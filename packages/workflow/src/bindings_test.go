package workflow

import (
	"context"
	"testing"
)

func TestSpecificBuilderRequirementsCannotBeWeakenedByBinding(t *testing.T) {
	e := openFixture(t)
	builder := agentTemplate("builder", "go-developer", false)
	builder.RequiredReviews = []string{"go:code", "go:test"}
	install(t, e, builder)
	reviewer := agentTemplate("reviewer", "go-code-reviewer", true)
	reviewer.ReviewKey = "go:code"
	install(t, e, reviewer)
	generic := sampleTemplate()
	install(t, e, generic)
	req := CreateRequest{Template: generic.Ref(), Inputs: Values{"workItem": "APP-11", "sourceRevision": encode(Revision{Repository: "fixture", Commit: "base"})}, Bindings: Bindings{"builder": {{Template: builder.Ref()}}, "reviewer": {{Template: reviewer.Ref()}}}}
	if _, err := e.Create(context.Background(), req); err == nil {
		t.Fatal("test review requirement waived by binding")
	}
	testReview := reviewer
	testReview.ID = "test-reviewer"
	testReview.ReviewKey = "go:test"
	install(t, e, testReview)
	req.Bindings["reviewer"] = append(req.Bindings["reviewer"], Binding{Template: testReview.Ref()})
	if _, err := e.Create(context.Background(), req); err != nil {
		t.Fatal(err)
	}
}
func TestRunCannotBorrowAnotherStorySubtasks(t *testing.T) {
	e := openFixture(t)
	other := WorkItem{Key: "OTHER-1", IssueType: "Story", Summary: "Other", Status: "To Do"}
	child := WorkItem{Key: "OTHER-2", IssueType: "Sub-task", Parent: other.Key, Summary: "Other child", Status: "To Do"}
	if err := e.PutItems(context.Background(), map[string]WorkItem{other.Key: other, child.Key: child}); err != nil {
		t.Fatal(err)
	}
	generic := Template{ID: "story", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "subtasks": {Type: "list"}}}
	install(t, e, generic)
	if _, err := e.Create(context.Background(), CreateRequest{Template: generic.Ref(), Inputs: Values{"workItem": "APP-10", "subtasks": []any{child.Key}}}); err == nil {
		t.Fatal("Director assigned another Story's Sub-task")
	}
}
func TestAcceptanceRequiresEveryCriterionAndEvidence(t *testing.T) {
	inputs := Values{"workItem": encode(sampleItems()["APP-10"])}
	for _, assessment := range []Values{{}, {"AC-1": Values{"outcome": "pass"}}, {"AC-1": Values{"outcome": "unverified", "evidence": "not executed"}}} {
		if assessAcceptance(inputs, Values{"assessment": assessment}) == nil {
			t.Fatal("incomplete acceptance passed")
		}
	}
	if err := assessAcceptance(inputs, Values{"assessment": Values{"AC-1": Values{"outcome": "pass", "evidence": "observed scenario"}}}); err != nil {
		t.Fatal(err)
	}
}
