package workflow

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestIndependentReviewersCanRunTogether(t *testing.T) {
	e, r, x := deliveryFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var started atomic.Int32
	ready := make(chan struct{})
	got, err := e.Drive(ctx, r.RunID, x.ExecutionID, x.Token, executorFunc(func(ctx context.Context, task Task) (Result, error) {
		if task.Execution.Role == "builder" || task.Step.Action.Command == "workflow-integrate" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
		}
		if started.Add(1) == 2 {
			close(ready)
		}
		select {
		case <-ready:
			return Result{State: "completed", Outcome: "pass", Evidence: []string{"independent candidate assessment"}}, nil
		case <-ctx.Done():
			return Result{}, ctx.Err()
		}
	}))
	if err != nil || got.Outcome != "pass" {
		t.Fatalf("independent reviewers did not overlap: %+v %v", got, err)
	}
}
