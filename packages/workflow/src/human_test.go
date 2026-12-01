package workflow

import (
	"bytes"
	"context"
	"testing"
)

func TestEpicStatusIsExplicitlyHumanOwned(t *testing.T) {
	e, _, owner := deliveryFixture(t)
	template := Template{ID: "human-epic", Version: 1, Profile: "delivery", IssueType: "Epic", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Epic"}}, Statuses: []Status{{"To Do", "To Do"}, {"In Progress", "In Progress"}, {"Done", "Done"}}}
	install(t, e, template)
	if err := e.SetEpicStatus(context.Background(), "APP-1", "To Do", "Done"); err != nil {
		t.Fatal(err)
	}
	w, _ := e.Item("APP-1")
	if w.Status != "Done" {
		t.Fatal("human Epic status did not change")
	}
	if e.SetEpicStatus(context.Background(), "APP-1", "To Do", "In Progress") == nil {
		t.Fatal("stale human transition overwrote a newer status")
	}
	if e.SetEpicStatus(context.Background(), "APP-10", "To Do", "Done") == nil {
		t.Fatal("human Epic interface bypassed Story acceptance")
	}
	t.Setenv("WORKFLOW_STORE", e.Root)
	t.Setenv("WORKFLOW_EXECUTION_ID", owner.ExecutionID)
	t.Setenv("WORKFLOW_TOKEN", owner.Token)
	var out, errout bytes.Buffer
	if Main(context.Background(), []string{"epic", "status", "APP-1", "--from", "Done", "--to", "To Do"}, nil, &out, &errout) == 0 {
		t.Fatal("Director changed a human-owned Epic")
	}
}
