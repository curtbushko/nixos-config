package workflow

import (
	"context"
	"testing"
)

func TestReviewerLeafCannotReplaceTheBoundCandidate(t *testing.T) {
	e, original, owner := deliveryFixture(t)
	db, _ := e.read()
	bad := db.Templates[original.Bindings["reviewer"][0].Template.String()].Template
	bad.ID = "wrong-leaf-source"
	bad.Steps[0].Inputs = Values{"sourceRevision": encode(Revision{Repository: "fixture", Commit: "old"})}
	install(t, e, bad)
	bindings := original.Bindings
	bindings["reviewer"][0].Template = bad.Ref()
	r, err := e.Create(context.Background(), CreateRequest{Template: original.Template, Inputs: original.Inputs, Bindings: bindings})
	if err != nil {
		t.Fatal(err)
	}
	wrong := false
	got, err := e.Drive(context.Background(), r.RunID, owner.ExecutionID, owner.Token, executorFunc(func(ctx context.Context, task Task) (Result, error) {
		if task.Execution.Role == "reviewer" && revisionIdentity(task.Inputs["sourceRevision"]) == revisionIdentity(encode(Revision{Repository: "fixture", Commit: "old"})) {
			wrong = true
		}
		return passingDeliveryTask(ctx, task)
	}))
	if err == nil && got.Outcome == "pass" || wrong {
		t.Fatalf("reviewer assessed substituted source: %+v %v", got, err)
	}
}
func TestAcceptanceLeafCannotRemoveAssignedCriteria(t *testing.T) {
	e, _, owner := deliveryFixture(t)
	work, _ := e.Item("APP-10")
	reduced := work
	reduced.AcceptanceCriteria = nil
	template := agentTemplate("reduced-acceptance", "story-acceptance", true)
	template.Role = "acceptance"
	template.Inputs["workItem"] = Contract{Type: "work-item", IssueType: "Story"}
	template.Steps[0].Inputs = Values{"workItem": encode(reduced)}
	install(t, e, template)
	r, err := e.Create(context.Background(), CreateRequest{Template: template.Ref(), Inputs: Values{"workItem": work.Key, "sourceRevision": encode(Revision{Repository: "fixture", Commit: "candidate"})}})
	if err != nil {
		t.Fatal(err)
	}
	x := Execution{ExecutionID: newID("exec-"), RunID: r.RunID, Actor: "sub-agent", Role: "acceptance", Kind: "agent", Node: owner.Node, SupervisorExecutionID: owner.ExecutionID, State: "in-progress", ProcessState: "starting", Token: newID("cap-")}
	if err := e.tx(context.Background(), func(d *database) error { d.Executions[x.ExecutionID] = x; return nil }); err != nil {
		t.Fatal(err)
	}
	called := false
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(context.Context, Task) (Result, error) {
		called = true
		return Result{State: "completed", Outcome: "pass", Outputs: Values{"assessment": Values{}}}, nil
	}))
	if err == nil && got.Outcome == "pass" || called {
		t.Fatalf("acceptance assessed reduced scope: %+v %v", got, err)
	}
}
