package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type managedRequest struct {
	Store       string       `json:"store"`
	RunID       string       `json:"runID"`
	ExecutionID string       `json:"executionID"`
	Token       string       `json:"token"`
	Model       string       `json:"model,omitempty"`
	Runner      string       `json:"runner,omitempty"`
	Rex         *RexLocation `json:"rex,omitempty"`
}

func nodeName() string {
	if name := os.Getenv("WORKFLOW_NODE"); name != "" {
		return name
	}
	name, _ := os.Hostname()
	return strings.Split(name, ".")[0]
}
func (l *LocalExecutor) Director(ctx context.Context, e *Engine, runID string, x Execution) error {
	return l.launch(ctx, e, runID, x, true)
}
func (l *LocalExecutor) Actor(ctx context.Context, e *Engine, runID string, x Execution) error {
	return l.launch(ctx, e, runID, x, false)
}
func (l *LocalExecutor) launch(ctx context.Context, e *Engine, runID string, x Execution, director bool) error {
	if !director && x.Node != l.Node {
		return fmt.Errorf("workers must stay on Director node")
	}
	if l.Rex != nil {
		return l.launchRex(ctx, e, runID, x, director)
	}
	req := managedRequest{Store: e.Root, RunID: runID, ExecutionID: x.ExecutionID, Token: x.Token, Model: l.Model, Runner: l.AgentRunner}
	b, err := json.Marshal(req)
	if err != nil {
		return err
	}
	mode := "worker"
	if director {
		mode = "director"
	}
	var cmd *exec.Cmd
	if x.Node == l.Node {
		binary := l.Binary
		if binary == "" {
			binary, err = os.Executable()
			if err != nil {
				return err
			}
		}
		cmd = exec.Command(binary, mode, "--context-stdin")
	} else {
		if !validNode.MatchString(x.Node) {
			return fmt.Errorf("invalid SSH node name")
		}
		// Only fixed words enter SSH's remote shell; all context travels over stdin.
		cmd = exec.Command("ssh", "-oBatchMode=yes", "--", x.Node, "workflow", mode, "--context-stdin")
	}
	cmd.Stdin = bytes.NewReader(b)
	code, runErr := runProcess(ctx, cmd)
	return managedExit(ctx, e, x, code, runErr, cmd.Process != nil)
}
func managedExit(ctx context.Context, e *Engine, x Execution, code int, runErr error, started bool) error {
	if !started && runErr != nil {
		if err := e.endManaged(context.WithoutCancel(ctx), x.ExecutionID, x.Token, runErr); err != nil {
			return err
		}
		return runErr
	}
	if errors.Is(runErr, ErrUncertain) {
		return runErr
	}
	observed, readErr := e.Execution(x.ExecutionID)
	if readErr == nil && observed.ProcessState == "exited" {
		return nil
	}
	if runErr != nil || code != 0 {
		return fmt.Errorf("%w: Director/worker exit not confirmed (transport code %d): %s", ErrUncertain, code, observed.Reason)
	}
	return fmt.Errorf("%w: missing execution completion publication", ErrUncertain)
}
func (e *Engine) beginManaged(ctx context.Context, id, token, node, actor, runID string, placement *RexLocation) error {
	return e.tx(ctx, func(d *database) error {
		x, err := authorize(d, id, token)
		if err != nil {
			return err
		}
		if x.Actor != actor || x.Node != node || x.RunID != runID || x.ProcessState != "starting" {
			return fmt.Errorf("wrong actor/node or execution already started")
		}
		if (x.Rex == nil) != (placement == nil) || (x.Rex != nil && *x.Rex != *placement) {
			return fmt.Errorf("managed Rex placement differs from execution binding")
		}
		x.ProcessState = "running"
		x.PID = os.Getpid()
		d.Executions[id] = x
		return nil
	})
}
func (e *Engine) rejectStart(ctx context.Context, id, token string, cause error) error {
	return e.tx(context.WithoutCancel(ctx), func(d *database) error {
		x, ok := d.Executions[id]
		if !ok || token == "" || x.Token != token || x.ProcessState != "starting" {
			return nil
		}
		x.State = "failed"
		x.ProcessState = "exited"
		x.Reason = cause.Error()
		code := 1
		x.ExitCode = &code
		d.Executions[id] = x
		return nil
	})
}
func (e *Engine) endManaged(ctx context.Context, id, token string, runErr error) error {
	return e.tx(ctx, func(d *database) error {
		x, ok := d.Executions[id]
		if !ok || token == "" || x.Token != token {
			return fmt.Errorf("invalid execution capability")
		}
		r := d.Runs[x.RunID]
		uncertain := x.ProcessState == "unknown" || errors.Is(runErr, ErrUncertain)
		for _, child := range d.Executions {
			if child.ExecutionID != id && executionDescends(d, child.ExecutionID, id) && child.ProcessState != "exited" {
				uncertain = true
			}
		}
		x.ProcessState = "exited"
		if uncertain {
			x.ProcessState = "unknown"
		}
		x.State = r.State
		code := 0
		if runErr != nil {
			code = 1
			x.State = "failed"
			x.Reason = runErr.Error()
		} else if r.Reason != "" {
			x.Reason = r.Reason
		}
		x.ExitCode = &code
		d.Executions[id] = x
		return nil
	})
}
