package workflow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func TestGitHelpersRejectSurvivingFilterWriter(t *testing.T) {
	repo, _ := repository(t)
	dir := t.TempDir()
	pids := filepath.Join(dir, "pids")
	late := filepath.Join(dir, "late")
	script := filepath.Join(dir, "filter.sh")
	body := fmt.Sprintf("#!/usr/bin/env bash\nset -euo pipefail\n(sleep 30 & s=$!; printf '%%s %%s' \"$BASHPID\" \"$s\" > %q; wait \"$s\"; printf late > %q) >/dev/null 2>&1 &\ncat\n", pids, late)
	if err := os.WriteFile(script, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		data, _ := os.ReadFile(pids)
		for _, value := range strings.Fields(string(data)) {
			pid, _ := strconv.Atoi(value)
			if pid > 0 {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	})
	if err := os.WriteFile(filepath.Join(repo, ".gitattributes"), []byte("*.txt filter=fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "tracked.txt"), []byte("original\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"config", "filter.fixture.smudge", "bash " + script}, {"add", "."}, {"commit", "-qm", "Filter fixture"}} {
		if _, err := git(context.Background(), repo, args...); err != nil {
			t.Fatal(err)
		}
	}
	_, err := git(context.Background(), repo, "worktree", "add", "--detach", filepath.Join(dir, "checkout"), "HEAD")
	if err == nil {
		t.Fatal("Git helper accepted a surviving owned filter writer")
	}
}
func TestSnapshotRejectsChangedTargetBranch(t *testing.T) {
	repo, _ := repository(t)
	if _, err := git(context.Background(), repo, "checkout", "-qb", "other"); err != nil {
		t.Fatal(err)
	}
	if _, err := targetRevision(context.Background(), encode(Target{Repository: repo, Branch: "main"})); err == nil {
		t.Fatal("snapshot accepted another target branch")
	}
}
