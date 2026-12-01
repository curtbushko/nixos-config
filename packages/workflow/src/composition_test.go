package workflow

import (
	"context"
	"fmt"
	"testing"
)

func TestReviewerRoleCannotBeDisguisedBuilder(t *testing.T) {
	e := openFixture(t)
	builder := agentTemplate("builder", "go-developer", false)
	builder.Role = "builder"
	install(t, e, builder)
	impostor := builder
	impostor.ID = "pretend-reviewer"
	install(t, e, impostor)
	v := sampleTemplate()
	install(t, e, v)
	_, err := e.Create(context.Background(), CreateRequest{Template: v.Ref(), Inputs: Values{"workItem": "APP-11", "sourceRevision": encode(Revision{Repository: "fixture", Commit: "base"})}, Bindings: Bindings{"builder": {{Template: builder.Ref()}}, "reviewer": {{Template: impostor.Ref()}}}})
	if err == nil {
		t.Fatal("builder template accepted as independent reviewer")
	}
}
func TestStoryChildrenRespectBlockersAndLocalSupervision(t *testing.T) {
	e, sub, owner := deliveryFixture(t)
	statuses := []Status{{"To Do", "To Do"}, {"In Progress", "In Progress"}, {"Done", "Done"}}
	tpl := Template{ID: "story", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "subtasks": {Type: "list"}, "sourceRevision": {Type: "source-revision"}, "repairBudget": {Type: "budget"}}, Children: []Child{{ID: "tasks", ForEach: Ref("inputs.subtasks"), Template: sub.Template}}, Steps: []Step{{ID: "acceptance", Kind: "command", Needs: []string{"children.tasks"}, Action: Action{Command: "task test:integration"}}}, Completion: Gate{Requires: []Requirement{{Step: "acceptance", Outcome: "pass"}}}, Statuses: statuses, Transitions: []Transition{{From: "To Do", To: "In Progress", OnStart: true}, {From: "In Progress", To: "Done", Requires: []Requirement{{Step: "acceptance", Outcome: "pass"}}}}}
	install(t, e, tpl)
	r, err := e.Create(context.Background(), CreateRequest{Template: tpl.Ref(), Inputs: Values{"workItem": "APP-10", "subtasks": []any{"APP-12", "APP-11"}, "sourceRevision": encode(Revision{Repository: "fixture", Commit: "base"}), "repairBudget": encode(Budget{MaxCycles: 0})}, Bindings: sub.Bindings})
	if err != nil {
		t.Fatal(err)
	}
	ordered := []string{}
	got, err := e.Drive(context.Background(), r.RunID, owner.ExecutionID, owner.Token, executorFunc(func(_ context.Context, task Task) (Result, error) {
		key, _ := asValues(task.Inputs["workItem"])["key"].(string)
		if task.Execution.Role == "builder" {
			ordered = append(ordered, key)
			if key == "APP-12" {
				first, _ := e.Item("APP-11")
				if first.Status != "Done" {
					t.Error("dependent built before producer integrated")
				}
			}
		}
		if task.Step.Action.Skill == "go-developer" || task.Step.Action.Command == "workflow-integrate" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate-" + key})}}, nil
		}
		return Result{State: "completed", Outcome: "pass", Evidence: []string{"checked assigned candidate"}}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got.State != "completed" || got.Outcome != "pass" {
		t.Fatalf("parent run did not pass: %+v", got)
	}
	if fmt.Sprint(ordered) != "[APP-11 APP-12]" {
		t.Fatal(ordered)
	}
	w, _ := e.Item("APP-10")
	if w.Status != "Done" {
		t.Fatal(w.Status)
	}
	if len(got.Children["tasks"]) != 2 {
		t.Fatal(got.Children)
	}
	for _, id := range got.Children["tasks"] {
		child, _ := e.Run(id)
		if child.ParentRunID != got.RunID {
			t.Fatal("lost logical parent")
		}
	}
}
func TestUncertainWriterRetainsResource(t *testing.T) {
	e, r, x := deliveryFixture(t)
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(_ context.Context, task Task) (Result, error) {
		if task.Step.Action.Command == "workflow-integrate" {
			return Result{}, ErrUncertain
		}
		if task.Execution.Role == "builder" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
		}
		return Result{State: "completed", Outcome: "pass", Evidence: []string{"reviewed source"}}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got.State != "blocked" {
		t.Fatal(got.State)
	}
	d, _ := e.read()
	if len(d.Resources) != 1 {
		t.Fatal("uncertain writer reservation released")
	}
}
