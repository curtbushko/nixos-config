package workflow

import (
	"strings"
	"testing"
)

func TestEnclosingRepairPreflightsNestedDependencyBindings(t *testing.T) {
	d := fresh()
	leaf := Template{ID: "leaf", Version: 1}
	inner := Template{ID: "inner", Version: 1, Children: []Child{{ID: "first"}, {ID: "dependent", Needs: []string{"children.first"}, Inputs: Values{"payload": Ref("children.first.outputs")}}}}
	d.Templates[leaf.Ref().String()] = installed{Template: leaf}
	d.Templates[inner.Ref().String()] = installed{Template: inner}
	d.Runs["first"] = Run{RunID: "first", ParentRunID: "inner", Template: leaf.Ref(), Inputs: Values{}, Steps: map[string]Result{}}
	d.Runs["dependent"] = Run{RunID: "dependent", ParentRunID: "inner", Template: leaf.Ref(), Inputs: Values{"payload": "old producer"}, Steps: map[string]Result{}}
	d.Runs["inner"] = Run{RunID: "inner", ParentRunID: "outer", Template: inner.Ref(), Inputs: Values{}, Steps: map[string]Result{}, Children: map[string][]string{"first": {"first"}, "dependent": {"dependent"}}}
	parent := Run{RunID: "outer", Children: map[string][]string{"all": {"inner"}}, Inputs: Values{}}
	before := digest(d)
	err := resetGroup(&d, &parent, "all")
	if err == nil || !strings.Contains(err.Error(), "replan") {
		t.Fatalf("nested stale bindings were reset as valid: %v", err)
	}
	if digest(d) != before {
		t.Fatal("failed recursive preflight partially reset a child")
	}
}
