package workflow

import (
	"context"
	"testing"
)

func TestScopeIgnoresLiteralArtifactKeysAndUsesCanonicalBinding(t *testing.T) {
	e, r, _ := deliveryFixture(t)
	db, _ := e.read()
	template := db.Templates[r.Template.String()].Template
	template.ID = "artifact-scope"
	template.Inputs["artifact"] = Contract{Type: "artifact"}
	template.Inputs["related"] = Contract{Type: "work-item", Optional: true}
	install(t, e, template)
	other := WorkItem{Key: "OTHER-1", IssueType: "Story", Summary: "Unrelated", Status: "To Do"}
	if err := e.PutItems(context.Background(), map[string]WorkItem{other.Key: other}); err != nil {
		t.Fatal(err)
	}
	input := r.Inputs
	input["artifact"] = Values{"key": "literal-artifact-id", "path": "literal-path"}
	input["related"] = other.Key
	for i := 0; i < 10; i++ {
		created, err := e.Create(context.Background(), CreateRequest{Template: template.Ref(), Inputs: input, Bindings: r.Bindings})
		if err != nil {
			t.Fatal(err)
		}
		if created.StoryKey != "APP-10" {
			t.Fatalf("unrelated work item changed ownership: %s", created.StoryKey)
		}
	}
}
func TestSummaryChangesInvalidateScopeButStatusDoesNot(t *testing.T) {
	original := encode(WorkItem{Key: "A-1", IssueType: "Story", Summary: "First requirement", Status: "To Do"})
	changed := Values{}
	for k, v := range original {
		changed[k] = v
	}
	changed["status"] = "In Progress"
	if scopeHash(changed) != scopeHash(original) {
		t.Fatal("lifecycle transition invalidated scope")
	}
	changed["summary"] = "Different requirement"
	if scopeHash(changed) == scopeHash(original) {
		t.Fatal("intent-bearing summary change retained old approval")
	}
}
func TestDeliveryRejectsMismatchedIssueTypeBeforeClaim(t *testing.T) {
	e, r, _ := deliveryFixture(t)
	_, err := e.Create(context.Background(), CreateRequest{Template: r.Template, Inputs: Values{"workItem": "APP-10", "sourceRevision": r.Inputs["sourceRevision"], "repairBudget": r.Inputs["repairBudget"]}, Bindings: r.Bindings})
	if err == nil {
		t.Fatal("Sub-task template accepted a Story")
	}
}
