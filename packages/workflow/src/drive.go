package workflow

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Executors return only after their owned writer stopped. ErrUncertain preserves
// resource reservations and blocks replay when remote/process exit is unknown.
var ErrUncertain = errors.New("execution exit is uncertain")
var ErrResourceBusy = errors.New("exclusive resource is busy")

type Task struct {
	RunID          string          `json:"runID"`
	Step           Step            `json:"step"`
	Inputs         Values          `json:"inputs"`
	Execution      Execution       `json:"execution"`
	Workspace      string          `json:"workspace"`
	ReviewEvidence *ReviewEvidence `json:"reviewEvidence,omitempty"`
}
type Executor interface {
	Execute(context.Context, Task) (Result, error)
}

func (e *Engine) Drive(ctx context.Context, runID, executionID, token string, executor Executor) (out Run, returnErr error) {
	defer func() {
		if returnErr != nil {
			if err := e.blockOwned(ctx, runID, executionID, token, returnErr.Error()); err != nil {
				returnErr = errors.Join(returnErr, err)
			}
			if current, err := e.Run(runID); err == nil {
				out = current
			}
		}
	}()
	if executor == nil {
		return Run{}, fmt.Errorf("executor required")
	}
	_, sharedCheckout := executor.(*LocalExecutor)
	for {
		if err := ctx.Err(); err != nil {
			return Run{}, err
		}
		d, err := e.read()
		if err != nil {
			return Run{}, err
		}
		x, err := authorize(&d, executionID, token)
		if err != nil {
			return Run{}, err
		}
		r, ok := d.Runs[runID]
		if !ok {
			return r, fmt.Errorf("unknown run")
		}
		// A Director drives its logical descendants; an assigned worker only its own run.
		if x.Actor != "director" && x.RunID != runID {
			return r, fmt.Errorf("assignment does not own this run")
		}
		if x.Actor == "director" && r.StoryKey != d.Runs[x.RunID].StoryKey {
			return r, fmt.Errorf("Director cannot leave its Story")
		}
		if err = currentInputs(&d, r); err != nil {
			return r, err
		}
		if r.State == "completed" || r.State == "cancelled" || r.State == "failed" || r.State == "blocked" {
			return r, nil
		}
		t := d.Templates[r.Template.String()].Template
		if t.Profile == "agent" {
			if t.Role == "director" {
				if x.Actor != "director" || x.RunID != runID {
					return r, fmt.Errorf("Director workflow requires its own Director context")
				}
			} else if x.Actor != "sub-agent" || x.RunID != runID || x.Role != t.Role {
				return r, fmt.Errorf("agent workflow requires its own isolated role context")
			}
		}
		if t.Profile == "runtime" && x.Actor != "runtime" {
			return r, fmt.Errorf("only Runtime executes dispatch workflows")
		}
		if t.IssueType == "Epic" {
			return r, fmt.Errorf("Epic scope is human-owned; no automatic Epic delivery")
		}
		if err = e.tx(ctx, func(db *database) error {
			v := db.Runs[runID]
			v.State = "in-progress"
			v.Node = x.Node
			applyTransitions(db, &v, t, true)
			db.Runs[runID] = v
			return nil
		}); err != nil {
			return r, err
		}
		progress := false
		// Child composition creates no actor. The same Director drives these runs.
		for _, group := range t.Children {
			made, err := e.children(ctx, runID, group, x, sharedCheckout)
			if err != nil {
				return r, err
			}
			progress = progress || made
			currentState, readErr := e.read()
			if readErr != nil {
				return r, readErr
			}
			current := currentState.Runs[runID]
			if current.State == "blocked" {
				return current, nil
			}
			if !requirementsMet(&currentState, current, needsGate(group.Needs)) {
				continue
			}
			for _, childID := range current.Children[group.ID] {
				before, readErr := e.Run(childID)
				if readErr != nil {
					return r, readErr
				}
				if terminal(before.State) || before.State == "blocked" {
					continue
				}
				after, err := e.Drive(ctx, childID, executionID, token, executor)
				if err != nil {
					return r, err
				}
				if digest(before) != digest(after) {
					progress = true
				}
			}
		}
		d, err = e.read()
		if err != nil {
			return r, err
		}
		r = d.Runs[runID]
		if reason := childProblem(&d, r); reason != "" {
			if err := e.block(ctx, runID, reason); err != nil {
				return r, err
			}
			return e.Run(runID)
		}
		if !workReady(&d, r) {
			return r, nil
		}
		for _, s := range t.Steps {
			result := r.Steps[s.ID]
			if result.State != "pending" || !requirementsMet(&d, r, needsGate(s.Needs)) {
				continue
			}
			if s.Action.Role != "" {
				err = e.performRole(ctx, r, s, x, executor)
			} else {
				err = e.performLeaf(ctx, r, s, x, executor)
			}
			if errors.Is(err, ErrResourceBusy) {
				if waitErr := e.waiting(ctx, runID, s.ID, err.Error()); waitErr != nil {
					return r, waitErr
				}
				continue
			}
			if errors.Is(err, ErrUncertain) {
				if blockErr := e.block(context.WithoutCancel(ctx), runID, err.Error()); blockErr != nil {
					return r, blockErr
				}
				return e.Run(runID)
			}
			if err != nil {
				return r, err
			}
			progress = true
			r, err = e.Run(runID)
			if err != nil {
				return r, err
			}
			result = r.Steps[s.ID]
			if result.Outcome == "fail" && s.OnFailure != "" {
				if err = e.recover(ctx, runID, s, t.Recovery[s.OnFailure]); err != nil {
					return r, err
				}
				break
			}
			if result.State == "blocked" || result.Outcome == "unverified" {
				if err = e.block(ctx, runID, result.Reason); err != nil {
					return r, err
				}
				return e.Run(runID)
			}
			if result.Outcome == "fail" {
				if err = e.finish(ctx, runID, "fail", x); err != nil {
					return r, err
				}
				return e.Run(runID)
			}
		}
		d, err = e.read()
		if err != nil {
			return r, err
		}
		r = d.Runs[runID]
		if r.State == "blocked" {
			return r, nil
		}
		all := true
		for _, s := range t.Steps {
			v := r.Steps[s.ID]
			all = all && v.State == "completed" && v.Outcome == "pass"
		}
		for _, g := range t.Children {
			all = all && groupPassed(&d, r, g)
		}
		if all && requirementsMet(&d, r, t.Completion.Requires) {
			if err = e.finish(ctx, runID, "pass", x); err != nil {
				if errors.Is(err, ErrResourceBusy) {
					if waitErr := e.tx(ctx, func(d *database) error {
						current := d.Runs[runID]
						current.Reason = err.Error()
						d.Runs[runID] = current
						return nil
					}); waitErr != nil {
						return r, waitErr
					}
					return e.Run(runID)
				}
				return r, err
			}
			return e.Run(runID)
		}
		if !progress {
			return r, nil
		}
	}
}
func terminal(state string) bool {
	return state == "completed" || state == "failed" || state == "cancelled"
}
func needsGate(needs []string) []Requirement {
	out := make([]Requirement, len(needs))
	for i, n := range needs {
		out[i] = Requirement{n, "pass"}
	}
	return out
}
func requirementsMet(d *database, r Run, needs []Requirement) bool {
	for _, n := range needs {
		if strings.HasPrefix(n.Step, "children.") {
			name := strings.TrimPrefix(n.Step, "children.")
			found := false
			for _, g := range d.Templates[r.Template.String()].Template.Children {
				if g.ID == name {
					found = groupPassed(d, r, g)
				}
			}
			if !found || n.Outcome != "pass" {
				return false
			}
		} else {
			s, ok := r.Steps[n.Step]
			if !ok || s.State != "completed" || string(s.Outcome) != n.Outcome {
				return false
			}
		}
	}
	return true
}
func scopeFor(d *database, r Run) Values {
	steps := Values{}
	for key, result := range r.Steps {
		steps[key] = encode(result)
	}
	children := Values{}
	for group, ids := range r.Children {
		outputs := Values{}
		for _, id := range ids {
			for key, value := range d.Runs[id].Outputs {
				list, _ := outputs[key].([]any)
				outputs[key] = append(list, value)
			}
		}
		children[group] = Values{"outputs": outputs}
	}
	return Values{"inputs": r.Inputs, "steps": steps, "children": children}
}
func category(d *database, w WorkItem) StatusCategory {
	found := false
	var result StatusCategory
	for _, inst := range d.Templates {
		if inst.Template.IssueType == w.IssueType {
			for _, s := range inst.Template.Statuses {
				if s.Name == w.Status {
					if found && result != s.Category {
						return ""
					}
					found = true
					result = s.Category
				}
			}
		}
	}
	if found {
		return result
	}
	if w.Status == "Done" {
		return "Done"
	}
	return ""
}
func workReady(d *database, r Run) bool {
	key := ""
	if w := asValues(r.Inputs["workItem"]); w != nil {
		key, _ = w["key"].(string)
	}
	if key == "" {
		return true
	}
	for _, w := range d.Items {
		for _, l := range w.IssueLinks {
			if l.Type == "blocks" && (l.Key == key || l.Key == r.StoryKey) && !delivered(d, w) {
				return false
			}
			if l.Type == "is blocked by" && (w.Key == key || w.Key == r.StoryKey) && !delivered(d, d.Items[l.Key]) {
				return false
			}
		}
	}
	return true
}
func groupKey(value any) string {
	if key, ok := value.(string); ok {
		return key
	}
	key, _ := asValues(value)["key"].(string)
	return key
}
func groupItems(d *database, r Run, g Child) ([]any, error) {
	v, err := Resolve(g.ForEach, scopeFor(d, r))
	if err != nil {
		return nil, err
	}
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("forEach requires a list")
	}
	seen := map[string]bool{}
	for _, entry := range list {
		key := groupKey(entry)
		if !itemKey.MatchString(key) || seen[key] {
			return nil, fmt.Errorf("forEach requires distinct work-item keys")
		}
		seen[key] = true
	}
	return list, nil
}
func groupPassed(d *database, r Run, g Child) bool {
	list, err := groupItems(d, r, g)
	if err != nil || len(list) != len(r.Children[g.ID]) {
		return false
	}
	expected := map[string]bool{}
	for _, entry := range list {
		expected[groupKey(entry)] = true
	}
	for _, id := range r.Children[g.ID] {
		c := d.Runs[id]
		key := groupKey(c.Inputs["workItem"])
		if !expected[key] {
			return false
		}
		delete(expected, key)
		if c.State != "completed" || c.Outcome != "pass" || currentTree(d, c, map[string]bool{}) != nil {
			return false
		}
	}
	return true
}
func (e *Engine) children(ctx context.Context, runID string, g Child, owner Execution, serial bool) (bool, error) {
	made := false
	err := e.tx(ctx, func(d *database) error {
		r := d.Runs[runID]
		if err := currentInputs(d, r); err != nil {
			return err
		}
		if !workReady(d, r) || !requirementsMet(d, r, needsGate(g.Needs)) {
			return nil
		}
		list, err := groupItems(d, r, g)
		if err != nil {
			return err
		}
		existing := map[string]bool{}
		for _, id := range r.Children[g.ID] {
			if serial && (d.Runs[id].State != "completed" || d.Runs[id].Outcome != "pass") {
				return nil
			}
			item := asValues(d.Runs[id].Inputs["workItem"])
			key, _ := item["key"].(string)
			existing[key] = true
		}
		for _, entry := range list {
			key, ok := entry.(string)
			if !ok {
				key, _ = asValues(entry)["key"].(string)
			}
			w, ok := d.Items[key]
			if !ok {
				return fmt.Errorf("unknown child work item")
			}
			if !(w.IssueType == "Story" && w.Key == r.StoryKey || w.IssueType == "Sub-task" && w.Parent == r.StoryKey) {
				return fmt.Errorf("child work item is outside the Story")
			}
			if existing[key] {
				continue
			}
			probe := Run{Inputs: Values{"workItem": encode(w)}, StoryKey: r.StoryKey}
			if !workReady(d, probe) {
				continue
			}
			input := Values{}
			ct := d.Templates[g.Template.String()].Template
			for name := range ct.Inputs {
				if v, ok := r.Inputs[name]; ok {
					input[name] = v
				}
			}
			input["workItem"] = encode(w)
			if len(g.Inputs) > 0 {
				v, err := Resolve(g.Inputs, scopeFor(d, r))
				if err != nil {
					return err
				}
				for k, x := range asValues(v) {
					input[k] = x
				}
			}
			// Only default source inheritance follows the live target; explicit
			// template mappings remain literal/version-bound dataflow bindings.
			if target, ok := object(input["integrationTarget"]); ok && g.Inputs["sourceRevision"] == nil {
				normalized, err := materialize(d, map[string]Contract{"target": {Type: "integration-target"}}, Values{"target": target})
				if err != nil {
					return err
				}
				target = asValues(normalized["target"])
				input["integrationTarget"] = target
				var binding Target
				if err := convert(target, &binding); err != nil {
					return err
				}
				resources, err := targetResources(ctx, binding)
				if err != nil {
					return err
				}
				keys, lockErr := reserve(d, r, Step{Resources: resources}, owner.ExecutionID)
				if errors.Is(lockErr, ErrResourceBusy) {
					d.Runs[runID] = r
					return nil
				}
				if lockErr != nil {
					return lockErr
				}
				if lockErr == nil {
					rev, readErr := targetRevision(ctx, target)
					if readErr != nil {
						if errors.Is(readErr, ErrUncertain) {
							x := d.Executions[owner.ExecutionID]
							x.ProcessState = "unknown"
							x.Reason = readErr.Error()
							d.Executions[x.ExecutionID] = x
							d.Runs[runID] = blockedRun(r, readErr.Error())
							return nil
						}
						return readErr
					}
					input["sourceRevision"] = encode(rev)
					releaseResources(d, keys, owner.ExecutionID)
				}
			}
			bindings := r.Bindings
			if b, ok := r.ChildBindings[key]; ok {
				bindings = b
			}
			child, err := create(d, CreateRequest{Template: g.Template, ParentRunID: r.RunID, Inputs: input, Bindings: bindings, ChildBindings: r.ChildBindings})
			if err != nil {
				return err
			}
			child.Node = r.Node
			d.Runs[child.RunID] = child
			r.Children[g.ID] = append(r.Children[g.ID], child.RunID)
			existing[key] = true
			made = true
			if serial {
				break
			}
		}
		d.Runs[runID] = r
		return nil
	})
	return made, err
}
func (e *Engine) performRole(ctx context.Context, r Run, s Step, owner Execution, executor Executor) error {
	if owner.Actor == "sub-agent" {
		return fmt.Errorf("sub-agents cannot create nested actors")
	}
	var ids []string
	var executions []Execution
	err := e.tx(ctx, func(d *database) error {
		if _, err := authorize(d, owner.ExecutionID, owner.Token); err != nil {
			return err
		}
		live := d.Runs[r.RunID]
		if live.Steps[s.ID].State != "pending" {
			return fmt.Errorf("step already dispatched")
		}
		resolved, err := Resolve(s.Inputs, scopeFor(d, live))
		if err != nil {
			return err
		}
		if err := currentInputs(d, live); err != nil {
			return err
		}
		input := asValues(resolved)
		if _, err := reserve(d, live, s, stepLease(live.RunID, s.ID)); err != nil {
			return err
		}
		for _, binding := range live.Bindings[s.Action.Role] {
			ct := d.Templates[binding.Template.String()].Template
			values := Values{}
			for name := range ct.Inputs {
				if v, ok := live.Inputs[name]; ok {
					values[name] = v
				}
			}
			for k, v := range input {
				values[k] = v
			}
			if binding.Inputs != nil {
				v, err := Resolve(binding.Inputs, scopeFor(d, live))
				if err != nil {
					return err
				}
				for k, x := range asValues(v) {
					if original, reserved := values[k]; reserved && digest(original) != digest(x) {
						return fmt.Errorf("binding cannot replace resolved input %s", k)
					}
					values[k] = x
				}
			}
			child, err := create(d, CreateRequest{Template: binding.Template, ParentRunID: live.RunID, Inputs: values, Bindings: live.Bindings, ChildBindings: live.ChildBindings})
			if err != nil {
				return err
			}
			actor := "sub-agent"
			node := owner.Node
			if s.Action.Role == "director" {
				if owner.Actor != "runtime" || s.Action.Placement == nil {
					return fmt.Errorf("only Runtime places Directors")
				}
				actor = "director"
				v, err := Resolve(s.Action.Placement.Node, scopeFor(d, live))
				if err != nil {
					return err
				}
				node, _ = v.(string)
				if !validNode.MatchString(node) {
					return fmt.Errorf("valid node required")
				}
				if _, ok := d.Claims[child.StoryKey]; ok {
					return fmt.Errorf("Story already owned")
				}
			}
			x := Execution{ExecutionID: newID("exec-"), RunID: child.RunID, Actor: actor, Role: s.Action.Role, Kind: "agent", Node: node, SupervisorExecutionID: owner.ExecutionID, State: "in-progress", ProcessState: "starting", Token: newID("cap-")}
			if actor == "director" {
				d.Claims[child.StoryKey] = claim{ExecutionID: x.ExecutionID, RunID: child.RunID, ScopeHash: scopeHash(encode(d.Items[child.StoryKey]))}
			}
			child.Node = node
			d.Runs[child.RunID] = child
			d.Executions[x.ExecutionID] = x
			ids = append(ids, child.RunID)
			executions = append(executions, x)
		}
		if len(ids) == 0 {
			return fmt.Errorf("missing role binding")
		}
		var executionIDs []string
		for _, x := range executions {
			executionIDs = append(executionIDs, x.ExecutionID)
		}
		live.Steps[s.ID] = Result{State: "in-progress", Inputs: input, InputDigest: digest(input), Runs: ids, Executions: executionIDs}
		d.Runs[live.RunID] = live
		return nil
	})
	if err != nil {
		return err
	}
	// Fresh independent contexts; no reviewer receives another reviewer's output.
	started := make([]bool, len(ids))
	launchErrors := make([]error, len(ids))
	launchErr := parallel(ctx, len(ids), parallelism(executor), func(i int) error {
		started[i] = true
		id := ids[i]
		x := executions[i]
		var launchErr error
		if transport, ok := executor.(RemoteExecutor); ok && x.Actor == "director" {
			launchErr = transport.Director(ctx, e, id, x)
		} else if transport, ok := executor.(ActorExecutor); ok && x.Actor == "sub-agent" {
			launchErr = transport.Actor(ctx, e, id, x)
		} else if x.Node != owner.Node {
			launchErr = fmt.Errorf("remote Director transport unavailable")
		} else {
			_, launchErr = e.Drive(ctx, id, x.ExecutionID, x.Token, executor)
		}
		launchErrors[i] = launchErr
		return launchErr
	})
	quiet, err := e.settleRole(ctx, r, s, owner, executions, started, launchErrors)
	if err != nil {
		return err
	}
	if !quiet {
		return e.block(context.WithoutCancel(ctx), r.RunID, "owned actor/transport quiescence is unverified")
	}
	if launchErr != nil {
		return e.block(context.WithoutCancel(ctx), r.RunID, launchErr.Error())
	}
	return e.aggregateRole(ctx, r.RunID, s, ids, executions, owner)
}
func (e *Engine) aggregateRole(ctx context.Context, runID string, s Step, ids []string, executions []Execution, owner Execution) error {
	return e.tx(ctx, func(d *database) error {
		if _, err := authorize(d, owner.ExecutionID, owner.Token); err != nil {
			return err
		}
		live := d.Runs[runID]
		if err := currentInputs(d, live); err != nil {
			return err
		}
		result := live.Steps[s.ID]
		if result.State != "in-progress" || digest(result.Runs) != digest(ids) {
			return fmt.Errorf("stale group result binding")
		}
		result.State = "completed"
		result.Outcome = "pass"
		result.Outputs = Values{}
		for i, id := range ids {
			child := d.Runs[id]
			x := d.Executions[executions[i].ExecutionID]
			if x.State != "failed" && x.State != "cancelled" {
				x.State = child.State
			}
			if x.ProcessState != "unknown" {
				x.ProcessState = "exited"
			}
			d.Executions[x.ExecutionID] = x
			if child.State != "completed" || child.Outcome == "unverified" || child.Outcome == "" || x.ProcessState == "unknown" {
				result.State = "blocked"
				result.Outcome = "unverified"
				result.Reason = child.Reason
				if result.Reason == "" {
					result.Reason = x.Reason
				}
				if result.Reason == "" {
					result.Reason = "child workflow did not complete"
				}
			}
			if err := currentTree(d, child, map[string]bool{}); err != nil {
				result.State = "blocked"
				result.Outcome = "unverified"
				result.Reason = err.Error()
			}
			if child.Outcome == "fail" && result.Outcome != "unverified" {
				result.Outcome = "fail"
			}
			for key, value := range child.Outputs {
				if len(ids) == 1 {
					result.Outputs[key] = value
				} else {
					list, _ := result.Outputs[key].([]any)
					if values, ok := value.([]any); ok {
						list = append(list, values...)
					} else {
						if _, ok := object(value); ok {
							combined, _ := object(result.Outputs[key])
							if combined == nil {
								combined = Values{}
							}
							combined[child.Template.String()] = value
							result.Outputs[key] = combined
							continue
						}
						list = append(list, value)
					}
					result.Outputs[key] = list
				}
			}
		}
		if err := ValidateValues(s.Outputs, result.Outputs, string(result.Outcome)); err != nil {
			result.State = "blocked"
			result.Outcome = "unverified"
			result.Reason = err.Error()
		}
		live.Steps[s.ID] = result
		d.Runs[live.RunID] = live
		return nil
	})
}

type ActorExecutor interface {
	Actor(context.Context, *Engine, string, Execution) error
}
type RemoteExecutor interface {
	Director(context.Context, *Engine, string, Execution) error
}

func (e *Engine) performLeaf(ctx context.Context, r Run, s Step, owner Execution, executor Executor) error {
	var task Task
	var resources []string
	err := e.tx(ctx, func(d *database) error {
		if _, err := authorize(d, owner.ExecutionID, owner.Token); err != nil {
			return err
		}
		live := d.Runs[r.RunID]
		if live.Steps[s.ID].State != "pending" {
			return fmt.Errorf("step already dispatched")
		}
		resolved, err := Resolve(s.Inputs, scopeFor(d, live))
		if err != nil {
			return err
		}
		if err := currentInputs(d, live); err != nil {
			return err
		}
		input := Values{}
		for k, v := range live.Inputs {
			input[k] = v
		}
		for k, v := range asValues(resolved) {
			input[k] = v
		}
		if err := leafBindings(d, live, input); err != nil {
			return err
		}
		if s.Action.Command == "workflow-integrate" {
			if owner.Actor != "director" {
				return fmt.Errorf("only the Director integrates")
			}
			candidate := revisionIdentity(input["sourceRevision"])
			for _, other := range d.Templates[live.Template.String()].Template.Steps {
				if other.ID == s.ID || other.Action.Role == "builder" {
					continue
				}
				checked := live.Steps[other.ID]
				if other.Action.Role == "reviewer" {
					for _, id := range checked.Runs {
						child, ok := d.Runs[id]
						if !ok || child.State != "completed" || child.Outcome != "pass" || revisionIdentity(child.Inputs["sourceRevision"]) != candidate || currentTree(d, child, map[string]bool{}) != nil {
							return fmt.Errorf("actual reviewer run does not approve current candidate")
						}
					}
				}
				if checked.Inputs["sourceRevision"] != nil && revisionIdentity(checked.Inputs["sourceRevision"]) != candidate {
					return fmt.Errorf("required check/review belongs to another candidate")
				}
			}
		}
		x := owner
		if s.Kind == "command" {
			x = Execution{ExecutionID: newID("exec-"), RunID: r.RunID, Kind: "command", Role: "command", Node: owner.Node, SupervisorExecutionID: owner.ExecutionID, State: "in-progress", ProcessState: "starting", Token: newID("cap-")}
			d.Executions[x.ExecutionID] = x
		}
		if _, shared := executor.(*LocalExecutor); shared {
			var repository string
			if source := input["sourceRevision"]; source != nil {
				var revision Revision
				if err := convert(source, &revision); err != nil {
					return err
				}
				repository = revision.Repository
			} else if target := input["integrationTarget"]; target != nil {
				var binding Target
				if err := convert(target, &binding); err != nil {
					return err
				}
				repository = binding.Repository
			}
			if repository != "" {
				resource, err := checkoutResource(ctx, repository)
				if err != nil {
					return err
				}
				s.Resources = append(s.Resources, resource)
			}
		}
		resources, err = reserve(d, live, s, x.ExecutionID)
		if err != nil {
			return err
		}
		live.Steps[s.ID] = Result{State: "in-progress", Inputs: input, InputDigest: digest(input), Executions: []string{x.ExecutionID}}
		d.Runs[live.RunID] = live
		task = Task{RunID: r.RunID, Step: s, Inputs: input, Execution: x}
		if owner.Role == "reviewer" && s.Kind == "agent" {
			task.ReviewEvidence, err = reviewEvidenceFor(d, live, input)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	result, executeErr := executor.Execute(ctx, task)
	if err := e.settleLeaf(ctx, task, resources, executeErr); err != nil {
		return err
	}
	return e.tx(context.WithoutCancel(ctx), func(d *database) error {
		live := d.Runs[r.RunID]
		old := live.Steps[s.ID]
		if _, err := authorize(d, owner.ExecutionID, owner.Token); err != nil {
			if !errors.Is(executeErr, ErrUncertain) || d.Executions[owner.ExecutionID].Token != owner.Token {
				return err
			}
		}
		if err := currentInputs(d, live); err != nil {
			return err
		}
		if old.State != "in-progress" || old.InputDigest != digest(task.Inputs) {
			return fmt.Errorf("stale result binding")
		}
		result.Inputs = task.Inputs
		result.InputDigest = digest(task.Inputs)
		result.Executions = old.Executions
		result.Runs = nil
		uncertain := errors.Is(executeErr, ErrUncertain)
		if executeErr != nil {
			result.State = "blocked"
			result.Outcome = "unverified"
			result.Reason = executeErr.Error()
		} else if result.State == "" {
			result.State = "completed"
		}
		if result.State != "completed" && result.State != "blocked" {
			result.State = "blocked"
			result.Outcome = "unverified"
			result.Reason = "invalid execution result state"
		}
		if owner.Role == "acceptance" && result.Outcome == "pass" {
			if err := assessAcceptance(task.Inputs, result.Outputs); err != nil {
				result.State = "blocked"
				result.Outcome = "unverified"
				result.Reason = err.Error()
			}
		}
		if !validOutcome(string(result.Outcome)) {
			result.State = "blocked"
			result.Outcome = "unverified"
			result.Reason = "missing/invalid assessment outcome"
		}
		if err := ValidateValues(s.Outputs, result.Outputs, string(result.Outcome)); err != nil {
			result.State = "blocked"
			result.Outcome = "unverified"
			result.Reason = err.Error()
		}
		if result.Outcome == "fail" && s.Kind == "agent" && len(result.Evidence) == 0 {
			result.State = "blocked"
			result.Outcome = "unverified"
			result.Reason = "negative assessment needs source/scenario evidence"
		}

		if s.Kind == "command" {
			x := d.Executions[task.Execution.ExecutionID]
			x.State = result.State
			x.ProcessState = "exited"
			if uncertain {
				x.ProcessState = "unknown"
			}
			d.Executions[x.ExecutionID] = x
		}
		if owner.Actor == "director" && s.Action.Skill == "director" && result.Outcome == "pass" {
			if selected, ok := result.Outputs["bindings"]; ok {
				var bindings Bindings
				if err := convert(selected, &bindings); err != nil {
					return err
				}
				if live.Bindings == nil {
					live.Bindings = Bindings{}
				}
				for role, set := range bindings {
					live.Bindings[role] = set
				}
			}
			if selected, ok := result.Outputs["childBindings"]; ok {
				var bindings map[string]Bindings
				if err := convert(selected, &bindings); err != nil {
					return err
				}
				for key := range bindings {
					if d.Items[key].Parent != live.StoryKey {
						return fmt.Errorf("binding outside Director Story")
					}
				}
				live.ChildBindings = bindings
			}
		}
		live.Steps[s.ID] = result
		d.Runs[live.RunID] = live
		return nil
	})
}
func (e *Engine) recover(ctx context.Context, runID string, failed Step, route Recovery) error {
	return e.tx(ctx, func(d *database) error {
		r := d.Runs[runID]
		value, err := Resolve(route.Budget, scopeFor(d, r))
		if err != nil {
			return err
		}
		var budget Budget
		if err := convert(value, &budget); err != nil {
			return err
		}
		if r.RecoveryUsed[failed.OnFailure] >= budget.MaxCycles {
			r.State = "blocked"
			r.Outcome = "unverified"
			r.Reason = "recovery budget exhausted"
			d.Runs[runID] = r
			return nil
		}
		if err := dependentGroupReplan(d.Templates[r.Template.String()].Template, r, route.RestartAt); err != nil {
			d.Runs[runID] = blockedRun(r, err.Error())
			return nil
		}
		r.RecoveryUsed[failed.OnFailure]++
		if findings, ok := r.Steps[failed.ID].Outputs["findings"]; ok {
			r.Inputs["feedback"] = findings
		}
		if revision, ok := r.Steps[route.RestartAt].Outputs["revision"]; ok {
			r.Inputs["sourceRevision"] = revision
			r.Inputs["previousCandidate"] = revision
		}
		if failed.Action.Command == "workflow-integrate" {
			if revision := r.Steps[failed.ID].Outputs["targetRevision"]; revision != nil {
				r.Inputs["sourceRevision"] = revision
			}
		}

		t := d.Templates[r.Template.String()].Template
		if strings.HasPrefix(route.RestartAt, "children.") {
			if err := resetGroup(d, &r, strings.TrimPrefix(route.RestartAt, "children.")); err != nil {
				r.State = "blocked"
				r.Outcome = "unverified"
				r.Reason = err.Error()
				d.Runs[runID] = r
				return nil
			}
		}
		reset := invalidated(t, route.RestartAt)
		for id := range reset {
			if _, exists := r.Steps[id]; exists {
				r.Steps[id] = Result{State: "pending"}
			}
		}
		r.Outputs = nil
		r.Outcome = ""
		d.Runs[runID] = r
		return nil
	})
}
func (e *Engine) block(ctx context.Context, runID, reason string) error {
	return e.tx(ctx, func(d *database) error {
		r := d.Runs[runID]
		d.Runs[runID] = blockedRun(r, reason)
		return nil
	})
}
func (e *Engine) finish(ctx context.Context, runID string, outcome Outcome, owner Execution) error {
	return e.tx(ctx, func(d *database) error {
		if _, err := authorize(d, owner.ExecutionID, owner.Token); err != nil {
			return err
		}
		r := d.Runs[runID]
		if err := currentTree(d, r, map[string]bool{}); err != nil {
			d.Runs[runID] = blockedRun(r, err.Error())
			return nil
		}
		t := d.Templates[r.Template.String()].Template
		if outcome == "pass" {
			for _, s := range t.Steps {
				v := r.Steps[s.ID]
				if v.State != "completed" || v.Outcome != "pass" {
					return fmt.Errorf("mandatory step unmet")
				}
			}
			if !requirementsMet(d, r, t.Completion.Requires) {
				return fmt.Errorf("completion gate unmet")
			}
		}
		outputs := Values{}
		for key, c := range t.Outputs {
			value, err := Resolve(c.Value, scopeFor(d, r))
			if err == nil {
				outputs[key] = value
			}
		}
		if err := ValidateValues(t.Outputs, outputs, string(outcome)); err != nil {
			return err
		}
		if outcome == "pass" && t.IssueType == "Story" && r.Inputs["integrationTarget"] != nil && outputs["revision"] != nil {
			// The store lock fences new reservations; reject an already active
			// writer before observing Git and committing the Done transition.
			var target Target
			if err := convert(r.Inputs["integrationTarget"], &target); err != nil {
				return err
			}
			resources, err := targetResources(ctx, target)
			if err != nil {
				return err
			}
			keys, err := reserve(d, r, Step{Resources: resources}, owner.ExecutionID)
			if err != nil {
				return err
			}
			current, readErr := targetRevision(ctx, asValues(r.Inputs["integrationTarget"]))
			if errors.Is(readErr, ErrUncertain) {
				x := d.Executions[owner.ExecutionID]
				x.ProcessState = "unknown"
				x.Reason = readErr.Error()
				d.Executions[x.ExecutionID] = x
				d.Runs[runID] = blockedRun(r, readErr.Error())
				return nil
			}
			releaseResources(d, keys, owner.ExecutionID)
			if readErr != nil || revisionIdentity(encode(current)) != revisionIdentity(outputs["revision"]) {
				reason := "Story source changed after combined verification"
				if readErr != nil {
					reason = readErr.Error()
				}
				d.Runs[runID] = blockedRun(r, reason)
				return nil
			}
		}
		if outcome == "fail" && r.Reason == "" {
			for _, s := range t.Steps {
				v := r.Steps[s.ID]
				if v.Outcome == "fail" {
					r.Reason = "step " + s.ID + " failed"
					if v.Reason != "" {
						r.Reason += ": " + v.Reason
					}
					break
				}
			}
		}
		if outcome == "pass" {
			r.Reason = ""
		}
		r.State = "completed"
		r.Outcome = outcome
		r.Outputs = outputs
		if outcome == "pass" {
			applyTransitions(d, &r, t, false)
		}
		d.Runs[runID] = r
		return nil
	})
}
func applyTransitions(d *database, r *Run, t Template, onStart bool) {
	if t.Profile != "delivery" {
		return
	}
	item := asValues(r.Inputs["workItem"])
	key, _ := item["key"].(string)
	w, ok := d.Items[key]
	if !ok {
		return
	}
	for _, tr := range t.Transitions {
		if tr.OnStart == onStart && w.Status == tr.From && requirementsMet(d, *r, tr.Requires) {
			w.Status = tr.To
			break
		}
	}
	d.Items[key] = w
}
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
