package workflow

import "fmt"

// StatusName is extensible: these constants are standard labels, not a ban on
// project-specific statuses. Every status still maps to a fixed Jira category.
type StatusName string
type StatusCategory string
type StepKind string

const (
	StatusToDo         StatusName     = "To Do"
	StatusInProgress   StatusName     = "In Progress"
	StatusDone         StatusName     = "Done"
	CategoryToDo       StatusCategory = "To Do"
	CategoryInProgress StatusCategory = "In Progress"
	CategoryDone       StatusCategory = "Done"
	StepAgent          StepKind       = "agent"
	StepCommand        StepKind       = "command"
	OutcomePass        Outcome        = "pass"
	OutcomeFail        Outcome        = "fail"
	OutcomeUnverified  Outcome        = "unverified"
)

func StandardStatuses() []Status {
	return []Status{{Name: StatusToDo, Category: CategoryToDo}, {Name: StatusInProgress, Category: CategoryInProgress}, {Name: StatusDone, Category: CategoryDone}}
}

// FieldOptions describes standard choices separately from extension policy.
type FieldOptions struct {
	Field         string   `json:"field"`
	Values        []string `json:"values"`
	CustomAllowed bool     `json:"customAllowed"`
	Nullable      bool     `json:"nullable,omitempty"`
}

func StandardFieldOptions() []FieldOptions {
	return []FieldOptions{
		{Field: "status", Values: []string{string(StatusToDo), string(StatusInProgress), string(StatusDone)}, CustomAllowed: true},
		{Field: "status-category", Values: []string{string(CategoryToDo), string(CategoryInProgress), string(CategoryDone)}},
		{Field: "step-kind", Values: []string{string(StepAgent), string(StepCommand)}},
		{Field: "outcome", Values: []string{string(OutcomePass), string(OutcomeFail), string(OutcomeUnverified)}, Nullable: true},
	}
}

func fieldOptions(field string) (FieldOptions, error) {
	for _, options := range StandardFieldOptions() {
		if options.Field == field {
			return options, nil
		}
	}
	return FieldOptions{}, fmt.Errorf("unknown option field %q; use workflow options to list fields", field)
}
