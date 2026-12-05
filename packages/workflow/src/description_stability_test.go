package workflow

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func descriptionRuntimeFixture(t *testing.T, budget int) (*Engine, Run, Execution, Bindings, map[string]WorkItem) {
	t.Helper()
	original, sub, root, _ := runtimeFixtureWithStory(t, func(story *Template) {
		story.Steps = []Step{
			{ID: "verify", Kind: "command", Needs: []string{"children.tasks"}, Action: Action{Command: "task test"}, Outputs: map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}}}},
			{ID: "accept", Kind: "agent", Needs: []string{"verify"}, Action: Action{Role: "acceptance"}, Inputs: Values{"sourceRevision": Ref("steps.verify.outputs.revision")}},
		}
		story.Completion.Requires = append(story.Completion.Requires, Requirement{Step: "accept", Outcome: "pass"})
		story.Statuses = StandardStatuses()
		story.Transitions = []Transition{
			{From: "To Do", To: "In Progress", OnStart: true},
			{From: "In Progress", To: "Done", Requires: story.Completion.Requires},
		}
	})
	e := openFixture(t)
	expected := sampleItems()
	for key, item := range expected {
		item.Description = fmt.Sprintf("Deliver %s.\nPreserve its accepted interface; see REQ-%s.", item.Summary, key)
		expected[key] = item
	}
	if err := e.PutItems(t.Context(), expected); err != nil {
		t.Fatal(err)
	}
	db, err := original.read()
	if err != nil {
		t.Fatal(err)
	}
	for _, stored := range db.Templates {
		install(t, e, stored.Template)
	}
	install(t, e, StoryAcceptanceTemplate())
	root.Inputs["story"] = "APP-10"
	root.Inputs["subtasks"] = []any{"APP-11"}
	root.Inputs["repairBudget"] = encode(Budget{MaxCycles: budget})
	run, err := e.Create(t.Context(), CreateRequest{Template: root.Template, Inputs: root.Inputs, Bindings: root.Bindings})
	if err != nil {
		t.Fatal(err)
	}
	owner, err := e.Runtime(t.Context(), run.RunID, "node01")
	if err != nil {
		t.Fatal(err)
	}
	bindings := sub.Bindings
	bindings["acceptance"] = []Binding{{Template: StoryAcceptanceTemplate().Ref()}}
	return e, run, owner, bindings, expected
}

func assertStableTaskDefinitions(t *testing.T, e *Engine, expected map[string]WorkItem) {
	t.Helper()
	db, err := e.read()
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range expected {
		got, ok := db.Items[key]
		if !ok || got.Description != want.Description || !reflect.DeepEqual(got.AcceptanceCriteria, want.AcceptanceCriteria) {
			t.Fatalf("execution rewrote task requirements for %s: got description %q, criteria %+v", key, got.Description, got.AcceptanceCriteria)
		}
	}
}

func TestDescriptionsStayStableAcrossReviewRepairAcceptanceAndResume(t *testing.T) {
	for _, mode := range []string{"automatic-repair", "explicit-resume"} {
		t.Run(mode, func(t *testing.T) {
			budget := 1
			if mode == "explicit-resume" {
				budget = 0
			}
			e, root, owner, bindings, expected := descriptionRuntimeFixture(t, budget)
			builds, reviews, acceptances := 0, 0, 0
			rejected := false
			var mu sync.Mutex
			fixture := &remoteFixture{}
			fixture.executorFunc = func(ctx context.Context, task Task) (Result, error) {
				mu.Lock()
				defer mu.Unlock()
				assertStableTaskDefinitions(t, e, expected)
				if item := asValues(task.Inputs["workItem"]); item != nil {
					key, _ := item["key"].(string)
					if item["description"] != expected[key].Description {
						t.Errorf("assignment changed description for %s", key)
					}
				}
				if task.Step.Action.Skill == "director" {
					return Result{State: "completed", Outcome: "pass", Outputs: Values{"bindings": encode(bindings)}}, nil
				}
				if task.Execution.Role == "builder" {
					builds++
					if builds > 1 && task.Inputs["feedback"] == nil {
						t.Error("repair lost its separate feedback input")
					}
				}
				candidate := encode(Revision{Repository: "fixture", Commit: fmt.Sprintf("candidate-%d", builds)})
				if task.Step.Action.Skill == "go-code-reviewer" {
					reviews++
					if !rejected {
						rejected = true
						return Result{State: "completed", Outcome: "fail", Outputs: Values{"findings": []any{"missing required branch"}}, Evidence: []string{"source.go:12 branch absent"}}, nil
					}
				}
				if task.Execution.Role == "acceptance" {
					acceptances++
					return Result{State: "completed", Outcome: "pass", Outputs: Values{"assessment": Values{"AC-1": Values{"outcome": "pass", "evidence": "fixture scenario observed"}}}, Evidence: []string{"fixture scenario observed"}}, nil
				}
				if task.Execution.Role == "builder" || task.Step.Kind == "command" {
					return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": candidate}}, nil
				}
				return Result{State: "completed", Outcome: "pass", Evidence: []string{"current candidate independently assessed"}}, nil
			}
			got, err := e.Drive(t.Context(), root.RunID, owner.ExecutionID, owner.Token, fixture)
			if err != nil {
				t.Fatal(err)
			}
			assertStableTaskDefinitions(t, e, expected)
			if mode == "explicit-resume" {
				if got.State != "blocked" {
					t.Fatalf("rejected review did not block: %+v", got)
				}
				if err := e.endManaged(t.Context(), owner.ExecutionID, owner.Token, nil); err != nil {
					t.Fatal(err)
				}
				db, err := e.read()
				if err != nil {
					t.Fatal(err)
				}
				previous := db.Executions[db.Claims["APP-10"].ExecutionID]
				target := ""
				for id, run := range db.Runs {
					if db.Templates[run.Template.String()].Template.IssueType == "Sub-task" && run.ParentRunID != "" {
						target = id
					}
				}
				if target == "" {
					t.Fatal("missing failed Sub-task")
				}
				resumed, err := e.ResumeDirector(t.Context(), ResumeRequest{ExecutionID: previous.ExecutionID, RunID: target, RestartAt: "review", Node: "node01"})
				if err != nil {
					t.Fatal(err)
				}
				assertStableTaskDefinitions(t, e, expected)
				got, err = e.ContinueDirector(t.Context(), resumed, fixture)
				if err != nil {
					t.Fatal(err)
				}
			}
			if got.State != "completed" || got.Outcome != "pass" || reviews != 2 || acceptances != 1 {
				t.Fatalf("did not exercise final acceptance: %+v reviews=%d acceptance=%d", got, reviews, acceptances)
			}
			wantBuilds := 2
			if mode == "explicit-resume" {
				wantBuilds = 1
			}
			if builds != wantBuilds {
				t.Fatalf("repair/resume builds=%d, want %d", builds, wantBuilds)
			}
			assertStableTaskDefinitions(t, e, expected)
			item, err := e.Item("APP-10")
			if err != nil || item.Status != "Done" {
				t.Fatalf("Story lifecycle did not advance: %+v %v", item, err)
			}
			db, err := e.read()
			if err != nil {
				t.Fatal(err)
			}
			assessed := false
			for _, run := range db.Runs {
				if run.Template == StoryAcceptanceTemplate().Ref() && run.Outcome == "pass" {
					assessed = asValues(run.Outputs["assessment"])["AC-1"] != nil
				}
			}
			if !assessed {
				t.Fatal("criterion outcome was not recorded separately from its definition")
			}
		})
	}
}
