package workflow

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

type executorFunc func(context.Context, Task) (Result, error)

func (f executorFunc) Execute(ctx context.Context, t Task) (Result, error) { return f(ctx, t) }
func agentTemplate(id, skill string, review bool) Template {
	outputs := map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}}}
	if review {
		outputs = map[string]Contract{"findings": {Type: "findings", RequiredOn: []string{"fail"}}}
	}
	exposed := map[string]Contract{}
	for k, c := range outputs {
		c.Value = Ref("steps.work.outputs." + k)
		exposed[k] = c
	}
	role := "builder"
	if review {
		role = "reviewer"
	}
	return Template{ID: id, Version: 1, Profile: "agent", Role: role, Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Sub-task"}, "sourceRevision": {Type: "source-revision"}, "feedback": {Type: "list", Optional: true}}, Steps: []Step{{ID: "work", Kind: "agent", Action: Action{Skill: skill}, Outputs: outputs}}, Outputs: exposed, Completion: Gate{Requires: []Requirement{{Step: "work", Outcome: "pass"}}}}
}
func deliveryFixture(t *testing.T) (*Engine, Run, Execution) {
	t.Helper()
	e := openFixture(t)
	b := agentTemplate("go-builder", "go-developer", false)
	code := agentTemplate("code-reviewer", "go-code-reviewer", true)
	tests := agentTemplate("test-reviewer", "go-test-reviewer", true)
	for _, v := range []Template{b, code, tests} {
		install(t, e, v)
	}
	v := sampleTemplate()
	v.Inputs["repairBudget"] = Contract{Type: "budget"}
	v.Steps[1].OnFailure = "repair"
	v.Recovery = map[string]Recovery{"repair": {RestartAt: "build", Budget: Ref("inputs.repairBudget"), OnExhausted: "block"}}
	v.Steps = append(v.Steps, Step{ID: "integrate", Kind: "command", Needs: []string{"review"}, Action: Action{Command: "workflow-integrate"}, Inputs: Values{"sourceRevision": Ref("steps.build.outputs.revision")}, Outputs: map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}}}, Resources: []Resource{{Resource: "story-target", Access: "exclusive"}}})
	v.Completion.Requires = []Requirement{{Step: "integrate", Outcome: "pass"}}
	v.Outputs = map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}, Value: Ref("steps.integrate.outputs.revision")}}
	v.Statuses = []Status{{"To Do", "To Do"}, {"In Progress", "In Progress"}, {"Done", "Done"}}
	v.Transitions = []Transition{{From: "To Do", To: "In Progress", OnStart: true}, {From: "In Progress", To: "Done", Requires: v.Completion.Requires}}
	install(t, e, v)
	r, err := e.Create(context.Background(), CreateRequest{RunID: "delivery-1", Template: v.Ref(), Inputs: Values{"workItem": "APP-11", "sourceRevision": encode(Revision{Repository: "fixture", Commit: "base"}), "repairBudget": encode(Budget{MaxCycles: 1})}, Bindings: Bindings{"builder": {{Template: b.Ref()}}, "reviewer": {{Template: code.Ref()}, {Template: tests.Ref()}}}})
	if err != nil {
		t.Fatal(err)
	}
	x, err := e.ClaimStory(context.Background(), r.RunID, "node02", "runtime-1")
	if err != nil {
		t.Fatal(err)
	}
	return e, r, x
}
func TestDeliveryReviewSetRepairAndStatus(t *testing.T) {
	e, r, x := deliveryFixture(t)
	counts := map[string]int{}
	var mu sync.Mutex
	executor := executorFunc(func(ctx context.Context, task Task) (Result, error) {
		mu.Lock()
		defer mu.Unlock()
		counts[task.Step.Action.Skill]++
		revision := fmt.Sprintf("candidate-%d", counts["go-developer"])
		if task.Step.Action.Skill == "go-code-reviewer" && counts["go-code-reviewer"] == 1 {
			return Result{State: "completed", Outcome: "fail", Outputs: Values{"findings": []any{"missing error handling"}}, Evidence: []string{"api.go:12"}}, nil
		}
		if task.Step.Action.Skill == "go-developer" || task.Step.Action.Command == "workflow-integrate" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: revision})}}, nil
		}
		if got := asValues(task.Inputs["sourceRevision"])["commit"]; got != revision {
			t.Errorf("stale reviewer inputs: %v want %s", got, revision)
		}
		return Result{State: "completed", Outcome: "pass", Evidence: []string{"independently inspected candidate"}}, nil
	})
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executor)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != "completed" || got.Outcome != "pass" || got.RecoveryUsed["repair"] != 1 {
		t.Fatalf("run: %+v", got)
	}
	for _, skill := range []string{"go-developer", "go-code-reviewer", "go-test-reviewer"} {
		if counts[skill] != 2 {
			t.Fatalf("%s count=%d", skill, counts[skill])
		}
	}
	if asValues(got.Outputs["revision"])["commit"] != "candidate-2" {
		t.Fatal(got.Outputs)
	}
	w, _ := e.Item("APP-11")
	if w.Status != "Done" {
		t.Fatal(w.Status)
	}
	d, err := e.read()
	if err != nil {
		t.Fatal(err)
	}
	for _, execution := range d.Executions {
		if execution.Actor == "sub-agent" && execution.SupervisorExecutionID != x.ExecutionID {
			t.Fatalf("nested supervisor: %+v", execution)
		}
		if execution.Node != "node02" {
			t.Fatal("worker escaped Director node")
		}
	}
	if len(d.Resources) != 0 {
		t.Fatal("released writer still holds target")
	}
}
func TestFailedAndUnverifiedReviewsNeverDeliver(t *testing.T) {
	for _, outcome := range []Outcome{"fail", "unverified"} {
		t.Run(string(outcome), func(t *testing.T) {
			e, r, x := deliveryFixture(t)
			integrated := false
			result, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(_ context.Context, task Task) (Result, error) {
				if task.Step.Action.Skill == "go-developer" {
					return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
				}
				if task.Step.Action.Command != "" {
					integrated = true
				}
				return Result{State: "completed", Outcome: outcome, Outputs: Values{"findings": []any{"required behavior missing"}}, Reason: "needs intervention"}, nil
			}))
			if err != nil {
				t.Fatal(err)
			}
			if integrated || result.State != "blocked" || result.Outcome == "pass" {
				t.Fatalf("unsafe delivery: %+v", result)
			}
			w, _ := e.Item("APP-11")
			if w.Status == "Done" {
				t.Fatal("failed review marked Done")
			}
		})
	}
}
func TestStaleScopeAndRequiredOutputFailClosed(t *testing.T) {
	e, r, x := deliveryFixture(t)
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(ctx context.Context, task Task) (Result, error) {
		w, _ := e.Item("APP-11")
		w.Description = "Changed accepted scope"
		if err := e.PutItems(ctx, map[string]WorkItem{w.Key: w}); err != nil {
			return Result{}, err
		}
		return Result{State: "completed", Outcome: "pass"}, nil
	}))
	if err == nil && got.Outcome == "pass" {
		t.Fatal("stale/missing candidate delivered")
	}
	w, _ := e.Item("APP-11")
	if w.Status == "Done" {
		t.Fatal("scope change waived")
	}
}
