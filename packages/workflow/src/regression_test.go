package workflow

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestBindingCannotReplaceGenericCandidate(t *testing.T) {
	e, sub, _ := deliveryFixture(t)
	bindings := sub.Bindings
	bindings["reviewer"][0].Inputs = Values{"sourceRevision": encode(Revision{Repository: "fixture", Commit: "old-revision"})}
	_, err := e.Create(context.Background(), CreateRequest{Template: sub.Template, Inputs: sub.Inputs, Bindings: bindings})
	if err == nil {
		t.Fatal("reviewer binding replaced generic candidate")
	}
}
func TestExitedDirectorCapabilityCannotDriveFreshWork(t *testing.T) {
	e, r, x := deliveryFixture(t)
	if err := e.endManaged(context.Background(), x.ExecutionID, x.Token, nil); err != nil {
		t.Fatal(err)
	}
	called := false
	_, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(context.Context, Task) (Result, error) {
		called = true
		return Result{State: "completed", Outcome: "pass"}, nil
	}))
	if err == nil || called {
		t.Fatal("exited Director retained mutation authority")
	}
}
func TestChildScopeChangedAfterDeliveryIsNotCurrent(t *testing.T) {
	e, r, x := deliveryFixture(t)
	_, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(_ context.Context, task Task) (Result, error) {
		if task.Execution.Role == "builder" || task.Step.Action.Command == "workflow-integrate" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
		}
		return Result{State: "completed", Outcome: "pass", Evidence: []string{"independent assessment"}}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	w, _ := e.Item("APP-11")
	w.Description = "Changed requirements after integration"
	if err = e.PutItems(context.Background(), map[string]WorkItem{w.Key: w}); err != nil {
		t.Fatal(err)
	}
	db, _ := e.read()
	child := db.Runs[r.RunID]
	parent := Run{Children: map[string][]string{"tasks": {child.RunID}}, Inputs: Values{"subtasks": []any{w.Key}}}
	if groupPassed(&db, parent, Child{ID: "tasks", ForEach: Ref("inputs.subtasks")}) {
		t.Fatal("stale child accepted by group completion")
	}
}
func TestRepeatedEvidenceBearingReviewFailuresExhaustBudget(t *testing.T) {
	for _, budget := range []int{0, 1} {
		t.Run(string(rune('0'+budget)), func(t *testing.T) {
			e, r, x := deliveryFixture(t)
			if err := e.tx(context.Background(), func(d *database) error {
				v := d.Runs[r.RunID]
				v.Inputs["repairBudget"] = encode(Budget{MaxCycles: budget})
				d.Runs[v.RunID] = v
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			builds := 0
			integrated := false
			got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(_ context.Context, task Task) (Result, error) {
				if task.Execution.Role == "builder" {
					builds++
					return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
				}
				if task.Step.Action.Command != "" {
					integrated = true
				}
				return Result{State: "completed", Outcome: "fail", Outputs: Values{"findings": []any{"required behavior missing"}}, Evidence: []string{"api.go:12 required path absent"}}, nil
			}))
			if err != nil {
				t.Fatal(err)
			}
			if builds != budget+1 || integrated || got.State != "blocked" || got.Reason != "recovery budget exhausted" {
				t.Fatalf("budget not enforced: %+v builds=%d", got, builds)
			}
		})
	}
}
func TestSuccessfulShellWithSurvivingWriterIsUncertain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "late")
	cmd := exec.Command("bash", "-c", `(sleep 1; printf late > "$1") >/dev/null 2>&1 & exit 0`, "fixture", path)
	_, err := runProcess(context.Background(), cmd)
	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
	})
	if !errors.Is(err, ErrUncertain) {
		t.Fatalf("surviving writer reported success: %v", err)
	}
}
func TestTaskFlagsAreNotTargets(t *testing.T) {
	for _, target := range []string{"--dry", "-n", "--help"} {
		if regexpTaskTarget(target) {
			t.Fatalf("Task flag accepted as target: %s", target)
		}
	}
}
func TestCancellationStopsTermResistantWriter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "late")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	cmd := exec.Command("bash", "-c", `trap '' TERM; (trap '' TERM; sleep 2; printf late > "$1") >/dev/null 2>&1 & wait`, "fixture", path)
	_, err := runProcess(ctx, cmd)
	if err == nil {
		t.Fatal("cancelled writer reported success")
	}
	time.Sleep(2100 * time.Millisecond)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("TERM-resistant descendant survived cancellation")
	}
}
