package workflow

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIRejectionBlocksThenExplicitResumeKeepsPassedBuild(t *testing.T) {
	e, root, repo, binary, runner := cliFixture(t, 0)
	command := exec.Command(binary, "--store", e.Root, "runtime", "start", root.RunID, "--runner", runner)
	command.Env = append(os.Environ(), "WORKFLOW_TEST_REJECT_REVIEW=1")
	output, err := command.CombinedOutput()
	var exited *exec.ExitError
	if !errors.As(err, &exited) || exited.ExitCode() != 2 {
		t.Fatalf("rejected delivery did not report exit 2: %v %s", err, output)
	}
	if !strings.Contains(string(output), "Story APP-10 blocked (") {
		t.Fatalf("missing blocked Story report: %s", output)
	}
	if _, err := os.Stat(filepath.Join(repo, "candidate-APP-11.txt")); err != nil {
		t.Fatal("rejected candidate was not preserved in the shared Story checkout")
	}
	db, err := e.read()
	if err != nil {
		t.Fatal(err)
	}
	old := db.Executions[db.Claims["APP-10"].ExecutionID]
	target := ""
	var build Result
	for id, r := range db.Runs {
		if r.Template.ID == "subtask-delivery" && groupKey(r.Inputs["workItem"]) == "APP-11" {
			target = id
			build = r.Steps["build"]
			if r.Steps["integration"].State == "completed" || db.Items["APP-11"].Status == "Done" {
				t.Fatal("rejected candidate was accepted as delivered")
			}
		}
	}
	if target == "" || build.Outcome != "pass" {
		t.Fatal("fixture did not preserve a passed build before rejected review")
	}
	command = exec.Command(binary, "--store", e.Root, "runtime", "resume", old.ExecutionID, "--run", target, "--restart-at", "review", "--runner", runner)
	command.Env = append(os.Environ(), "WORKFLOW_TEST_REJECT_REVIEW=0")
	output, err = command.CombinedOutput()
	if err != nil {
		t.Fatalf("CLI resumption: %v %s", err, output)
	}
	if !strings.Contains(string(output), "Story APP-10 completed (pass)") || !strings.Contains(string(output), "reviewer APP-11") {
		t.Fatalf("missing resumed Story progress/result: %s", output)
	}
	if strings.Contains(string(output), "builder APP-11") {
		t.Fatalf("replayed old builder status on resume: %s", output)
	}
	final, err := e.Run(root.RunID)
	if err != nil || final.Outcome != "pass" {
		t.Fatalf("resumed root: %+v %v", final, err)
	}
	db, _ = e.read()
	current := db.Executions[db.Claims["APP-10"].ExecutionID]
	if current.ExecutionID == old.ExecutionID || current.RunID != old.RunID || current.Node != old.Node {
		t.Fatal("replacement lost run/node identity")
	}
	if digest(db.Runs[target].Steps["build"]) != digest(build) {
		t.Fatal("resumption repeated or rewrote the passed build")
	}
	trees, err := git(t.Context(), repo, "worktree", "list", "--porcelain")
	if err != nil || strings.Count(trees, "worktree ") != 1 {
		t.Fatalf("replacement created another checkout: %s %v", trees, err)
	}
	for _, key := range []string{"APP-10", "APP-11", "APP-12"} {
		if db.Items[key].Status != "Done" {
			t.Fatalf("%s not delivered after complete reassessment", key)
		}
	}
}
