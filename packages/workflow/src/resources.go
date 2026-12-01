package workflow

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

func stepLease(runID, stepID string) string { return "step:" + runID + ":" + stepID }
func leaseRun(owner string) string {
	parts := strings.Split(owner, ":")
	if len(parts) == 3 && parts[0] == "step" {
		return parts[1]
	}
	return ""
}
func resourceState(d *database, owner string) string {
	if x, ok := d.Executions[owner]; ok {
		return x.ProcessState
	}
	parts := strings.Split(owner, ":")
	if len(parts) != 3 || parts[0] != "step" {
		return "unknown"
	}
	run, ok := d.Runs[parts[1]]
	if !ok {
		return "unknown"
	}
	result := run.Steps[parts[2]]
	if result.State != "in-progress" {
		return "unknown"
	}
	if claim, ok := d.Claims[run.StoryKey]; ok {
		state := d.Executions[claim.ExecutionID].ProcessState
		if state != "running" && state != "starting" {
			return "unknown"
		}
	}
	for _, id := range result.Executions {
		state := d.Executions[id].ProcessState
		if state == "unknown" || state == "" {
			return "unknown"
		}
	}
	return "running"
}
func reserve(d *database, r Run, s Step, owner string) ([]string, error) {
	var keys []string
	for _, res := range s.Resources {
		value, err := Resolve(res.Resource, scopeFor(d, r))
		if err != nil {
			return nil, err
		}
		key := digest(value)
		if holder, ok := d.Resources[key]; ok && holder != owner {
			if ancestor := leaseRun(holder); ancestor != "" && descends(d, r.RunID, ancestor) {
				return nil, fmt.Errorf("nested exclusive resource duplicates an ancestor step reservation")
			}
			state := resourceState(d, holder)
			if state != "starting" && state != "running" {
				return nil, fmt.Errorf("%w: reservation %s requires explicit quiescence/release", ErrUncertain, holder)
			}
			return nil, fmt.Errorf("%w: held by %s", ErrResourceBusy, holder)
		}
		keys = append(keys, key)
	}
	for _, key := range keys {
		d.Resources[key] = owner
	}
	return keys, nil
}
func releaseResources(d *database, keys []string, owner string) {
	for _, key := range keys {
		if d.Resources[key] == owner {
			delete(d.Resources, key)
		}
	}
}

// Physical exit observations survive rejected/stale workflow results. They do
// not grant permission to publish a pass or mutate issue status.
func (e *Engine) settleLeaf(ctx context.Context, task Task, keys []string, executeErr error) error {
	return e.tx(context.WithoutCancel(ctx), func(d *database) error {
		x, ok := d.Executions[task.Execution.ExecutionID]
		if !ok || x.Token != task.Execution.Token {
			return fmt.Errorf("execution identity changed before exit publication")
		}
		uncertain := errors.Is(executeErr, ErrUncertain)
		if task.Step.Kind == "command" {
			x.ProcessState = "exited"
			x.State = "completed"
			if executeErr != nil {
				x.State = "failed"
			}
		}
		if uncertain {
			x.ProcessState = "unknown"
		}
		if executeErr != nil {
			x.Reason = executeErr.Error()
		}
		d.Executions[x.ExecutionID] = x
		if !uncertain {
			releaseResources(d, keys, x.ExecutionID)
		}
		return nil
	})
}
func (e *Engine) settleRole(ctx context.Context, r Run, s Step, owner Execution, executions []Execution, started []bool, launchErrors []error) (bool, error) {
	quiet := true
	err := e.tx(context.WithoutCancel(ctx), func(d *database) error {
		for i, original := range executions {
			x := d.Executions[original.ExecutionID]
			if x.Token != original.Token {
				return fmt.Errorf("execution identity changed before group settlement")
			}
			err := launchErrors[i]
			if !started[i] {
				x.ProcessState = "exited"
				x.State = "failed"
				x.Reason = "cancelled before dispatch"
			}
			if errors.Is(err, ErrUncertain) {
				quiet = false
			}
			if x.ProcessState != "exited" {
				if errors.Is(err, ErrUncertain) || x.ProcessState == "unknown" {
					x.ProcessState = "unknown"
				} else {
					x.ProcessState = "exited"
					if err != nil {
						x.State = "failed"
						x.Reason = err.Error()
					}
				}
			}
			if x.ProcessState != "exited" {
				quiet = false
			}
			d.Executions[x.ExecutionID] = x
		}
		if quiet {
			lease := stepLease(r.RunID, s.ID)
			for key, holder := range d.Resources {
				if holder == lease {
					delete(d.Resources, key)
				}
			}
		} else {
			current := d.Executions[owner.ExecutionID]
			current.ProcessState = "unknown"
			current.Reason = "owned actor/transport quiescence is unverified"
			d.Executions[current.ExecutionID] = current
		}
		return nil
	})
	return quiet, err
}
