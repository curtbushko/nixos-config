package workflow

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

var ErrNotDelivered = errors.New("workflow did not pass")

func deliveredResult(out io.Writer, r Run) error {
	if err := dump(out, r); err != nil {
		return err
	}
	if r.State != "completed" || r.Outcome != "pass" {
		return fmt.Errorf("%w: %s: %s", ErrNotDelivered, r.State, r.Reason)
	}
	return nil
}
func runtimeCommand(ctx context.Context, e *Engine, args []string, out, errout io.Writer) error {
	if len(args) < 2 {
		return fmt.Errorf("runtime start RUN, resume EXEC, or release STORY required")
	}
	opts := flag.NewFlagSet("runtime "+args[0], flag.ContinueOnError)
	opts.SetOutput(errout)
	if args[0] == "release" {
		expected := opts.String("execution", "", "expected current Director execution")
		if err := opts.Parse(args[2:]); err != nil {
			return err
		}
		if *expected == "" || opts.NArg() != 0 {
			return fmt.Errorf("release requires --execution ID")
		}
		if err := e.ReleaseStory(ctx, args[1], *expected); err != nil {
			return err
		}
		return dump(out, Values{"released": args[1]})
	}
	if args[0] != "start" && args[0] != "resume" {
		return fmt.Errorf("unknown Runtime operation")
	}
	model := opts.String("model", "", "live agent model")
	runner := opts.String("runner", "", "explicit trusted fixture adapter")
	rex := opts.Bool("rex", false, "place supervised actors in a local Story-named Rex session")
	rexSession := opts.String("rex-session", "", "explicit existing Story session ID when selection is ambiguous")
	runID, restartAt := "", ""
	if args[0] == "resume" {
		opts.StringVar(&runID, "run", "", "enclosing delivery run to restart")
		opts.StringVar(&restartAt, "restart-at", "", "earliest affected node")
	}
	if err := opts.Parse(args[2:]); err != nil {
		return err
	}
	if opts.NArg() != 0 || (*model == "") == (*runner == "") {
		return fmt.Errorf("choose exactly one of --model or --runner, without positional extras")
	}
	if *rexSession != "" && !*rex {
		return fmt.Errorf("--rex-session requires --rex")
	}
	if args[0] == "resume" && !*rex {
		old, err := e.Execution(args[1])
		if err != nil {
			return err
		}
		if old.Rex != nil {
			return fmt.Errorf("resuming a Rex-backed Director requires --rex; no headless fallback")
		}
	}
	node := nodeName()
	local := &LocalExecutor{Engine: e, Skills: os.Getenv("WORKFLOW_SKILL_ROOT"), Model: *model, AgentRunner: *runner, Node: node, RexSession: *rexSession}
	if *rex {
		var targetNode string
		if args[0] == "resume" {
			x, err := e.Execution(args[1])
			if err != nil {
				return err
			}
			targetNode = x.Node
		} else {
			r, err := e.Run(args[1])
			if err != nil {
				return err
			}
			targetNode, _ = r.Inputs["targetNode"].(string)
		}
		if targetNode != node {
			return fmt.Errorf("Rex requires Runtime on the assigned Director node %s; no remote placement or headless fallback", targetNode)
		}
		var err error
		local.Rex, err = discoverRex(ctx)
		if err != nil {
			return err
		}
		placementRunID := args[1]
		if args[0] == "resume" {
			old, err := e.Execution(args[1])
			if err != nil {
				return err
			}
			placementRunID = old.RunID
			if old.Rex != nil && old.Rex.Server == local.Rex.Server {
				local.Rex.SessionID = old.Rex.SessionID
			}
		}
		placementRun, err := e.Run(placementRunID)
		if err != nil {
			return err
		}
		local.Rex.SessionID, err = local.storyRexSession(ctx, e, placementRun)
		if err != nil {
			return err
		}
	}
	report := func(owner Execution, deliver func() (Run, error)) (Run, error) {
		if local.Rex != nil {
			return deliver() // The managed Director owns its visible coordination UI.
		}
		return reportDelivery(e, owner, errout, deliver)
	}
	if args[0] == "resume" {
		if runID == "" || restartAt == "" {
			return fmt.Errorf("resume requires --run and --restart-at")
		}
		session, err := e.ResumeDirector(ctx, ResumeRequest{ExecutionID: args[1], RunID: runID, RestartAt: restartAt, Node: node})
		if err != nil {
			return err
		}
		r, err := report(session.Runtime, func() (Run, error) {
			return e.ContinueDirector(ctx, session, local)
		})
		if err != nil {
			return err
		}
		return deliveredResult(out, r)
	}
	x, err := e.Runtime(ctx, args[1], node)
	if err != nil {
		return err
	}
	r, err := report(x, func() (Run, error) {
		r, driveErr := e.Drive(ctx, args[1], x.ExecutionID, x.Token, local)
		endErr := e.endManaged(context.WithoutCancel(ctx), x.ExecutionID, x.Token, driveErr)
		return r, errors.Join(driveErr, endErr)
	})
	if err != nil {
		return err
	}
	return deliveredResult(out, r)
}
func epicCommand(ctx context.Context, e *Engine, args []string, out, errout io.Writer) error {
	if len(args) < 2 || args[0] != "status" {
		return fmt.Errorf("epic status KEY --from STATUS --to STATUS required")
	}
	opts := flag.NewFlagSet("epic status", flag.ContinueOnError)
	opts.SetOutput(errout)
	from := opts.String("from", "", "expected current status")
	to := opts.String("to", "", "explicit human-selected status")
	if err := opts.Parse(args[2:]); err != nil {
		return err
	}
	if *from == "" || *to == "" || opts.NArg() != 0 {
		return fmt.Errorf("explicit --from and --to required")
	}
	if err := e.SetEpicStatus(ctx, args[1], *from, *to); err != nil {
		return err
	}
	return dump(out, Values{"key": args[1], "status": *to})
}
