package workflow

import (
	"context"
	"testing"
)

type remoteFixture struct {
	executorFunc
	launches int
}

func (f *remoteFixture) Director(ctx context.Context, e *Engine, id string, x Execution) error {
	f.launches++
	_, err := e.Drive(ctx, id, x.ExecutionID, x.Token, f)
	return err
}
func runtimeFixture(t *testing.T) (*Engine, Run, Run, Execution) {
	return runtimeFixtureWithStory(t, nil)
}
func runtimeFixtureWithStory(t *testing.T, edit func(*Template)) (*Engine, Run, Run, Execution) {
	t.Helper()
	e, sub, _ := deliveryFixture(t)
	// Fresh engine, retaining template definitions but no previous Story claim.
	freshEngine := openFixture(t)
	db, _ := e.read()
	for _, v := range db.Templates {
		install(t, freshEngine, v.Template)
	}
	e = freshEngine
	story := Template{ID: "story", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "subtasks": {Type: "list"}, "sourceRevision": {Type: "source-revision"}, "repairBudget": {Type: "budget"}}, Children: []Child{{ID: "tasks", ForEach: Ref("inputs.subtasks"), Template: sub.Template}}, Completion: Gate{Requires: []Requirement{{Step: "children.tasks", Outcome: "pass"}}}}
	if edit != nil {
		edit(&story)
	}
	install(t, e, story)
	director := Template{ID: "director", Version: 1, Profile: "agent", Role: "director", Inputs: story.Inputs, Steps: []Step{{ID: "plan", Kind: "agent", Action: Action{Skill: "director"}, Outputs: map[string]Contract{"bindings": {Type: "result", RequiredOn: []string{"pass"}}}}}, Children: []Child{{ID: "story", Needs: []string{"plan"}, ForEach: []any{Ref("inputs.workItem")}, Template: story.Ref()}}, Completion: Gate{Requires: []Requirement{{Step: "children.story", Outcome: "pass"}}}}
	install(t, e, director)
	runtime := Template{ID: "runtime", Version: 1, Profile: "runtime", Inputs: map[string]Contract{"story": {Type: "work-item", IssueType: "Story"}, "targetNode": {Type: "node"}, "subtasks": {Type: "list"}, "sourceRevision": {Type: "source-revision"}, "repairBudget": {Type: "budget"}}, Steps: []Step{{ID: "deliver", Kind: "agent", Action: Action{Role: "director", Placement: &Placement{Node: Ref("inputs.targetNode")}}, Inputs: Values{"workItem": Ref("inputs.story")}}}, Completion: Gate{Requires: []Requirement{{Step: "deliver", Outcome: "pass"}}}}
	install(t, e, runtime)
	r, err := e.Create(context.Background(), CreateRequest{Template: runtime.Ref(), Inputs: Values{"story": "APP-10", "targetNode": "node02", "subtasks": []any{"APP-11"}, "sourceRevision": encode(Revision{Repository: "fixture", Commit: "base"}), "repairBudget": encode(Budget{MaxCycles: 0})}, Bindings: Bindings{"director": {{Template: director.Ref()}}}})
	if err != nil {
		t.Fatal(err)
	}
	x, err := e.Runtime(context.Background(), r.RunID, "node01")
	if err != nil {
		t.Fatal(err)
	}
	return e, sub, r, x
}
func TestRuntimePlacesOnlyDirectorAndDirectorSelectsWorkers(t *testing.T) {
	e, sub, r, x := runtimeFixture(t)
	fixture := &remoteFixture{}
	fixture.executorFunc = func(_ context.Context, task Task) (Result, error) {
		if task.Step.Action.Skill == "director" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"bindings": encode(sub.Bindings)}}, nil
		}
		if task.Execution.Node != "node02" {
			t.Errorf("worker escaped node02: %+v", task.Execution)
		}
		if task.Execution.Actor == "runtime" {
			t.Error("Runtime executed worker work")
		}
		if task.Execution.Role == "builder" || task.Step.Action.Command == "workflow-integrate" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
		}
		return Result{State: "completed", Outcome: "pass", Evidence: []string{"independent review"}}, nil
	}
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, fixture)
	if err != nil {
		t.Fatal(err)
	}
	if got.Outcome != "pass" || fixture.launches != 1 {
		t.Fatalf("runtime result %+v, launches %d", got, fixture.launches)
	}
	state, _ := e.read()
	for _, execution := range state.Executions {
		if execution.Actor == "sub-agent" {
			parent := state.Executions[execution.SupervisorExecutionID]
			if parent.Actor != "director" || parent.Node != execution.Node {
				t.Fatal("worker not locally supervised by Director")
			}
		}
	}
}
