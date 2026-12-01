package workflow

import "fmt"

func descends(d *database, runID, ancestor string) bool {
	for runID != "" {
		if runID == ancestor {
			return true
		}
		r, ok := d.Runs[runID]
		if !ok {
			return false
		}
		runID = r.ParentRunID
	}
	return false
}
func preflightGroupReset(d *database, parent Run, group string) error {
	for _, g := range d.Templates[parent.Template.String()].Template.Children {
		if g.ID == group && len(parent.Children[group]) > 0 && len(g.Inputs) > 0 {
			return fmt.Errorf("mapped child group %s requires explicit replan/new run", group)
		}
	}
	for _, id := range parent.Children[group] {
		child, ok := d.Runs[id]
		if !ok {
			return fmt.Errorf("missing child run")
		}
		t := d.Templates[child.Template.String()].Template
		for _, x := range d.Executions {
			if descends(d, x.RunID, id) && x.ProcessState != "exited" {
				return fmt.Errorf("child repair has active/uncertain executions; no automatic takeover")
			}
		}
		for _, g := range t.Children {
			if len(child.Children[g.ID]) > 0 && (len(g.Needs) > 0 || len(g.Inputs) > 0) {
				return fmt.Errorf("nested dependent child group %s requires explicit replan/new run", g.ID)
			}
			if err := preflightGroupReset(d, child, g.ID); err != nil {
				return err
			}
		}
	}
	return nil
}
func resetGroup(d *database, parent *Run, group string) error {
	if err := preflightGroupReset(d, *parent, group); err != nil {
		return err
	}
	return applyGroupReset(d, parent, group)
}
func applyGroupReset(d *database, parent *Run, group string) error {
	source := parent.Inputs["sourceRevision"]
	for _, step := range d.Templates[parent.Template.String()].Template.Steps {
		result := parent.Steps[step.ID]
		if step.Action.Command == "workflow-snapshot" && result.State == "completed" && result.Outcome == "pass" && result.Outputs["revision"] != nil {
			source = result.Outputs["revision"]
		}
	}
	for _, childID := range parent.Children[group] {
		for _, execution := range d.Executions {
			if descends(d, execution.RunID, childID) && execution.ProcessState != "exited" {
				return fmt.Errorf("child repair has active/uncertain executions; no automatic takeover")
			}
		}
	}
	for _, childID := range parent.Children[group] {
		child := d.Runs[childID]
		t := d.Templates[child.Template.String()].Template
		child.State = "pending"
		child.Outcome = ""
		child.Outputs = nil
		child.Reason = ""
		if findings, ok := parent.Inputs["feedback"]; ok {
			child.Inputs["feedback"] = findings
		}
		for _, step := range t.Steps {
			if step.Action.Role == "builder" {
				if revision := child.Steps[step.ID].Outputs["revision"]; revision != nil {
					child.Inputs["previousCandidate"] = revision
				}
			}
		}
		if source != nil {
			child.Inputs["sourceRevision"] = source
		}
		for _, step := range t.Steps {
			child.Steps[step.ID] = Result{State: "pending"}
		}
		for _, nested := range t.Children {
			if err := applyGroupReset(d, &child, nested.ID); err != nil {
				return err
			}
		}
		d.Runs[childID] = child
	}
	return nil
}
