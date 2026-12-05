package workflow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckoutReservationRejectsDescendantGitDirectory(t *testing.T) {
	repo, _ := repository(t)
	nested := filepath.Join(repo, "component")
	if err := os.Mkdir(nested, 0700); err != nil {
		t.Fatal(err)
	}
	root, err := checkoutResource(t.Context(), repo)
	if err != nil {
		t.Fatal(err)
	}
	descendant, err := checkoutResource(t.Context(), nested)
	if err == nil {
		t.Fatalf("same Git worktree admitted as distinct checkout leases: root=%+v descendant=%+v", root, descendant)
	}
	if !strings.Contains(err.Error(), "Git worktree root") {
		t.Fatalf("wrong boundary rejection: %v", err)
	}
}

func TestLocalSourceRejectsDescendantBeforeStartingWriter(t *testing.T) {
	e := openFixture(t)
	repo, head := repository(t)
	nested := filepath.Join(repo, "component")
	if err := os.Mkdir(nested, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "writer-started")
	runner := filepath.Join(t.TempDir(), "runner")
	t.Setenv("REX_TEST_STARTED", marker)
	if err := os.WriteFile(runner, []byte("#!/usr/bin/env bash\nset -euo pipefail\ntouch \"$REX_TEST_STARTED\"\nprintf '%s\\n' '{\"state\":\"completed\",\"outcome\":\"pass\"}' >\"$WORKFLOW_RESULT\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	local := &LocalExecutor{Engine: e, Node: "local", AgentRunner: runner}
	task := Task{RunID: "fixture", Step: Step{ID: "work", Kind: "agent", Action: Action{Skill: "go-developer"}}, Inputs: Values{"sourceRevision": encode(Revision{Repository: nested, Commit: head})}, Execution: Execution{ExecutionID: "fixture", Actor: "sub-agent", Role: "builder", Node: "local"}}
	_, err := local.Execute(t.Context(), task)
	if err == nil || !strings.Contains(err.Error(), "Git worktree root") {
		t.Fatalf("descendant admitted: %v", err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("writer started through descendant checkout alias")
	}
}

func TestConfiguredGitRootCannotRedirectPreparedSource(t *testing.T) {
	e := openFixture(t)
	repo, head := repository(t)
	if _, err := git(t.Context(), repo, "config", "core.worktree", repo); err != nil {
		t.Fatal(err)
	}
	alias := t.TempDir()
	if err := os.WriteFile(filepath.Join(alias, ".git"), []byte("gitdir: "+filepath.Join(repo, ".git")+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "writer-started")
	runner := filepath.Join(t.TempDir(), "runner")
	t.Setenv("REX_TEST_STARTED", marker)
	if err := os.WriteFile(runner, []byte("#!/usr/bin/env bash\nset -euo pipefail\ntouch \"$REX_TEST_STARTED\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	local := &LocalExecutor{Engine: e, Node: "local", AgentRunner: runner}
	task := Task{RunID: "fixture", Step: Step{ID: "work", Kind: "agent", Action: Action{Skill: "go-developer"}}, Inputs: Values{"sourceRevision": encode(Revision{Repository: alias, Commit: head})}, Execution: Execution{ExecutionID: "fixture", Actor: "sub-agent", Role: "builder", Node: "local"}}
	_, err := local.Execute(t.Context(), task)
	if err == nil || !strings.Contains(err.Error(), "actual Git worktree root") {
		t.Fatalf("redirected Git root admitted: %v", err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("writer started outside declared Git root")
	}
}

func TestSeparateLinkedWorktreesKeepDistinctCheckoutReservations(t *testing.T) {
	repo, _ := repository(t)
	linked := filepath.Join(t.TempDir(), "linked")
	if _, err := git(t.Context(), repo, "worktree", "add", "-b", "linked-fixture", linked); err != nil {
		t.Fatal(err)
	}
	first, err := checkoutResource(t.Context(), repo)
	if err != nil {
		t.Fatal(err)
	}
	second, err := checkoutResource(t.Context(), linked)
	if err != nil {
		t.Fatal(err)
	}
	if digest(first.Resource) == digest(second.Resource) {
		t.Fatal("separate prepared worktrees collapsed into one checkout")
	}
}
