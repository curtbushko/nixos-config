package workflow

import (
	"encoding/json"
	"strings"
	"testing"
)

func sampleItems() map[string]WorkItem {
	return map[string]WorkItem{
		"APP-1":  {Key: "APP-1", IssueType: "Epic", Summary: "Human goal", Status: "To Do"},
		"APP-10": {Key: "APP-10", IssueType: "Story", Parent: "APP-1", Summary: "Deliver outcome", Status: "To Do", AcceptanceCriteria: []Criterion{{ID: "AC-1", Description: "Observable outcome"}}},
		"APP-11": {Key: "APP-11", IssueType: "Sub-task", Parent: "APP-10", Summary: "Implementation", Status: "To Do"},
		"APP-12": {Key: "APP-12", IssueType: "Sub-task", Parent: "APP-10", Summary: "Consumer", Status: "To Do", IssueLinks: []Link{{Type: "is blocked by", Key: "APP-11"}}},
	}
}
func TestWorkItems(t *testing.T) {
	if err := ValidateItems(sampleItems()); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(map[string]WorkItem){
		"wrong parent": func(m map[string]WorkItem) { v := m["APP-11"]; v.Parent = "APP-1"; m[v.Key] = v },
		"unknown blocker": func(m map[string]WorkItem) {
			v := m["APP-10"]
			v.IssueLinks = []Link{{Type: "blocks", Key: "MISSING"}}
			m[v.Key] = v
		},
		"blocking cycle": func(m map[string]WorkItem) {
			v := m["APP-11"]
			v.IssueLinks = []Link{{Type: "is blocked by", Key: "APP-12"}}
			m[v.Key] = v
		},
		"duplicate acceptance": func(m map[string]WorkItem) {
			v := m["APP-10"]
			v.AcceptanceCriteria = append(v.AcceptanceCriteria, v.AcceptanceCriteria[0])
			m[v.Key] = v
		},
		"unsafe key":         func(m map[string]WorkItem) { v := m["APP-10"]; v.Key = "../escape"; m["APP-10"] = v },
		"invalid issue type": func(m map[string]WorkItem) { v := m["APP-10"]; v.IssueType = "Task"; m[v.Key] = v },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			m := sampleItems()
			change(m)
			if ValidateItems(m) == nil {
				t.Fatal("accepted invalid work items")
			}
		})
	}
	m := sampleItems()
	v := m["APP-11"]
	v.IssueLinks = []Link{{Type: "relates to", Key: "APP-12"}}
	m[v.Key] = v
	if err := ValidateItems(m); err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(m["APP-10"])
	for _, field := range []string{"runID", "executionID", "recordRef", "state", "node"} {
		if strings.Contains(string(data), `"`+field+`"`) {
			t.Fatalf("runtime field %s leaked into issue", field)
		}
	}
}
func sampleTemplate() Template {
	return Template{ID: "delivery", Version: 1, Profile: "delivery", IssueType: "Sub-task", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Sub-task"}, "sourceRevision": {Type: "source-revision"}}, Steps: []Step{
		{ID: "build", Kind: "agent", Action: Action{Role: "builder"}, Inputs: Values{"workItem": Ref("inputs.workItem"), "sourceRevision": Ref("inputs.sourceRevision")}, Outputs: map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}}}},
		{ID: "review", Kind: "agent", Needs: []string{"build"}, Action: Action{Role: "reviewer"}, Inputs: Values{"workItem": Ref("inputs.workItem"), "sourceRevision": Ref("steps.build.outputs.revision")}},
	}, Completion: Gate{Requires: []Requirement{{Step: "review", Outcome: "pass"}}}}
}
func TestTemplateContracts(t *testing.T) {
	if err := ValidateTemplate(sampleTemplate()); err != nil {
		t.Fatal(err)
	}
	tests := map[string]func(*Template){
		"unknown kind":          func(v *Template) { v.Steps[0].Kind = "workflow" },
		"cycle":                 func(v *Template) { v.Steps[0].Needs = []string{"review"} },
		"unknown prerequisite":  func(v *Template) { v.Steps[1].Needs = []string{"missing"} },
		"unsequenced reference": func(v *Template) { v.Steps[1].Needs = nil },
		"unknown reference":     func(v *Template) { v.Steps[1].Inputs["sourceRevision"] = Ref("steps.build.outputs.missing") },
		"no external review": func(v *Template) {
			v.Steps = v.Steps[:1]
			v.Completion.Requires = []Requirement{{Step: "build", Outcome: "pass"}}
		},
		"placement outside runtime": func(v *Template) { v.Steps[0].Action.Placement = &Placement{Node: "node02"} },
		"unknown recovery":          func(v *Template) { v.Steps[1].OnFailure = "missing" },
		"unbounded recovery": func(v *Template) {
			v.Steps[1].OnFailure = "repair"
			v.Recovery = map[string]Recovery{"repair": {RestartAt: "build", OnExhausted: "block"}}
		},
		"unknown output type": func(v *Template) { v.Inputs["sourceRevision"] = Contract{Type: "expression"} },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			v := sampleTemplate()
			change(&v)
			if ValidateTemplate(v) == nil {
				t.Fatal("accepted invalid template")
			}
		})
	}
}
func TestResolveAndOutputs(t *testing.T) {
	scope := Values{"inputs": Values{"literal": "inputs.workItem", "workItem": "APP-11"}, "steps": Values{"build": Values{"outputs": Values{"revision": "abc"}}}}
	got, err := Resolve(Values{"literal": "inputs.workItem", "bound": Ref("inputs.workItem")}, scope)
	if err != nil {
		t.Fatal(err)
	}
	m := got.(Values)
	if m["literal"] != "inputs.workItem" || m["bound"] != "APP-11" {
		t.Fatal(m)
	}
	if _, err := Resolve(Ref("inputs.absent"), scope); err == nil {
		t.Fatal("resolved nonexistent reference")
	}
	contract := map[string]Contract{"findings": {Type: "findings", RequiredOn: []string{"fail"}}}
	if ValidateValues(contract, Values{}, "fail") == nil {
		t.Fatal("rejection without findings accepted")
	}
	if err := ValidateValues(contract, Values{"findings": []any{"missing cancellation"}}, "fail"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateValues(contract, Values{}, "pass"); err != nil {
		t.Fatal(err)
	}
}
