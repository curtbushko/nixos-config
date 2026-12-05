package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The fake CLI talks to the test-owned server. Terminal helpers remain children
// of this test, rather than detached children of the short-lived CLI command.
func TestRexFixtureCLI(t *testing.T) {
	if os.Getenv("WORKFLOW_REX_TEST_CLI") != "1" {
		return
	}
	at := slices.Index(os.Args, "--")
	if at < 0 {
		os.Exit(1)
	}
	b, _ := json.Marshal(os.Args[at+1:])
	resp, err := http.Post(os.Getenv("WORKFLOW_REX_TEST_URL"), "application/json", bytes.NewReader(b))
	if err != nil {
		os.Exit(1)
	}
	defer resp.Body.Close()
	_, err = io.Copy(os.Stdout, resp.Body)
	if err != nil || resp.StatusCode != 200 {
		os.Exit(1)
	}
	os.Exit(0)
}

type rexTestWindow struct {
	Label, Cwd, Session, Block string
	Args                       []string
}
type rexTestSession struct {
	SessionID string `json:"session_id"`
	Label     string `json:"label"`
}

type rexTestServer struct {
	mu              sync.Mutex
	windows         []rexTestWindow
	cancel          []context.CancelFunc
	exits           map[string]int
	outputs         map[string]string
	closed          map[string]bool
	engine          *Engine
	closedLiveActor bool
	sessionsCreated int
	sessionLabel    string
	sessions        *[]rexTestSession
	sessionSequence [][]rexTestSession
}

type rexTestCapture struct {
	server *rexTestServer
	block  string
}

func (w rexTestCapture) Write(p []byte) (int, error) {
	w.server.mu.Lock()
	defer w.server.mu.Unlock()
	w.server.outputs[w.block] += string(p)
	return len(p), nil
}

func fakeRex(t *testing.T) *rexTestServer {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("fake Rex PTY fixture requires Linux; use the opt-in live Rex test")
	}
	f := &rexTestServer{exits: map[string]int{}, closed: map[string]bool{}, outputs: map[string]string{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var args []string
		if err := json.NewDecoder(r.Body).Decode(&args); err != nil {
			http.Error(w, "invalid request", 400)
			return
		}
		if slices.Contains(args, "whoami") {
			endpoint := "unix:///fixture"
			if os.Getenv("REX_TEST_FAILURE") == "remote-server" {
				endpoint = "tcp://fixture:1234"
			}
			fmt.Fprintf(w, `{"endpoint":%q,"principal":{"transport":"unix","uid":%d}}`, endpoint, os.Getuid())
			return
		}
		if slices.Contains(args, "close") && slices.Contains(args, "block") {
			if failure := os.Getenv("REX_TEST_FAILURE"); failure == "close-terminal" || strings.HasPrefix(failure, "malformed-") {
				http.Error(w, "fixture close failure", 500)
				return
			}
			block := args[len(args)-1]
			sessionAt, serverAt := slices.Index(args, "-s"), slices.Index(args, "--server")
			if sessionAt < 0 || serverAt < 0 || args[serverAt+1] != "unix:///fixture" {
				http.Error(w, "incorrect close scope", 400)
				return
			}
			f.mu.Lock()
			known := false
			for _, window := range f.windows {
				if window.Block == block && window.Session == args[sessionAt+1] {
					known = true
					break
				}
			}
			if !known {
				f.mu.Unlock()
				http.Error(w, "unknown pane", 404)
				return
			}
			if f.closed[block] {
				f.mu.Unlock()
				http.Error(w, "already closed", 404)
				return
			}
			if f.engine != nil {
				db, err := f.engine.read()
				if err != nil {
					f.mu.Unlock()
					http.Error(w, "fixture state unavailable", 500)
					return
				}
				for _, x := range db.Executions {
					if x.Rex != nil && x.Rex.BlockID == block && (x.ProcessState != "exited" || (x.PID > 0 && syscall.Kill(x.PID, 0) == nil)) {
						f.closedLiveActor = true
					}
				}
			}
			f.closed[block] = true
			f.mu.Unlock()
			return
		}
		if slices.Contains(args, "ls") {
			failure := os.Getenv("REX_TEST_FAILURE")
			if failure == "session-gone" && !slices.Contains(args, "block") {
				fmt.Fprint(w, `{"sessions":[{"session_id":"session:unrelated"}]}`)
				return
			}
			if failure == "missing-session-label" && !slices.Contains(args, "block") {
				fmt.Fprint(w, `{"sessions":[{"session_id":"session:fixture"}]}`)
				return
			}
			if failure == "null-session-label" && !slices.Contains(args, "block") {
				fmt.Fprint(w, `{"sessions":[{"session_id":"session:fixture","label":null}]}`)
				return
			}
			if failure == "malformed-sessions" && !slices.Contains(args, "block") {
				fmt.Fprint(w, `{}`)
				return
			}
			if failure == "malformed-null" {
				fmt.Fprint(w, `null`)
				return
			}
			if failure == "malformed-blocks" && slices.Contains(args, "block") {
				fmt.Fprint(w, `{}`)
				return
			}
			f.mu.Lock()
			defer f.mu.Unlock()
			if slices.Contains(args, "block") {
				type block struct {
					BlockID string `json:"block_id"`
				}
				var blocks []block
				for _, window := range f.windows {
					if !f.closed[window.Block] {
						blocks = append(blocks, block{window.Block})
					}
				}
				_ = json.NewEncoder(w).Encode(struct {
					Blocks []block `json:"blocks"`
				}{blocks})
			} else {
				sessions := []rexTestSession{{SessionID: "session:fixture", Label: f.sessionLabel}}
				if f.sessions != nil {
					sessions = *f.sessions
				}
				if len(f.sessionSequence) > 0 {
					sessions = f.sessionSequence[0]
					f.sessionSequence = f.sessionSequence[1:]
				}
				_ = json.NewEncoder(w).Encode(struct {
					Sessions []rexTestSession `json:"sessions"`
				}{sessions})
			}
			return
		}
		at := slices.Index(args, "new")
		separator := slices.Index(args, "--")
		if at < 0 || separator < 0 || separator+1 >= len(args) {
			http.Error(w, "bad create", 400)
			return
		}
		opt := func(key string) string {
			i := slices.Index(args, key)
			if i >= 0 && i+1 < len(args) {
				return args[i+1]
			}
			return ""
		}
		f.mu.Lock()
		n := len(f.windows) + 1
		tab := rexTestWindow{Label: args[at+1], Cwd: opt("-c"), Session: "session:fixture", Block: fmt.Sprintf("block:fixture-%d", n), Args: args}
		if at == 0 || args[at-1] != "window" {
			f.sessionsCreated++
			f.sessionLabel = args[at+1]
			tab.Label = opt("--window")
		} else if args[at+1] == "-s" {
			tab.Session = opt("-s")
			tab.Label = args[at+3]
		}
		f.windows = append(f.windows, tab)
		ctx, cancel := context.WithCancel(context.Background())
		f.cancel = append(f.cancel, cancel)
		f.mu.Unlock()
		cmd := exec.CommandContext(ctx, args[separator+1], args[separator+2:]...)
		cmd.Dir = tab.Cwd
		sessionEnv := tab.Session
		// Rex can start the initial terminal before injecting its session ID.
		if at == 0 || args[at-1] != "window" {
			sessionEnv = ""
		}
		blockEnv := tab.Block
		if os.Getenv("REX_TEST_FAILURE") == "wrong-terminal" {
			blockEnv = "block:wrong-terminal"
		}
		cmd.Env = append(os.Environ(), "REX_SESSION="+sessionEnv, "REX_BLOCK="+blockEnv)
		master, terminal := rexTestPTY(t)
		captured := make(chan struct{})
		go func() {
			_, _ = io.Copy(rexTestCapture{f, tab.Block}, master)
			close(captured)
		}()
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
		cmd.Stdin, cmd.Stdout, cmd.Stderr = terminal, terminal, terminal
		if err := cmd.Start(); err != nil {
			terminal.Close()
			http.Error(w, err.Error(), 500)
			return
		}
		done := make(chan struct{})
		go func() {
			_ = cmd.Wait()
			f.mu.Lock()
			f.exits[tab.Block] = cmd.ProcessState.ExitCode()
			f.mu.Unlock()
			_ = terminal.Close()
			<-captured
			_ = master.Close()
			close(done)
		}()
		t.Cleanup(func() {
			cancel()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Error("Rex terminal helper did not exit")
			}
		})
		if os.Getenv("REX_TEST_FAILURE") == "lost-response" {
			_, _ = io.WriteString(w, "not-json")
			return
		}
		if slices.Contains(args, "window") {
			fmt.Fprintf(w, `{"window_id":"window:fixture-%d","block_ids":[%q]}`, n, tab.Block)
		} else {
			fmt.Fprintf(w, `{"session_id":%q,"initial_windows":[{"window_id":"window:fixture-%d","block_ids":[%q]}]}`, tab.Session, n, tab.Block)
		}
	}))
	t.Cleanup(server.Close)
	dir := t.TempDir()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	script := "#!" + bash + "\nset -euo pipefail\nexec \"$WORKFLOW_REX_TEST_BINARY\" -test.run='^TestRexFixtureCLI$' -- \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "rex"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("WORKFLOW_REX_TEST_CLI", "1")
	t.Setenv("WORKFLOW_REX_TEST_BINARY", binary)
	t.Setenv("WORKFLOW_REX_TEST_URL", server.URL)
	return f
}

func rexWorkflowBinary(t *testing.T) string {
	t.Helper()
	if binary := os.Getenv("WORKFLOW_TEST_BINARY"); binary != "" {
		info, err := os.Stat(binary)
		if err != nil || !filepath.IsAbs(binary) || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
			t.Fatal("WORKFLOW_TEST_BINARY must name an absolute executable file")
		}
		return binary
	}
	binary := filepath.Join(t.TempDir(), "workflow")
	if output, err := exec.Command("go", "build", "-o", binary, "./cmd/workflow").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, output)
	}
	return binary
}

func rexDeliveryFixture(t *testing.T) (*Engine, Run, string, string) {
	t.Helper()
	original, sub, _ := deliveryFixture(t)
	e := openFixture(t)
	db, _ := original.read()
	for _, stored := range db.Templates {
		if stored.Template.Profile == "agent" {
			install(t, e, stored.Template)
		}
	}
	subTemplate := db.Templates[sub.Template.String()].Template
	subTemplate.ID = "rex-subtask"
	subTemplate.Inputs["integrationTarget"] = Contract{Type: "integration-target"}
	install(t, e, subTemplate)
	inputs := map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "subtasks": {Type: "list"}, "sourceRevision": {Type: "source-revision"}, "integrationTarget": {Type: "integration-target"}, "repairBudget": {Type: "budget"}}
	story := Template{ID: "rex-story", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: inputs, Children: []Child{{ID: "tasks", ForEach: Ref("inputs.subtasks"), Template: subTemplate.Ref()}}, Completion: Gate{Requires: []Requirement{{Step: "children.tasks", Outcome: "pass"}}}}
	install(t, e, story)
	director := Template{ID: "rex-director", Version: 1, Profile: "agent", Role: "director", Inputs: inputs, Steps: []Step{{ID: "plan", Kind: "agent", Action: Action{Skill: "director"}, Outputs: map[string]Contract{"bindings": {Type: "result", RequiredOn: []string{"pass"}}}}}, Children: []Child{{ID: "story", Needs: []string{"plan"}, ForEach: []any{Ref("inputs.workItem")}, Template: story.Ref()}}, Completion: Gate{Requires: []Requirement{{Step: "children.story", Outcome: "pass"}}}}
	install(t, e, director)
	runtime := Template{ID: "rex-runtime", Version: 1, Profile: "runtime", Inputs: map[string]Contract{"story": {Type: "work-item", IssueType: "Story"}, "targetNode": {Type: "node"}, "subtasks": {Type: "list"}, "sourceRevision": {Type: "source-revision"}, "integrationTarget": {Type: "integration-target"}, "repairBudget": {Type: "budget"}}, Steps: []Step{{ID: "deliver", Kind: "agent", Action: Action{Role: "director", Placement: &Placement{Node: Ref("inputs.targetNode")}}, Inputs: Values{"workItem": Ref("inputs.story")}}}, Completion: Gate{Requires: []Requirement{{Step: "deliver", Outcome: "pass"}}}}
	install(t, e, runtime)
	repo, head := repository(t)
	run, err := e.Create(t.Context(), CreateRequest{Template: runtime.Ref(), Inputs: Values{"story": "APP-10", "targetNode": nodeName(), "subtasks": []any{"APP-11"}, "sourceRevision": encode(Revision{Repository: repo, Commit: head}), "integrationTarget": encode(Target{Repository: repo, Branch: "main"}), "repairBudget": encode(Budget{MaxCycles: 0})}, Bindings: Bindings{"director": {{Template: director.Ref()}}}})
	if err != nil {
		t.Fatal(err)
	}
	bindings, _ := json.Marshal(sub.Bindings)
	t.Setenv("REX_TEST_BINDINGS", string(bindings))
	observations := t.TempDir()
	t.Setenv("REX_TEST_OBSERVATIONS", observations)
	runner := filepath.Join(t.TempDir(), "runner")
	body, err := os.ReadFile(filepath.Join("testdata", "rex-runner.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(runner, body, 0700); err != nil {
		t.Fatal(err)
	}
	return e, run, runner, repo
}

func TestRuntimeRexPlacesRealSupervisedActors(t *testing.T) {
	t.Setenv("WORKFLOW_EXECUTION_ID", "")
	binary := rexWorkflowBinary(t)
	server := fakeRex(t)
	e, r, runner, repo := rexDeliveryFixture(t)
	cmd := exec.Command(binary, "--store", e.Root, "runtime", "start", r.RunID, "--runner", runner, "--rex")
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	var output, diagnostics bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &diagnostics
	code, err := runGroup(ctx, cmd)
	if err != nil || code != 0 {
		t.Fatalf("Rex launch: code=%d err=%v %s %s", code, err, output.String(), diagnostics.String())
	}
	var delivered Run
	if err := json.Unmarshal(output.Bytes(), &delivered); err != nil {
		t.Fatalf("Runtime stdout is not JSON: %v %s", err, output.String())
	}
	if strings.Contains(diagnostics.String(), "builder APP-11") || strings.Contains(diagnostics.String(), "Story APP-10 completed") {
		t.Fatalf("Rex coordination leaked into a separate Runtime console: %s", diagnostics.String())
	}
	waitRexFixture(t, func() bool {
		server.mu.Lock()
		defer server.mu.Unlock()
		return strings.Contains(server.outputs["block:fixture-1"], "Story APP-10 completed (pass)")
	})
	server.mu.Lock()
	directorOutput := server.outputs["block:fixture-1"]
	directorClosed := server.closed["block:fixture-1"]
	server.mu.Unlock()
	if directorClosed || !strings.Contains(directorOutput, "builder APP-11") || !strings.Contains(directorOutput, "reviewer APP-11") {
		t.Fatalf("Director lost its coordination/result display (closed=%v): %s", directorClosed, directorOutput)
	}
	got, _ := e.Run(r.RunID)
	if got.Outcome != "pass" {
		t.Fatalf("delivery: %+v", got)
	}
	db, _ := e.read()
	server.mu.Lock()
	windows := slices.Clone(server.windows)
	server.mu.Unlock()
	if len(windows) != 4 {
		t.Fatalf("expected Director, builder and two independent reviewer tabs; got %+v", windows)
	}
	directors := 0
	for _, x := range db.Executions {
		if x.Actor != "director" && x.Actor != "sub-agent" {
			continue
		}
		if x.Actor == "director" {
			directors++
		}
		if x.Rex == nil || x.Rex.SessionID != "session:fixture" {
			t.Fatalf("placement was not bound to execution: %+v", x)
		}
		for _, tab := range windows {
			if strings.Contains(strings.Join(tab.Args, " "), x.Token) {
				t.Fatal("capability leaked into Rex arguments")
			}
		}
		if x.ProcessState != "exited" || x.PID == 0 {
			t.Fatalf("no physical actor observation: %+v", x)
		}
		b, err := os.ReadFile(filepath.Join(os.Getenv("REX_TEST_OBSERVATIONS"), x.ExecutionID+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var obs struct {
			Role, Session, Block, Cwd string
			Controlling               bool
			ActorParentPID            int
		}
		if err := json.Unmarshal(b, &obs); err != nil {
			t.Fatal(err)
		}
		if obs.Cwd != repo || obs.Session != "session:fixture" || obs.Block == "" || !obs.Controlling {
			t.Fatalf("actor outside assigned terminal/checkout: %+v", obs)
		}
		parent := db.Executions[x.SupervisorExecutionID]
		if obs.ActorParentPID <= 0 || obs.ActorParentPID != parent.PID {
			t.Fatalf("actor detached from actual engine supervisor: parent=%d expected=%d", obs.ActorParentPID, parent.PID)
		}
		tab := slices.IndexFunc(windows, func(tab rexTestWindow) bool { return tab.Block == obs.Block })
		if tab < 0 || windows[tab].Cwd != repo || !strings.Contains(windows[tab].Label, x.Role) || !strings.Contains(windows[tab].Label, x.ExecutionID) {
			t.Fatalf("wrong actor tab: %+v windows=%+v", x, windows)
		}
		if x.Actor == "director" && tab != 0 {
			t.Fatal("Director not in initial tab")
		}
		if _, err := e.Authorize(x.ExecutionID, "wrong-capability"); err == nil {
			t.Fatal("Rex weakened capabilities")
		}
	}
	if directors != 1 || len(db.Resources) != 0 {
		t.Fatalf("duplicate Directors or leaked leases: %d %+v", directors, db.Resources)
	}
	if !slices.Contains(windows[0].Args, "APP-10") {
		t.Fatal("session not named by Story key")
	}
}

func TestRuntimeRexPreflightDoesNotPublishState(t *testing.T) {
	t.Setenv("WORKFLOW_EXECUTION_ID", "")
	e, r, runner, _ := rexDeliveryFixture(t)
	t.Setenv("PATH", "/nonexistent")
	var out, errout bytes.Buffer
	code := Main(t.Context(), []string{"--store", e.Root, "runtime", "start", r.RunID, "--runner", runner, "--rex"}, nil, &out, &errout)
	db, _ := e.read()
	if code == 0 || !strings.Contains(errout.String(), "Rex") || len(db.Executions) != 0 || len(db.Claims) != 0 {
		t.Fatalf("missing Rex mutated state or wrong error: %d %s %+v", code, errout.String(), db.Claims)
	}
}
