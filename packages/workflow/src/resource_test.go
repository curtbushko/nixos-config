package workflow

import (
	"context"
	"testing"
)

func TestBusyResourceQueuesWithoutRepeatingCompletedWork(t *testing.T) {
	e, r, x := deliveryFixture(t)
	key := digest("story-target")
	if err := e.tx(context.Background(), func(d *database) error {
		d.Resources[key] = "other-writer"
		d.Executions["other-writer"] = Execution{ExecutionID: "other-writer", Kind: "command", ProcessState: "running"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	builds := 0
	executor := executorFunc(func(_ context.Context, task Task) (Result, error) {
		if task.Execution.Role == "builder" {
			builds++
		}
		if task.Execution.Role == "builder" || task.Step.Action.Command == "workflow-integrate" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
		}
		return Result{State: "completed", Outcome: "pass", Evidence: []string{"independent assessment"}}, nil
	})
	got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executor)
	if err != nil {
		t.Fatal(err)
	}
	if got.Steps["integrate"].State != "pending" || got.State != "in-progress" {
		t.Fatalf("contention was not queued: %+v", got)
	}
	if err = e.tx(context.Background(), func(d *database) error { delete(d.Resources, key); return nil }); err != nil {
		t.Fatal(err)
	}
	got, err = e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executor)
	if err != nil || got.Outcome != "pass" || builds != 1 {
		t.Fatalf("queued delivery: %+v %v builds=%d", got, err, builds)
	}
}
