package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Real installed Pi, real PTYs and a loopback-only synthetic provider. No paid
// model, user credentials, live project or saved conversation is involved.
func TestPiNativeUIWithFixtureProvider(t *testing.T) {
	if os.Getenv("WORKFLOW_TEST_LIVE_PI") != "1" {
		t.Skip("set WORKFLOW_TEST_LIVE_PI=1 to exercise installed Pi")
	}
	for _, mode := range []string{"pass", "incomplete-after-submission"} {
		t.Run(mode, func(t *testing.T) { testPiNativeUI(t, mode) })
	}
}

func testPiNativeUI(t *testing.T, mode string) {
	if _, err := exec.LookPath("pi"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WORKFLOW_EXECUTION_ID", "")
	t.Setenv("PI_OFFLINE", "1")
	t.Setenv("PI_SKIP_VERSION_CHECK", "1")
	t.Setenv("PI_TELEMETRY", "0")
	t.Setenv("PI_CODING_AGENT_SESSION_DIR", filepath.Join(t.TempDir(), "sessions"))
	configDir := t.TempDir()
	t.Setenv("PI_CODING_AGENT_DIR", configDir)
	resources, err := filepath.Abs(testResources(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("WORKFLOW_SKILL_ROOT", filepath.Join(resources, "skills"))
	binary := rexWorkflowBinary(t)
	rex := fakeRex(t)
	e, run, runner, _ := rexDeliveryFixture(t)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Messages []struct {
				Role string `json:"role"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "invalid fixture request", 400)
			return
		}
		if len(request.Messages) == 0 {
			http.Error(w, "no messages", 400)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		send := func(delta Values, finish any) {
			data, _ := json.Marshal(Values{"id": "fixture", "object": "chat.completion.chunk", "model": "fixture", "choices": []any{Values{"index": 0, "delta": delta, "finish_reason": finish}}})
			fmt.Fprintf(w, "data: %s\n\n", data)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
		if request.Messages[len(request.Messages)-1].Role == "tool" {
			send(Values{"role": "assistant", "content": "Assignment submitted."}, nil)
			finish := "stop"
			if mode != "pass" {
				finish = "length"
			}
			send(Values{}, finish)
		} else {
			send(Values{"role": "assistant", "content": "Inspecting assigned source."}, nil)
			time.Sleep(100 * time.Millisecond)
			args, _ := json.Marshal(Values{"command": "printf 'fixture-tool-output\\n'; bash " + strconv.Quote(runner)})
			send(Values{"tool_calls": []any{Values{"index": 0, "id": "fixture-call", "type": "function", "function": Values{"name": "bash", "arguments": string(args)}}}}, nil)
			send(Values{}, "tool_calls")
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer provider.Close()
	config := Values{"providers": Values{"fixture": Values{"baseUrl": provider.URL + "/v1", "api": "openai-completions", "apiKey": "fixture-only", "models": []any{Values{"id": "fixture", "input": []string{"text"}, "contextWindow": 32768, "maxTokens": 1024}}}}}
	data, _ := json.Marshal(config)
	if err := os.WriteFile(filepath.Join(configDir, "models.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	cmd := exec.Command(binary, "--store", e.Root, "runtime", "start", run.RunID, "--model", "fixture/fixture", "--rex")
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	code, err := runGroup(ctx, cmd)
	rex.mu.Lock()
	screens := make(map[string]string, len(rex.outputs))
	for block, text := range rex.outputs {
		screens[block] = text
	}
	rex.mu.Unlock()
	if err != nil || (mode == "pass" && code != 0) || (mode != "pass" && code == 0) {
		t.Fatalf("native UI delivery (%s): %d %v %s\nscreens: %v", mode, code, err, output.String(), screens)
	}
	db, err := e.read()
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range db.Executions {
		if x.Rex == nil {
			continue
		}
		screen := screens[x.Rex.BlockID]
		for _, want := range []string{"Inspecting assigned source.", "fixture-tool-output", "Assignment submitted."} {
			if !strings.Contains(screen, want) {
				t.Errorf("%s pane missing native Pi output %q: %s", x.Role, want, screen)
			}
		}
		if x.Actor == "director" {
			if mode == "pass" && !strings.Contains(screen, "Story APP-10 completed (pass)") {
				t.Errorf("Director missing final result: %s", screen)
			}
			if mode != "pass" && (!strings.Contains(screen, "Story APP-10 blocked (") || strings.Contains(screen, "Story APP-10 completed (pass)")) {
				t.Errorf("incomplete Pi response masked by pass submission: %s", screen)
			}
		}
	}
	for _, root := range []string{configDir, os.Getenv("PI_CODING_AGENT_SESSION_DIR")} {
		_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".jsonl") {
				t.Errorf("persisted Pi conversation: %s", path)
			}
			return nil
		})
	}
}
