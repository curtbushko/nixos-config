package workflow

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
)

type ResumeRequest struct{ ExecutionID, RunID, RestartAt, Node string }
type Resumption struct {
	Runtime, Director Execution
	ParentRunID       string
	Step              Step
}

func quietStory(d *database, key string) error {
	for _, x := range d.Executions {
		if d.Runs[x.RunID].StoryKey == key && x.ProcessState != "exited" {
			return fmt.Errorf("quiescence not established for execution %s", x.ExecutionID)
		}
	}
	return nil
}
func storyResource(d *database, owner, key string) bool {
	if runID := leaseRun(owner); runID != "" {
		return d.Runs[runID].StoryKey == key
	}
	return d.Runs[d.Executions[owner].RunID].StoryKey == key
}
func retireStory(d *database, key string) {
	for id, x := range d.Executions {
		if d.Runs[x.RunID].StoryKey == key {
			x.Token = ""
			d.Executions[id] = x
		}
	}
	for resource, owner := range d.Resources {
		if storyResource(d, owner, key) {
			delete(d.Resources, resource)
		}
	}
}
func invalidated(t Template, start string) map[string]bool {
	reset := map[string]bool{start: true}
	changed := true
	for changed {
		changed = false
		for _, s := range t.Steps {
			for _, need := range s.Needs {
				if reset[need] && !reset[s.ID] {
					reset[s.ID] = true
					changed = true
				}
			}
		}
		for _, g := range t.Children {
			id := "children." + g.ID
			for _, need := range g.Needs {
				if reset[need] && !reset[id] {
					reset[id] = true
					changed = true
				}
			}
		}
	}
	return reset
}
func dependentGroupReplan(t Template, r Run, start string) error {
	reset := invalidated(t, start)
	for _, g := range t.Children {
		id := "children." + g.ID
		if reset[id] && start != id && len(r.Children[g.ID]) > 0 {
			return fmt.Errorf("dependent child group %s requires explicit replan/new run; no stale child evidence reuse", g.ID)
		}
	}
	return nil
}
func restart(d *database, r *Run, start string) error {
	t := d.Templates[r.Template.String()].Template
	exists := false
	for _, s := range t.Steps {
		exists = exists || s.ID == start
	}
	for _, g := range t.Children {
		exists = exists || "children."+g.ID == start
	}
	if !exists {
		return fmt.Errorf("unknown restart node")
	}
	reset := invalidated(t, start)
	if err := dependentGroupReplan(t, *r, start); err != nil {
		return err
	}
	var findings []any
	for _, result := range r.Steps {
		if value, ok := result.Outputs["findings"]; ok {
			if list, ok := value.([]any); ok {
				findings = append(findings, list...)
			} else {
				findings = append(findings, value)
			}
		}
	}
	if len(findings) > 0 {
		r.Inputs["feedback"] = findings
	}
	for _, s := range t.Steps {
		if s.Action.Role == "builder" && reset[s.ID] {
			if revision := r.Steps[s.ID].Outputs["revision"]; revision != nil {
				r.Inputs["previousCandidate"] = revision
				r.Inputs["sourceRevision"] = revision
			}
		}
	}
	for _, s := range t.Steps {
		if s.Action.Command == "workflow-integrate" && r.Steps[s.ID].Outputs["targetRevision"] != nil {
			for _, builder := range t.Steps {
				if builder.Action.Role == "builder" && reset[builder.ID] {
					r.Inputs["sourceRevision"] = r.Steps[s.ID].Outputs["targetRevision"]
				}
			}
		}
	}
	if strings.HasPrefix(start, "children.") {
		if err := resetGroup(d, r, strings.TrimPrefix(start, "children.")); err != nil {
			return err
		}
	}
	for id := range reset {
		if _, ok := r.Steps[id]; ok {
			r.Steps[id] = Result{State: "pending"}
		}
	}
	r.State = "in-progress"
	r.Outcome = ""
	r.Outputs = nil
	r.Reason = ""
	return nil
}

// Resume is an explicit operator action, never failure detection or takeover.
// It preserves node, scope, pinned versions, prior valid results and budgets.
func (e *Engine) ResumeDirector(ctx context.Context, req ResumeRequest) (Resumption, error) {
	var res Resumption
	err := e.tx(ctx, func(d *database) error {
		old, ok := d.Executions[req.ExecutionID]
		if !ok || old.Actor != "director" {
			return fmt.Errorf("expected Director execution")
		}
		root := d.Runs[old.RunID]
		key := root.StoryKey
		claim, ok := d.Claims[key]
		if !ok || claim.ExecutionID != old.ExecutionID {
			return fmt.Errorf("Story claim changed; refusing stale recovery")
		}
		if !validNode.MatchString(req.Node) {
			return fmt.Errorf("valid Runtime node required")
		}
		if err := quietStory(d, key); err != nil {
			return err
		}
		if root.State == "completed" && root.Outcome == "pass" {
			return fmt.Errorf("successful run is already complete; prepare a new run for rework")
		}
		if claim.ScopeHash != scopeHash(encode(d.Items[key])) {
			return fmt.Errorf("Story scope changed; release and explicitly prepare a new run")
		}
		if err := currentTree(d, root, map[string]bool{}); err != nil {
			return err
		}
		target, ok := d.Runs[req.RunID]
		if !ok || !descends(d, target.RunID, root.RunID) {
			return fmt.Errorf("restart run is outside this Director")
		}
		t := d.Templates[target.Template.String()].Template
		if t.Profile != "delivery" && !(target.RunID == root.RunID && t.Role == "director") {
			return fmt.Errorf("restart the enclosing delivery role step, not an old worker execution")
		}
		parent, ok := d.Runs[root.ParentRunID]
		if !ok || d.Templates[parent.Template.String()].Template.Profile != "runtime" {
			return fmt.Errorf("resumption requires the original Runtime dispatch run")
		}
		found := false
		for _, s := range d.Templates[parent.Template.String()].Template.Steps {
			result := parent.Steps[s.ID]
			if s.Action.Role == "director" && len(result.Runs) == 1 && result.Runs[0] == root.RunID {
				res.Step = s
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("missing original Director dispatch binding")
		}
		if err := restart(d, &target, req.RestartAt); err != nil {
			return err
		}
		d.Runs[target.RunID] = target
		child := target
		for child.RunID != root.RunID {
			ancestor := d.Runs[child.ParentRunID]
			at := d.Templates[ancestor.Template.String()].Template
			for _, g := range at.Children {
				for _, id := range ancestor.Children[g.ID] {
					if id == child.RunID {
						if err := dependentGroupReplan(at, ancestor, "children."+g.ID); err != nil {
							return err
						}
						for resetID := range invalidated(at, "children."+g.ID) {
							if _, ok := ancestor.Steps[resetID]; ok {
								ancestor.Steps[resetID] = Result{State: "pending"}
							}
						}
					}
				}
			}
			ancestor.State = "in-progress"
			ancestor.Outcome = ""
			ancestor.Outputs = nil
			ancestor.Reason = ""
			d.Runs[ancestor.RunID] = ancestor
			child = ancestor
		}
		retireStory(d, key)
		if _, err := reserve(d, parent, res.Step, stepLease(parent.RunID, res.Step.ID)); err != nil {
			return err
		}
		runtime := Execution{ExecutionID: newID("exec-"), RunID: parent.RunID, Actor: "runtime", Kind: "agent", Node: req.Node, State: "in-progress", ProcessState: "running", Token: newID("cap-"), PID: os.Getpid()}
		director := Execution{ExecutionID: newID("exec-"), RunID: root.RunID, Actor: "director", Role: "director", Kind: "agent", Node: old.Node, SupervisorExecutionID: runtime.ExecutionID, State: "in-progress", ProcessState: "starting", Token: newID("cap-")}
		d.Executions[runtime.ExecutionID] = runtime
		d.Executions[director.ExecutionID] = director
		claim.ExecutionID = director.ExecutionID
		d.Claims[key] = claim
		result := parent.Steps[res.Step.ID]
		result.State = "in-progress"
		result.Outcome = ""
		result.Outputs = nil
		result.Reason = ""
		result.Executions = []string{director.ExecutionID}
		parent.Steps[res.Step.ID] = result
		parent.State = "in-progress"
		parent.Outcome = ""
		parent.Outputs = nil
		parent.Reason = ""
		d.Runs[parent.RunID] = parent
		res.Runtime = runtime
		res.Director = director
		res.ParentRunID = parent.RunID
		return nil
	})
	return res, err
}
func (e *Engine) ContinueDirector(ctx context.Context, res Resumption, executor Executor) (Run, error) {
	state, err := e.read()
	if err != nil {
		return Run{}, err
	}
	currentRuntime, err := authorize(&state, res.Runtime.ExecutionID, res.Runtime.Token)
	if err != nil {
		return Run{}, err
	}
	currentDirector, ok := state.Executions[res.Director.ExecutionID]
	if !ok || currentDirector.Actor != "director" || currentDirector.Token != res.Director.Token || currentDirector.SupervisorExecutionID != currentRuntime.ExecutionID || currentDirector.RunID != res.Director.RunID || currentRuntime.Actor != "runtime" || currentRuntime.RunID != res.ParentRunID {
		return Run{}, fmt.Errorf("resumption identity/supervision mismatch")
	}
	stored := state.Runs[res.ParentRunID]
	found := false
	for _, s := range state.Templates[stored.Template.String()].Template.Steps {
		result := stored.Steps[s.ID]
		if s.Action.Role == "director" && len(result.Runs) == 1 && result.Runs[0] == currentDirector.RunID {
			res.Step = s
			found = true
			break
		}
	}
	if !found {
		return Run{}, fmt.Errorf("resumption dispatch binding is missing")
	}
	res.Director = currentDirector
	res.Runtime = currentRuntime
	var launchErr error
	if transport, ok := executor.(RemoteExecutor); ok {
		launchErr = transport.Director(ctx, e, res.Director.RunID, res.Director)
	} else if res.Director.Node == res.Runtime.Node {
		_, launchErr = e.Drive(ctx, res.Director.RunID, res.Director.ExecutionID, res.Director.Token, executor)
	} else {
		launchErr = fmt.Errorf("remote Director transport unavailable")
	}
	parent, err := e.Run(res.ParentRunID)
	if err != nil {
		return parent, err
	}
	quiet, err := e.settleRole(ctx, parent, res.Step, res.Runtime, []Execution{res.Director}, []bool{true}, []error{launchErr})
	if err != nil {
		return parent, err
	}
	if !quiet {
		err = e.block(context.WithoutCancel(ctx), parent.RunID, "owned actor/transport quiescence is unverified")
	} else if launchErr != nil {
		err = e.block(context.WithoutCancel(ctx), parent.RunID, launchErr.Error())
	} else {
		err = e.aggregateRole(ctx, parent.RunID, res.Step, []string{res.Director.RunID}, []Execution{res.Director}, res.Runtime)
	}
	if err == nil && quiet && launchErr == nil {
		parent, err = e.Drive(ctx, parent.RunID, res.Runtime.ExecutionID, res.Runtime.Token, executor)
	}
	if err != nil {
		err = errors.Join(err, e.blockOwned(ctx, parent.RunID, res.Runtime.ExecutionID, res.Runtime.Token, err.Error()))
	}
	if current, readErr := e.Run(parent.RunID); readErr == nil {
		parent = current
	} else {
		err = errors.Join(err, readErr)
	}
	endErr := e.endManaged(context.WithoutCancel(ctx), res.Runtime.ExecutionID, res.Runtime.Token, err)
	return parent, errors.Join(err, endErr)
}
func (e *Engine) ReleaseStory(ctx context.Context, storyKey, expectedExecutionID string) error {
	return e.tx(ctx, func(d *database) error {
		owner, ok := d.Claims[storyKey]
		if !ok || owner.ExecutionID != expectedExecutionID {
			return fmt.Errorf("Story claim changed; expected current execution")
		}
		if err := quietStory(d, storyKey); err != nil {
			return err
		}
		retireStory(d, storyKey)
		delete(d.Claims, storyKey)
		for id, r := range d.Runs {
			if r.StoryKey == storyKey && (r.State == "pending" || r.State == "in-progress" || r.State == "blocked") {
				r.State = "cancelled"
				r.Outcome = "unverified"
				r.Reason = "explicit operator release; prepare a new run"
				d.Runs[id] = r
			}
		}
		return nil
	})
}
