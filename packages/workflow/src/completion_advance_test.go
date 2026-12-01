package workflow

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestStoryCompletionRejectsTargetAdvancedAfterVerification(t *testing.T) {
	e, r, owner, repo := completionFixture(t)
	got, err := e.Drive(context.Background(), r.RunID, owner.ExecutionID, owner.Token, executorFunc(func(ctx context.Context, task Task) (Result, error) {
		if err := os.WriteFile(filepath.Join(repo, "advanced.txt"), []byte("another candidate\n"), 0600); err != nil {
			return Result{}, err
		}
		if _, err := git(ctx, repo, "add", "."); err != nil {
			return Result{}, err
		}
		if _, err := git(ctx, repo, "commit", "-qm", "Advance target fixture"); err != nil {
			return Result{}, err
		}
		return passingDeliveryTask(ctx, task)
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got.State != "blocked" || got.Outcome != "unverified" {
		t.Fatalf("old verification completed a new target: %+v", got)
	}
	w, _ := e.Item("APP-10")
	if w.Status == "Done" {
		t.Fatal("advanced target marked Done without reassessment")
	}
}
