package workflow

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalActorsAndChecksSharePreparedStoryCheckout(t *testing.T) {
	if _, err := exec.LookPath("task"); err != nil {
		t.Skip("Task CLI unavailable")
	}
	e := openFixture(t)
	repo, head := repository(t)
	capture := filepath.Join(t.TempDir(), "directories")
	taskfile := "version: '3'\ntasks:\n  test:\n    cmds:\n      - pwd >> " + capture + "\n"
	if err := os.WriteFile(filepath.Join(repo, "Taskfile.yml"), []byte(taskfile), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := git(context.Background(), repo, "add", "."); err != nil {
		t.Fatal(err)
	}
	if _, err := git(context.Background(), repo, "commit", "-qm", "Shared checkout fixture"); err != nil {
		t.Fatal(err)
	}
	head, _ = cleanRevision(context.Background(), repo)
	runner := filepath.Join(t.TempDir(), "agent")
	script := "#!/usr/bin/env bash\nset -euo pipefail\nprintf '%s\\n' \"$PWD\" >> " + capture + "\nif [[ \"$(jq -r .execution.role \"$WORKFLOW_ASSIGNMENT\")\" == builder ]]; then printf 'candidate\\n' > candidate.txt; git add candidate.txt; git commit -qm 'Candidate'; fi\nprintf '%s\\n' '{\"state\":\"completed\",\"outcome\":\"pass\"}' >\"$WORKFLOW_RESULT\"\n"
	if err := os.WriteFile(runner, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	local := &LocalExecutor{Engine: e, Node: "local", AgentRunner: runner}
	task := Task{RunID: "fixture", Step: Step{ID: "work", Kind: "agent", Action: Action{Skill: "go-developer"}}, Inputs: Values{"sourceRevision": encode(Revision{Repository: repo, Commit: head})}, Execution: Execution{ExecutionID: "builder", Role: "builder", Node: "local"}}
	result, err := local.Execute(context.Background(), task)
	if err != nil {
		t.Fatal(err)
	}
	var candidate Revision
	if err := convert(result.Outputs["revision"], &candidate); err != nil {
		t.Fatal(err)
	}
	actual, err := cleanRevision(context.Background(), repo)
	if err != nil || actual != candidate.Commit {
		t.Fatal("builder did not use the prepared Story checkout")
	}
	task.Execution.ExecutionID = "reviewer"
	task.Execution.Role = "reviewer"
	task.Step.Action.Skill = "go-code-reviewer"
	task.Inputs["sourceRevision"] = encode(candidate)
	if _, err := local.Execute(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	task.Execution.ExecutionID = "command"
	task.Step = Step{ID: "test", Kind: "command", Action: Action{Command: "task test"}}
	if _, err := local.Execute(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(capture)
	if err != nil {
		t.Fatal(err)
	}
	paths := strings.Fields(string(data))
	if len(paths) != 3 {
		t.Fatalf("missing executions: %q", data)
	}
	for _, path := range paths {
		if path != repo {
			t.Errorf("execution used another checkout: %s", path)
		}
	}
	trees, err := git(context.Background(), repo, "worktree", "list", "--porcelain")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(trees, "worktree ") != 1 {
		t.Fatalf("per-execution worktrees created: %s", trees)
	}
	if parallelism(local) != 1 {
		t.Fatal("shared-checkout actors could overlap")
	}
	task.Execution.ExecutionID = "stale-check"
	task.Inputs["sourceRevision"] = encode(Revision{Repository: repo, Commit: head})
	if _, err := local.Execute(context.Background(), task); err == nil {
		t.Fatal("stale assignment rewound or checked a different candidate")
	}
	if actual, err := cleanRevision(context.Background(), repo); err != nil || actual != candidate.Commit {
		t.Fatal("stale check changed the shared checkout")
	}
}

func TestIndependentSubtasksUseLatestSharedStorySource(t *testing.T) {
	e, original, repo, binary, runner := cliFixture(t, 1)
	item, err := e.Item("APP-12")
	if err != nil {
		t.Fatal(err)
	}
	item.IssueLinks = nil
	if err := e.PutItems(context.Background(), map[string]WorkItem{item.Key: item}); err != nil {
		t.Fatal(err)
	}
	input := original.Inputs
	input["subtasks"] = []any{"APP-12", "APP-11"}
	run, err := e.Create(context.Background(), CreateRequest{Template: original.Template, Inputs: input, Bindings: original.Bindings})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "--store", e.Root, "runtime", "start", run.RunID, "--runner", runner)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("independent shared-checkout delivery: %v %s", err, output)
	}
	final, err := e.Run(run.RunID)
	if err != nil || final.Outcome != "pass" {
		t.Fatalf("later Sub-task did not use latest Story source: %+v %v", final, err)
	}
	for _, key := range []string{"APP-11", "APP-12"} {
		if _, err := os.Stat(filepath.Join(repo, "candidate-"+key+".txt")); err != nil {
			t.Fatal(err)
		}
	}
	trees, err := git(context.Background(), repo, "worktree", "list", "--porcelain")
	if err != nil || strings.Count(trees, "worktree ") != 1 {
		t.Fatalf("independent tasks created more checkouts: %s %v", trees, err)
	}
}

func TestSharedCheckoutLeaseProtectsSymlinkAliases(t *testing.T) {
	e := openFixture(t)
	repo, head := repository(t)
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(repo, alias); err != nil {
		t.Fatal(err)
	}
	template := Template{ID: "shared-lease", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "sourceRevision": {Type: "source-revision"}}, Steps: []Step{{ID: "check", Kind: "command", Inputs: Values{"sourceRevision": Ref("inputs.sourceRevision")}, Action: Action{Command: "task mutate"}}}, Completion: Gate{Requires: []Requirement{{Step: "check", Outcome: "pass"}}}}
	install(t, e, template)
	run, err := e.Create(t.Context(), CreateRequest{Template: template.Ref(), Inputs: Values{"workItem": "APP-10", "sourceRevision": encode(Revision{Repository: alias, Commit: head})}})
	if err != nil {
		t.Fatal(err)
	}
	owner, err := e.ClaimStory(t.Context(), run.RunID, "local", "runtime-fixture")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.tx(t.Context(), func(d *database) error {
		d.Resources[digest("story-checkout:"+repo)] = "uncertain-writer"
		d.Executions["uncertain-writer"] = Execution{ExecutionID: "uncertain-writer", ProcessState: "unknown", Kind: "command"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	result, err := e.Drive(t.Context(), run.RunID, owner.ExecutionID, owner.Token, &LocalExecutor{Engine: e, Node: "local"})
	if err != nil {
		t.Fatal(err)
	}
	if result.State != "blocked" || result.Outcome != "unverified" || result.Steps["check"].State != "pending" {
		t.Fatalf("aliased checkout bypassed uncertain writer reservation: %+v", result)
	}
	if _, err := os.Stat(filepath.Join(repo, "unexpected-source")); !os.IsNotExist(err) {
		t.Fatal("command ran against reserved checkout")
	}
}

func TestSerialWorkspaceSchedulingStopsAfterUncertainWriter(t *testing.T) {
	seen := 0
	err := parallel(context.Background(), 3, 1, func(i int) error { seen++; return ErrUncertain })
	if !errors.Is(err, ErrUncertain) || seen != 1 {
		t.Fatalf("another actor launched after writer uncertainty: count=%d err=%v", seen, err)
	}
}
