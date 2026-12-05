package workflow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// Dispatch and finalization must fence the same checkout, including aliases.
func checkoutResource(ctx context.Context, repository string) (Resource, error) {
	canonical, err := canonicalCheckout(ctx, repository)
	if err != nil {
		return Resource{}, err
	}
	return Resource{Resource: "story-checkout:" + canonical, Access: "exclusive"}, nil
}

// Every live target observation must fence both declared target access and the
// same canonical checkout used by source-only leaves, regardless of branch.
func targetResources(ctx context.Context, target Target) ([]Resource, error) {
	checkout, err := checkoutResource(ctx, target.Repository)
	if err != nil {
		return nil, err
	}
	return []Resource{{Resource: encode(target), Access: "exclusive"}, checkout}, nil
}

// Admission must not launch a Git probe before its checkout fence exists.
// Require a root metadata marker using only filesystem operations; cleanRevision
// verifies Git's actual root after admission, before any agent or command runs.
func canonicalCheckout(ctx context.Context, repository string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	canonical, err := filepath.EvalSymlinks(repository)
	if err != nil {
		return "", err
	}
	marker, err := os.Stat(filepath.Join(canonical, ".git"))
	if !filepath.IsAbs(canonical) || err != nil || (!marker.IsDir() && !marker.Mode().IsRegular()) {
		return "", fmt.Errorf("prepared Story checkout must be the Git worktree root with a .git marker")
	}
	return canonical, nil
}

// The integration target is the prepared, human-selected Story checkout. Actor
// identity does not select a new copy of its source. Replacements reuse this path.
func (l *LocalExecutor) storyCheckout(ctx context.Context, task Task, source Revision) (string, error) {
	workspace, err := canonicalCheckout(ctx, source.Repository)
	if err != nil {
		return "", err
	}
	d, err := l.Engine.read()
	if err != nil {
		return "", err
	}
	run, known := d.Runs[task.RunID]
	expected := source.Repository
	for known {
		if target, exists := run.Inputs["integrationTarget"]; exists {
			var binding Target
			if err := convert(target, &binding); err != nil {
				return "", err
			}
			expected = binding.Repository
			break
		}
		if value, exists := run.Inputs["sourceRevision"]; exists {
			var binding Revision
			if err := convert(value, &binding); err != nil {
				return "", err
			}
			expected = binding.Repository
		}
		run, known = d.Runs[run.ParentRunID]
	}
	canonical, err := canonicalCheckout(ctx, expected)
	if err != nil {
		return "", err
	}
	if workspace != canonical {
		return "", fmt.Errorf("source repository differs from the prepared Story checkout")
	}
	return workspace, nil
}
