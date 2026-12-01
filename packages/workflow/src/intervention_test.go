package workflow

import (
	"context"
	"strings"
	"testing"
)

func stoppedRuntimeFixture(t *testing.T) (*Engine, Run, Execution, string, Bindings, int) {
	t.Helper()
	e, sub, root, x := runtimeFixture(t)
	builds := 0
	fixture := &remoteFixture{}
	fixture.executorFunc = func(ctx context.Context, task Task) (Result, error) {
		if task.Step.Action.Skill == "director" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"bindings": encode(sub.Bindings)}}, nil
		}
		if task.Execution.Role == "builder" {
			builds++
			return passingDeliveryTask(ctx, task)
		}
		return Result{State: "completed", Outcome: "fail", Outputs: Values{"findings": []any{"missing required branch"}}, Evidence: []string{"source.go:12 branch absent"}}, nil
	}
	got, err := e.Drive(context.Background(), root.RunID, x.ExecutionID, x.Token, fixture)
	if err != nil || got.State != "blocked" {
		t.Fatalf("setup did not block: %+v %v", got, err)
	}
	if err := e.endManaged(context.Background(), x.ExecutionID, x.Token, nil); err != nil {
		t.Fatal(err)
	}
	db, _ := e.read()
	owner := db.Executions[db.Claims["APP-10"].ExecutionID]
	target := ""
	for id, r := range db.Runs {
		template := db.Templates[r.Template.String()].Template
		if template.Profile == "delivery" && template.IssueType == "Sub-task" && r.ParentRunID != "" {
			target = id
		}
	}
	if target == "" {
		t.Fatal("missing failed Sub-task")
	}
	return e, root, owner, target, sub.Bindings, builds
}
func TestExplicitReplacementContinuesSameRunAndPreservesPassedBuild(t *testing.T) {
	e, root, old, target, _, builds := stoppedRuntimeFixture(t)
	resumed, err := e.ResumeDirector(context.Background(), ResumeRequest{ExecutionID: old.ExecutionID, RunID: target, RestartAt: "review", Node: "node01"})
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Director.ExecutionID == old.ExecutionID || resumed.Director.RunID != old.RunID || resumed.Director.Node != old.Node {
		t.Fatal("resumption changed workflow identity/node or reused execution")
	}
	if _, err := e.Authorize(old.ExecutionID, old.Token); err == nil {
		t.Fatal("old Director capability remains active")
	}
	current, _ := e.Run(target)
	if current.Steps["build"].State != "completed" || current.Steps["review"].State != "pending" {
		t.Fatal("explicit restart lost completed progress or kept failed gate")
	}
	fixture := &remoteFixture{executorFunc: func(ctx context.Context, task Task) (Result, error) {
		if task.Execution.Role == "builder" {
			builds++
		}
		if task.Step.Action.Skill == "director" {
			t.Error("accepted binding plan was unnecessarily repeated")
		}
		return passingDeliveryTask(ctx, task)
	}}
	got, err := e.ContinueDirector(context.Background(), resumed, fixture)
	if err != nil || got.Outcome != "pass" || got.RunID != root.RunID || builds != 1 {
		t.Fatalf("resumption: %+v %v builds=%d", got, err, builds)
	}
}
func TestExplicitRecoveryRejectsUnknownWriterAndChangedScope(t *testing.T) {
	for _, changeScope := range []bool{false, true} {
		t.Run(map[bool]string{false: "unknown-writer", true: "changed-scope"}[changeScope], func(t *testing.T) {
			e, _, old, target, _, _ := stoppedRuntimeFixture(t)
			if changeScope {
				w, _ := e.Item("APP-11")
				w.Description = "Different requirements"
				if err := e.PutItems(context.Background(), map[string]WorkItem{w.Key: w}); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := e.tx(context.Background(), func(d *database) error {
					x := d.Executions[old.ExecutionID]
					x.ProcessState = "unknown"
					d.Executions[x.ExecutionID] = x
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			_, err := e.ResumeDirector(context.Background(), ResumeRequest{ExecutionID: old.ExecutionID, RunID: target, RestartAt: "build", Node: "node01"})
			if err == nil {
				t.Fatal("unsafe resumption accepted")
			}
			db, _ := e.read()
			if db.Claims["APP-10"].ExecutionID != old.ExecutionID {
				t.Fatal("failed resumption transferred ownership")
			}
		})
	}
}
func TestExplicitReleaseRequiresQuiescenceAndPreservesRecords(t *testing.T) {
	e, root, old, _, _, _ := stoppedRuntimeFixture(t)
	if err := e.ReleaseStory(context.Background(), "APP-10", "wrong-execution"); err == nil {
		t.Fatal("stale release accepted")
	}
	if err := e.ReleaseStory(context.Background(), "APP-10", old.ExecutionID); err != nil {
		t.Fatal(err)
	}
	db, _ := e.read()
	if _, ok := db.Claims["APP-10"]; ok {
		t.Fatal("explicit release kept claim")
	}
	if _, ok := db.Executions[old.ExecutionID]; !ok {
		t.Fatal("release erased execution identity")
	}
	if _, ok := db.Runs[root.RunID]; !ok {
		t.Fatal("release erased run")
	}
	e, _, old, _, _, _ = stoppedRuntimeFixture(t)
	if err := e.tx(context.Background(), func(d *database) error {
		x := d.Executions[old.ExecutionID]
		x.ProcessState = "unknown"
		d.Executions[x.ExecutionID] = x
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := e.ReleaseStory(context.Background(), "APP-10", old.ExecutionID); err == nil || !strings.Contains(err.Error(), "quiescence") {
		t.Fatalf("unknown owner released: %v", err)
	}
}
