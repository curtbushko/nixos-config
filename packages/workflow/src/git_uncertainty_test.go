package workflow

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func TestGitUncertaintyCannotBecomeAnOrdinaryIntegrationFailure(t *testing.T) {
	for _, operation := range []string{"merge-base", "symbolic-ref"} {
		t.Run(operation, func(t *testing.T) {
			e := openFixture(t)
			repo, head := repository(t)
			realGit, err := exec.LookPath("git")
			if err != nil {
				t.Fatal(err)
			}
			bash, err := exec.LookPath("bash")
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			pids := filepath.Join(dir, "pids")
			script := fmt.Sprintf("#!%s\nset -euo pipefail\ncase \" $* \" in\n *' %s '*) (sleep 30 & s=$!; printf '%%s %%s' \"$BASHPID\" \"$s\" > %q; wait \"$s\") >/dev/null 2>&1 & while [[ ! -s %q ]]; do sleep .01; done; exit 0 ;;\nesac\nexec %q \"$@\"\n", bash, operation, pids, pids, realGit)
			if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Cleanup(func() {
				data, _ := os.ReadFile(pids)
				for _, value := range strings.Fields(string(data)) {
					pid, _ := strconv.Atoi(value)
					if pid > 0 {
						_ = syscall.Kill(pid, syscall.SIGKILL)
					}
				}
			})
			local := &LocalExecutor{Engine: e}
			task := Task{RunID: "fixture", Step: Step{ID: "integration", Kind: "command", Action: Action{Command: "workflow-integrate"}}, Inputs: Values{"sourceRevision": encode(Revision{Repository: repo, Commit: head}), "integrationTarget": encode(Target{Repository: repo, Branch: "main"})}, Execution: Execution{ExecutionID: "integration-fixture", Kind: "command"}}
			result, err := local.Execute(context.Background(), task)
			if !errors.Is(err, ErrUncertain) {
				t.Fatalf("Git uncertainty became repairable/known failure: %+v %v", result, err)
			}
		})
	}
}
