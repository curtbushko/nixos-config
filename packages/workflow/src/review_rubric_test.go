package workflow

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestProducerReviewRubricDoesNotRequireHistoricalExecutionProof(t *testing.T) {
	root := testResources(t)
	for _, skill := range []string{"go-builder", "go-developer", "node-builder", "node-developer", "zig-builder", "zig-developer", "godot", "godot-csharp", "repo-maintainer"} {
		t.Run(skill, func(t *testing.T) {
			template, err := LoadTemplate(context.Background(), filepath.Join(root, "skills", skill, skill+".template.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			criterion := asValues(asValues(template.Outputs["criteria"].Value)["regressions"])
			validation := asValues(criterion["validation"])
			if template.Version != 2 {
				t.Errorf("changed review contract did not receive a new immutable version: %d", template.Version)
			}
			if !strings.Contains(criterion["description"].(string), "regression detection") || !strings.Contains(validation["method"].(string), "pre-fix replay") || !strings.Contains(validation["passWhen"].(string), "Historical execution order is not a reviewer gate") {
				t.Errorf("producer process leaked into review gate: %+v", criterion)
			}
		})
	}
}

func TestPreviousProducerVersionsRetainTheirOriginalRubric(t *testing.T) {
	root := testResources(t)
	for _, skill := range []string{"go-builder", "go-developer", "node-builder", "node-developer", "zig-builder", "zig-developer", "godot", "godot-csharp", "repo-maintainer"} {
		t.Run(skill, func(t *testing.T) {
			previous, err := LoadTemplate(t.Context(), filepath.Join(root, "skills", skill, skill+".v1.template.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			current, err := LoadTemplate(t.Context(), filepath.Join(root, "skills", skill, skill+".template.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if previous.Version != 1 || digest(previous.Steps) != digest(current.Steps) || digest(previous.RequiredReviews) != digest(current.RequiredReviews) {
				t.Fatal("developer procedure or required independent reviewers changed")
			}
			if digest(previous.Outputs["criteria"].Value) == digest(current.Outputs["criteria"].Value) {
				t.Fatal("review rubric was not corrected")
			}
			var before, after Values
			if err := LoadDocument(t.Context(), filepath.Join(root, "skills", skill, skill+".v1.template.yaml"), &before); err != nil {
				t.Fatal(err)
			}
			if err := LoadDocument(t.Context(), filepath.Join(root, "skills", skill, skill+".template.yaml"), &after); err != nil {
				t.Fatal(err)
			}
			if digest(before["criteria"]) != digest(after["criteria"]) {
				t.Fatal("developer's own TDD criteria were weakened")
			}
		})
	}
}
