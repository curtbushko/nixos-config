package workflow

import (
	"context"
	"testing"
)

func TestDirectorCannotExecuteReviewerInItsOwnContext(t *testing.T) {
	e, parent, x := deliveryFixture(t)
	r, err := e.Create(context.Background(), CreateRequest{Template: parent.Bindings["reviewer"][0].Template, Inputs: parent.Inputs})
	if err != nil {
		t.Fatal(err)
	}
	called := false
	_, err = e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(context.Context, Task) (Result, error) {
		called = true
		return Result{State: "completed", Outcome: "pass"}, nil
	}))
	if err == nil || called {
		t.Fatal("Director performed its own independent review")
	}
}
func TestFailedProducerFinishesWithoutWaitingForDependentChecks(t *testing.T) {
	e, parent, owner := deliveryFixture(t)
	db, _ := e.read()
	template := db.Templates[parent.Bindings["reviewer"][0].Template.String()].Template
	template.ID = "failed-producer"
	template.Steps = append(template.Steps, Step{ID: "dependent", Kind: "command", Needs: []string{"work"}, Action: Action{Command: "task test"}})
	template.Completion.Requires = append(template.Completion.Requires, Requirement{Step: "dependent", Outcome: "pass"})
	install(t, e, template)
	r, err := e.Create(context.Background(), CreateRequest{Template: template.Ref(), Inputs: parent.Inputs})
	if err != nil {
		t.Fatal(err)
	}
	x := Execution{ExecutionID: newID("exec-"), RunID: r.RunID, Actor: "sub-agent", Role: "reviewer", Kind: "agent", Node: owner.Node, SupervisorExecutionID: owner.ExecutionID, State: "in-progress", ProcessState: "starting", Token: newID("cap-")}
	if err := e.tx(context.Background(), func(d *database) error { d.Executions[x.ExecutionID] = x; return nil }); err != nil {
		t.Fatal(err)
	}
	calls := 0
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(context.Context, Task) (Result, error) {
		calls++
		return Result{State: "completed", Outcome: "fail", Outputs: Values{"findings": []any{"required branch absent"}}, Evidence: []string{"source.go:12 branch absent"}}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got.State != "completed" || got.Outcome != "fail" || calls != 1 {
		t.Fatalf("failed dependency kept supervision alive: %+v calls=%d", got, calls)
	}
}
