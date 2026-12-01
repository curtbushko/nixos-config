package workflow

import (
	"context"
	"testing"
)

func TestIntegrationCannotSkipReviewOrClaimDoneOnStart(t *testing.T) {
	v := sampleTemplate()
	v.Steps = append(v.Steps, Step{ID: "integrate", Kind: "command", Needs: []string{"build"}, Action: Action{Command: "workflow-integrate"}, Resources: []Resource{{Resource: "target", Access: "exclusive"}}})
	if ValidateTemplate(v) == nil {
		t.Fatal("integration without reviewed candidate allowed")
	}
	v = sampleTemplate()
	v.Statuses = []Status{{"To Do", "To Do"}, {"Done", "Done"}}
	v.Transitions = []Transition{{From: "To Do", To: "Done", OnStart: true}}
	if ValidateTemplate(v) == nil {
		t.Fatal("Done transition allowed on start")
	}
}
func TestStoryScopeRevokesDelegatedMutationAuthority(t *testing.T) {
	e, r, x := deliveryFixture(t)
	w, _ := e.Item("APP-10")
	w.Description = "Material scope change"
	if err := e.PutItems(context.Background(), map[string]WorkItem{w.Key: w}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Authorize(x.ExecutionID, x.Token); err == nil {
		t.Fatalf("old scope authority retained for %s", r.StoryKey)
	}
}
