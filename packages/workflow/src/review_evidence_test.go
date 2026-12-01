package workflow

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestReviewReceivesProducerClaimsAndMatchingCommandEvidence(t *testing.T) {
	e := openFixture(t)
	builder := agentTemplate("evidence-builder", "go-developer", false)
	builder.Steps = append(builder.Steps,
		Step{ID: "test", Kind: "command", Needs: []string{"work"}, Action: Action{Command: "task test"}, Inputs: Values{"sourceRevision": Ref("steps.work.outputs.revision")}},
		Step{ID: "older-check", Kind: "command", Needs: []string{"work"}, Action: Action{Command: "task lint"}, Inputs: Values{"sourceRevision": encode(Revision{Repository: "fixture", Commit: "older"})}},
	)
	builder.Completion.Requires = append(builder.Completion.Requires, Requirement{Step: "test", Outcome: "pass"}, Requirement{Step: "older-check", Outcome: "pass"})
	code := agentTemplate("evidence-code", "go-code-reviewer", true)
	tests := agentTemplate("evidence-test", "go-test-reviewer", true)
	delivery := sampleTemplate()
	for _, template := range []Template{builder, code, tests, delivery} {
		install(t, e, template)
	}
	r, err := e.Create(context.Background(), CreateRequest{Template: delivery.Ref(), Inputs: Values{"workItem": "APP-11", "sourceRevision": encode(Revision{Repository: "fixture", Commit: "base"})}, Bindings: Bindings{
		"builder":  {{Template: builder.Ref()}},
		"reviewer": {{Template: code.Ref(), Inputs: Values{"reviewEvidence": Values{"producerClaims": "forged"}}}, {Template: tests.Ref()}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	x, err := e.ClaimStory(context.Background(), r.RunID, "node02", "runtime-1")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	seen := map[string]bool{}
	result, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(_ context.Context, task Task) (Result, error) {
		if task.Step.Action.Skill == "go-developer" {
			if task.ReviewEvidence != nil {
				t.Error("builder received review context")
			}
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}, Evidence: []string{"Reported RED then GREEN for TestGreeting"}}, nil
		}
		if task.Step.Kind == "command" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"result": Values{"exitCode": 0}}, Evidence: []string{"engine command execution"}}, nil
		}
		context := task.ReviewEvidence
		if context == nil {
			t.Error("review assignment omitted producer/check evidence")
			return Result{State: "completed", Outcome: "unverified"}, nil
		}
		if context.SourceRevision.Commit != "candidate" {
			t.Errorf("wrong candidate: %+v", context)
		}
		if len(context.ProducerClaims) != 1 || context.ProducerClaims[0].Evidence[0] != "Reported RED then GREEN for TestGreeting" {
			t.Errorf("missing or untrusted producer claims: %+v", context.ProducerClaims)
		}
		if len(context.Checks) != 1 || context.Checks[0].Command != "task test" || context.Checks[0].SourceRevision.Commit != "candidate" || context.Checks[0].ExitCode == nil || *context.Checks[0].ExitCode != 0 {
			t.Errorf("missing matching check or leaked stale check: %+v", context.Checks)
		}
		mu.Lock()
		seen[task.Step.Action.Skill] = true
		mu.Unlock()
		return Result{State: "completed", Outcome: "pass", Outputs: Values{"findings": []any{}}, Evidence: []string{"independently assessed current source"}}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if result.State != "completed" || result.Outcome != "pass" {
		t.Fatalf("review delivery blocked: %+v", result)
	}
	if !seen["go-code-reviewer"] || !seen["go-test-reviewer"] {
		t.Fatal("not every independent reviewer received evidence")
	}
}

func TestReviewEvidenceRefreshesAfterRepair(t *testing.T) {
	e, r, x := deliveryFixture(t)
	var mu sync.Mutex
	builds, codeReviews := 0, 0
	result, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(_ context.Context, task Task) (Result, error) {
		mu.Lock()
		defer mu.Unlock()
		if task.Step.Action.Skill == "go-developer" {
			builds++
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: fmt.Sprintf("candidate-%d", builds)})}, Evidence: []string{fmt.Sprintf("producer claim %d", builds)}}, nil
		}
		if task.Step.Action.Skill != "" {
			context := task.ReviewEvidence
			if context == nil || context.SourceRevision.Commit != fmt.Sprintf("candidate-%d", builds) || len(context.ProducerClaims) != 1 || context.ProducerClaims[0].Evidence[0] != fmt.Sprintf("producer claim %d", builds) {
				t.Errorf("review received stale/missing evidence: %+v", context)
			}
			if task.Step.Action.Skill == "go-code-reviewer" {
				codeReviews++
				if codeReviews == 1 {
					return Result{State: "completed", Outcome: "fail", Outputs: Values{"findings": []any{"real source defect"}}, Evidence: []string{"independent first-candidate finding"}}, nil
				}
			}
		}
		return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: fmt.Sprintf("candidate-%d", builds)})}, Evidence: []string{"independent assessment"}}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if result.State != "completed" || result.Outcome != "pass" || builds != 2 || codeReviews != 2 {
		t.Fatalf("repair did not re-assess the current producer: %+v", result)
	}
}

func TestUnverifiedEmptyFindingsStillBlockDelivery(t *testing.T) {
	e, r, x := deliveryFixture(t)
	result, err := e.Drive(context.Background(), r.RunID, x.ExecutionID, x.Token, executorFunc(func(_ context.Context, task Task) (Result, error) {
		if task.Step.Action.Skill == "go-developer" {
			return Result{State: "completed", Outcome: "pass", Outputs: Values{"revision": encode(Revision{Repository: "fixture", Commit: "candidate"})}}, nil
		}
		return Result{State: "completed", Outcome: "unverified", Reason: "could not verify required scenario", Outputs: Values{"findings": []any{}}}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if result.State != "blocked" || result.Outcome != "unverified" || !strings.Contains(result.Reason, "could not verify") {
		t.Fatalf("unverified assessment was waived or its reason lost: %+v", result)
	}
	item, err := e.Item("APP-11")
	if err != nil || item.Status == "Done" {
		t.Fatal("unverified source delivered")
	}
}

func TestEmptyOptionalFindingsDoNotInvalidateAssessment(t *testing.T) {
	contracts := map[string]Contract{"findings": {Type: "findings", RequiredOn: []string{"fail"}}}
	for _, outcome := range []string{"pass", "unverified"} {
		for _, empty := range []any{[]any{}, []string{}} {
			if err := ValidateValues(contracts, Values{"findings": empty}, outcome); err != nil {
				t.Errorf("optional empty findings rejected for %s: %v", outcome, err)
			}
		}
	}
	for _, value := range []Values{{}, {"findings": []any{}}, {"findings": []string{}}, {"findings": "not a list"}} {
		if err := ValidateValues(contracts, value, "fail"); err == nil {
			t.Errorf("failure without valid required findings accepted: %v", value)
		}
	}
	if err := ValidateValues(contracts, Values{"findings": "not a list"}, "pass"); err == nil {
		t.Error("malformed optional findings accepted")
	}
	if err := ValidateValues(map[string]Contract{"findings": {Type: "findings", RequiredOn: []string{"pass"}}}, Values{"findings": []any{}}, "pass"); err == nil {
		t.Error("explicit required findings were weakened")
	}
}
