package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLISeparatesIssuesAndAgentAuthority(t *testing.T) {
	store := t.TempDir()
	doc := filepath.Join(t.TempDir(), "items.yaml")
	if err := os.WriteFile(doc, []byte("- key: APP-10\n  issuetype: Story\n  summary: Outcome\n  status: To Do\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, errout bytes.Buffer
	if code := Main(context.Background(), []string{"--store", store, "item", "put", doc}, strings.NewReader(""), &out, &errout); code != 0 {
		t.Fatal(errout.String())
	}
	out.Reset()
	if Main(context.Background(), []string{"--store", store, "item", "show", "APP-10"}, nil, &out, &errout) != 0 {
		t.Fatal(errout.String())
	}
	var w Values
	if err := json.Unmarshal(out.Bytes(), &w); err != nil {
		t.Fatal(err)
	}
	if w["issuetype"] != "Story" || w["state"] != nil || w["runID"] != nil {
		t.Fatal(w)
	}
	t.Setenv("WORKFLOW_EXECUTION_ID", "forged")
	t.Setenv("WORKFLOW_TOKEN", "forged")
	out.Reset()
	if Main(context.Background(), []string{"--store", store, "item", "put", doc}, nil, &out, &errout) == 0 {
		t.Fatal("forged agent wrote issues")
	}
}
func cliFixture(t *testing.T, budget int) (*Engine, Run, string, string, string) {
	t.Helper()
	if _, err := exec.LookPath("task"); err != nil {
		t.Skip("Task CLI unavailable")
	}
	resources := testResources(t)
	for _, key := range []string{"WORKFLOW_EXECUTION_ID", "WORKFLOW_TOKEN", "WORKFLOW_STEP_ID"} {
		t.Setenv(key, "")
	}
	e := openFixture(t)
	repo, head := repository(t)
	taskfile := `version: '3'
tasks:
  build: {cmds: ['git diff --exit-code']}
  lint: {cmds: ['git diff --exit-code']}
  fmt-check: {cmds: ['git diff --exit-code']}
  test: {cmds: ['git diff --exit-code']}
  test:integration: {cmds: ['test -f candidate-APP-11.txt && test -f candidate-APP-12.txt']}
`
	if err := os.WriteFile(filepath.Join(repo, "Taskfile.yml"), []byte(taskfile), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := git(context.Background(), repo, "add", "."); err != nil {
		t.Fatal(err)
	}
	if _, err := git(context.Background(), repo, "commit", "-qm", "Workflow gates"); err != nil {
		t.Fatal(err)
	}
	head, _ = cleanRevision(context.Background(), repo)
	// For this fixture, builder integration gates verify the local candidate rather
	// than requiring the other Sub-task before the final combined check.
	for _, id := range []string{"go-developer", "go-code-reviewer", "go-test-reviewer", "zig-developer", "zig-code-reviewer", "zig-test-reviewer", "director"} {
		v, err := LoadTemplate(context.Background(), filepath.Join(resources, "skills", id, id+".template.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if id != "director" {
			for i := range v.Steps {
				if v.Steps[i].Action.Command == "task test:integration" {
					v.Steps[i].Action.Command = "task test"
				}
			}
		}
		install(t, e, v)
	}
	for _, template := range BuiltinTemplates() {
		install(t, e, template)
	}
	binary := filepath.Join(t.TempDir(), "workflow")
	build := exec.Command("go", "build", "-o", binary, "./cmd/workflow")
	if data, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v %s", err, data)
	}
	runner := filepath.Join(t.TempDir(), "agent")
	script := `#!/usr/bin/env bash
set -euo pipefail
role="$(jq -r .execution.role "$WORKFLOW_ASSIGNMENT")"
result="$WORKFLOW_RESULT.submission"
if [[ "$role" == director ]]; then
 "$WORKFLOW_BIN" item show APP-11 | jq -e '.summary != ""' >/dev/null
 if "$WORKFLOW_BIN" item show APP-1 >/dev/null 2>&1; then exit 91; fi
else
 if "$WORKFLOW_BIN" item show APP-10 >/dev/null 2>&1; then exit 90; fi
fi
case "$role" in
 director)
  jq -n '{state:"completed",outcome:"pass",outputs:{bindings:{acceptance:[{template:{id:"story-acceptance",version:1}}]},childBindings:{"APP-11":{builder:[{template:{id:"go-developer",version:2}}],reviewer:[{template:{id:"go-code-reviewer",version:1}},{template:{id:"go-test-reviewer",version:1}}]},"APP-12":{builder:[{template:{id:"zig-developer",version:2}}],reviewer:[{template:{id:"zig-code-reviewer",version:1}},{template:{id:"zig-test-reviewer",version:1}}]}}}}' >"$result"
  ;;
 builder)
  key="$(jq -r .inputs.workItem.key "$WORKFLOW_ASSIGNMENT")"
  printf 'candidate\n' >"candidate-$key.txt"
  git add "candidate-$key.txt"
  git commit -qm 'Candidate'
  jq -n '{state:"completed",outcome:"pass",outputs:{}}' >"$result"
  ;;
 acceptance)
  jq '{state:"completed",outcome:"pass",outputs:{assessment:(.inputs.workItem.acceptanceCriteria|map({key:.id,value:{outcome:"pass",evidence:"Both fixture source changes and combined checks observed"}})|from_entries)},evidence:["Fixture scenario verified"]}' "$WORKFLOW_ASSIGNMENT" >"$result"
  ;;
 reviewer)
  [[ "$(jq -r .inputs.sourceRevision.commit "$WORKFLOW_ASSIGNMENT")" == "$(git rev-parse HEAD)" ]]
  if [[ "${WORKFLOW_TEST_REJECT_REVIEW:-0}" == 1 ]]; then
   jq -n '{state:"completed",outcome:"fail",outputs:{findings:["Fixture required behavior rejected"]},evidence:["candidate source assessed at assigned revision"]}' >"$result"
  else
   jq -n '{state:"completed",outcome:"pass",outputs:{},evidence:["Fixture candidate independently inspected"]}' >"$result"
  fi
  ;;
 *) exit 92 ;;
esac
"$WORKFLOW_BIN" submit "$result"
`
	if err := os.WriteFile(runner, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	r, err := e.Create(context.Background(), CreateRequest{RunID: "end-to-end", Template: TemplateRef{"runtime-dispatch", 1}, Inputs: Values{"story": "APP-10", "targetNode": nodeName(), "subtasks": []any{"APP-12", "APP-11"}, "sourceRevision": encode(Revision{Repository: repo, Commit: head}), "integrationTarget": encode(Target{Repository: repo, Branch: "main"}), "repairBudget": encode(Budget{MaxCycles: budget})}, Bindings: Bindings{"director": {{Template: TemplateRef{"director", 1}}}}})
	if err != nil {
		t.Fatal(err)
	}
	return e, r, repo, binary, runner
}
func TestCLIStoryThroughRealLocalActorProcesses(t *testing.T) {
	e, r, repo, binary, runner := cliFixture(t, 1)
	command := exec.Command(binary, "--store", e.Root, "runtime", "start", r.RunID, "--runner", runner)
	var diagnostics bytes.Buffer
	command.Stderr = &diagnostics
	output, err := command.Output()
	if err != nil {
		t.Fatalf("CLI delivery: %v %s", err, diagnostics.String())
	}
	assertProgressJSON(t, output, diagnostics.Bytes())
	final, err := e.Run(r.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Outcome != "pass" {
		t.Fatalf("delivery did not pass: %+v", final)
	}
	for _, key := range []string{"APP-10", "APP-11", "APP-12"} {
		w, _ := e.Item(key)
		if w.Status != "Done" {
			t.Fatalf("%s status %s", key, w.Status)
		}
	}
	for _, key := range []string{"APP-11", "APP-12"} {
		if _, err := os.Stat(filepath.Join(repo, "candidate-"+key+".txt")); err != nil {
			t.Fatal("missing integrated result", err)
		}
	}
	trees, err := git(context.Background(), repo, "worktree", "list", "--porcelain")
	if err != nil || strings.Count(trees, "worktree ") != 1 {
		t.Fatalf("delivery created additional checkouts: %s %v", trees, err)
	}
	if _, err := os.Stat(filepath.Join(e.Root, "workspaces")); !os.IsNotExist(err) {
		t.Fatal("delivery created per-execution workspace directories")
	}
	state, _ := e.read()
	for _, x := range state.Executions {
		if x.Actor == "sub-agent" && state.Executions[x.SupervisorExecutionID].Actor != "director" {
			t.Fatal("worker supervisor is not Director")
		}
	}
}
