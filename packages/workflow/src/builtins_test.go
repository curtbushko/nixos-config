package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestBootstrapDoesNotNeedExternalOrchestrationTemplates(t *testing.T) {
	t.Setenv("WORKFLOW_TEMPLATE_ROOT", "/missing")
	t.Setenv("WORKFLOW_SKILL_ROOT", "")
	t.Setenv("WORKFLOW_EXECUTION_ID", "")
	store := t.TempDir()
	var out, errout bytes.Buffer
	t.Run("without-external-tools", func(t *testing.T) {
		t.Setenv("PATH", "/nonexistent")
		if code := Main(t.Context(), []string{"--store", store, "template", "bootstrap"}, nil, &out, &errout); code != 0 {
			t.Fatalf("standalone bootstrap failed: %s", errout.String())
		}
	})
	engine, err := Open(store)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"runtime-dispatch", "epic-delivery", "story-delivery", "subtask-delivery", "story-acceptance"} {
		previous, err := LoadTemplate(context.Background(), filepath.Join("testdata", "templates", id+".template.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		db, err := engine.read()
		if err != nil {
			t.Fatal(err)
		}
		stored, ok := db.Templates[previous.Ref().String()]
		if !ok || digest(stored.Template) != digest(previous) {
			t.Errorf("built-in %s changed its pinned version-1 meaning", id)
		}
	}
}

func TestBuiltinDefinitionsAreFreshAndCustomStatusLabelsRemainValid(t *testing.T) {
	first := StoryDeliveryTemplate()
	first.Statuses[0].Name = "Waiting"
	first.Transitions[0].From = "Waiting"
	if err := ValidateTemplate(first); err != nil {
		t.Fatalf("custom status label rejected: %v", err)
	}
	if StoryDeliveryTemplate().Statuses[0].Name != StatusToDo {
		t.Fatal("caller mutation changed standard workflow")
	}
	first.Statuses[0].Category = "Unsupported"
	if err := ValidateTemplate(first); err == nil {
		t.Fatal("invalid Jira status category accepted")
	}
}

func TestStandardStatusOptionsDoNotNeedRepositoryOrStore(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("WORKFLOW_STORE", "")
	t.Setenv("WORKFLOW_EXECUTION_ID", "")
	var out, errout bytes.Buffer
	if code := Main(t.Context(), []string{"options", "status"}, nil, &out, &errout); code != 0 {
		t.Fatalf("standard options unavailable: %s", errout.String())
	}
	var options struct {
		Field         string   `json:"field"`
		Values        []string `json:"values"`
		CustomAllowed bool     `json:"customAllowed"`
	}
	if err := json.Unmarshal(out.Bytes(), &options); err != nil {
		t.Fatal(err)
	}
	if options.Field != "status" || !options.CustomAllowed || len(options.Values) != 3 || options.Values[0] != "To Do" || options.Values[1] != "In Progress" || options.Values[2] != "Done" {
		t.Fatalf("incorrect status choices: %+v", options)
	}
}
