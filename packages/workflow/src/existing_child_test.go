package workflow

import (
	"context"
	"testing"
)

func TestExistingChildStillWaitsForItsGroupPrerequisite(t *testing.T) {
	e, sub, owner := deliveryFixture(t)
	tpl := Template{ID: "existing-child", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "sourceRevision": {Type: "source-revision"}, "repairBudget": {Type: "budget"}}, Steps: []Step{{ID: "gate", Kind: "command", Action: Action{Command: "task gate"}}}, Children: []Child{{ID: "tasks", Needs: []string{"gate"}, ForEach: []any{"APP-11"}, Template: sub.Template}}, Completion: Gate{Requires: []Requirement{{Step: "children.tasks", Outcome: "pass"}}}}
	install(t, e, tpl)
	parent, err := e.Create(context.Background(), CreateRequest{Template: tpl.Ref(), Inputs: Values{"workItem": "APP-10", "sourceRevision": sub.Inputs["sourceRevision"], "repairBudget": sub.Inputs["repairBudget"]}, Bindings: sub.Bindings})
	if err != nil {
		t.Fatal(err)
	}
	child, err := e.Create(context.Background(), CreateRequest{Template: sub.Template, ParentRunID: parent.RunID, Inputs: sub.Inputs, Bindings: sub.Bindings})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.tx(context.Background(), func(d *database) error {
		r := d.Runs[parent.RunID]
		r.Children["tasks"] = []string{child.RunID}
		d.Runs[r.RunID] = r
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var order []string
	got, err := e.Drive(context.Background(), parent.RunID, owner.ExecutionID, owner.Token, executorFunc(func(ctx context.Context, task Task) (Result, error) {
		order = append(order, task.Step.Action.Command)
		return passingDeliveryTask(ctx, task)
	}))
	if err != nil || got.Outcome != "pass" || len(order) == 0 || order[0] != "task gate" {
		t.Fatalf("existing child bypassed prerequisite: %v %+v %v", order, got, err)
	}
}
