package workflow

import (
	"context"
	"strings"
	"testing"
)

func TestBlockedChildStopsParentInsteadOfPollingForever(t *testing.T) {
	e, sub, x := deliveryFixture(t)
	story := Template{ID: "blocked-story", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "sourceRevision": {Type: "source-revision"}, "subtasks": {Type: "list"}, "repairBudget": {Type: "budget"}}, Children: []Child{{ID: "tasks", ForEach: Ref("inputs.subtasks"), Template: sub.Template}}, Completion: Gate{Requires: []Requirement{{Step: "children.tasks", Outcome: "pass"}}}}
	install(t, e, story)
	r, err := e.Create(context.Background(), CreateRequest{Template: story.Ref(), Inputs: Values{"workItem": "APP-10", "sourceRevision": sub.Inputs["sourceRevision"], "subtasks": []any{"APP-11"}, "repairBudget": encode(Budget{MaxCycles: 0})}, Bindings: sub.Bindings})
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(_ context.Context, task Task) (Result, error) {
		if task.Execution.Role == "builder" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
		}
		return Result{State: "completed", Outcome: "fail", Outputs: Values{"findings": []any{"rejected"}}, Evidence: []string{"source path absent"}}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got.State != "blocked" || !strings.Contains(got.Reason, "budget exhausted") {
		t.Fatalf("parent kept polling: %+v", got)
	}
}
func TestScopeChangeAndMissingOutputAreIndependentGuards(t *testing.T) {
	for _, changeScope := range []bool{false, true} {
		name := "missing-output"
		if changeScope {
			name = "changed-scope"
		}
		t.Run(name, func(t *testing.T) {
			e, r, x := deliveryFixture(t)
			integrated := false
			got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(ctx context.Context, task Task) (Result, error) {
				if task.Step.Action.Command == "workflow-integrate" {
					integrated = true
				}
				if task.Execution.Role == "builder" {
					if changeScope {
						w, _ := e.Item("APP-11")
						w.Description = "New scope"
						if err := e.PutItems(ctx, map[string]WorkItem{w.Key: w}); err != nil {
							return Result{}, err
						}
						return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
					}
					return Result{State: "completed", Outcome: "pass"}, nil
				}
				return Result{State: "completed", Outcome: "pass", Evidence: []string{"checked"}}, nil
			}))
			if err != nil {
				t.Fatal(err)
			}
			if integrated || got.Outcome == "pass" || got.State != "blocked" {
				t.Fatalf("guard bypass: %+v", got)
			}
			expected := "revision"
			if changeScope {
				expected = "scope"
			}
			if !strings.Contains(got.Reason, expected) {
				t.Fatalf("wrong independent guard: %s", got.Reason)
			}
		})
	}
}
