package workflow

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPiActorInterfaceSeparatesVisibilityFromPersistence(t *testing.T) {
	resources, err := filepath.Abs(testResources(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, interactive := range []bool{true, false} {
		t.Run(map[bool]string{true: "rex", false: "headless"}[interactive], func(t *testing.T) {
			l := &LocalExecutor{Skills: filepath.Join(resources, "skills"), Model: "fixture/model"}
			if interactive {
				l.Rex = &RexLocation{SessionID: "session:fixture"}
			}
			cmd, err := l.piCommand("skill.md", "prompt")
			if err != nil {
				t.Fatal(err)
			}
			for _, flag := range []string{"--no-session", "--no-extensions", "--no-mcp"} {
				if !slices.Contains(cmd.Args, flag) {
					t.Fatalf("missing %s: %v", flag, cmd.Args)
				}
			}
			if slices.Contains(cmd.Args, "--print") == interactive {
				t.Fatalf("wrong Pi interface: %v", cmd.Args)
			}
			if interactive {
				at := slices.Index(cmd.Args, "--extension")
				expected := filepath.Join(resources, "agent-contracts", "pi-actor-ui.mjs")
				if at < 0 || cmd.Args[at+1] != expected {
					t.Fatalf("missing trusted lifecycle extension: %v", cmd.Args)
				}
				at = slices.Index(cmd.Args, "--tui-mode")
				if at < 0 || cmd.Args[at+1] != "regular" {
					t.Fatalf("planning transcript would disappear on UI exit: %v", cmd.Args)
				}
			}
		})
	}
}

func TestPiActorUIFailsClosedWithoutLifecycleExtension(t *testing.T) {
	root := t.TempDir()
	l := &LocalExecutor{Skills: filepath.Join(root, "skills"), Model: "fixture/model", Rex: &RexLocation{}}
	if _, err := l.piCommand("skill.md", "prompt"); err == nil {
		t.Fatal("missing UI lifecycle silently accepted")
	}
	if err := os.MkdirAll(filepath.Join(root, "agent-contracts"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "agent-contracts", "pi-actor-ui.mjs"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := l.piCommand("skill.md", "prompt"); err == nil {
		t.Fatal("non-file lifecycle accepted")
	}
}
