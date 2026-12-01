package workflow

func SubtaskDeliveryTemplate() Template {
	return Template{
		ID: "subtask-delivery", Version: 1, Profile: "delivery", IssueType: "Sub-task",
		Inputs: map[string]Contract{
			"workItem": {Type: "work-item", IssueType: "Sub-task"}, "sourceRevision": {Type: "source-revision"},
			"integrationTarget": {Type: "integration-target"}, "repairBudget": {Type: "budget"},
			"feedback": {Type: "list", Optional: true}, "previousCandidate": {Type: "source-revision", Optional: true},
		},
		Steps: []Step{
			{ID: "build", Kind: StepAgent, Inputs: Values{"workItem": Ref("inputs.workItem"), "sourceRevision": Ref("inputs.sourceRevision")}, Action: Action{Role: "builder"},
				Criteria: []string{"A clean committed candidate is submitted with required local checks.", "Submission is not independent acceptance."},
				Outputs:  map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}}, "criteria": {Type: "result", RequiredOn: []string{"pass"}}, "findings": {Type: "findings", RequiredOn: []string{"fail"}}}, OnFailure: "repair"},
			{ID: "unit-tests", Kind: StepCommand, Needs: []string{"build"}, Inputs: Values{"sourceRevision": Ref("steps.build.outputs.revision")}, Action: Action{Command: "task test"},
				Criteria: []string{"Unit tests pass against the submitted candidate."},
				Outputs:  map[string]Contract{"result": {Type: "result", RequiredOn: []string{"pass", "fail"}}, "findings": {Type: "findings", RequiredOn: []string{"fail"}}}, OnFailure: "repair"},
			{ID: "review", Kind: StepAgent, Needs: []string{"build"}, Inputs: Values{"workItem": Ref("inputs.workItem"), "sourceRevision": Ref("steps.build.outputs.revision"), "producerCriteria": Ref("steps.build.outputs.criteria")}, Action: Action{Role: "reviewer"},
				Criteria: []string{"Every required independent reviewer passes against the current candidate.", "Assigned acceptance criteria and producer requirements are assessed."},
				Outputs:  map[string]Contract{"findings": {Type: "findings", RequiredOn: []string{"fail"}}}, OnFailure: "repair"},
			{ID: "integration", Kind: StepCommand, Needs: []string{"unit-tests", "review"}, Inputs: Values{"sourceRevision": Ref("steps.build.outputs.revision"), "integrationTarget": Ref("inputs.integrationTarget")}, Action: Action{Command: "workflow-integrate"},
				Criteria: []string{"The reviewed candidate is integrated into the Story working source."}, Resources: []Resource{{Resource: Ref("inputs.integrationTarget"), Access: "exclusive"}},
				Outputs: map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}}, "findings": {Type: "findings", RequiredOn: []string{"fail"}}, "targetRevision": {Type: "source-revision"}}, OnFailure: "repair"},
		},
		Recovery:   map[string]Recovery{"repair": {RestartAt: "build", Budget: Ref("inputs.repairBudget"), OnExhausted: "block"}},
		Completion: Gate{Requires: []Requirement{{Step: "unit-tests", Outcome: "pass"}, {Step: "review", Outcome: "pass"}, {Step: "integration", Outcome: "pass"}}},
		Outputs:    map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}, Value: Ref("steps.integration.outputs.revision")}},
		Statuses:   StandardStatuses(), Transitions: []Transition{
			{From: StatusToDo, To: StatusInProgress, OnStart: true, Requires: []Requirement{}},
			{From: StatusInProgress, To: StatusDone, Requires: []Requirement{{Step: "integration", Outcome: "pass"}, {Step: "review", Outcome: "pass"}}},
			{From: StatusDone, To: StatusInProgress, OnStart: true, Requires: []Requirement{}},
		},
	}
}
