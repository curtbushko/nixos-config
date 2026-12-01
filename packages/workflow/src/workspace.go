package workflow

import (
	"fmt"
	"path/filepath"
)

// The integration target is the prepared, human-selected Story checkout. Actor
// identity does not select a new copy of its source. Replacements reuse this path.
func (l *LocalExecutor) storyCheckout(task Task, source Revision) (string, error) {
	workspace, err := filepath.EvalSymlinks(source.Repository)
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
	canonical, err := filepath.EvalSymlinks(expected)
	if err != nil {
		return "", err
	}
	if workspace != canonical {
		return "", fmt.Errorf("source repository differs from the prepared Story checkout")
	}
	return workspace, nil
}
