package workflow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoryPlanningTemplatesRequireSeparateDraftFiles(t *testing.T) {
	root := testResources(t)
	for _, skill := range []string{"to-stories", "write-story"} {
		t.Run(skill, func(t *testing.T) {
			template, err := LoadTemplate(t.Context(), filepath.Join(root, "skills", skill, skill+".template.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if template.Version != 2 {
				t.Errorf("planning output change needs a new version, got %d", template.Version)
			}
			contract, ok := template.Steps[0].Outputs["storyFiles"]
			if !ok || contract.Type != "list" || len(contract.RequiredOn) != 1 || contract.RequiredOn[0] != "pass" {
				t.Error("planner can finish with only a Markdown plan")
			}
			if err := ValidateValues(template.Steps[0].Outputs, Values{"result": Values{"markdown": "combined plan"}}, "pass"); err == nil {
				t.Error("Markdown-only result bypassed required Story-file output")
			}
			previous, err := LoadTemplate(t.Context(), filepath.Join(root, "skills", skill, skill+".v1.template.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if previous.Version != 1 {
				t.Fatal("historical planning template version changed")
			}
			if _, ok := previous.Steps[0].Outputs["storyFiles"]; ok {
				t.Fatal("historical output contract rewritten")
			}
			exposed, ok := template.Outputs["storyFiles"]
			if !ok || digest(exposed.Value) != digest(Ref("steps.work.outputs.storyFiles")) {
				t.Error("Story files are not exposed to caller")
			}
		})
	}
}

func TestDocumentedStoryDraftUsesWorkItemSchema(t *testing.T) {
	root := testResources(t)
	doc, err := os.ReadFile(filepath.Join(root, "agent-contracts", "STORY-FILES.md"))
	if err != nil {
		t.Fatal(err)
	}
	blocks := strings.Split(string(doc), "```yaml\n")
	if len(blocks) != 2 {
		t.Fatal("expected one canonical Story-file example")
	}
	yaml := strings.SplitN(blocks[1], "```", 2)[0]
	file := filepath.Join(t.TempDir(), "APP-20.yaml")
	if err := os.WriteFile(file, []byte(yaml), 0600); err != nil {
		t.Fatal(err)
	}
	var story WorkItem
	if err := LoadDocument(t.Context(), file, &story); err != nil {
		t.Fatal(err)
	}
	if story.Key != "APP-20" || story.IssueType != "Story" || story.Parent != "APP-1" || story.Status != StatusToDo || len(story.AcceptanceCriteria) == 0 {
		t.Fatalf("invalid draft Story shape: %+v", story)
	}
	if err := ValidateItems(map[string]WorkItem{"APP-1": sampleItems()["APP-1"], story.Key: story}); err != nil {
		t.Fatal(err)
	}
}
