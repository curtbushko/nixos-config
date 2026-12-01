package workflow

// BuiltinTemplates returns fresh typed definitions. Installing them still pins
// immutable snapshots; changing their meaning requires a new template version.
func BuiltinTemplates() []Template {
	return []Template{RuntimeDispatchTemplate(), EpicDeliveryTemplate(), StoryDeliveryTemplate(), SubtaskDeliveryTemplate(), StoryAcceptanceTemplate()}
}

func RuntimeDispatchTemplate() Template {
	return Template{
		ID: "runtime-dispatch", Version: 1, Profile: "runtime",
		Inputs: map[string]Contract{
			"story": {Type: "work-item", IssueType: "Story"}, "targetNode": {Type: "node"}, "subtasks": {Type: "list"},
			"sourceRevision": {Type: "source-revision"}, "integrationTarget": {Type: "integration-target"}, "repairBudget": {Type: "budget"},
		},
		Steps: []Step{{
			ID: "deliver-story", Kind: StepAgent, Inputs: Values{"workItem": Ref("inputs.story")},
			Action:   Action{Role: "director", Placement: &Placement{Node: Ref("inputs.targetNode")}},
			Criteria: []string{"The assigned Director finishes the pinned Story delivery workflow successfully.", "Process launch or exit alone does not establish delivery."},
			Outputs:  map[string]Contract{"delivery-result": {Type: "result", RequiredOn: []string{"pass"}}},
		}},
		Completion: Gate{Requires: []Requirement{{Step: "deliver-story", Outcome: "pass"}}},
		Outputs:    map[string]Contract{"delivery-result": {Type: "result", RequiredOn: []string{"pass"}, Value: Ref("steps.deliver-story.outputs.delivery-result")}},
	}
}

func EpicDeliveryTemplate() Template {
	return Template{ID: "epic-delivery", Version: 1, Profile: "delivery", IssueType: "Epic",
		Inputs:     map[string]Contract{"workItem": {Type: "work-item", IssueType: "Epic"}},
		Completion: Gate{Requires: []Requirement{}}, Statuses: StandardStatuses(),
	}
}

func StoryAcceptanceTemplate() Template {
	return Template{ID: "story-acceptance", Version: 1, Profile: "agent", Role: "acceptance",
		Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "sourceRevision": {Type: "source-revision"}},
		Steps: []Step{{ID: "assess", Kind: StepAgent, Action: Action{Skill: "product-manager"},
			Criteria: []string{"Independently assess each accepted Story scenario against the integrated revision.", "Return assessment keyed by acceptance-criterion ID, with outcome and evidence.", "Do not treat code approval or source inspection as proof of unexecuted scenarios."},
			Outputs:  map[string]Contract{"assessment": {Type: "assessment", RequiredOn: []string{"pass"}}, "findings": {Type: "findings", RequiredOn: []string{"fail"}}},
		}},
		Completion: Gate{Requires: []Requirement{{Step: "assess", Outcome: "pass"}}},
		Outputs: map[string]Contract{
			"assessment": {Type: "assessment", RequiredOn: []string{"pass"}, Value: Ref("steps.assess.outputs.assessment")},
			"findings":   {Type: "findings", RequiredOn: []string{"fail"}, Value: Ref("steps.assess.outputs.findings")},
		},
	}
}
