package workflow

import (
	"context"
	"testing"
)

func completionFixture(t *testing.T) (*Engine, Run, Execution, string) {
	t.Helper()
	e, _, owner := deliveryFixture(t)
	repo, head := repository(t)
	template := Template{ID: "completion-fence", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "integrationTarget": {Type: "integration-target"}}, Outputs: map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}, Value: encode(Revision{Repository: repo, Commit: head})}}, Steps: []Step{{ID: "verified", Kind: "command", Action: Action{Command: "task test"}}}, Completion: Gate{Requires: []Requirement{{Step: "verified", Outcome: "pass"}}}, Statuses: []Status{{"To Do", "To Do"}, {"In Progress", "In Progress"}, {"Done", "Done"}}, Transitions: []Transition{{From: "To Do", To: "In Progress", OnStart: true}, {From: "In Progress", To: "Done", Requires: []Requirement{{Step: "verified", Outcome: "pass"}}}}}
	install(t, e, template)
	r, err := e.Create(context.Background(), CreateRequest{Template: template.Ref(), Inputs: Values{"workItem": "APP-10", "integrationTarget": encode(Target{Repository: repo, Branch: "main"})}})
	if err != nil {
		t.Fatal(err)
	}
	return e, r, owner, repo
}
func TestStoryCompletionWaitsForExistingTargetWriter(t *testing.T) {
	e, r, owner, _ := completionFixture(t)
	key := digest(r.Inputs["integrationTarget"])
	if err := e.tx(context.Background(), func(d *database) error {
		d.Resources[key] = "writer"
		d.Executions["writer"] = Execution{ExecutionID: "writer", Kind: "command", ProcessState: "running"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	executor := executorFunc(passingDeliveryTask)
	got, err := e.Drive(context.Background(), r.RunID, owner.ExecutionID, owner.Token, executor)
	if err != nil || got.State != "in-progress" {
		t.Fatalf("completed during another writer: %+v %v", got, err)
	}
	if err := e.tx(context.Background(), func(d *database) error { delete(d.Resources, key); return nil }); err != nil {
		t.Fatal(err)
	}
	got, err = e.Drive(context.Background(), r.RunID, owner.ExecutionID, owner.Token, executor)
	if err != nil || got.Outcome != "pass" {
		t.Fatalf("completion did not resume: %+v %v", got, err)
	}
	db, _ := e.read()
	if len(db.Resources) != 0 {
		t.Fatal("completion fence leaked")
	}
}
