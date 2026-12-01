package workflow

import (
	"context"
	"strings"
	"testing"
)

func TestDirectMappedGroupResetRequiresReplan(t *testing.T) {
	d := fresh()
	child := Template{ID: "mapped-child", Version: 1}
	parentTemplate := Template{ID: "mapped-parent", Version: 1, Children: []Child{{ID: "mapped", Inputs: Values{"sourceRevision": Ref("inputs.chosen")}}}}
	d.Templates[child.Ref().String()] = installed{Template: child}
	d.Templates[parentTemplate.Ref().String()] = installed{Template: parentTemplate}
	d.Runs["child"] = Run{RunID: "child", Template: child.Ref(), Inputs: Values{"sourceRevision": "explicit binding"}, Steps: map[string]Result{}}
	parent := Run{RunID: "parent", Template: parentTemplate.Ref(), Inputs: Values{"sourceRevision": "inherited source"}, Children: map[string][]string{"mapped": {"child"}}}
	before := digest(d)
	err := resetGroup(&d, &parent, "mapped")
	if err == nil || !strings.Contains(err.Error(), "replan") || digest(d) != before {
		t.Fatalf("explicit mapping overwritten by group reset: %v", err)
	}
}
func TestReviewerCannotMakeItsSourceBindingOptional(t *testing.T) {
	e := openFixture(t)
	review := agentTemplate("optional-source-review", "go-code-reviewer", true)
	review.Inputs["workItem"] = Contract{Type: "work-item", IssueType: "Story"}
	review.Inputs["sourceRevision"] = Contract{Type: "source-revision", Optional: true}
	install(t, e, review)
	parent := Template{ID: "unbound-review", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}}, Steps: []Step{{ID: "review", Kind: "agent", Action: Action{Role: "reviewer"}, Inputs: Values{"workItem": Ref("inputs.workItem")}}}, Completion: Gate{Requires: []Requirement{{Step: "review", Outcome: "pass"}}}}
	install(t, e, parent)
	if _, err := e.Create(context.Background(), CreateRequest{Template: parent.Ref(), Inputs: Values{"workItem": "APP-10"}, Bindings: Bindings{"reviewer": {{Template: review.Ref()}}}}); err == nil {
		t.Fatal("required reviewer was allowed to assess no source")
	}
}
