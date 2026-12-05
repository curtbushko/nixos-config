package workflow

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRexGitRootProbeUncertaintyRetainsCheckoutFence(t *testing.T) {
	t.Setenv("WORKFLOW_EXECUTION_ID", "")
	binary := rexWorkflowBinary(t)
	fakeRex(t)
	e, r, runner, repo := rexDeliveryFixture(t)
	probe := installGitProbe(t, "director")
	cmd := exec.Command(binary, "--store", e.Root, "runtime", "start", r.RunID, "--runner", runner, "--rex")
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	code, err := runGroup(ctx, cmd)
	if code == 0 && err == nil {
		t.Fatalf("uncertain Git probe delivered: %s", output.String())
	}
	db, err := e.read()
	if err != nil {
		t.Fatal(err)
	}
	owner := db.Executions[db.Claims["APP-10"].ExecutionID]
	key := digest("story-checkout:" + repo)
	if owner.ProcessState != "unknown" || db.Resources[key] == "" {
		t.Fatalf("owned Git probe lost uncertainty or checkout fence: process=%s resources=%v", owner.ProcessState, db.Resources)
	}
	if err := e.ReleaseStory(t.Context(), "APP-10", owner.ExecutionID); err == nil {
		t.Fatal("unverified Git group permitted Story release")
	}
	files, err := os.ReadDir(os.Getenv("REX_TEST_OBSERVATIONS"))
	if err != nil || len(files) != 0 {
		t.Fatal("agent started despite uncertain source probe")
	}
	before, err := os.ReadFile(probe.Calls)
	if err != nil {
		t.Fatal(err)
	}
	// A separate Story must not execute even its source probe through this fence.
	item, _ := e.Item("APP-10")
	item.Key = "APP-20"
	if err := e.PutItems(t.Context(), map[string]WorkItem{item.Key: item}); err != nil {
		t.Fatal(err)
	}
	template := Template{ID: "probe-contender", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "sourceRevision": {Type: "source-revision"}}, Steps: []Step{{ID: "check", Kind: "command", Action: Action{Command: "task test"}}}, Completion: Gate{Requires: []Requirement{{Step: "check", Outcome: "pass"}}}}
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
	if err != nil && !strings.Contains(err.Error(), "uncertain") {
		t.Fatal(err)
	}
	if got.State != "blocked" || got.Steps["check"].State != "pending" {
		t.Fatalf("another Story bypassed probe fence: %+v", got)
	}
	after, _ := os.ReadFile(probe.Calls)
	if !bytes.Equal(before, after) {
		t.Fatal("another probe started through uncertain checkout fence")
	}
}
