package workflow

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

type CreateRequest struct {
	RunID         string              `json:"runID"`
	ParentRunID   string              `json:"parentRunID,omitempty"`
	Template      TemplateRef         `json:"template"`
	Inputs        Values              `json:"inputs"`
	Bindings      Bindings            `json:"bindings,omitempty"`
	ChildBindings map[string]Bindings `json:"childBindings,omitempty"`
}

func materialize(d *database, contracts map[string]Contract, inputs Values) (Values, error) {
	result := Values{}
	for k, v := range inputs {
		result[k] = v
	}
	for name, c := range contracts {
		if c.Type == "integration-target" && result[name] != nil {
			var target Target
			if err := convert(result[name], &target); err != nil {
				return nil, err
			}
			absolute, err := filepath.Abs(target.Repository)
			if err != nil {
				return nil, err
			}
			target.Repository = absolute
			if canonical, err := filepath.EvalSymlinks(target.Repository); err == nil {
				target.Repository = canonical
			}
			result[name] = encode(target)
		}
		if name == "subtasks" && c.Type == "list" && result[name] != nil {
			list, ok := result[name].([]any)
			if !ok {
				if stringsList, isStrings := result[name].([]string); isStrings {
					for _, key := range stringsList {
						list = append(list, key)
					}
					ok = true
				}
			}
			if !ok {
				return nil, fmt.Errorf("subtasks requires a list")
			}
			var snapshots []any
			for _, entry := range list {
				key := groupKey(entry)
				w, exists := d.Items[key]
				if !exists {
					return nil, fmt.Errorf("unknown Sub-task %s", key)
				}
				if snapshot, isMap := object(entry); isMap && snapshot["issuetype"] != nil && scopeHash(snapshot) != scopeHash(encode(w)) {
					return nil, fmt.Errorf("Sub-task scope changed before preparation")
				}
				snapshots = append(snapshots, encode(w))
			}
			if snapshots == nil {
				snapshots = []any{}
			}
			result[name] = snapshots
		}
		if c.Type == "work-item" {
			if key, ok := result[name].(string); ok {
				w, exists := d.Items[key]
				if !exists {
					return nil, fmt.Errorf("unknown work item %s", key)
				}
				result[name] = encode(w)
			}
		}
	}
	if err := ValidateValues(contracts, result, "input"); err != nil {
		return nil, err
	}
	return result, nil
}
func storyOf(d *database, inputs Values) string {
	for _, name := range []string{"workItem", "story"} {
		if m, ok := object(inputs[name]); ok {
			key, _ := m["key"].(string)
			w, ok := d.Items[key]
			if ok {
				if w.IssueType == "Story" {
					return key
				}
				if w.IssueType == "Sub-task" {
					return w.Parent
				}
			}
		}
	}
	return ""
}
func (e *Engine) Create(ctx context.Context, req CreateRequest) (Run, error) {
	var r Run
	err := e.tx(ctx, func(d *database) error { var err error; r, err = create(d, req); return err })
	return r, err
}
func create(d *database, req CreateRequest) (Run, error) {
	if req.RunID == "" {
		req.RunID = newID("run-")
	}
	if !validID(req.RunID) {
		return Run{}, fmt.Errorf("invalid runID")
	}
	if _, exists := d.Runs[req.RunID]; exists {
		return Run{}, fmt.Errorf("run already exists")
	}
	inst, ok := d.Templates[req.Template.String()]
	if !ok {
		return Run{}, fmt.Errorf("unknown pinned template %s", req.Template.String())
	}
	if req.ParentRunID != "" {
		if _, ok := d.Runs[req.ParentRunID]; !ok {
			return Run{}, fmt.Errorf("unknown parent run")
		}
	}
	inputs, err := materialize(d, inst.Template.Inputs, req.Inputs)
	if err != nil {
		return Run{}, err
	}
	if inst.Template.Profile == "delivery" && asValues(inputs["workItem"])["issuetype"] != inst.Template.IssueType {
		return Run{}, fmt.Errorf("delivery work-item type differs from template")
	}
	scopeInputs := Values{}
	for _, name := range []string{"workItem", "story"} {
		if inst.Template.Inputs[name].Type == "work-item" {
			scopeInputs[name] = inputs[name]
		}
	}
	story := storyOf(d, scopeInputs)
	if entries, ok := inputs["subtasks"].([]any); ok {
		seen := map[string]bool{}
		for _, entry := range entries {
			key, ok := entry.(string)
			if !ok {
				key, _ = asValues(entry)["key"].(string)
			}
			work, exists := d.Items[key]
			if !exists || work.IssueType != "Sub-task" || work.Parent != story || seen[key] {
				return Run{}, fmt.Errorf("invalid, duplicate or out-of-Story Sub-task %s", key)
			}
			seen[key] = true
		}
	}
	if err = checkPlan(d, inst.Template, req.Bindings, req.ChildBindings, map[string]bool{}); err != nil {
		return Run{}, err
	}
	r := Run{RunID: req.RunID, ParentRunID: req.ParentRunID, Template: req.Template, TemplateDigest: inst.Digest, Inputs: inputs, Bindings: req.Bindings, ChildBindings: req.ChildBindings, State: "pending", Steps: map[string]Result{}, Children: map[string][]string{}, RecoveryUsed: map[string]int{}, StoryKey: story}
	if err := currentInputs(d, r); err != nil {
		return Run{}, err
	}
	for _, s := range inst.Template.Steps {
		r.Steps[s.ID] = Result{State: "pending"}
	}
	d.Runs[r.RunID] = r
	return r, nil
}
func checkPlan(d *database, t Template, bindings Bindings, perChild map[string]Bindings, stack map[string]bool) error {
	if stack[t.Ref().String()] {
		return fmt.Errorf("recursive template composition")
	}
	stack[t.Ref().String()] = true
	defer delete(stack, t.Ref().String())
	for _, s := range t.Steps {
		if s.Action.Role == "" {
			continue
		}
		set := bindings[s.Action.Role]
		if len(set) == 0 {
			return fmt.Errorf("missing binding for %s", s.Action.Role)
		}
		if s.Action.Role == "builder" && len(set) != 1 {
			return fmt.Errorf("builder role requires exactly one independent writer")
		}
		seen := map[string]bool{}
		for _, b := range set {
			inst, ok := d.Templates[b.Template.String()]
			if !ok {
				return fmt.Errorf("unknown binding %s", b.Template.String())
			}
			bt := inst.Template
			if bt.Inputs["workItem"].Type != "work-item" {
				return fmt.Errorf("bound agent needs typed workItem input")
			}
			if s.Action.Role == "reviewer" || s.Action.Role == "acceptance" {
				assessment := false
				for _, step := range bt.Steps {
					assessment = assessment || step.Kind == "agent" && step.Action.Skill != ""
				}
				if !assessment || bt.Inputs["sourceRevision"].Type != "source-revision" || bt.Inputs["sourceRevision"].Optional {
					return fmt.Errorf("required reviewer needs an executable source-bound assessment")
				}
			}
			for name, override := range b.Inputs {
				expected, reserved := s.Inputs[name]
				if !reserved {
					if _, declared := t.Inputs[name]; declared {
						expected = Ref("inputs." + name)
						reserved = true
					}
				}
				if reserved && digest(expected) != digest(override) {
					return fmt.Errorf("binding cannot override generic input %s", name)
				}
			}
			if bt.Role != s.Action.Role {
				return fmt.Errorf("binding %s does not implement role %s", bt.ID, s.Action.Role)
			}
			if s.Action.Role == "builder" {
				for _, scope := range bt.RequiredReviews {
					found := false
					for _, reviewer := range bindings["reviewer"] {
						if d.Templates[reviewer.Template.String()].Template.ReviewKey == scope {
							found = true
						}
					}
					if !found {
						return fmt.Errorf("required independent review scope %s is missing", scope)
					}
				}
			}
			if seen[b.Template.String()] {
				return fmt.Errorf("duplicate role binding")
			}
			seen[b.Template.String()] = true
			if s.Action.Role == "reviewer" {
				for _, builder := range bindings["builder"] {
					if builder.Template == b.Template {
						return fmt.Errorf("builder cannot review its own work")
					}
				}
			}
			if t.Profile == "runtime" && s.Action.Role == "director" {
				if bt.Profile != "agent" {
					return fmt.Errorf("Director needs specific agent template")
				}
			} else if bt.Profile != "agent" {
				return fmt.Errorf("role binding needs specific agent template")
			}
			for name, c := range bt.Inputs {
				value, exists := s.Inputs[name]
				if !exists {
					value, exists = b.Inputs[name]
				}
				if !exists {
					if inherited, ok := t.Inputs[name]; ok {
						if inherited.Type != c.Type {
							return fmt.Errorf("incompatible binding input %s", name)
						}
						continue
					}
					if !c.Optional {
						return fmt.Errorf("binding %s needs input %s", b.Template.ID, name)
					}
					continue
				}
				if m, isRef := object(value); isRef && m["ref"] != nil {
					p, _ := m["ref"].(string)
					pieces := strings.Split(p, ".")
					var source Contract
					if len(pieces) == 2 && pieces[0] == "inputs" {
						source = t.Inputs[pieces[1]]
					} else if len(pieces) == 4 && pieces[0] == "steps" {
						for _, producer := range t.Steps {
							if producer.ID == pieces[1] {
								source = producer.Outputs[pieces[3]]
							}
						}
					}
					if source.Type != "" && (source.Type != c.Type || c.IssueType != "" && source.IssueType != "" && source.IssueType != c.IssueType) {
						return fmt.Errorf("incompatible binding input %s", name)
					}
				}
			}
			for name, c := range s.Outputs {
				out, ok := bt.Outputs[name]
				if !ok || out.Type != c.Type {
					return fmt.Errorf("binding output contract mismatch: %s", name)
				}
			}
			if bt.Role == "director" {
				if err := checkComposition(d, bt, map[string]bool{}); err != nil {
					return err
				}
			} else if err := checkPlan(d, bt, bindings, perChild, stack); err != nil {
				return err
			}
		}
	}
	for _, g := range t.Children {
		inst, ok := d.Templates[g.Template.String()]
		if !ok {
			return fmt.Errorf("unknown child template")
		}
		if t.Role == "director" {
			if err := checkComposition(d, inst.Template, map[string]bool{}); err != nil {
				return err
			}
			continue
		}
		if len(perChild) > 0 {
			for _, b := range perChild {
				if err := checkPlan(d, inst.Template, b, nil, stack); err != nil {
					return err
				}
			}
		} else if err := checkPlan(d, inst.Template, bindings, nil, stack); err != nil {
			return err
		}
	}
	return nil
}
func scopeHash(v Values) string {
	// Lifecycle changes do not change intent; summaries can carry requirements.
	copy := Values{}
	for k, x := range v {
		if k != "status" {
			copy[k] = x
		}
	}
	return digest(copy)
}
func currentInputs(d *database, run Run) error {
	inst, ok := d.Templates[run.Template.String()]
	if !ok || inst.Digest != run.TemplateDigest {
		return fmt.Errorf("pinned template changed")
	}
	for name, contract := range inst.Template.Inputs {
		if name == "subtasks" && contract.Type == "list" {
			value, present := run.Inputs[name]
			if (!present || value == nil) && contract.Optional {
				continue
			}
			list, ok := value.([]any)
			if !ok {
				return fmt.Errorf("invalid prepared Sub-task scope list")
			}
			for _, entry := range list {
				snapshot, ok := object(entry)
				w, exists := d.Items[groupKey(entry)]
				if !ok || !exists || scopeHash(snapshot) != scopeHash(encode(w)) {
					return fmt.Errorf("Sub-task scope changed; reassess the binding plan")
				}
			}
			continue
		}
		if contract.Type != "work-item" {
			continue
		}
		value, present := run.Inputs[name]
		if (!present || value == nil) && contract.Optional {
			continue
		}
		m, ok := object(value)
		key, _ := m["key"].(string)
		w, exists := d.Items[key]
		if !ok || !exists || scopeHash(m) != scopeHash(encode(w)) {
			return fmt.Errorf("work-item scope changed; replan before dispatch")
		}
	}
	return nil
}
