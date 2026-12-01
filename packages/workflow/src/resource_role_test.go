package workflow

import (
	"context"
	"strings"
	"testing"
)

func passingDeliveryTask(_ context.Context, task Task) (Result, error) {
	if task.Execution.Role == "builder" || task.Step.Action.Command == "workflow-integrate" {
		return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
	}
	return Result{State: "completed", Outcome: "pass", Evidence: []string{"independent source assessment"}}, nil
}
func roleResourceFixture(t *testing.T) (*Engine, Run, Execution) {
	t.Helper()
	e, original, x := deliveryFixture(t)
	db, _ := e.read()
	template := db.Templates[original.Template.String()].Template
	template.ID = "role-resource"
	template.Steps[0].Resources = []Resource{{Resource: "story-target", Access: "exclusive"}}
	install(t, e, template)
	r, err := e.Create(context.Background(), CreateRequest{Template: template.Ref(), Inputs: original.Inputs, Bindings: original.Bindings})
	if err != nil {
		t.Fatal(err)
	}
	return e, r, x
}
func TestRoleStepHonorsExclusiveResource(t *testing.T) {
	e, r, x := roleResourceFixture(t)
	key := digest("story-target")
	if err := e.tx(context.Background(), func(d *database) error {
		d.Resources[key] = "writer"
		d.Executions["writer"] = Execution{ExecutionID: "writer", ProcessState: "running"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	calls := 0
	executor := executorFunc(func(ctx context.Context, task Task) (Result, error) { calls++; return passingDeliveryTask(ctx, task) })
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executor)
	if err != nil || calls != 0 || got.Steps["build"].State != "pending" {
		t.Fatalf("role ignored its reservation: %+v %v calls=%d", got, err, calls)
	}
	if err := e.tx(context.Background(), func(d *database) error { delete(d.Resources, key); return nil }); err != nil {
		t.Fatal(err)
	}
	got, err = e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executor)
	if err != nil || got.Outcome != "pass" {
		t.Fatalf("queued role failed: %+v %v", got, err)
	}
	db, _ := e.read()
	if len(db.Resources) != 0 {
		t.Fatal("known-stopped role leaked a reservation")
	}
}
func TestUncertainActorRetainsRoleReservationAndSupervisorUncertainty(t *testing.T) {
	e, r, x := roleResourceFixture(t)
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(context.Context, Task) (Result, error) { return Result{}, ErrUncertain }))
	if err != nil || got.State != "blocked" {
		t.Fatalf("uncertain role: %+v %v", got, err)
	}
	db, _ := e.read()
	if len(db.Resources) != 1 || db.Executions[x.ExecutionID].ProcessState != "unknown" {
		t.Fatal("actor uncertainty lost its reservation/supervisor state")
	}
	if err := e.endManaged(context.Background(), x.ExecutionID, x.Token, nil); err != nil {
		t.Fatal(err)
	}
	observed, _ := e.Execution(x.ExecutionID)
	if observed.ProcessState != "unknown" {
		t.Fatal("wrapper exit falsely proved descendant quiescence")
	}
}
func TestDuplicateNestedReservationBlocksRatherThanDeadlocks(t *testing.T) {
	e, r, x := roleResourceFixture(t)
	db, _ := e.read()
	builder := db.Templates[r.Bindings["builder"][0].Template.String()].Template
	builder.ID = "nested-resource-builder"
	builder.Steps[0].Resources = []Resource{{Resource: "story-target", Access: "exclusive"}}
	install(t, e, builder)
	if err := e.tx(context.Background(), func(d *database) error {
		v := d.Runs[r.RunID]
		v.Bindings["builder"] = []Binding{{Template: builder.Ref()}}
		d.Runs[v.RunID] = v
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(passingDeliveryTask))
	if err != nil || got.State != "blocked" || !strings.Contains(got.Reason, "nested exclusive") {
		t.Fatalf("nested reservation did not block: %+v %v", got, err)
	}
}
func TestActualReviewerInputIsCheckedAtIntegration(t *testing.T) {
	e, r, x := deliveryFixture(t)
	key := digest("story-target")
	if err := e.tx(context.Background(), func(d *database) error {
		d.Resources[key] = "writer"
		d.Executions["writer"] = Execution{ExecutionID: "writer", ProcessState: "running"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(passingDeliveryTask)); err != nil {
		t.Fatal(err)
	}
	if err := e.tx(context.Background(), func(d *database) error {
		parent := d.Runs[r.RunID]
		id := parent.Steps["review"].Runs[0]
		child := d.Runs[id]
		child.Inputs["sourceRevision"] = encode(Revision{Repository: "fixture", Commit: "not-reviewed-candidate"})
		d.Runs[id] = child
		delete(d.Resources, key)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	integrated := false
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(ctx context.Context, task Task) (Result, error) {
		if task.Step.Action.Command == "workflow-integrate" {
			integrated = true
		}
		return passingDeliveryTask(ctx, task)
	}))
	if err == nil || integrated || got.Outcome == "pass" {
		t.Fatalf("actual reviewer binding was not enforced: %+v %v", got, err)
	}
}
