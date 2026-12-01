package workflow

import "fmt"

// Validate the current consumption tree, not only the caller's own scope.
// Historical runs no longer referenced by a current step are not gate evidence.
func currentTree(d *database, r Run, path map[string]bool) error {
	if path[r.RunID] {
		return fmt.Errorf("cyclic run consumption")
	}
	path[r.RunID] = true
	defer delete(path, r.RunID)
	if err := currentInputs(d, r); err != nil {
		return fmt.Errorf("run %s: %w", r.RunID, err)
	}
	t := d.Templates[r.Template.String()].Template
	if (t.Role == "reviewer" || t.Role == "acceptance") && r.State == "completed" && r.Outcome == "pass" {
		if err := ValidateValues(map[string]Contract{"sourceRevision": {Type: "source-revision"}}, r.Inputs, "input"); err != nil {
			return fmt.Errorf("review has no valid bound source: %w", err)
		}
		assessed := false
		for _, step := range t.Steps {
			result := r.Steps[step.ID]
			if step.Kind == "agent" && step.Action.Skill != "" && result.State == "completed" && result.Outcome == "pass" && len(result.Executions) > 0 {
				assessed = true
			}
		}
		if !assessed {
			return fmt.Errorf("review has no independently executed assessment")
		}
	}
	var children []string
	for _, ids := range r.Children {
		children = append(children, ids...)
	}
	for _, step := range d.Templates[r.Template.String()].Template.Steps {
		result := r.Steps[step.ID]
		if step.Action.Role == "" && result.State == "completed" {
			if err := leafBindings(d, r, result.Inputs); err != nil {
				return err
			}
		}
		children = append(children, result.Runs...)
	}
	for _, id := range children {
		child, ok := d.Runs[id]
		if !ok {
			return fmt.Errorf("missing consumed child run %s", id)
		}
		if err := currentTree(d, child, path); err != nil {
			return err
		}
	}
	return nil
}
func leafBindings(d *database, r Run, input Values) error {
	if expected := r.Inputs["workItem"]; expected != nil && scopeHash(asValues(expected)) != scopeHash(asValues(input["workItem"])) {
		return fmt.Errorf("leaf cannot replace bound work-item scope/acceptance criteria")
	}
	t := d.Templates[r.Template.String()].Template
	if t.Role == "reviewer" || t.Role == "acceptance" {
		contracts := map[string]Contract{"sourceRevision": {Type: "source-revision"}}
		for _, values := range []Values{r.Inputs, input} {
			if err := ValidateValues(contracts, values, "input"); err != nil {
				return fmt.Errorf("assessment requires a bound source: %w", err)
			}
		}
	}
	if t.Profile == "agent" && t.Role != "builder" && r.Inputs["sourceRevision"] != nil && revisionIdentity(input["sourceRevision"]) != revisionIdentity(r.Inputs["sourceRevision"]) {
		return fmt.Errorf("assessment leaf cannot replace bound source revision")
	}
	return nil
}
func childProblem(d *database, r Run) string {
	for _, ids := range r.Children {
		for _, id := range ids {
			child, ok := d.Runs[id]
			if !ok {
				return "missing child run " + id
			}
			if err := currentTree(d, child, map[string]bool{}); err != nil {
				return err.Error()
			}
			if child.State == "blocked" || child.State == "failed" || child.State == "cancelled" || child.Outcome == "fail" {
				return fmt.Sprintf("child %s cannot proceed: %s %s", id, child.State, child.Reason)
			}
		}
	}
	return ""
}
func delivered(d *database, w WorkItem) bool {
	if category(d, w) != "Done" {
		return false
	}
	if w.IssueType == "Epic" {
		return true
	}
	observed := false
	for _, run := range d.Runs {
		key, _ := asValues(run.Inputs["workItem"])["key"].(string)
		if key != w.Key || d.Templates[run.Template.String()].Template.Profile != "delivery" {
			continue
		}
		observed = true
		if run.State == "completed" && run.Outcome == "pass" && currentTree(d, run, map[string]bool{}) == nil {
			return true
		}
	}
	// An operator may import already-delivered external work. Agents cannot import
	// work items or forge status transitions through their restricted interface.
	return !observed
}
func executionDescends(d *database, id, ancestor string) bool {
	seen := map[string]bool{}
	for id != "" {
		if id == ancestor {
			return true
		}
		if seen[id] {
			return false
		}
		seen[id] = true
		current, ok := d.Executions[id]
		if !ok {
			return false
		}
		id = current.SupervisorExecutionID
	}
	return false
}
