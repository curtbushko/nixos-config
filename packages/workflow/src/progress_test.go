package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

type progressSignal struct {
	bytes.Buffer
	builder chan struct{}
}

func (w *progressSignal) Write(p []byte) (int, error) {
	if strings.Contains(string(p), "builder APP-11") {
		select {
		case w.builder <- struct{}{}:
		default:
		}
	}
	return w.Buffer.Write(p)
}

func TestDeliveryProgressReportsLiveRolesAndFinalResult(t *testing.T) {
	e, sub, root, owner := runtimeFixture(t)
	output := &progressSignal{builder: make(chan struct{}, 1)}
	fixture := &remoteFixture{}
	fixture.executorFunc = func(ctx context.Context, task Task) (Result, error) {
		if task.Step.Action.Skill == "director" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"bindings": encode(sub.Bindings)}}, nil
		}
		if task.Execution.Role == "builder" {
			select {
			case <-output.builder:
			case <-time.After(5 * time.Second):
				return Result{}, errors.New("builder status was not visible during execution")
			}
		}
		if task.Execution.Role == "builder" || task.Step.Action.Command == "workflow-integrate" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
		}
		return Result{State: "completed", Outcome: "pass", Evidence: []string{"independent assessment"}}, nil
	}
	got, err := reportDelivery(e, owner, output, func() (Run, error) {
		return e.Drive(context.Background(), root.RunID, owner.ExecutionID, owner.Token, fixture)
	})
	if err != nil || got.Outcome != "pass" {
		t.Fatalf("delivery: %+v %v\n%s", got, err, output.String())
	}
	text := output.String()
	for _, want := range []string{"director APP-10", "builder APP-11", "reviewer APP-11", "integrate APP-11", "Story APP-10 completed (pass)"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in %s", want, text)
		}
	}
	if strings.Count(text, "builder APP-11") != 1 {
		t.Errorf("duplicate builder updates: %s", text)
	}
	db, _ := e.read()
	for _, x := range db.Executions {
		if x.Token != "" && strings.Contains(text, x.Token) {
			t.Fatal("progress leaked a capability")
		}
	}
}

func TestDeliveryProgressNeverReportsErrorAsSuccess(t *testing.T) {
	for _, state := range []string{"blocked", "failed", "cancelled", "error"} {
		t.Run(state, func(t *testing.T) {
			e, _, root, owner := runtimeFixture(t)
			var out bytes.Buffer
			cause := errors.New("transport uncertain")
			_, err := reportDelivery(e, owner, &out, func() (Run, error) {
				root.State, root.Outcome, root.Reason = state, "unverified", "required review unavailable"
				if state == "error" {
					return Run{}, cause
				}
				return root, nil
			})
			if state == "error" && !errors.Is(err, cause) {
				t.Fatalf("lost error: %v", err)
			}
			if !strings.Contains(out.String(), "Story APP-10") || strings.Contains(out.String(), "completed (pass)") {
				t.Fatalf("misleading final status: %s", out.String())
			}
			reason := "required review unavailable"
			if state == "error" {
				reason = cause.Error()
			}
			if !strings.Contains(out.String(), reason) {
				t.Fatalf("missing reason: %s", out.String())
			}
		})
	}
}

func TestProgressCommandsAreBriefAndScoped(t *testing.T) {
	d := fresh()
	d.Templates["checks@1"] = installed{Template: Template{Steps: []Step{{ID: "verify", Kind: "command", Action: Action{Command: "echo private-command-detail"}}}}}
	d.Runs["root"] = Run{RunID: "root", StoryKey: "APP-10"}
	for _, id := range []string{"child", "unrelated"} {
		r := Run{RunID: id, StoryKey: "APP-10", Template: TemplateRef{"checks", 1}, Steps: map[string]Result{"verify": {State: "in-progress"}}}
		if id == "child" {
			r.ParentRunID = "root"
		}
		d.Runs[id] = r
	}
	messages := progressCommands(&d, "root")
	if len(messages) != 1 {
		t.Fatalf("reported unrelated work: %v", messages)
	}
	for _, message := range messages {
		if message != "Running verify APP-10" {
			t.Fatalf("expected brief step label, not command detail: %s", message)
		}
	}
}

func TestActorConsoleWaitsForPlanningUI(t *testing.T) {
	var output bytes.Buffer
	console := &actorConsole{Writer: &output}
	console.mu.Lock()
	started, done := make(chan struct{}), make(chan struct{})
	go func() {
		close(started)
		_, _ = console.Write([]byte("Launching builder APP-11\n"))
		close(done)
	}()
	<-started
	select {
	case <-done:
		console.mu.Unlock()
		t.Fatal("coordination wrote over the native UI")
	case <-time.After(30 * time.Millisecond):
	}
	console.mu.Unlock()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("coordination did not resume after planning")
	}
	if output.String() != "Launching builder APP-11\n" {
		t.Fatalf("lost coordination: %s", output.String())
	}
}

func assertProgressJSON(t *testing.T, stdout, stderr []byte) {
	t.Helper()
	var run Run
	if err := json.Unmarshal(stdout, &run); err != nil {
		t.Fatalf("progress contaminated JSON: %v\n%s", err, stdout)
	}
	for _, want := range []string{"builder APP-11", "reviewer APP-11", "Story APP-10 completed (pass)"} {
		if !bytes.Contains(stderr, []byte(want)) {
			t.Errorf("missing operator status %q: %s", want, stderr)
		}
	}
}
