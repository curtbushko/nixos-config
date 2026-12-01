package workflow

import (
	"context"
	"strings"
	"testing"
)

func TestPreparedSubtaskScopeInvalidatesBindingPlanBeforeDispatch(t *testing.T) {
	e, _, root, owner := runtimeFixture(t)
	w, _ := e.Item("APP-11")
	w.Summary = "Changed language and deliverable"
	if err := e.PutItems(context.Background(), map[string]WorkItem{w.Key: w}); err != nil {
		t.Fatal(err)
	}
	calls := 0
	got, err := e.Drive(context.Background(), root.RunID, owner.ExecutionID, owner.Token, executorFunc(func(context.Context, Task) (Result, error) { calls++; return Result{}, nil }))
	if err == nil || !strings.Contains(err.Error(), "scope") || calls != 0 || got.State != "blocked" {
		t.Fatalf("stale binding plan dispatched: %+v %v calls=%d", got, err, calls)
	}
	db, _ := e.read()
	if len(db.Claims) != 0 {
		t.Fatal("stale preparation claimed a Story")
	}
}
func TestForEachCannotReplaceItsWorkItemAndRejectsDuplicates(t *testing.T) {
	e, sub, owner := deliveryFixture(t)
	template := Template{ID: "child-scope", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "tasks": {Type: "list"}, "sourceRevision": {Type: "source-revision"}, "repairBudget": {Type: "budget"}}, Children: []Child{{ID: "tasks", ForEach: Ref("inputs.tasks"), Template: sub.Template, Inputs: Values{"workItem": "APP-12"}}}, Completion: Gate{Requires: []Requirement{{Step: "children.tasks", Outcome: "pass"}}}}
	if ValidateTemplate(template) == nil {
		t.Fatal("forEach allowed replacement of required work-item identity")
	}
	template.Children[0].Inputs = nil
	install(t, e, template)
	r, err := e.Create(context.Background(), CreateRequest{Template: template.Ref(), Inputs: Values{"workItem": "APP-10", "tasks": []any{"APP-11", "APP-11"}, "sourceRevision": sub.Inputs["sourceRevision"], "repairBudget": sub.Inputs["repairBudget"]}, Bindings: sub.Bindings})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.Drive(context.Background(), r.RunID, owner.ExecutionID, owner.Token, executorFunc(passingDeliveryTask))
	if err == nil || !strings.Contains(err.Error(), "distinct") {
		t.Fatalf("duplicate iteration accepted: %v", err)
	}
}
func TestChildCompletionMatchesRequiredKeysNotOnlyCardinality(t *testing.T) {
	e, r, owner := deliveryFixture(t)
	if _, err := e.Drive(context.Background(), r.RunID, owner.ExecutionID, owner.Token, executorFunc(passingDeliveryTask)); err != nil {
		t.Fatal(err)
	}
	db, _ := e.read()
	parent := Run{Inputs: Values{"required": []any{"APP-12"}}, Children: map[string][]string{"tasks": {r.RunID}}}
	if groupPassed(&db, parent, Child{ID: "tasks", ForEach: Ref("inputs.required")}) {
		t.Fatal("another completed work item satisfied required child")
	}
}
