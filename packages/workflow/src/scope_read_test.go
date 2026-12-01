package workflow

import (
	"bytes"
	"context"
	"testing"
)

func TestDirectorCanReadOnlyItsStoryAndSubtasks(t *testing.T) {
	e, _, x := deliveryFixture(t)
	other := WorkItem{Key: "OTHER-1", IssueType: "Story", Summary: "Unrelated", Status: "To Do"}
	if err := e.PutItems(context.Background(), map[string]WorkItem{other.Key: other}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WORKFLOW_STORE", e.Root)
	t.Setenv("WORKFLOW_EXECUTION_ID", x.ExecutionID)
	t.Setenv("WORKFLOW_TOKEN", x.Token)
	for _, key := range []string{"APP-10", "APP-11", "APP-12"} {
		var out, errout bytes.Buffer
		if code := Main(context.Background(), []string{"item", "show", key}, nil, &out, &errout); code != 0 {
			t.Fatalf("Director cannot read its scope %s: %s", key, errout.String())
		}
	}
	var out, errout bytes.Buffer
	if Main(context.Background(), []string{"item", "show", other.Key}, nil, &out, &errout) == 0 {
		t.Fatal("Director read unrelated Story")
	}
}
