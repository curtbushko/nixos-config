package workflow

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func validateTestResources(root string) error {
	if root == "" {
		return fmt.Errorf("empty resource root")
	}
	for _, name := range []string{"skills/director/director.template.yaml", "skills/go-developer/go-developer.template.yaml", "skills/node-developer/node-developer.template.yaml", "skills/zig-developer/zig-developer.template.yaml", "agent-contracts/pi-actor-ui.mjs"} {
		info, err := os.Stat(filepath.Join(root, name))
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("missing packaged resource %s", name)
		}
	}
	return nil
}
func testResources(t *testing.T) string {
	t.Helper()
	root, explicit := os.LookupEnv("WORKFLOW_TEST_RESOURCES")
	if !explicit {
		root = "../../../modules/home/llm"
	}
	if err := validateTestResources(root); err != nil {
		if explicit {
			t.Fatal(err)
		}
		t.Skip("repository resources unavailable outside the supplied package fixture")
	}
	return root
}
func TestExplicitResourceRootMustBeComplete(t *testing.T) {
	for _, root := range []string{"", filepath.Join(t.TempDir(), "missing"), t.TempDir()} {
		if validateTestResources(root) == nil {
			t.Fatal("missing/incomplete resource root was accepted")
		}
	}
}
