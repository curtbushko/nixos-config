package workflow

func StoryDeliveryTemplate() Template {
	return Template{
		ID: "story-delivery", Version: 1, Profile: "delivery", IssueType: "Story",
		Inputs: map[string]Contract{
			"workItem": {Type: "work-item", IssueType: "Story"}, "subtasks": {Type: "list"}, "sourceRevision": {Type: "source-revision"},
			"integrationTarget": {Type: "integration-target"}, "repairBudget": {Type: "budget"},
		},
		Children: []Child{{ID: "subtasks", ForEach: Ref("inputs.subtasks"), Template: TemplateRef{ID: "subtask-delivery", Version: 1}}},
		Steps: []Step{
			{ID: "snapshot", Kind: StepCommand, Needs: []string{"children.subtasks"}, Inputs: Values{"integrationTarget": Ref("inputs.integrationTarget")}, Action: Action{Command: "workflow-snapshot"},
				Resources: []Resource{{Resource: Ref("inputs.integrationTarget"), Access: "exclusive"}}, Criteria: []string{"Capture the integrated Story revision for combined verification."},
				Outputs: map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}}}, OnFailure: "repair"},
			{ID: "combined-checks", Kind: StepCommand, Needs: []string{"snapshot"}, Inputs: Values{"sourceRevision": Ref("steps.snapshot.outputs.revision")}, Action: Action{Command: "task test:integration"},
				Criteria: []string{"The combined Story passes its required integration checks."},
				Outputs:  map[string]Contract{"result": {Type: "result", RequiredOn: []string{"pass", "fail"}}, "findings": {Type: "findings", RequiredOn: []string{"fail"}}}, OnFailure: "repair"},
			{ID: "acceptance", Kind: StepAgent, Needs: []string{"combined-checks"}, Inputs: Values{"workItem": Ref("inputs.workItem"), "sourceRevision": Ref("steps.snapshot.outputs.revision")}, Action: Action{Role: "acceptance"},
				Criteria: []string{"Every Story acceptance criterion has a current independent assessment and evidence.", "No required outcome is unmet or unverified."},
				Outputs:  map[string]Contract{"assessment": {Type: "assessment", RequiredOn: []string{"pass"}}, "findings": {Type: "findings", RequiredOn: []string{"fail"}}}, OnFailure: "repair"},
		},
		Recovery:   map[string]Recovery{"repair": {RestartAt: "children.subtasks", Budget: Ref("inputs.repairBudget"), OnExhausted: "block"}},
		Completion: Gate{Requires: []Requirement{{Step: "children.subtasks", Outcome: "pass"}, {Step: "combined-checks", Outcome: "pass"}, {Step: "acceptance", Outcome: "pass"}}},
		Outputs: map[string]Contract{
			"revision":        {Type: "source-revision", RequiredOn: []string{"pass"}, Value: Ref("steps.snapshot.outputs.revision")},
			"delivery-result": {Type: "result", RequiredOn: []string{"pass"}, Value: Values{"workItem": Ref("inputs.workItem"), "revision": Ref("steps.snapshot.outputs.revision")}},
		},
		Statuses: StandardStatuses(), Transitions: []Transition{
			{From: StatusToDo, To: StatusInProgress, OnStart: true, Requires: []Requirement{}},
			{From: StatusInProgress, To: StatusDone, Requires: []Requirement{{Step: "children.subtasks", Outcome: "pass"}, {Step: "combined-checks", Outcome: "pass"}, {Step: "acceptance", Outcome: "pass"}}},
		},
	}
}
