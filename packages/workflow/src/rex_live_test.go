package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Opt-in only: creates and closes isolated fixture sessions on the installed
// local Rex server. It never reads or publishes an operator's Story state.
func TestRuntimeRexLiveServer(t *testing.T) {
	if os.Getenv("WORKFLOW_TEST_LIVE_REX") != "1" {
		t.Skip("set WORKFLOW_TEST_LIVE_REX=1 to exercise the installed Rex server")
	}
	t.Setenv("WORKFLOW_EXECUTION_ID", "")
	t.Setenv("REX_TEST_LIVE_DELAY", "1")
	binary := rexWorkflowBinary(t)
	for _, mode := range []string{"pass", "reuse", "ctrl-c", "tab-close"} {
		t.Run(mode, func(t *testing.T) {
			deliver := mode == "pass" || mode == "reuse"
			if !deliver {
				t.Setenv("REX_TEST_SLOW", "1")
			}
			e, r, runner, repo := rexDeliveryFixture(t)
			key := fmt.Sprintf("REXTEST%d-10", time.Now().UnixNano())
			subKey := strings.TrimSuffix(key, "10") + "11"
			story, _ := e.Item("APP-10")
			story.Key = key
			sub, _ := e.Item("APP-11")
			sub.Key = subKey
			sub.Parent = key
			if err := e.PutItems(t.Context(), map[string]WorkItem{key: story, subKey: sub}); err != nil {
				t.Fatal(err)
			}
			r.Inputs["story"] = key
			r.Inputs["subtasks"] = []any{subKey}
			var err error
			r, err = e.Create(t.Context(), CreateRequest{Template: r.Template, Inputs: r.Inputs, Bindings: r.Bindings})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			existingSession := ""
			if mode == "reuse" {
				payload, _ := json.Marshal(struct {
					Label string `json:"label"`
				}{key})
				var created rexCreated
				if err := rexJSON(ctx, "", []string{"api", "call", "session.create", string(payload)}, &created); err != nil {
					t.Fatal(err)
				}
				existingSession = created.SessionID
				if existingSession == "" {
					t.Fatal("fixture session was not created")
				}
			}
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
			session, server := "", ""
			t.Cleanup(func() {
				cancel()
				if session != "" {
					_, _ = exec.Command("rex", "--autostart=false", "--server", server, "kill", session).CombinedOutput()
				}
				if existingSession != "" && existingSession != session {
					_, _ = exec.Command("rex", "--autostart=false", "kill", existingSession).CombinedOutput()
				}
			})
			waitRexFixture(t, func() bool {
				db, err := e.read()
				if err != nil {
					return false
				}
				for _, x := range db.Executions {
					if x.Actor == "director" && x.Rex != nil {
						session, server = x.Rex.SessionID, x.Rex.Server
						return true
					}
				}
				select {
				case result := <-done:
					t.Fatalf("Runtime exited before placement: %d %v %s", result.code, result.err, output.String())
				default:
				}
				return false
			})
			t.Logf("isolated %s fixture: Story %s, session %s", mode, key, session)
			if existingSession != "" && session != existingSession {
				t.Fatalf("engine created a duplicate instead of reusing %s: got %s", existingSession, session)
			}
			if !deliver {
				var worker Execution
				waitRexFixture(t, func() bool {
					db, err := e.read()
					if err != nil {
						return false
					}
					for _, x := range db.Executions {
						if x.Role == "builder" && x.Rex != nil {
							if _, err := os.Stat(filepath.Join(os.Getenv("REX_TEST_OBSERVATIONS"), x.ExecutionID+".json")); err == nil {
								worker = x
								return true
							}
						}
					}
					return false
				})
				args := []string{"--autostart=false", "--server", server}
				if mode == "ctrl-c" {
					args = append(args, "send-key", "-s", session, "-b", worker.Rex.BlockID, "ctrl+c")
				} else {
					args = append(args, "block", "close", "-s", session, worker.Rex.BlockID)
				}
				if b, err := exec.Command("rex", args...).CombinedOutput(); err != nil {
					t.Fatalf("interrupt actual Rex terminal: %v %s", err, b)
				}
			}
			seen := map[string]bool{}
			if deliver {
				// Inspect real placement while actors are live, before cleanup removes it.
				waitRexFixture(t, func() bool {
					db, err := e.read()
					if err != nil {
						return false
					}
					for _, x := range db.Executions {
						if x.Rex == nil || seen[x.ExecutionID] || x.ProcessState != "running" {
							continue
						}
						var layout struct {
							Label   string `json:"label"`
							Windows []struct {
								WindowID string `json:"window_id"`
								Label    string `json:"label"`
							} `json:"windows"`
						}
						if err := rexJSON(ctx, server, []string{"session", "inspect", session, "--json"}, &layout); err != nil {
							t.Fatal(err)
						}
						if layout.Label != key {
							t.Fatal("wrong live session label")
						}
						for i, window := range layout.Windows {
							if window.WindowID == x.Rex.WindowID {
								if !strings.Contains(window.Label, x.Role) || !strings.Contains(window.Label, x.ExecutionID) || (x.Actor == "director" && i != 0) {
									t.Fatal("wrong live actor tab placement")
								}
								seen[x.ExecutionID] = true
							}
						}
					}
					return len(seen) == 4
				})
			}
			select {
			case result := <-done:
				if deliver && (result.err != nil || result.code != 0) {
					t.Fatalf("live Rex launch failed: %d %v %s", result.code, result.err, output.String())
				}
				if !deliver && result.err == nil && result.code == 0 {
					t.Fatalf("interrupted live actor accepted: %s", output.String())
				}
			case <-time.After(15 * time.Second):
				t.Fatal("live Runtime did not settle")
			}
			db, err := e.read()
			if err != nil {
				t.Fatal(err)
			}
			var layout struct {
				Label   string `json:"label"`
				Windows []struct {
					WindowID string `json:"window_id"`
					Label    string `json:"label"`
				} `json:"windows"`
			}
			var sessions struct {
				Sessions []struct {
					SessionID string `json:"session_id"`
				} `json:"sessions"`
			}
			if err := rexJSON(ctx, server, []string{"ls", "--json"}, &sessions); err != nil {
				t.Fatal(err)
			}
			for _, candidate := range sessions.Sessions {
				if candidate.SessionID == session {
					if err := rexJSON(ctx, server, []string{"session", "inspect", session, "--json"}, &layout); err != nil {
						t.Fatal(err)
					}
				}
			}
			if deliver && (len(layout.Windows) != 1 || !strings.HasPrefix(layout.Windows[0].Label, "director ")) {
				t.Fatalf("expected only the readable Director result: %+v", layout.Windows)
			}
			count := 0
			for _, x := range db.Executions {
				if x.Actor != "director" && x.Actor != "sub-agent" {
					continue
				}
				count++
				if deliver && !seen[x.ExecutionID] {
					t.Fatal("actor placement was not observed while live")
				}
				for _, window := range layout.Windows {
					if x.Rex != nil && window.WindowID == x.Rex.WindowID && x.ProcessState == "exited" && x.Actor != "director" {
						t.Fatal("known-stopped worker window left open")
					}
				}
				if x.Rex == nil || x.Rex.SessionID != session || x.PID == 0 {
					t.Fatalf("actor missing actual Rex placement: %+v", x)
				}
				if deliver && x.Actor == "director" {
					capture, err := exec.Command("rex", "--autostart=false", "--server", server, "capture", "-s", session, "-b", x.Rex.BlockID, "--trim").CombinedOutput()
					if err != nil || !strings.Contains(string(capture), "Story "+key+" completed (pass)") || !strings.Contains(string(capture), "builder "+subKey) {
						t.Fatalf("Director lost coordination/final result: %v %s", err, capture)
					}
				}
				b, err := os.ReadFile(filepath.Join(os.Getenv("REX_TEST_OBSERVATIONS"), x.ExecutionID+".json"))
				if err != nil {
					t.Fatal(err)
				}
				var obs struct {
					Cwd, Block, Session string
					Controlling         bool
					PID                 int
				}
				if err := json.Unmarshal(b, &obs); err != nil {
					t.Fatal(err)
				}
				if obs.Cwd != repo || obs.Block != x.Rex.BlockID || obs.Session != session || (runtime.GOOS == "linux" && !obs.Controlling) {
					t.Fatalf("actor is not in actual assigned terminal/checkout: %+v", obs)
				}
				waitRexFixture(t, func() bool { alive, err := groupAlive(obs.PID); return !alive && err == nil })
			}
			if deliver && count != 4 {
				t.Fatalf("expected one Director, builder and two independent reviewer terminals, got %d", count)
			}
			current, _ := e.Run(r.RunID)
			if deliver && current.Outcome != "pass" {
				t.Fatalf("live delivery not passed: %+v", current)
			}
			if !deliver && current.Outcome == "pass" {
				t.Fatal("interrupted fixture passed")
			}
		})
	}
}
