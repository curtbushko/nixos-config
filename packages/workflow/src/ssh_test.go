package workflow

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestActualSSHLauncherWithoutNetworking(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "workflow")
	cmd := exec.Command("go", "build", "-o", binary, "./cmd/workflow")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build transport fixture: %v %s", err, output)
	}
	for _, mode := range []string{"complete", "disconnect", "no-publication"} {
		t.Run(mode, func(t *testing.T) {
			e := openFixture(t)
			director := Template{ID: "transport-director", Version: 1, Profile: "agent", Role: "director", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}}}
			install(t, e, director)
			runtime := Template{ID: "transport-runtime", Version: 1, Profile: "runtime", Inputs: map[string]Contract{"story": {Type: "work-item", IssueType: "Story"}, "targetNode": {Type: "node"}}, Steps: []Step{{ID: "director", Kind: "agent", Inputs: Values{"workItem": Ref("inputs.story")}, Action: Action{Role: "director", Placement: &Placement{Node: Ref("inputs.targetNode")}}}}, Completion: Gate{Requires: []Requirement{{Step: "director", Outcome: "pass"}}}}
			install(t, e, runtime)
			r, err := e.Create(context.Background(), CreateRequest{Template: runtime.Ref(), Inputs: Values{"story": "APP-10", "targetNode": "node02"}, Bindings: Bindings{"director": {{Template: director.Ref()}}}})
			if err != nil {
				t.Fatal(err)
			}
			x, err := e.Runtime(context.Background(), r.RunID, "node01")
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			counter := filepath.Join(dir, "calls")
			request := filepath.Join(dir, "context")
			script := `#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ "$#" == 6 && "$1" == -oBatchMode=yes && "$2" == -- && "$3" == node02 && "$4" == workflow && "$5" == director && "$6" == --context-stdin ]]
printf x >>"$SSH_TEST_COUNTER"
jq -c . >"$SSH_TEST_CONTEXT"
case "$SSH_TEST_MODE" in
 complete) WORKFLOW_NODE=node02 "$SSH_TEST_BINARY" director --context-stdin <"$SSH_TEST_CONTEXT" ;;
 disconnect) exit 255 ;;
 no-publication) exit 0 ;;
esac
`
			bash, err := exec.LookPath("bash")
			if err != nil {
				t.Fatal(err)
			}
			script = strings.Replace(script, "#!/usr/bin/env bash", "#!"+bash, 1)
			if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("SSH_TEST_MODE", mode)
			t.Setenv("SSH_TEST_BINARY", binary)
			t.Setenv("SSH_TEST_COUNTER", counter)
			t.Setenv("SSH_TEST_CONTEXT", request)
			local := &LocalExecutor{Engine: e, Node: "node01", Binary: binary}
			got, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, local)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "complete" {
				if got.Outcome != "pass" {
					t.Fatalf("valid remote publication rejected: %+v", got)
				}
			} else {
				if got.State != "blocked" || got.Outcome != "unverified" {
					t.Fatalf("transport exit accepted as delivery: %+v", got)
				}
				if _, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, local); err == nil {
					t.Fatal("uncertain Runtime capability permitted replay")
				}
			}
			calls, err := os.ReadFile(counter)
			if err != nil || string(calls) != "x" {
				t.Fatalf("transport was relaunched: %q %v", calls, err)
			}
			state, _ := e.read()
			if len(state.Claims) != 1 {
				t.Fatal("ownership was released on transport uncertainty")
			}
			if mode != "complete" {
				for _, claim := range state.Claims {
					if state.Executions[claim.ExecutionID].ProcessState != "unknown" {
						t.Fatal("uncertain Director was reported stopped")
					}
				}
			}
		})
	}
}
