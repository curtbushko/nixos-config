package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestManagedUncertaintyBeforeLeafCannotBecomeKnownExit(t *testing.T) {
	e, run, owner, _ := completionFixture(t)
	if err := e.endManaged(t.Context(), owner.ExecutionID, owner.Token, ErrUncertain); err != nil {
		t.Fatal(err)
	}
	observed, _ := e.Execution(owner.ExecutionID)
	if observed.ProcessState != "unknown" {
		t.Fatalf("uncertain control operation reported stopped: %+v", observed)
	}
	if err := e.ReleaseStory(t.Context(), run.StoryKey, owner.ExecutionID); err == nil {
		t.Fatal("uncertain control process allowed ownership release")
	}
}

func TestManagedContextRejectsWrongRunAndTrailingJSONBeforeStart(t *testing.T) {
	for _, kind := range []string{"wrong-run", "trailing-json"} {
		t.Run(kind, func(t *testing.T) {
			e := openFixture(t)
			template := Template{ID: "managed-framing", Version: 1, Profile: "agent", Role: "director", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}}}
			install(t, e, template)
			r, err := e.Create(context.Background(), CreateRequest{Template: template.Ref(), Inputs: Values{"workItem": "APP-10"}})
			if err != nil {
				t.Fatal(err)
			}
			x, err := e.ClaimStory(context.Background(), r.RunID, nodeName(), "runtime-fixture")
			if err != nil {
				t.Fatal(err)
			}
			req := managedRequest{Store: e.Root, RunID: r.RunID, ExecutionID: x.ExecutionID, Token: x.Token}
			if kind == "wrong-run" {
				req.RunID = "missing-run"
			}
			data, _ := json.Marshal(req)
			if kind == "trailing-json" {
				data = append(data, []byte("\n{}")...)
			}
			var out, errout bytes.Buffer
			code := Main(context.Background(), []string{"director", "--context-stdin"}, bytes.NewReader(data), &out, &errout)
			current, _ := e.Execution(x.ExecutionID)
			if code == 0 || current.PID != 0 {
				t.Fatalf("invalid context started execution: code=%d pid=%d %s", code, current.PID, errout.String())
			}
		})
	}
}
