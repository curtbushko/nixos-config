package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type gitProbeFixture struct{ Calls, PIDs, Marker, Directory string }

func installGitProbe(t *testing.T, mode string) gitProbeFixture {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	probe := gitProbeFixture{Calls: filepath.Join(dir, "calls"), PIDs: filepath.Join(dir, "pids"), Marker: filepath.Join(dir, "after-command"), Directory: dir}
	body, err := os.ReadFile(filepath.Join("testdata", "git-probe.sh"))
	if err != nil {
		t.Fatal(err)
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	body = bytes.Replace(body, []byte("#!/usr/bin/env bash"), []byte("#!"+bash), 1)
	if err := os.WriteFile(filepath.Join(dir, "git"), body, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_TEST_REAL", real)
	t.Setenv("GIT_TEST_CALLS", probe.Calls)
	t.Setenv("GIT_TEST_PIDS", probe.PIDs)
	t.Setenv("GIT_TEST_MARKER", probe.Marker)
	t.Setenv("GIT_TEST_MODE", mode)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Cleanup(func() {
		data, _ := os.ReadFile(probe.PIDs)
		values := strings.Fields(string(data))
		if len(values) > 0 {
			group, _ := strconv.Atoi(values[0])
			if group > 0 {
				_ = signalGroup(group, syscall.SIGKILL)
			}
		}
	})
	return probe
}

func TestPostCommandGitUncertaintyRetainsExecutionAndFence(t *testing.T) {
	t.Setenv("WORKFLOW_EXECUTION_ID", "")
	binary := rexWorkflowBinary(t)
	e := openFixture(t)
	repo, head := repository(t)
	template := Template{ID: "post-command-probe", Version: 1, Profile: "agent", Role: "director", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "sourceRevision": {Type: "source-revision"}}, Steps: []Step{{ID: "check", Kind: "command", Action: Action{Command: "task test"}}}, Completion: Gate{Requires: []Requirement{{Step: "check", Outcome: "pass"}}}}
	install(t, e, template)
	r, err := e.Create(t.Context(), CreateRequest{Template: template.Ref(), Inputs: Values{"workItem": "APP-10", "sourceRevision": encode(Revision{Repository: repo, Commit: head})}})
	if err != nil {
		t.Fatal(err)
	}
	owner, err := e.ClaimStory(t.Context(), r.RunID, nodeName(), "fixture")
	if err != nil {
		t.Fatal(err)
	}
	realTask, err := exec.LookPath("task")
	if err != nil {
		t.Fatal(err)
	}
	probe := installGitProbe(t, "after-task")
	body, err := os.ReadFile(filepath.Join("testdata", "probe-task.sh"))
	if err != nil {
		t.Fatal(err)
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	body = bytes.Replace(body, []byte("#!/usr/bin/env bash"), []byte("#!"+bash), 1)
	if err := os.WriteFile(filepath.Join(probe.Directory, "task"), body, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_TEST_REAL_TASK", realTask)
	data, _ := json.Marshal(managedRequest{Store: e.Root, RunID: r.RunID, ExecutionID: owner.ExecutionID, Token: owner.Token})
	cmd := exec.Command(binary, "director", "--context-stdin")
	cmd.Stdin = bytes.NewReader(data)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if _, err := runProcess(ctx, cmd); err != nil {
		t.Fatal(err)
	}
	db, err := e.read()
	if err != nil {
		t.Fatal(err)
	}
	current := db.Executions[owner.ExecutionID]
	key := digest("story-checkout:" + repo)
	if current.ProcessState != "unknown" || db.Resources[key] == "" {
		t.Fatalf("post-command Git uncertainty lost: process=%s resources=%v", current.ProcessState, db.Resources)
	}
	command := db.Executions[db.Resources[key]]
	if command.Kind != "command" || command.ProcessState != "unknown" {
		t.Fatalf("command was falsely quiesced: %+v", command)
	}
	if _, err := os.Stat(probe.Marker); err != nil {
		t.Fatal("fixture command never completed")
	}
	if _, err := os.Stat(probe.PIDs); err != nil {
		t.Fatal("post-command probe did not leave a supervised group")
	}
	if err := e.ReleaseStory(t.Context(), r.StoryKey, owner.ExecutionID); err == nil {
		t.Fatal("post-command uncertainty allowed release")
	}
}

func childProbeFixture(t *testing.T) (*Engine, Run, Execution, Child, string) {
	t.Helper()
	e, base, _, repo := rexDeliveryFixture(t)
	var bindings Bindings
	if err := json.Unmarshal([]byte(os.Getenv("REX_TEST_BINDINGS")), &bindings); err != nil {
		t.Fatal(err)
	}
	inputs := Values{"workItem": "APP-10", "subtasks": base.Inputs["subtasks"], "sourceRevision": base.Inputs["sourceRevision"], "integrationTarget": base.Inputs["integrationTarget"], "repairBudget": base.Inputs["repairBudget"]}
	r, err := e.Create(t.Context(), CreateRequest{Template: TemplateRef{"rex-story", 1}, Inputs: inputs, Bindings: bindings})
	if err != nil {
		t.Fatal(err)
	}
	owner, err := e.ClaimStory(t.Context(), r.RunID, nodeName(), "fixture")
	if err != nil {
		t.Fatal(err)
	}
	db, _ := e.read()
	return e, r, owner, db.Templates[r.Template.String()].Template.Children[0], repo
}

func TestChildSourceRefreshHonorsExistingCanonicalFence(t *testing.T) {
	for _, state := range []string{"running", "unknown"} {
		t.Run(state, func(t *testing.T) {
			e, r, owner, group, repo := childProbeFixture(t)
			probe := installGitProbe(t, "observe")
			if err := e.tx(t.Context(), func(d *database) error {
				d.Resources[digest("story-checkout:"+repo)] = "other-writer"
				d.Executions["other-writer"] = Execution{ExecutionID: "other-writer", Kind: "command", ProcessState: state}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			made, err := e.children(t.Context(), r.RunID, group, owner, true)
			if err != nil && !errors.Is(err, ErrUncertain) {
				t.Fatal(err)
			}
			if made {
				t.Fatal("child source was observed/instantiated through another checkout writer")
			}
			calls, _ := os.ReadFile(probe.Calls)
			if len(calls) != 0 {
				t.Fatalf("source probe crossed canonical fence: %s", calls)
			}
			if state == "running" {
				if err := e.tx(t.Context(), func(d *database) error { delete(d.Resources, digest("story-checkout:"+repo)); return nil }); err != nil {
					t.Fatal(err)
				}
				made, err = e.children(t.Context(), r.RunID, group, owner, true)
				if err != nil || !made {
					t.Fatalf("child refresh did not resume after known writer release: %v %v", made, err)
				}
				db, _ := e.read()
				if len(db.Resources) != 0 || len(db.Runs[r.RunID].Children[group.ID]) != 1 {
					t.Fatal("child refresh leaked resources or duplicated children")
				}
			}
		})
	}
}

func TestChildSourceRefreshUncertaintyRetainsCanonicalFence(t *testing.T) {
	e, r, owner, group, repo := childProbeFixture(t)
	probe := installGitProbe(t, "all")
	made, err := e.children(t.Context(), r.RunID, group, owner, true)
	if err != nil || made {
		t.Fatalf("unexpected child refresh: made=%v err=%v", made, err)
	}
	db, _ := e.read()
	key := digest("story-checkout:" + repo)
	if db.Executions[owner.ExecutionID].ProcessState != "unknown" || db.Resources[key] != owner.ExecutionID {
		t.Fatalf("uncertain child refresh lost checkout fence: resources=%v", db.Resources)
	}
	before, _ := os.ReadFile(probe.Calls)
	item, _ := e.Item("APP-10")
	item.Key = "APP-20"
	if err := e.PutItems(t.Context(), map[string]WorkItem{item.Key: item}); err != nil {
		t.Fatal(err)
	}
	template := Template{ID: "child-probe-contender", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "sourceRevision": {Type: "source-revision"}}, Steps: []Step{{ID: "check", Kind: "command", Action: Action{Command: "task test"}}}, Completion: Gate{Requires: []Requirement{{Step: "check", Outcome: "pass"}}}}
	install(t, e, template)
	contender, err := e.Create(t.Context(), CreateRequest{Template: template.Ref(), Inputs: Values{"workItem": item.Key, "sourceRevision": r.Inputs["sourceRevision"]}})
	if err != nil {
		t.Fatal(err)
	}
	next, err := e.ClaimStory(t.Context(), contender.RunID, nodeName(), "fixture")
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.Drive(t.Context(), contender.RunID, next.ExecutionID, next.Token, &LocalExecutor{Engine: e, Node: nodeName()})
	if err != nil && !errors.Is(err, ErrUncertain) {
		t.Fatal(err)
	}
	if got.State != "blocked" || got.Steps["check"].State != "pending" {
		t.Fatalf("another Story crossed child-refresh fence: %+v", got)
	}
	after, _ := os.ReadFile(probe.Calls)
	if !bytes.Equal(before, after) {
		t.Fatal("another source probe ran while child refresh group was uncertain")
	}
	if err := e.ReleaseStory(t.Context(), r.StoryKey, owner.ExecutionID); err == nil {
		t.Fatal("uncertain child refresh permitted release")
	}
}
