package workflow

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func repository(t *testing.T) (string, string) {
	t.Helper()
	repo := t.TempDir()
	ctx := context.Background()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "Fixture"}, {"config", "user.email", "fixture@example.invalid"}} {
		if _, err := git(ctx, repo, args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, "Taskfile.yml"), []byte("version: '3'\ntasks:\n  test:\n    cmds:\n      - git diff --exit-code\n  fail:\n    cmds:\n      - exit 7\n  mutate:\n    cmds:\n      - touch unexpected-source\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := git(ctx, repo, "add", "."); err != nil {
		t.Fatal(err)
	}
	if _, err := git(ctx, repo, "commit", "-qm", "Fixture"); err != nil {
		t.Fatal(err)
	}
	head, err := cleanRevision(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}
	return repo, head
}
func TestLocalSourceBoundExecution(t *testing.T) {
	if _, err := exec.LookPath("task"); err != nil {
		t.Skip("Task CLI unavailable")
	}
	e := openFixture(t)
	repo, head := repository(t)
	runner := filepath.Join(t.TempDir(), "agent")
	body := "#!/usr/bin/env bash\nset -euo pipefail\nprintf 'candidate\\n' > candidate.txt\ngit add candidate.txt\ngit commit -qm 'Candidate'\nprintf '%s\\n' '{\"state\":\"completed\",\"outcome\":\"pass\"}' >\"$WORKFLOW_RESULT\"\n"
	if err := os.WriteFile(runner, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	local := &LocalExecutor{Engine: e, Node: "node02", AgentRunner: runner}
	input := Values{"sourceRevision": encode(Revision{Repository: repo, Commit: head})}
	task := Task{RunID: "builder-run", Step: Step{ID: "work", Kind: "agent", Action: Action{Skill: "go-developer"}}, Inputs: input, Execution: Execution{ExecutionID: "builder-exec", Role: "builder", Actor: "sub-agent", Node: "node02"}}
	result, err := local.Execute(context.Background(), task)
	if err != nil {
		t.Fatal(err)
	}
	candidate := asValues(result.Outputs["revision"])
	if candidate["commit"] == head || candidate["commit"] == "" {
		t.Fatal("builder revision was not observed")
	}
	original, _ := cleanRevision(context.Background(), repo)
	if original != candidate["commit"] {
		t.Fatal("builder did not leave its candidate in the shared Story checkout")
	}
	for _, name := range []string{"test", "fail", "mutate"} {
		task := Task{Step: Step{ID: name, Kind: "command", Action: Action{Command: "task " + name}}, Inputs: Values{"sourceRevision": candidate}, Execution: Execution{ExecutionID: "command-" + name, Node: "node02"}}
		got, err := local.Execute(context.Background(), task)
		if name == "mutate" {
			if err == nil {
				t.Fatal("source-mutating check accepted")
			}
			// Preserve the offending file, then explicitly repair the test fixture.
			// The adapter must not clean or rewind a mutated shared checkout.
			if _, err := cleanRevision(context.Background(), repo); err == nil {
				t.Fatal("check mutation was silently cleaned")
			}
			if err := os.Rename(filepath.Join(repo, "unexpected-source"), filepath.Join(t.TempDir(), "unexpected-source")); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		want := Outcome("pass")
		if name == "fail" {
			want = "fail"
		}
		if got.Outcome != want {
			t.Fatalf("%s: %+v", name, got)
		}
	}
	task.Step = Step{ID: "integrate", Kind: "command", Action: Action{Command: "workflow-integrate"}}
	task.Execution.ExecutionID = "integrate"
	task.Inputs = Values{"sourceRevision": candidate, "integrationTarget": encode(Target{Repository: repo, Branch: "main"})}
	integrated, err := local.Execute(context.Background(), task)
	if err != nil {
		t.Fatal(err)
	}
	if integrated.Outcome != "pass" {
		t.Fatal(integrated)
	}
	now, _ := cleanRevision(context.Background(), repo)
	if now != candidate["commit"] {
		t.Fatal("candidate not integrated")
	}
	task.Execution.Node = "node03"
	if _, err := local.Execute(context.Background(), task); err == nil {
		t.Fatal("worker remotely placed itself")
	}
	task.Execution.Node = "node02"
	task.Execution.ExecutionID = "injection"
	task.Step.Action.Command = "task test; true"
	if _, err := local.Execute(context.Background(), task); err == nil {
		t.Fatal("shell command injection accepted")
	}
}
func TestCancellationStopsOwnedCommand(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err := runProcess(ctx, exec.Command("bash", "-c", "sleep 30 & wait"))
	if err == nil {
		t.Fatal("cancelled command passed")
	}
}
func TestYAMLContractsAndSingleDocument(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workflow.yaml")
	if err := os.WriteFile(path, []byte("id: check\nversion: 1\nprofile: agent\nrole: reviewer\ninputs: {}\nsteps:\n  - id: review\n    kind: agent\n    action:\n      skill: go-code-reviewer\ncompletion:\n  requires:\n    - step: review\n      outcome: pass\n"), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := LoadTemplate(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if v.ID != "check" || len(v.Steps) != 1 {
		t.Fatal(v)
	}
	for _, bad := range []string{"id: [", "id: first\n---\nid: second", "id: typo\nversion: 1\nprofile: agent\ntranistions: []"} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadTemplate(context.Background(), path); err == nil {
			t.Fatal("malformed/unknown schema accepted")
		}
	}
}
