package workflow

import (
	"context"
	"strings"
	"testing"
)

func groupStory(tpl *Template) {
	child := tpl.Children[0].Template
	tpl.Children = []Child{{ID: "first", ForEach: []any{"APP-11"}, Template: child}, {ID: "dependent", ForEach: []any{"APP-12"}, Needs: []string{"children.first"}, Template: child, Inputs: Values{"upstream": Ref("children.first.outputs")}}}
	tpl.Steps = []Step{{ID: "verify", Kind: "command", Needs: []string{"children.first", "children.dependent"}, Action: Action{Command: "task final"}, OnFailure: "repair", Outputs: map[string]Contract{"findings": {Type: "findings", RequiredOn: []string{"fail"}}}}}
	tpl.Recovery = map[string]Recovery{"repair": {RestartAt: "children.first", Budget: Ref("inputs.repairBudget"), OnExhausted: "block"}}
	tpl.Completion = Gate{Requires: []Requirement{{Step: "verify", Outcome: "pass"}}}
}
func TestAutomaticRepairCannotReuseDependentChildGroupEvidence(t *testing.T) {
	e, sub, root, owner := runtimeFixtureWithStory(t, groupStory)
	if err := e.tx(context.Background(), func(d *database) error {
		r := d.Runs[root.RunID]
		r.Inputs["repairBudget"] = encode(Budget{MaxCycles: 1})
		d.Runs[r.RunID] = r
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	builds := map[string]int{}
	checks := 0
	fixture := &remoteFixture{executorFunc: func(ctx context.Context, task Task) (Result, error) {
		if task.Step.Action.Skill == "director" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"bindings": encode(sub.Bindings)}}, nil
		}
		if task.Execution.Role == "builder" {
			builds[groupKey(task.Inputs["workItem"])]++
		}
		if task.Step.Action.Command == "task final" {
			checks++
			if checks == 1 {
				return Result{State: "completed", Outcome: "fail", Outputs: Values{"findings": []any{"repair upstream"}}}, nil
			}
		}
		return passingDeliveryTask(ctx, task)
	}}
	got, err := e.Drive(context.Background(), root.RunID, owner.ExecutionID, owner.Token, fixture)
	if err != nil {
		t.Fatal(err)
	}
	if got.Outcome == "pass" && builds["APP-11"] > 1 && builds["APP-12"] == 1 {
		t.Fatal("changed upstream reused dependent child result")
	}
	if got.Outcome != "pass" && !strings.Contains(got.Reason, "replan") {
		t.Fatalf("not an explicit safe replan blocker: %+v", got)
	}
}
func TestExplicitDescendantRepairCannotReuseDependentChildGroupEvidence(t *testing.T) {
	e, sub, root, owner := runtimeFixtureWithStory(t, groupStory)
	fixture := &remoteFixture{executorFunc: func(ctx context.Context, task Task) (Result, error) {
		if task.Step.Action.Skill == "director" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"bindings": encode(sub.Bindings)}}, nil
		}
		if task.Step.Action.Command == "task final" {
			return Result{State: "completed", Outcome: "fail", Outputs: Values{"findings": []any{"repair upstream"}}}, nil
		}
		return passingDeliveryTask(ctx, task)
	}}
	if _, err := e.Drive(context.Background(), root.RunID, owner.ExecutionID, owner.Token, fixture); err != nil {
		t.Fatal(err)
	}
	if err := e.endManaged(context.Background(), owner.ExecutionID, owner.Token, nil); err != nil {
		t.Fatal(err)
	}
	db, _ := e.read()
	old := db.Executions[db.Claims["APP-10"].ExecutionID]
	target := ""
	for id, r := range db.Runs {
		if r.Template == sub.Template && groupKey(r.Inputs["workItem"]) == "APP-11" {
			target = id
		}
	}
	_, err := e.ResumeDirector(context.Background(), ResumeRequest{ExecutionID: old.ExecutionID, RunID: target, RestartAt: "build", Node: "node01"})
	if err == nil || !strings.Contains(err.Error(), "replan") {
		t.Fatalf("dependent group was silently retained: %v", err)
	}
	current, _ := e.read()
	if current.Claims["APP-10"].ExecutionID != old.ExecutionID {
		t.Fatal("rejected replan transferred ownership")
	}
}
