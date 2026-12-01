package workflow

import (
	"fmt"
	"regexp"
	"strings"
)

var identifier = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,119}$`)
var validNode = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,253}$`)

// Preserve existing stable keys; Jira-style numbering is a convention, not a migration.
var itemKey = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,159}$`)

func validID(s string) bool      { return identifier.MatchString(s) }
func issueType(s string) bool    { return s == "Epic" || s == "Story" || s == "Sub-task" }
func validOutcome(s string) bool { return s == "pass" || s == "fail" || s == "unverified" }
func ValidateItems(items map[string]WorkItem) error {
	edges := map[string][]string{}
	for key, w := range items {
		if w.Key != key || !itemKey.MatchString(key) || !issueType(w.IssueType) || strings.TrimSpace(w.Summary) == "" || w.Status == "" {
			return fmt.Errorf("invalid work item %s", key)
		}
		if w.IssueType == "Epic" && w.Parent != "" {
			return fmt.Errorf("Epic cannot have a parent")
		}
		if w.Parent != "" {
			p, ok := items[w.Parent]
			if !ok || !(w.IssueType == "Story" && p.IssueType == "Epic" || w.IssueType == "Sub-task" && p.IssueType == "Story") {
				return fmt.Errorf("invalid parent for %s", key)
			}
		} else if w.IssueType == "Sub-task" {
			return fmt.Errorf("Sub-task requires a Story parent")
		}
		ids := map[string]bool{}
		for _, a := range w.AcceptanceCriteria {
			if !validID(a.ID) || strings.TrimSpace(a.Description) == "" || ids[a.ID] {
				return fmt.Errorf("invalid/duplicate acceptance criterion on %s", key)
			}
			ids[a.ID] = true
		}
		for _, l := range w.IssueLinks {
			if _, ok := items[l.Key]; !ok {
				return fmt.Errorf("unknown linked issue %s", l.Key)
			}
			switch l.Type {
			case "blocks":
				edges[l.Key] = append(edges[l.Key], key)
			case "is blocked by":
				edges[key] = append(edges[key], l.Key)
			case "relates to":
			default:
				return fmt.Errorf("unknown issue link %s", l.Type)
			}
		}
	}
	return acyclic(edges)
}
func acyclic(edges map[string][]string) error {
	marks := map[string]int{}
	var visit func(string) error
	visit = func(k string) error {
		if marks[k] == 1 {
			return fmt.Errorf("dependency cycle at %s", k)
		}
		if marks[k] == 2 {
			return nil
		}
		marks[k] = 1
		for _, p := range edges[k] {
			if err := visit(p); err != nil {
				return err
			}
		}
		marks[k] = 2
		return nil
	}
	for k := range edges {
		if err := visit(k); err != nil {
			return err
		}
	}
	return nil
}
func contractType(c Contract) error {
	switch c.Type {
	case "string", "number", "boolean", "work-item", "source-revision", "integration-target", "node", "budget", "findings", "assessment", "result", "list", "artifact":
	default:
		return fmt.Errorf("unknown contract type %q", c.Type)
	}
	if c.IssueType != "" && !issueType(c.IssueType) {
		return fmt.Errorf("invalid issue-type constraint")
	}
	for _, v := range c.RequiredOn {
		if !validOutcome(v) {
			return fmt.Errorf("invalid requiredOn outcome %s", v)
		}
	}
	return nil
}
func ValidateValues(contracts map[string]Contract, values Values, outcome string) error {
	for key, c := range contracts {
		if err := contractType(c); err != nil {
			return err
		}
		value, present := values[key]
		required := outcome == "input" && !c.Optional
		for _, o := range c.RequiredOn {
			required = required || o == outcome
		}
		if !present || value == nil {
			if required {
				return fmt.Errorf("required %s output/input %s missing", outcome, key)
			}
			continue
		}
		ok := false
		m, isMap := object(value)
		switch c.Type {
		case "string", "node":
			s, isString := value.(string)
			ok = isString && strings.TrimSpace(s) != ""
			if c.Type == "node" {
				ok = ok && validNode.MatchString(s)
			}
		case "number":
			_, ok = value.(float64)
			if _, isInt := value.(int); isInt {
				ok = true
			}
		case "boolean":
			_, ok = value.(bool)
		case "list", "findings":
			_, ok = value.([]any)
			if _, isStrings := value.([]string); isStrings {
				ok = true
			}
			if c.Type == "findings" && (required || outcome == "fail") {
				switch list := value.(type) {
				case []any:
					ok = ok && len(list) > 0
				case []string:
					ok = ok && len(list) > 0
				}
			}
		case "work-item":
			key, _ := m["key"].(string)
			ty, _ := m["issuetype"].(string)
			ok = isMap && itemKey.MatchString(key) && issueType(ty) && (c.IssueType == "" || ty == c.IssueType)
		case "source-revision":
			repo, _ := m["repository"].(string)
			commit, _ := m["commit"].(string)
			ok = isMap && repo != "" && commit != ""
		case "integration-target":
			repo, _ := m["repository"].(string)
			branch, _ := m["branch"].(string)
			ok = isMap && repo != "" && branch != ""
		case "budget":
			var b Budget
			ok = convert(value, &b) == nil && b.MaxCycles >= 0
		case "assessment", "result", "artifact":
			ok = isMap
		}
		if !ok {
			return fmt.Errorf("%s does not satisfy %s contract", key, c.Type)
		}
	}
	return nil
}
func refs(v any) ([]string, error) {
	var result []string
	if m, ok := object(v); ok {
		if p, exists := m["ref"]; exists {
			s, ok := p.(string)
			if !ok || len(m) != 1 {
				return nil, fmt.Errorf("invalid reference object")
			}
			return []string{s}, nil
		}
		for _, x := range m {
			r, e := refs(x)
			if e != nil {
				return nil, e
			}
			result = append(result, r...)
		}
	}
	if list, ok := v.([]any); ok {
		for _, x := range list {
			r, e := refs(x)
			if e != nil {
				return nil, e
			}
			result = append(result, r...)
		}
	}
	return result, nil
}
func ValidateTemplate(t Template) error {
	if !validID(t.ID) || t.Version < 1 {
		return fmt.Errorf("template requires id and positive version")
	}
	if t.Profile != "runtime" && t.Profile != "delivery" && t.Profile != "agent" {
		return fmt.Errorf("invalid template profile")
	}
	if t.Profile != "delivery" && (len(t.Statuses) > 0 || len(t.Transitions) > 0) {
		return fmt.Errorf("only delivery templates control issue status")
	}
	if t.Profile == "delivery" && !issueType(t.IssueType) {
		return fmt.Errorf("delivery template needs issuetype")
	}
	for _, contracts := range []map[string]Contract{t.Inputs, t.Outputs} {
		for key, c := range contracts {
			if !validID(key) {
				return fmt.Errorf("invalid contract name")
			}
			if err := contractType(c); err != nil {
				return err
			}
		}
	}
	for _, name := range []string{"workItem", "story"} {
		if c, ok := t.Inputs[name]; ok && c.Type != "work-item" {
			return fmt.Errorf("canonical scope input %s must have work-item type", name)
		}
	}
	if t.Profile == "delivery" || (t.Profile == "agent" && t.Role == "director") {
		c, ok := t.Inputs["workItem"]
		if !ok || c.Type != "work-item" || c.Optional {
			return fmt.Errorf("delivery/Director templates require canonical workItem input")
		}
		if t.Role == "director" && c.IssueType != "Story" {
			return fmt.Errorf("Director scope must be one Story")
		}
	}
	nodes := map[string]bool{}
	steps := map[string]Step{}
	groups := map[string]bool{}
	edges := map[string][]string{}
	builder, reviewer := false, false
	if t.Profile == "agent" && t.Role != "director" && len(t.Children) > 0 {
		return fmt.Errorf("worker workflows cannot dispatch child runs")
	}
	for _, g := range t.Children {
		if _, override := g.Inputs["workItem"]; override {
			return fmt.Errorf("forEach owns the child workItem binding")
		}
		if !validID(g.ID) || nodes["children."+g.ID] || !validID(g.Template.ID) || g.Template.Version < 1 {
			return fmt.Errorf("invalid child group")
		}
		nodes["children."+g.ID] = true
		groups[g.ID] = true
		edges["children."+g.ID] = g.Needs
	}
	for _, s := range t.Steps {
		if !validID(s.ID) || nodes[s.ID] {
			return fmt.Errorf("invalid/duplicate step %s", s.ID)
		}
		nodes[s.ID] = true
		steps[s.ID] = s
		edges[s.ID] = s.Needs
		if s.Kind != StepAgent && s.Kind != StepCommand {
			return fmt.Errorf("invalid step kind")
		}
		count := 0
		for _, x := range []string{s.Action.Role, s.Action.Skill, s.Action.Command} {
			if x != "" {
				count++
			}
		}
		if s.Action.Skill != "" && !validID(s.Action.Skill) {
			return fmt.Errorf("invalid skill name")
		}
		if s.Action.Role != "" && !validID(s.Action.Role) {
			return fmt.Errorf("invalid role name")
		}
		if count != 1 {
			return fmt.Errorf("step %s needs exactly one action", s.ID)
		}
		if s.Kind == "command" && s.Action.Command == "" || s.Kind == "agent" && s.Action.Command != "" {
			return fmt.Errorf("action/kind mismatch")
		}
		if s.Action.Role == "builder" {
			builder = true
		}
		if s.Action.Role == "reviewer" {
			reviewer = true
		}
		if s.Action.Placement != nil && (t.Profile != "runtime" || s.Action.Role != "director") {
			return fmt.Errorf("only Runtime may place a Director")
		}
		if s.Action.Skill != "" && t.Profile != "agent" {
			return fmt.Errorf("skill actions belong to assigned-agent templates")
		}
		if s.OnFailure != "" {
			r, ok := t.Recovery[s.OnFailure]
			if !ok || r.Budget == nil || r.OnExhausted != "block" {
				return fmt.Errorf("missing/budgetless recovery")
			}
		}
		for _, c := range s.Outputs {
			if err := contractType(c); err != nil {
				return err
			}
		}
		for _, r := range s.Resources {
			if r.Access != "exclusive" || r.Resource == nil {
				return fmt.Errorf("invalid resource declaration")
			}
		}
	}
	if builder && !reviewer {
		return fmt.Errorf("builder requires independent reviewer step")
	}
	for _, s := range t.Steps {
		for _, p := range s.Needs {
			if !nodes[p] {
				return fmt.Errorf("unknown prerequisite %s", p)
			}
		}
	}
	for _, g := range t.Children {
		for _, p := range g.Needs {
			if !nodes[p] {
				return fmt.Errorf("unknown child prerequisite %s", p)
			}
		}
	}
	if err := acyclic(edges); err != nil {
		return err
	}
	var depends func(string, string) bool
	depends = func(a, b string) bool {
		for _, p := range edges[a] {
			if p == b || depends(p, b) {
				return true
			}
		}
		return false
	}
	for _, s := range t.Steps {
		if s.Action.Command == "workflow-integrate" {
			if t.Profile != "delivery" || t.IssueType != "Sub-task" || len(s.Resources) == 0 {
				return fmt.Errorf("integration requires a Sub-task delivery template and exclusive resource")
			}
			for _, review := range t.Steps {
				if review.Action.Role == "reviewer" && !depends(s.ID, review.ID) {
					return fmt.Errorf("integration must depend on every required review")
				}
			}
			if !reviewer {
				return fmt.Errorf("integration requires independent review")
			}
		}
	}
	checkRefs := func(value any, consumer string) error {
		paths, err := refs(value)
		if err != nil {
			return err
		}
		for _, path := range paths {
			p := strings.Split(path, ".")
			switch {
			case len(p) == 2 && p[0] == "inputs":
				if _, ok := t.Inputs[p[1]]; !ok {
					return fmt.Errorf("unknown input reference %s", path)
				}
			case len(p) == 2 && p[0] == "steps":
				if _, ok := steps[p[1]]; !ok {
					return fmt.Errorf("unknown step reference %s", path)
				}
				if consumer != "" && !depends(consumer, p[1]) {
					return fmt.Errorf("reference lacks prerequisite: %s", path)
				}
			case len(p) == 4 && p[0] == "steps" && p[2] == "outputs":
				s, ok := steps[p[1]]
				if !ok {
					return fmt.Errorf("unknown step reference %s", path)
				}
				if _, ok := s.Outputs[p[3]]; !ok {
					return fmt.Errorf("unknown output reference %s", path)
				}
				if consumer != "" && !depends(consumer, p[1]) {
					return fmt.Errorf("reference lacks prerequisite: %s", path)
				}
			case len(p) >= 3 && p[0] == "children" && groups[p[1]]:
				if consumer != "" && !depends(consumer, "children."+p[1]) {
					return fmt.Errorf("child reference lacks prerequisite")
				}
			default:
				return fmt.Errorf("invalid reference %s", path)
			}
		}
		return nil
	}
	for _, s := range t.Steps {
		if err := checkRefs(s.Inputs, s.ID); err != nil {
			return err
		}
		if s.Action.Placement != nil {
			if err := checkRefs(s.Action.Placement.Node, s.ID); err != nil {
				return err
			}
		}
		for _, r := range s.Resources {
			if err := checkRefs(r.Resource, s.ID); err != nil {
				return err
			}
		}
	}
	for _, g := range t.Children {
		if err := checkRefs(g.Inputs, "children."+g.ID); err != nil {
			return err
		}
		if err := checkRefs(g.ForEach, "children."+g.ID); err != nil {
			return err
		}
	}
	for _, r := range t.Recovery {
		if !nodes[r.RestartAt] {
			return fmt.Errorf("unknown restart step")
		}
		if err := checkRefs(r.Budget, ""); err != nil {
			return err
		}
	}
	for _, c := range t.Outputs {
		if c.Value == nil {
			return fmt.Errorf("workflow output needs a value mapping")
		}
		if err := checkRefs(c.Value, ""); err != nil {
			return err
		}
	}
	checkGate := func(requirements []Requirement) error {
		for _, r := range requirements {
			if !nodes[r.Step] || !validOutcome(r.Outcome) {
				return fmt.Errorf("invalid gate requirement %s", r.Step)
			}
		}
		return nil
	}
	if err := checkGate(t.Completion.Requires); err != nil {
		return err
	}
	statusNames := map[StatusName]bool{}
	for _, s := range t.Statuses {
		if s.Name == "" || statusNames[s.Name] || !(s.Category == CategoryToDo || s.Category == CategoryInProgress || s.Category == CategoryDone) {
			return fmt.Errorf("invalid status declaration")
		}
		statusNames[s.Name] = true
	}
	for _, tr := range t.Transitions {
		for _, status := range t.Statuses {
			if status.Name == tr.To && status.Category == "Done" && tr.OnStart {
				return fmt.Errorf("Done cannot be entered on workflow start")
			}
		}
		if !statusNames[tr.From] || !statusNames[tr.To] {
			return fmt.Errorf("unknown transition status")
		}
		if err := checkGate(tr.Requires); err != nil {
			return err
		}
		if !tr.OnStart && len(tr.Requires) == 0 {
			return fmt.Errorf("unguarded transition")
		}
	}
	return nil
}
