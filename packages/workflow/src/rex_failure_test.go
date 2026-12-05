package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func waitRexFixture(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timed out waiting for supervised Rex fixture")
}

func TestRuntimeRexCancellationAndSupervisorDeath(t *testing.T) {
	binary := rexWorkflowBinary(t)
	for _, mode := range []string{"tab-close", "runtime-cancel", "runtime-hard-death"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("WORKFLOW_EXECUTION_ID", "")
			t.Setenv("REX_TEST_SLOW", "1")
			server := fakeRex(t)
			e, r, runner, _ := rexDeliveryFixture(t)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			cmd := exec.Command(binary, "--store", e.Root, "runtime", "start", r.RunID, "--runner", runner, "--rex")
			var output bytes.Buffer
			cmd.Stdout = &output
			cmd.Stderr = &output
			type exit struct {
				code int
				err  error
			}
			done := make(chan exit, 1)
			go func() { code, err := runGroup(ctx, cmd); done <- exit{code, err} }()
			runtimePID := 0
			writerPID := 0
			waitRexFixture(t, func() bool {
				db, err := e.read()
				if err != nil {
					return false
				}
				for _, x := range db.Executions {
					if x.Actor == "runtime" {
						runtimePID = x.PID
					}
					if x.Role == "builder" && x.PID != 0 {
						b, err := os.ReadFile(filepath.Join(os.Getenv("REX_TEST_OBSERVATIONS"), x.ExecutionID+".json"))
						if err != nil {
							return false
						}
						var obs struct{ PID int }
						if json.Unmarshal(b, &obs) != nil {
							return false
						}
						writerPID = obs.PID
					}
				}
				return runtimePID != 0 && writerPID != 0
			})
			switch mode {
			case "tab-close":
				server.mu.Lock()
				server.cancel[1]()
				server.mu.Unlock()
			case "runtime-cancel":
				if err := syscall.Kill(runtimePID, syscall.SIGTERM); err != nil {
					t.Fatal(err)
				}
			case "runtime-hard-death":
				if err := syscall.Kill(runtimePID, syscall.SIGKILL); err != nil {
					t.Fatal(err)
				}
			}
			select {
			case result := <-done:
				if result.code == 0 && result.err == nil {
					t.Fatalf("interruption reported successful delivery: %s", output.String())
				}
			case <-time.After(8 * time.Second):
				t.Fatal("Runtime did not return after interruption")
			}
			waitRexFixture(t, func() bool { alive, err := groupAlive(writerPID); return !alive && err == nil })
			waitRexFixture(t, func() bool {
				db, err := e.read()
				if err != nil {
					return false
				}
				for _, x := range db.Executions {
					if x.PID > 0 && syscall.Kill(x.PID, 0) == nil {
						return false
					}
				}
				return true
			})
			got, _ := e.Run(r.RunID)
			item, _ := e.Item("APP-11")
			db, _ := e.read()
			if got.Outcome == "pass" || item.Status == "Done" || len(db.Claims) != 1 {
				t.Fatalf("interrupted actor accepted or ownership released: %+v", got)
			}
			if _, err := os.Stat(filepath.Join(os.Getenv("REX_TEST_OBSERVATIONS"), "late-writer")); !os.IsNotExist(err) {
				t.Fatal("cancelled writer continued")
			}
		})
	}
}

func TestRuntimeRexKeepsUncertainWritersAndRejectsReviewMutation(t *testing.T) {
	binary := rexWorkflowBinary(t)
	for _, mode := range []string{"detached-writer", "changed-review-source", "lost-response", "nonzero-after-pass"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("WORKFLOW_EXECUTION_ID", "")
			switch mode {
			case "detached-writer":
				t.Setenv("REX_TEST_DETACH", "1")
			case "changed-review-source":
				t.Setenv("REX_TEST_MUTATE_REVIEW", "1")
			case "lost-response":
				t.Setenv("REX_TEST_FAILURE", "lost-response")
			case "nonzero-after-pass":
				t.Setenv("REX_TEST_EXIT_AFTER_PASS", "7")
			}
			server := fakeRex(t)
			e, r, runner, repo := rexDeliveryFixture(t)
			cmd := exec.Command(binary, "--store", e.Root, "runtime", "start", r.RunID, "--runner", runner, "--rex")
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			var output bytes.Buffer
			cmd.Stdout = &output
			cmd.Stderr = &output
			code, err := runGroup(ctx, cmd)
			if code == 0 && err == nil {
				t.Fatalf("unsafe Rex delivery passed: %s", output.String())
			}
			got, _ := e.Run(r.RunID)
			db, _ := e.read()
			item, _ := e.Item("APP-11")
			if got.Outcome == "pass" || item.Status == "Done" || len(db.Claims) != 1 {
				t.Fatalf("unsafe source accepted or claim lost: %+v", got)
			}
			server.mu.Lock()
			count := len(server.windows)
			server.mu.Unlock()
			if mode == "lost-response" {
				if count != 1 {
					t.Fatal("ambiguous response retried")
				}
				for _, x := range db.Executions {
					if x.Actor == "director" && x.PID != 0 {
						t.Fatal("Director started without verified placement")
					}
				}
				files, _ := os.ReadDir(os.Getenv("REX_TEST_OBSERVATIONS"))
				if len(files) != 0 {
					t.Fatal("agent ran after ambiguous placement")
				}
			}
			if mode == "nonzero-after-pass" {
				if count != 2 || len(db.Resources) != 0 {
					t.Fatalf("failed actor replayed or did not quiesce: tabs=%d resources=%v", count, db.Resources)
				}
				for _, x := range db.Executions {
					if x.ProcessState != "exited" {
						t.Fatalf("ordinary failed actor not observed stopped: %+v", x)
					}
				}
			}
			if mode == "changed-review-source" {
				if _, err := os.Stat(filepath.Join(repo, "reviewer-change")); err != nil {
					t.Fatal("review mutation was silently reset")
				}
			}
			if mode == "detached-writer" {
				unknown := false
				for _, x := range db.Executions {
					if x.Role != "builder" {
						continue
					}
					if x.ProcessState == "unknown" {
						unknown = true
					}
					b, readErr := os.ReadFile(filepath.Join(os.Getenv("REX_TEST_OBSERVATIONS"), x.ExecutionID+".json"))
					if readErr != nil {
						t.Fatal(readErr)
					}
					var obs struct{ PID int }
					if err := json.Unmarshal(b, &obs); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = signalGroup(obs.PID, syscall.SIGKILL) })
				}
				if !unknown || len(db.Resources) == 0 {
					t.Fatal("surviving writer reported quiescent or reservation released")
				}
				waitRexFixture(t, func() bool {
					server.mu.Lock()
					defer server.mu.Unlock()
					_, done := server.exits["block:fixture-2"]
					return done
				})
				server.mu.Lock()
				terminalCode := server.exits["block:fixture-2"]
				server.mu.Unlock()
				if terminalCode == 0 {
					t.Fatal("Rex terminal reported successful quiescence while worker remained unknown")
				}
				target := ""
				for id, child := range db.Runs {
					if db.Templates[child.Template.String()].Template.IssueType == "Sub-task" && child.ParentRunID != "" {
						target = id
					}
				}
				if target == "" {
					t.Fatal("missing valid Sub-task recovery target")
				}
				_, err := e.ResumeDirector(t.Context(), ResumeRequest{ExecutionID: db.Claims["APP-10"].ExecutionID, RunID: target, RestartAt: "build", Node: nodeName()})
				if err == nil || !strings.Contains(err.Error(), "quiescence") {
					t.Fatalf("wrong uncertainty recovery guard: %v", err)
				}
				after, _ := e.read()
				if len(after.Executions) != len(db.Executions) || after.Claims["APP-10"] != db.Claims["APP-10"] {
					t.Fatal("blocked recovery changed ownership or executions")
				}
			}
		})
	}
}

func TestRuntimeRexRejectsRemotePlacementBeforeClaim(t *testing.T) {
	for _, mode := range []string{"remote-server", "remote-director"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("WORKFLOW_EXECUTION_ID", "")
			fakeRex(t)
			e, r, runner, _ := rexDeliveryFixture(t)
			if mode == "remote-server" {
				t.Setenv("REX_TEST_FAILURE", mode)
			} else {
				r.Inputs["targetNode"] = "other-node"
				var err error
				r, err = e.Create(t.Context(), CreateRequest{Template: r.Template, Inputs: r.Inputs, Bindings: r.Bindings})
				if err != nil {
					t.Fatal(err)
				}
			}
			var out, errout bytes.Buffer
			code := Main(t.Context(), []string{"--store", e.Root, "runtime", "start", r.RunID, "--runner", runner, "--rex"}, nil, &out, &errout)
			db, _ := e.read()
			if code == 0 || len(db.Executions) != 0 || len(db.Claims) != 0 {
				t.Fatalf("unsupported placement launched or claimed: %d %s", code, errout.String())
			}
		})
	}
}
