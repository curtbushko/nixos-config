package workflow

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRexMalformedSessionLabelsNeverCreateDuplicates(t *testing.T) {
	binary := rexWorkflowBinary(t)
	for _, kind := range []string{"missing-session-label", "null-session-label"} {
		t.Run(kind, func(t *testing.T) {
			t.Setenv("WORKFLOW_EXECUTION_ID", "")
			t.Setenv("REX_TEST_FAILURE", kind)
			server := fakeRex(t)
			e, r, runner, _ := rexDeliveryFixture(t)
			cmd := exec.Command(binary, "--store", e.Root, "runtime", "start", r.RunID, "--runner", runner, "--rex")
			var output bytes.Buffer
			cmd.Stdout = &output
			cmd.Stderr = &output
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			code, err := runGroup(ctx, cmd)
			if err != nil {
				t.Fatal(err)
			}
			db, _ := e.read()
			server.mu.Lock()
			defer server.mu.Unlock()
			if code == 0 || len(db.Executions) != 0 || len(db.Claims) != 0 || server.sessionsCreated != 0 || len(server.windows) != 0 {
				t.Fatalf("malformed session metadata created state/UI: code=%d executions=%d sessions=%d %s", code, len(db.Executions), server.sessionsCreated, output.String())
			}
		})
	}
}

func TestStoryRexSessionSelection(t *testing.T) {
	for _, kind := range []string{"named", "recorded", "prior-director", "deleted", "ambiguous", "explicit", "wrong-story", "missing-explicit", "malformed", "foreign-story", "foreign-node", "foreign-server", "foreign-actor", "explicit-renamed", "empty-array"} {
		t.Run(kind, func(t *testing.T) {
			server := fakeRex(t)
			e, r, _, _ := rexDeliveryFixture(t)
			local := &LocalExecutor{Engine: e, Node: nodeName(), Rex: &RexLocation{Server: "unix:///fixture"}}
			sessions := []rexTestSession{{SessionID: "session:first", Label: "APP-10"}}
			expected := "session:first"
			switch kind {
			case "recorded", "explicit-renamed", "foreign-story", "foreign-node", "foreign-server", "foreign-actor":
				sessions[0].Label = "operator-renamed"
				if strings.HasPrefix(kind, "foreign-") {
					expected = ""
				}
				if kind == "explicit-renamed" {
					local.RexSession = "session:first"
				}
			case "prior-director", "ambiguous", "explicit":
				sessions = append(sessions, rexTestSession{SessionID: "session:second", Label: "APP-10"})
				expected = "session:second"
			case "deleted":
				sessions = nil // session.list permits null as its empty collection.
				expected = ""
			case "empty-array":
				sessions = []rexTestSession{}
				expected = ""
			case "wrong-story":
				sessions[0].Label = "OTHER-10"
				local.RexSession = "session:first"
			case "missing-explicit":
				local.RexSession = "session:missing"
			case "malformed":
				t.Setenv("REX_TEST_FAILURE", "malformed-sessions")
			}
			if kind == "recorded" || kind == "prior-director" || kind == "explicit-renamed" || strings.HasPrefix(kind, "foreign-") {
				if err := e.tx(t.Context(), func(d *database) error {
					for _, s := range sessions {
						id := "prior-" + s.SessionID
						prior := Execution{ExecutionID: id, Actor: "director", RunID: r.RunID, Node: local.Node, ProcessState: "exited", Rex: &RexLocation{Server: local.Rex.Server, SessionID: s.SessionID}}
						switch kind {
						case "foreign-story":
							other := r
							other.RunID = "other-story-run"
							other.StoryKey = "OTHER-10"
							d.Runs[other.RunID] = other
							prior.RunID = other.RunID
						case "foreign-node":
							prior.Node = "other-node"
						case "foreign-server":
							prior.Rex.Server = "unix:///other-server"
						case "foreign-actor":
							prior.Actor = "sub-agent"
						}
						d.Executions[id] = prior
					}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			if kind == "prior-director" {
				local.Rex.SessionID = "session:second"
			}
			if kind == "explicit" {
				local.RexSession = "session:second"
			}
			server.mu.Lock()
			server.sessions = &sessions
			server.mu.Unlock()
			id, err := local.storyRexSession(t.Context(), e, r)
			failure := kind == "ambiguous" || kind == "wrong-story" || kind == "missing-explicit" || kind == "malformed"
			if failure {
				if err == nil {
					t.Fatalf("unsafe session choice accepted: %s", id)
				}
				if kind == "ambiguous" && !strings.Contains(err.Error(), "--rex-session") {
					t.Fatal("ambiguous sessions have no recovery instruction")
				}
			} else if err != nil || id != expected {
				t.Fatalf("session choice: got %s %v want %s", id, err, expected)
			}
			server.mu.Lock()
			defer server.mu.Unlock()
			if server.sessionsCreated != 0 {
				t.Fatal("session lookup created a duplicate")
			}
		})
	}
}

func TestRexRuntimeReusesNamedSessionOrStopsOnAmbiguity(t *testing.T) {
	binary := rexWorkflowBinary(t)
	for _, kind := range []string{"named", "ambiguous", "explicit"} {
		t.Run(kind, func(t *testing.T) {
			t.Setenv("WORKFLOW_EXECUTION_ID", "")
			server := fakeRex(t)
			e, r, runner, _ := rexDeliveryFixture(t)
			sessions := []rexTestSession{{SessionID: "session:fixture", Label: "APP-10"}}
			if kind != "named" {
				sessions = append(sessions, rexTestSession{SessionID: "session:older", Label: "APP-10"})
			}
			server.mu.Lock()
			server.sessions = &sessions
			server.mu.Unlock()
			args := []string{"--store", e.Root, "runtime", "start", r.RunID, "--runner", runner, "--rex"}
			if kind == "explicit" {
				args = append(args, "--rex-session", "session:older")
			}
			cmd := exec.Command(binary, args...)
			var output bytes.Buffer
			cmd.Stdout = &output
			cmd.Stderr = &output
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			code, err := runGroup(ctx, cmd)
			if err != nil {
				t.Fatal(err)
			}
			if kind == "ambiguous" {
				db, _ := e.read()
				if len(db.Executions) != 0 || len(db.Claims) != 0 {
					t.Fatal("ambiguous UI choice published execution/ownership state")
				}
				if code == 0 || !strings.Contains(output.String(), "--rex-session") {
					t.Fatalf("ambiguous session did not stop with actionable error: %d %s", code, output.String())
				}
			} else if code != 0 {
				t.Fatalf("existing session launch failed: %d %s", code, output.String())
			}
			if kind == "explicit" {
				db, _ := e.read()
				for _, x := range db.Executions {
					if x.Rex != nil && x.Rex.SessionID != "session:older" {
						t.Fatalf("explicit second session not used: %+v", x.Rex)
					}
				}
			}
			server.mu.Lock()
			defer server.mu.Unlock()
			if server.sessionsCreated != 0 {
				t.Fatal("existing sessions caused another Story session to be created")
			}
			if kind == "ambiguous" && len(server.windows) != 0 {
				t.Fatal("ambiguous session started an actor")
			}
		})
	}
}

func TestRexSessionListingChangeCannotStartAnAmbiguousActor(t *testing.T) {
	t.Setenv("WORKFLOW_EXECUTION_ID", "")
	binary := rexWorkflowBinary(t)
	server := fakeRex(t)
	e, r, runner, _ := rexDeliveryFixture(t)
	server.mu.Lock()
	server.sessionSequence = [][]rexTestSession{
		{{SessionID: "session:fixture", Label: "APP-10"}},
		{{SessionID: "session:fixture", Label: "APP-10"}, {SessionID: "session:concurrent", Label: "APP-10"}},
	}
	server.mu.Unlock()
	cmd := exec.Command(binary, "--store", e.Root, "runtime", "start", r.RunID, "--runner", runner, "--rex")
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	code, err := runGroup(ctx, cmd)
	if err != nil {
		t.Fatal(err)
	}
	if code == 0 || !strings.Contains(output.String(), "--rex-session") {
		t.Fatalf("changed listing did not block: %d %s", code, output.String())
	}
	server.mu.Lock()
	defer server.mu.Unlock()
	if server.sessionsCreated != 0 || len(server.windows) != 0 {
		t.Fatal("ambiguous changed listing created UI/actors")
	}
	db, _ := e.read()
	for _, x := range db.Executions {
		if x.Actor == "director" && x.PID != 0 {
			t.Fatal("ambiguous UI launched a Director")
		}
	}
}

func TestRexRecoveryReusesStorySessionWithoutReusingDirector(t *testing.T) {
	t.Setenv("WORKFLOW_EXECUTION_ID", "")
	binary := rexWorkflowBinary(t)
	server := fakeRex(t)
	e, r, runner, _ := rexDeliveryFixture(t)
	run := func(args ...string) (int, string) {
		t.Helper()
		cmd := exec.Command(binary, append([]string{"--store", e.Root, "runtime"}, args...)...)
		var output bytes.Buffer
		cmd.Stdout = &output
		cmd.Stderr = &output
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		code, err := runGroup(ctx, cmd)
		if err != nil {
			t.Fatal(err)
		}
		return code, output.String()
	}
	t.Setenv("REX_TEST_EXIT_AFTER_PASS", "7")
	if code, output := run("start", r.RunID, "--runner", runner, "--rex"); code == 0 {
		t.Fatalf("fixture did not stop: %s", output)
	}
	db, err := e.read()
	if err != nil {
		t.Fatal(err)
	}
	old := db.Executions[db.Claims["APP-10"].ExecutionID]
	if old.Rex == nil {
		t.Fatal("missing original session binding")
	}
	target := ""
	for id, child := range db.Runs {
		if db.Templates[child.Template.String()].Template.IssueType == "Sub-task" && child.ParentRunID != "" {
			target = id
		}
	}
	if target == "" {
		t.Fatal("missing recovery target")
	}
	t.Setenv("REX_TEST_EXIT_AFTER_PASS", "")
	if code, output := run("resume", old.ExecutionID, "--run", target, "--restart-at", "build", "--runner", runner, "--rex"); code != 0 {
		t.Fatalf("recovery failed: %d %s", code, output)
	}
	db, err = e.read()
	if err != nil {
		t.Fatal(err)
	}
	replacement := db.Executions[db.Claims["APP-10"].ExecutionID]
	if replacement.ExecutionID == old.ExecutionID || replacement.Rex == nil || replacement.Rex.SessionID != old.Rex.SessionID {
		t.Fatalf("replacement reused actor or changed Story session: old=%+v new=%+v", old.Rex, replacement.Rex)
	}
	server.mu.Lock()
	defer server.mu.Unlock()
	if server.sessionsCreated != 1 {
		t.Fatalf("recovery created duplicate Story sessions: %d", server.sessionsCreated)
	}
	directorTabs := 0
	for _, window := range server.windows {
		if window.Label == "director "+old.ExecutionID || window.Label == "director "+replacement.ExecutionID {
			directorTabs++
		}
	}
	if directorTabs != 2 {
		t.Fatalf("replacement did not get a distinct Director tab: %d", directorTabs)
	}
	if server.closed[old.Rex.BlockID] || server.closed[replacement.Rex.BlockID] {
		t.Fatal("recovery removed a Director result pane")
	}
	if !strings.Contains(server.outputs[old.Rex.BlockID], "Story APP-10 blocked (") || !strings.Contains(server.outputs[replacement.Rex.BlockID], "Story APP-10 completed (pass)") {
		t.Fatal("recovery did not keep distinct old/new Director results")
	}
}
