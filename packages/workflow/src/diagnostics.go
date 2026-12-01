package workflow

import "context"

// A current actor can report why its own run stopped even after a semantic scope
// change revokes delivery authority. This never accepts outputs or changes issues.
func (e *Engine) blockOwned(ctx context.Context, runID, id, token, reason string) error {
	return e.tx(context.WithoutCancel(ctx), func(d *database) error {
		x, ok := d.Executions[id]
		if !ok || token == "" || x.Token != token || x.State != "in-progress" {
			return nil
		}
		r, ok := d.Runs[runID]
		if !ok || (r.State != "pending" && r.State != "in-progress") {
			return nil
		}
		allowed := false
		switch x.Actor {
		case "runtime":
			allowed = x.RunID == runID && d.Templates[r.Template.String()].Template.Profile == "runtime"
		case "director":
			template := d.Templates[r.Template.String()].Template
			allowed = d.Claims[r.StoryKey].ExecutionID == x.ExecutionID && r.StoryKey == d.Runs[x.RunID].StoryKey && (template.Profile == "delivery" || (template.Profile == "agent" && template.Role == "director" && x.RunID == runID))
		case "sub-agent":
			template := d.Templates[r.Template.String()].Template
			allowed = x.RunID == runID && template.Profile == "agent" && template.Role == x.Role && executionDescends(d, x.ExecutionID, d.Claims[r.StoryKey].ExecutionID)
		}
		if !allowed {
			return nil
		}
		d.Runs[runID] = blockedRun(r, reason)
		return nil
	})
}
func blockedRun(r Run, reason string) Run {
	r.State = "blocked"
	r.Outcome = "unverified"
	r.Reason = reason
	r.Outputs = nil
	for id, result := range r.Steps {
		if result.State == "in-progress" {
			result.State = "blocked"
			result.Outcome = "unverified"
			result.Reason = reason
			result.Outputs = nil
			r.Steps[id] = result
		}
	}
	return r
}
func (e *Engine) waiting(ctx context.Context, runID, stepID, reason string) error {
	return e.tx(ctx, func(d *database) error {
		r := d.Runs[runID]
		result := r.Steps[stepID]
		if result.State == "pending" {
			result.Reason = reason
			r.Steps[stepID] = result
			d.Runs[runID] = r
		}
		return nil
	})
}
