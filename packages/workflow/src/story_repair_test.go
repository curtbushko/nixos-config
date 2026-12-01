package workflow

import (
	"context"
	"testing"
)

func TestStoryCombinedFailureRepairsChildrenWithinBudget(t *testing.T) {
	e, sub, owner := deliveryFixture(t)
	tpl := Template{ID: "repair-story", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "subtasks": {Type: "list"}, "sourceRevision": {Type: "source-revision"}, "repairBudget": {Type: "budget"}}, Children: []Child{{ID: "tasks", ForEach: Ref("inputs.subtasks"), Template: sub.Template}}, Steps: []Step{{ID: "combined", Kind: "command", Needs: []string{"children.tasks"}, Action: Action{Command: "task test:integration"}, OnFailure: "repair"}}, Recovery: map[string]Recovery{"repair": {RestartAt: "children.tasks", Budget: Ref("inputs.repairBudget"), OnExhausted: "block"}}, Completion: Gate{Requires: []Requirement{{Step: "combined", Outcome: "pass"}}}}
	install(t, e, tpl)
	r, err := e.Create(context.Background(), CreateRequest{Template: tpl.Ref(), Inputs: Values{"workItem": "APP-10", "subtasks": []any{"APP-11"}, "sourceRevision": encode(Revision{Repository: "fixture", Commit: "base"}), "repairBudget": encode(Budget{MaxCycles: 1})}, Bindings: sub.Bindings})
	if err != nil {
		t.Fatal(err)
	}
	builds, combined := 0, 0
	got, err := e.Drive(context.Background(), r.RunID, owner.ExecutionID, owner.Token, executorFunc(func(_ context.Context, task Task) (Result, error) {
		if task.Execution.Role == "builder" {
			builds++
		}
		if task.Step.Action.Command == "task test:integration" {
			combined++
			if combined == 1 {
				return Result{State: "completed", Outcome: "fail", Outputs: Values{"findings": []any{"combined scenario regression"}}}, nil
			}
		}
		if task.Execution.Role == "builder" || task.Step.Action.Command == "workflow-integrate" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
		}
		return Result{State: "completed", Outcome: "pass", Evidence: []string{"independent current assessment"}}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got.Outcome != "pass" || builds != 2 || combined != 2 || got.RecoveryUsed["repair"] != 1 {
		t.Fatalf("Story repair failed: %+v builds=%d checks=%d", got, builds, combined)
	}
}
