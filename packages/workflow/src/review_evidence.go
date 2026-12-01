package workflow

import "fmt"

// ReviewEvidence separates a producer's assertions from engine-run check results.
// Neither is a peer review or automatic approval of the candidate.
type ReviewEvidence struct {
	SourceRevision Revision        `json:"sourceRevision"`
	ProducerClaims []ProducerClaim `json:"producerClaims,omitempty"`
	Checks         []ReviewCheck   `json:"checks,omitempty"`
}

type ProducerClaim struct {
	RunID    string   `json:"runID"`
	StepID   string   `json:"stepID"`
	Outcome  Outcome  `json:"outcome"`
	Evidence []string `json:"evidence"`
}

// reviewEvidenceFor reads only the current producer consumption tree, never peer
// reviews or historical attempts. It is engine-owned assignment context, not a
// template input that a binding or agent can replace.
func reviewEvidenceFor(d *database, reviewer Run, inputs Values) (*ReviewEvidence, error) {
	parent, ok := d.Runs[reviewer.ParentRunID]
	if !ok {
		return nil, nil
	}
	var source Revision
	if err := convert(inputs["sourceRevision"], &source); err != nil {
		return nil, err
	}
	candidate := revisionIdentity(inputs["sourceRevision"])
	if candidate == "" {
		return nil, fmt.Errorf("review evidence requires a bound candidate")
	}
	context := &ReviewEvidence{SourceRevision: source}
	for _, step := range d.Templates[parent.Template.String()].Template.Steps {
		result := parent.Steps[step.ID]
		if step.Action.Role == "builder" && result.State == "completed" && result.Outcome == "pass" && revisionIdentity(result.Outputs["revision"]) == candidate {
			for _, id := range result.Runs {
				producer, ok := d.Runs[id]
				if !ok || producer.State != "completed" || producer.Outcome != "pass" || revisionIdentity(producer.Outputs["revision"]) != candidate {
					return nil, fmt.Errorf("review evidence producer is missing or not bound to current candidate")
				}
				if err := currentTree(d, producer, map[string]bool{}); err != nil {
					return nil, err
				}
				for _, procedure := range d.Templates[producer.Template.String()].Template.Steps {
					observed := producer.Steps[procedure.ID]
					if procedure.Kind == "agent" && observed.State == "completed" && observed.Outcome == "pass" && len(observed.Executions) > 0 && len(observed.Evidence) > 0 {
						context.ProducerClaims = append(context.ProducerClaims, ProducerClaim{RunID: producer.RunID, StepID: procedure.ID, Outcome: observed.Outcome, Evidence: append([]string(nil), observed.Evidence...)})
					}
					appendReviewCheck(context, producer.RunID, procedure, observed, candidate)
				}
			}
		}
		appendReviewCheck(context, parent.RunID, step, result, candidate)
	}
	return context, nil
}

func appendReviewCheck(context *ReviewEvidence, runID string, step Step, result Result, candidate string) {
	if step.Kind != "command" || result.State != "completed" || len(result.Executions) == 0 || revisionIdentity(result.Inputs["sourceRevision"]) != candidate {
		return
	}
	var source Revision
	if convert(result.Inputs["sourceRevision"], &source) != nil {
		return
	}
	var commandResult struct {
		ExitCode *int `json:"exitCode"`
	}
	_ = convert(result.Outputs["result"], &commandResult)
	context.Checks = append(context.Checks, ReviewCheck{RunID: runID, StepID: step.ID, Command: step.Action.Command, SourceRevision: source, Outcome: result.Outcome, ExitCode: commandResult.ExitCode, Evidence: append([]string(nil), result.Evidence...)})
}

type ReviewCheck struct {
	RunID          string   `json:"runID"`
	StepID         string   `json:"stepID"`
	Command        string   `json:"command"`
	SourceRevision Revision `json:"sourceRevision"`
	Outcome        Outcome  `json:"outcome"`
	ExitCode       *int     `json:"exitCode,omitempty"`
	Evidence       []string `json:"evidence,omitempty"`
}
