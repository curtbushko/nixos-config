package workflow

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func completionFixture(t *testing.T) (*Engine, Run, Execution, string) {
	t.Helper()
	e, _, owner := deliveryFixture(t)
	repo, head := repository(t)
	template := Template{ID: "completion-fence", Version: 1, Profile: "delivery", IssueType: "Story", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}, "integrationTarget": {Type: "integration-target"}}, Outputs: map[string]Contract{"revision": {Type: "source-revision", RequiredOn: []string{"pass"}, Value: encode(Revision{Repository: repo, Commit: head})}}, Steps: []Step{{ID: "verified", Kind: "command", Action: Action{Command: "task test"}}}, Completion: Gate{Requires: []Requirement{{Step: "verified", Outcome: "pass"}}}, Statuses: []Status{{"To Do", "To Do"}, {"In Progress", "In Progress"}, {"Done", "Done"}}, Transitions: []Transition{{From: "To Do", To: "In Progress", OnStart: true}, {From: "In Progress", To: "Done", Requires: []Requirement{{Step: "verified", Outcome: "pass"}}}}}
	install(t, e, template)
	r, err := e.Create(context.Background(), CreateRequest{Template: template.Ref(), Inputs: Values{"workItem": "APP-10", "integrationTarget": encode(Target{Repository: repo, Branch: "main"})}})
	if err != nil {
		t.Fatal(err)
	}
	return e, r, owner, repo
}
func TestStoryCompletionUsesCanonicalCheckoutLease(t *testing.T) {
	for _, state := range []string{"running", "unknown"} {
		t.Run(state, func(t *testing.T) {
			e, r, owner, repo := completionFixture(t)
			alias := filepath.Join(t.TempDir(), "alias")
			if err := os.Symlink(repo, alias); err != nil {
				t.Fatal(err)
			}
			var err error
			r, err = e.Create(t.Context(), CreateRequest{Template: r.Template, Inputs: Values{"workItem": "APP-10", "integrationTarget": encode(Target{Repository: alias, Branch: "main"})}})
			if err != nil {
				t.Fatal(err)
			}
			executor := executorFunc(func(ctx context.Context, task Task) (Result, error) {
				if err := e.tx(ctx, func(d *database) error {
					d.Resources[digest("story-checkout:"+repo)] = "writer"
					d.Executions["writer"] = Execution{ExecutionID: "writer", Kind: "command", ProcessState: state}
					return nil
				}); err != nil {
					return Result{}, err
				}
				return passingDeliveryTask(ctx, task)
			})
			got, err := e.Drive(t.Context(), r.RunID, owner.ExecutionID, owner.Token, executor)
			if err != nil && !errors.Is(err, ErrUncertain) {
				t.Fatal(err)
			}
			got, _ = e.Run(r.RunID)
			if got.Steps["verified"].Outcome != "pass" {
				t.Fatalf("did not reach completion: %+v", got)
			}
			item, _ := e.Item("APP-10")
			if got.State == "completed" || got.Outcome == "pass" || item.Status == "Done" {
				t.Fatalf("completed during canonical checkout writer (%s): %+v", state, got)
			}
			if state == "running" {
				if err := e.tx(t.Context(), func(d *database) error { delete(d.Resources, digest("story-checkout:"+repo)); return nil }); err != nil {
					t.Fatal(err)
				}
				resumed, err := e.Drive(t.Context(), r.RunID, owner.ExecutionID, owner.Token, executor)
				if err != nil || resumed.Outcome != "pass" {
					t.Fatalf("completion did not resume after writer release: %+v %v", resumed, err)
				}
				db, _ := e.read()
				if len(db.Resources) != 0 {
					t.Fatal("completion leaked canonical reservations")
				}
			}
		})
	}
}

func TestStoryCompletionWaitsForExistingTargetWriter(t *testing.T) {
	e, r, owner, _ := completionFixture(t)
	key := digest(r.Inputs["integrationTarget"])
	if err := e.tx(context.Background(), func(d *database) error {
		d.Resources[key] = "writer"
		d.Executions["writer"] = Execution{ExecutionID: "writer", Kind: "command", ProcessState: "running"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	executor := executorFunc(passingDeliveryTask)
	got, err := e.Drive(context.Background(), r.RunID, owner.ExecutionID, owner.Token, executor)
	if err != nil || got.State != "in-progress" {
		t.Fatalf("completed during another writer: %+v %v", got, err)
	}
	if err := e.tx(context.Background(), func(d *database) error { delete(d.Resources, key); return nil }); err != nil {
		t.Fatal(err)
	}
	got, err = e.Drive(context.Background(), r.RunID, owner.ExecutionID, owner.Token, executor)
	if err != nil || got.Outcome != "pass" {
		t.Fatalf("completion did not resume: %+v %v", got, err)
	}
	db, _ := e.read()
	if len(db.Resources) != 0 {
		t.Fatal("completion fence leaked")
	}
}
