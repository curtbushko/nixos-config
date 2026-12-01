package workflow

import (
	"context"
	"testing"
)

func TestReviewerBindingCannotSatisfyGateWithNoAssessment(t *testing.T) {
	e, r, _ := deliveryFixture(t)
	db, _ := e.read()
	empty := db.Templates[r.Bindings["reviewer"][0].Template.String()].Template
	empty.ID = "vacuous-reviewer"
	empty.ReviewKey = "required:review"
	empty.Steps = nil
	empty.Completion = Gate{}
	empty.Outputs = map[string]Contract{"findings": {Type: "findings", RequiredOn: []string{"fail"}, Value: []any{"unused on pass"}}}
	install(t, e, empty)
	bindings := r.Bindings
	bindings["reviewer"][0].Template = empty.Ref()
	if _, err := e.Create(context.Background(), CreateRequest{Template: r.Template, Inputs: r.Inputs, Bindings: bindings}); err == nil {
		t.Fatal("required reviewer bound to an empty successful workflow")
	}
}
