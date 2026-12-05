package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

func TestRexTerminalCleanupAcceptsAlreadyClosedPane(t *testing.T) {
	server := fakeRex(t)
	server.mu.Lock()
	server.windows = []rexTestWindow{{Session: "session:fixture", Block: "block:fixture-1"}}
	server.closed["block:fixture-1"] = true
	server.mu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := closeRexTerminal(ctx, RexLocation{Server: "unix:///fixture", SessionID: "session:fixture", WindowID: "window:fixture-1", BlockID: "block:fixture-1"}); err != nil {
		t.Fatalf("already-closed terminal cleanup failed: %v", err)
	}
}

func TestRexTerminalCleanupPreservesOtherPanes(t *testing.T) {
	server := fakeRex(t)
	server.mu.Lock()
	server.windows = []rexTestWindow{{Session: "session:fixture", Block: "block:actor"}, {Session: "session:fixture", Block: "block:sibling"}, {Session: "session:other", Block: "block:other-session"}}
	server.mu.Unlock()
	if err := closeRexTerminal(t.Context(), RexLocation{Server: "unix:///fixture", SessionID: "session:fixture", WindowID: "window:actor", BlockID: "block:actor"}); err != nil {
		t.Fatal(err)
	}
	server.mu.Lock()
	defer server.mu.Unlock()
	if !server.closed["block:actor"] || len(server.closed) != 1 {
		t.Fatalf("cleanup targeted unrelated panes: %v", server.closed)
	}
}

func TestRexTerminalCleanupRejectsUnrecognizedAbsenceResponses(t *testing.T) {
	for _, kind := range []string{"malformed-sessions", "malformed-null", "malformed-blocks", "session-gone"} {
		t.Run(kind, func(t *testing.T) {
			fakeRex(t)
			t.Setenv("REX_TEST_FAILURE", kind)
			err := closeRexTerminal(t.Context(), RexLocation{Server: "unix:///fixture", SessionID: "session:fixture", WindowID: "window:actor", BlockID: "block:actor"})
			if kind == "session-gone" {
				if err != nil {
					t.Fatalf("removed session not recognized: %v", err)
				}
			} else if err == nil {
				t.Fatal("malformed listing suppressed cleanup failure")
			}
		})
	}
}

func TestRexFinishedWorkersCloseAndDirectorResultRemains(t *testing.T) {
	binary := rexWorkflowBinary(t)
	for _, mode := range []string{"pass", "failed", "uncertain", "cleanup-failure", "cancelled", "startup-failure"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("WORKFLOW_EXECUTION_ID", "")
			switch mode {
			case "failed":
				t.Setenv("REX_TEST_EXIT_AFTER_PASS", "7")
			case "uncertain":
				t.Setenv("REX_TEST_DETACH", "1")
			case "cleanup-failure":
				t.Setenv("REX_TEST_FAILURE", "close-terminal")
			case "cancelled":
				t.Setenv("REX_TEST_SLOW", "1")
			case "startup-failure":
				t.Setenv("REX_TEST_FAILURE", "wrong-terminal")
			}
			server := fakeRex(t)
			e, r, runner, _ := rexDeliveryFixture(t)
			server.mu.Lock()
			server.engine = e
			server.mu.Unlock()
			ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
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
			if mode == "cancelled" {
				waitRexFixture(t, func() bool {
					server.mu.Lock()
					defer server.mu.Unlock()
					files, _ := os.ReadDir(os.Getenv("REX_TEST_OBSERVATIONS"))
					return len(server.windows) >= 2 && len(files) >= 2
				})
				server.mu.Lock()
				server.cancel[1]()
				server.mu.Unlock()
			}
			var result exit
			select {
			case result = <-done:
			// The race-instrumented fake CLI adds exit delay to every metadata/cleanup RPC.
			case <-time.After(35 * time.Second):
				t.Fatal("Runtime did not finish")
			}
			if mode == "pass" || mode == "cleanup-failure" {
				if result.code != 0 || result.err != nil {
					t.Fatalf("delivery changed by cleanup: %d %v %s", result.code, result.err, output.String())
				}
			}
			db, err := e.read()
			if err != nil {
				t.Fatal(err)
			}
			if mode == "uncertain" {
				for _, x := range db.Executions {
					if x.Role == "builder" {
						data, _ := os.ReadFile(os.Getenv("REX_TEST_OBSERVATIONS") + "/" + x.ExecutionID + ".json")
						var obs struct{ PID int }
						_ = json.Unmarshal(data, &obs)
						if obs.PID > 0 {
							t.Cleanup(func() { _ = signalGroup(obs.PID, syscall.SIGKILL) })
						}
					}
				}
			}
			server.mu.Lock()
			defer server.mu.Unlock()
			if mode == "startup-failure" && (len(server.windows) != 1 || len(server.closed) != 1) {
				t.Fatal("failed startup left its known terminal open")
			}
			if server.closedLiveActor {
				t.Fatal("closed actor terminal before physical exit")
			}
			if mode == "pass" || mode == "cleanup-failure" {
				current, _ := e.Run(r.RunID)
				if len(server.windows) != 4 || current.Outcome != "pass" {
					t.Fatal("UI cleanup replayed actors or changed recorded delivery")
				}
			}
			if mode == "uncertain" {
				unknownBuilder := false
				for _, x := range db.Executions {
					if x.Role == "builder" && x.ProcessState == "unknown" {
						unknownBuilder = true
					}
				}
				if !unknownBuilder {
					t.Fatal("uncertainty scenario did not exercise an unknown builder")
				}
			}
			if mode == "cleanup-failure" {
				reported := bytes.Contains(output.Bytes(), []byte("could not close Rex terminal"))
				for _, screen := range server.outputs {
					reported = reported || bytes.Contains([]byte(screen), []byte("could not close Rex terminal"))
				}
				if !reported {
					t.Fatal("cleanup failure not reported in Director pane")
				}
				return
			}
			for _, x := range db.Executions {
				if x.Rex == nil {
					continue
				}
				if mode == "uncertain" && x.ProcessState == "unknown" {
					if server.closed[x.Rex.BlockID] {
						t.Fatal("uncertain actor terminal automatically closed")
					}
				} else if x.Actor == "director" && x.PID > 0 {
					if server.closed[x.Rex.BlockID] {
						t.Fatal("Director result disappeared with its terminal")
					}
				} else if x.ProcessState == "exited" && !server.closed[x.Rex.BlockID] {
					t.Fatalf("finished %s terminal left open: %s", x.Role, x.Rex.BlockID)
				}
			}
		})
	}
}
