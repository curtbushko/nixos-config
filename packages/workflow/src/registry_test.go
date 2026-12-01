package workflow

import (
	"context"
	"path/filepath"
	"testing"
)

func TestRepositoryTemplatesUseExecutableSchema(t *testing.T) {
	root := testResources(t)
	e := openFixture(t)
	count := 0
	for _, template := range BuiltinTemplates() {
		install(t, e, template)
		count++
	}
	paths, err := filepath.Glob(filepath.Join(root, "skills", "*", "*.template.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		var header struct {
			ID string `json:"id"`
		}
		var metadata Values
		if err := LoadDocument(context.Background(), path, &metadata); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		header.ID, _ = metadata["id"].(string)
		if header.ID == "" {
			continue
		}
		v, err := LoadTemplate(context.Background(), path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		install(t, e, v)
		count++
	}
	if count < 40 {
		t.Fatalf("executable workflow registry incomplete: %d", count)
	}
}
