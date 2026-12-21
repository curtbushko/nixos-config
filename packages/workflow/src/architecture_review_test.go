package workflow

import (
	"path/filepath"
	"testing"
)

func TestLanguageArchitectureScopesRequireTheirOwnReviewer(t *testing.T) {
	root := testResources(t)
	for _, language := range []string{"go", "node", "zig"} {
		t.Run(language, func(t *testing.T) {
			e := openFixture(t)
			builder := agentTemplate("architecture-fixture-builder", language+"-developer", false)
			builder.RequiredReviews = []string{language + ":architecture"}
			install(t, e, builder)
			delivery := sampleTemplate()
			install(t, e, delivery)

			reviewers := make(map[string]Template)
			for _, candidate := range []string{"go", "node", "zig"} {
				id := candidate + "-architecture-reviewer"
				reviewer, err := LoadTemplate(t.Context(), filepath.Join(root, "skills", id, id+".template.yaml"))
				if err != nil {
					t.Fatal(err)
				}
				if reviewer.ReviewKey != candidate+":architecture" || len(reviewer.Steps) != 1 || reviewer.Steps[0].Action.Skill != id {
					t.Fatalf("not an independent language architecture role: %+v", reviewer)
				}
				if candidate == "zig" && reviewer.Version != 2 {
					t.Fatal("Zig's historical alias version was repurposed")
				}
				install(t, e, reviewer)
				reviewers[candidate] = reviewer
			}
			generic := agentTemplate("generic-architecture-fixture", "fixture-reviewer", true)
			generic.ReviewKey = "architecture"
			install(t, e, generic)
			for label, reviewer := range map[string]Template{"generic": generic, "go": reviewers["go"], "node": reviewers["node"], "zig": reviewers["zig"]} {
				req := CreateRequest{
					Template: delivery.Ref(),
					Inputs:   Values{"workItem": "APP-11", "sourceRevision": encode(Revision{Repository: "fixture", Commit: "base"})},
					Bindings: Bindings{"builder": {{Template: builder.Ref()}}, "reviewer": {{Template: reviewer.Ref()}}},
				}
				_, err := e.Create(t.Context(), req)
				if label == language {
					if err != nil {
						t.Fatalf("matching architecture role rejected: %v", err)
					}
				} else if err == nil {
					t.Fatalf("%s review incorrectly satisfied %s architecture scope", label, language)
				}
			}
		})
	}
}
