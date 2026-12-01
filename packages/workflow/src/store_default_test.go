package workflow

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIDefaultStoreIsRepositoryRootWorkflow(t *testing.T) {
	for _, nested := range []bool{false, true} {
		t.Run(map[bool]string{false: "root", true: "subdirectory"}[nested], func(t *testing.T) {
			repo, _ := repository(t)
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
			t.Setenv("WORKFLOW_STORE", "")
			t.Setenv("WORKFLOW_EXECUTION_ID", "")
			cwd := repo
			if nested {
				cwd = filepath.Join(repo, "packages", "hello")
				if err := os.MkdirAll(cwd, 0700); err != nil {
					t.Fatal(err)
				}
			}
			t.Chdir(cwd)
			document := filepath.Join(t.TempDir(), "epic.yaml")
			if err := os.WriteFile(document, []byte("key: DEMO-1\nissuetype: Epic\nsummary: Demo\nstatus: To Do\n"), 0600); err != nil {
				t.Fatal(err)
			}
			var out, errout bytes.Buffer
			if code := Main(context.Background(), []string{"item", "put", document}, nil, &out, &errout); code != 0 {
				t.Fatal(errout.String())
			}
			if _, err := os.Stat(filepath.Join(repo, ".workflow", "engine.json")); err != nil {
				t.Fatalf("repository-local state missing: %v", err)
			}
			for _, outside := range []string{filepath.Join(home, "state", "workflow"), filepath.Join(home, ".local", "state", "workflow")} {
				if _, err := os.Stat(outside); !os.IsNotExist(err) {
					t.Fatalf("CLI used global store %s", outside)
				}
			}
			if nested {
				if _, err := os.Stat(filepath.Join(cwd, ".workflow")); !os.IsNotExist(err) {
					t.Fatal("CLI created a separate nested store")
				}
			}
		})
	}
}
func TestCLIStoreOverridesWorkOutsideGit(t *testing.T) {
	for _, flagOverride := range []bool{false, true} {
		t.Run(map[bool]string{false: "environment", true: "flag-precedence"}[flagOverride], func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("WORKFLOW_EXECUTION_ID", "")
			base := t.TempDir()
			environment := filepath.Join(base, "environment")
			explicit := filepath.Join(base, "explicit")
			t.Setenv("WORKFLOW_STORE", environment)
			args := []string{"template", "list"}
			expected := environment
			if flagOverride {
				args = append([]string{"--store", explicit}, args...)
				expected = explicit
			}
			var out, errout bytes.Buffer
			if code := Main(context.Background(), args, nil, &out, &errout); code != 0 {
				t.Fatal(errout.String())
			}
			if _, err := os.Stat(expected); err != nil {
				t.Fatal(err)
			}
			if flagOverride {
				if _, err := os.Stat(environment); !os.IsNotExist(err) {
					t.Fatal("flag override still opened environment store")
				}
			}
		})
	}
}
func TestCLINoImplicitGlobalStoreOutsideGit(t *testing.T) {
	t.Chdir(t.TempDir())
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("WORKFLOW_STORE", "")
	t.Setenv("WORKFLOW_EXECUTION_ID", "")
	var out, errout bytes.Buffer
	code := Main(context.Background(), []string{"template", "list"}, nil, &out, &errout)
	if code == 0 || !strings.Contains(errout.String(), "Git repository") {
		t.Fatalf("outside-repository request silently selected a store: code=%d %s", code, errout.String())
	}
	if _, err := os.Stat(filepath.Join(home, "state")); !os.IsNotExist(err) {
		t.Fatal("failed discovery created global state")
	}
}
