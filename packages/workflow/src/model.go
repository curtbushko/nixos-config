// Package workflow implements the Jira-shaped work model and the independent
// template/run/execution contracts. It does not implement the Jira REST API.
package workflow

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Values map[string]any

func Ref(path string) Values { return Values{"ref": path} }

type Criterion struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}
type Link struct {
	Type string `json:"type"`
	Key  string `json:"key"`
}
type WorkItem struct {
	Key                string      `json:"key"`
	IssueType          string      `json:"issuetype"`
	Parent             string      `json:"parent,omitempty"`
	Summary            string      `json:"summary"`
	Description        string      `json:"description,omitempty"`
	Status             StatusName  `json:"status"`
	AcceptanceCriteria []Criterion `json:"acceptanceCriteria,omitempty"`
	IssueLinks         []Link      `json:"issuelinks,omitempty"`
}
type Contract struct {
	Type       string   `json:"type"`
	IssueType  string   `json:"issuetype,omitempty"`
	Optional   bool     `json:"optional,omitempty"`
	RequiredOn []string `json:"requiredOn,omitempty"`
	Value      any      `json:"value,omitempty"`
}
type TemplateRef struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
}
type Binding struct {
	Template TemplateRef `json:"template"`
	Inputs   Values      `json:"inputs,omitempty"`
}
type Bindings map[string][]Binding
type Placement struct {
	Node any `json:"node"`
}
type Action struct {
	Role      string     `json:"role,omitempty"`
	Skill     string     `json:"skill,omitempty"`
	Command   string     `json:"command,omitempty"`
	Placement *Placement `json:"placement,omitempty"`
}
type Resource struct {
	Resource any    `json:"resource"`
	Access   string `json:"access"`
}
type Step struct {
	ID        string              `json:"id"`
	Kind      StepKind            `json:"kind"`
	Needs     []string            `json:"needs,omitempty"`
	Inputs    Values              `json:"inputs,omitempty"`
	Action    Action              `json:"action"`
	Criteria  []string            `json:"criteria,omitempty"`
	Outputs   map[string]Contract `json:"outputs,omitempty"`
	Resources []Resource          `json:"resources,omitempty"`
	OnFailure string              `json:"onFailure,omitempty"`
}
type Child struct {
	Needs    []string    `json:"needs,omitempty"`
	ID       string      `json:"id"`
	ForEach  any         `json:"forEach"`
	Template TemplateRef `json:"template"`
	Inputs   Values      `json:"inputs,omitempty"`
}
type Recovery struct {
	RestartAt   string `json:"restartAt"`
	Budget      any    `json:"budget"`
	OnExhausted string `json:"onExhausted"`
}
type Requirement struct {
	Step    string `json:"step"`
	Outcome string `json:"outcome"`
}
type Gate struct {
	Requires []Requirement `json:"requires"`
}
type Status struct {
	Name     StatusName     `json:"name"`
	Category StatusCategory `json:"category"`
}
type Transition struct {
	From     StatusName    `json:"from"`
	To       StatusName    `json:"to"`
	Requires []Requirement `json:"requires"`
	OnStart  bool          `json:"onStart,omitempty"`
}
type Template struct {
	ID              string              `json:"id"`
	Version         int                 `json:"version"`
	Profile         string              `json:"profile"`
	Role            string              `json:"role,omitempty"`
	ReviewKey       string              `json:"reviewKey,omitempty"`
	RequiredReviews []string            `json:"requiredReviews,omitempty"`
	IssueType       string              `json:"issuetype,omitempty"`
	Inputs          map[string]Contract `json:"inputs,omitempty"`
	Outputs         map[string]Contract `json:"outputs,omitempty"`
	Steps           []Step              `json:"steps,omitempty"`
	Children        []Child             `json:"children,omitempty"`
	Recovery        map[string]Recovery `json:"recovery,omitempty"`
	Completion      Gate                `json:"completion"`
	Statuses        []Status            `json:"statuses,omitempty"`
	Transitions     []Transition        `json:"transitions,omitempty"`
}

func (t Template) Ref() TemplateRef  { return TemplateRef{t.ID, t.Version} }
func (r TemplateRef) String() string { return fmt.Sprintf("%s@%d", r.ID, r.Version) }

type Outcome string

func (v Outcome) MarshalJSON() ([]byte, error) {
	if v == "" {
		return []byte("null"), nil
	}
	return json.Marshal(string(v))
}
func (v *Outcome) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*v = ""
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	*v = Outcome(s)
	return nil
}

type Result struct {
	State       string   `json:"state"`
	Outcome     Outcome  `json:"outcome"`
	Reason      string   `json:"reason,omitempty"`
	Inputs      Values   `json:"inputs,omitempty"`
	InputDigest string   `json:"inputDigest,omitempty"`
	Outputs     Values   `json:"outputs,omitempty"`
	Evidence    []string `json:"evidence,omitempty"`
	Executions  []string `json:"executions,omitempty"`
	Runs        []string `json:"runs,omitempty"`
}
type Run struct {
	RunID          string              `json:"runID"`
	ParentRunID    string              `json:"parentRunID,omitempty"`
	Template       TemplateRef         `json:"template"`
	TemplateDigest string              `json:"templateDigest"`
	Inputs         Values              `json:"inputs"`
	Bindings       Bindings            `json:"bindings,omitempty"`
	ChildBindings  map[string]Bindings `json:"childBindings,omitempty"`
	State          string              `json:"state"`
	Outcome        Outcome             `json:"outcome"`
	Reason         string              `json:"reason,omitempty"`
	Outputs        Values              `json:"outputs,omitempty"`
	Steps          map[string]Result   `json:"steps"`
	Children       map[string][]string `json:"children,omitempty"`
	RecoveryUsed   map[string]int      `json:"recoveryUsed,omitempty"`
	StoryKey       string              `json:"storyKey,omitempty"`
	Node           string              `json:"node,omitempty"`
}
type Execution struct {
	ExecutionID           string       `json:"executionID"`
	RunID                 string       `json:"runID"`
	Actor                 string       `json:"actor,omitempty"`
	Kind                  string       `json:"kind"`
	Role                  string       `json:"role,omitempty"`
	Node                  string       `json:"node"`
	SupervisorExecutionID string       `json:"supervisorExecutionID,omitempty"`
	State                 string       `json:"state"`
	ProcessState          string       `json:"processState"`
	Reason                string       `json:"reason,omitempty"`
	Token                 string       `json:"token,omitempty"`
	PID                   int          `json:"pid,omitempty"`
	ExitCode              *int         `json:"exitCode,omitempty"`
	Rex                   *RexLocation `json:"rex,omitempty"`
}
type Revision struct {
	Repository string `json:"repository"`
	Commit     string `json:"commit"`
	Workspace  string `json:"workspace,omitempty"`
}
type Target struct {
	Repository string `json:"repository"`
	Branch     string `json:"branch"`
}
type Budget struct {
	MaxCycles int `json:"maxCycles"`
}

func object(v any) (Values, bool) {
	switch m := v.(type) {
	case Values:
		return m, true
	case map[string]any:
		return Values(m), true
	}
	return nil, false
}
func asValues(v any) Values { m, _ := object(v); return m }
func encode(v any) Values {
	b, _ := json.Marshal(v)
	m := Values{}
	_ = json.Unmarshal(b, &m)
	return m
}
func convert(v any, to any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, to)
}

// Resolve only traverses named references. It never interpolates/evaluates strings.
func Resolve(v any, scope Values) (any, error) {
	if m, ok := object(v); ok {
		if raw, exists := m["ref"]; exists {
			p, ok := raw.(string)
			if !ok || len(m) != 1 {
				return nil, fmt.Errorf("reference must be a single string ref")
			}
			var cur any = scope
			for _, key := range strings.Split(p, ".") {
				m, ok := object(cur)
				if !ok {
					return nil, fmt.Errorf("unavailable reference %s", p)
				}
				cur, ok = m[key]
				if !ok {
					return nil, fmt.Errorf("unavailable reference %s", p)
				}
			}
			return cur, nil
		}
		out := Values{}
		for k, x := range m {
			r, e := Resolve(x, scope)
			if e != nil {
				return nil, e
			}
			out[k] = r
		}
		return out, nil
	}
	if list, ok := v.([]any); ok {
		out := make([]any, len(list))
		for i, x := range list {
			r, e := Resolve(x, scope)
			if e != nil {
				return nil, e
			}
			out[i] = r
		}
		return out, nil
	}
	return v, nil
}
