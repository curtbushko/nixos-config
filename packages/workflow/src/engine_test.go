package workflow

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func openFixture(t *testing.T) *Engine {
	t.Helper()
	e, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = e.PutItems(context.Background(), sampleItems()); err != nil {
		t.Fatal(err)
	}
	return e
}
func install(t *testing.T, e *Engine, v Template) {
	t.Helper()
	if err := e.Install(context.Background(), v); err != nil {
		t.Fatal(err)
	}
}
func TestPersistenceTemplatesAndClaims(t *testing.T) {
	e := openFixture(t)
	v := Template{ID: "simple", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}}}
	install(t, e, v)
	install(t, e, v)
	v.Inputs["other"] = Contract{Type: "string"}
	if e.Install(context.Background(), v) == nil {
		t.Fatal("replaced immutable version")
	}
	r, err := e.Create(context.Background(), CreateRequest{RunID: "story-1", Template: TemplateRef{"simple", 1}, Inputs: Values{"workItem": "APP-10"}})
	if err != nil {
		t.Fatal(err)
	}
	again, err := Open(e.Root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := again.Run(r.RunID)
	if err != nil || got.Inputs["workItem"] == nil {
		t.Fatalf("lost run: %#v %v", got, err)
	}
	var wg sync.WaitGroup
	success := make(chan Execution, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			owner, err := again.ClaimStory(context.Background(), r.RunID, "node02", "runtime-1")
			if err == nil {
				success <- owner
			}
		}()
	}
	wg.Wait()
	close(success)
	if len(success) != 1 {
		t.Fatalf("exclusive claim successes=%d", len(success))
	}
	owner := <-success
	if owner.RunID != r.RunID || owner.ExecutionID == r.RunID || owner.Actor != "director" || owner.Node != "node02" || owner.Token == "" {
		t.Fatal(owner)
	}
	if _, err := again.Authorize(owner.ExecutionID, "wrong"); err == nil {
		t.Fatal("wrong capability accepted")
	}
	if _, err := again.Authorize(owner.ExecutionID, owner.Token); err != nil {
		t.Fatal(err)
	}
	// Disconnection is not a release. No lease/timeout can steal the claim.
	if _, err := again.ClaimStory(context.Background(), r.RunID, "node03", "runtime-2"); err == nil {
		t.Fatal("claim stolen")
	}
}
func TestInterruptedStoreNeverTakesOver(t *testing.T) {
	e := openFixture(t)
	if err := os.Mkdir(filepath.Join(e.Root, ".lock"), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err := e.PutItems(ctx, sampleItems())
	if err == nil {
		t.Fatal("interrupted lock taken over")
	}
	if _, err := os.Stat(filepath.Join(e.Root, ".lock")); err != nil {
		t.Fatal("lock removed")
	}
	if _, err := Open(e.Root + "/../escape"); err == nil {
		t.Fatal("noncanonical root accepted")
	}
}
func TestTypedBindingCannotRemoveReviews(t *testing.T) {
	e := openFixture(t)
	v := sampleTemplate()
	install(t, e, v)
	builder := Template{ID: "go-builder", Version: 1, Profile: "agent", Role: "builder", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Sub-task"}, "sourceRevision": {Type: "source-revision"}}, Outputs: map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}, Value: Ref("steps.work.outputs.revision")}}, Steps: []Step{{ID: "work", Kind: "agent", Action: Action{Skill: "go-developer"}, Outputs: map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}}}}}, Completion: Gate{Requires: []Requirement{{Step: "work", Outcome: "pass"}}}}
	install(t, e, builder)
	req := CreateRequest{RunID: "task-1", Template: v.Ref(), Inputs: Values{"workItem": "APP-11", "sourceRevision": encode(Revision{Repository: "/fixture", Commit: "abc"})}, Bindings: Bindings{"builder": {{Template: builder.Ref()}}}}
	if _, err := e.Create(context.Background(), req); err == nil || !strings.Contains(err.Error(), "reviewer") {
		t.Fatalf("missing reviewers: %v", err)
	}
	bad := builder
	bad.ID = "bad-reviewer"
	bad.Role = "reviewer"
	bad.Inputs = map[string]Contract{"sourceRevision": {Type: "number"}}
	install(t, e, bad)
	req.Bindings["reviewer"] = []Binding{{Template: bad.Ref()}}
	if _, err := e.Create(context.Background(), req); err == nil {
		t.Fatal("incompatible binding accepted")
	}
}
