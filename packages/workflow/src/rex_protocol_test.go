package workflow

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestRexFrameRejectsMalformedAndOversizedContext(t *testing.T) {
	for _, body := range []string{`{}`, `{} {}`, `{"ready":true,"unknown":true}`} {
		var encoded bytes.Buffer
		_ = binary.Write(&encoded, binary.BigEndian, uint32(len(body)))
		_, _ = encoded.WriteString(body)
		var value rexReady
		err := readRexFrame(&encoded, &value)
		if body == `{}` && err != nil {
			t.Fatal(err)
		}
		if body != `{}` && err == nil {
			t.Fatalf("invalid frame accepted: %q", body)
		}
	}
	for _, size := range []uint32{0, 1<<20 + 1} {
		var encoded bytes.Buffer
		_ = binary.Write(&encoded, binary.BigEndian, size)
		var value rexReady
		if err := readRexFrame(&encoded, &value); err == nil {
			t.Fatal("unbounded frame accepted")
		}
	}
}

func TestRexRendezvousIsPrivate(t *testing.T) {
	listener, err := newRexListener()
	if err != nil {
		t.Fatal(err)
	}
	defer listener.close()
	for path, expected := range map[string]os.FileMode{listener.dir: 0700, listener.path: 0600} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != expected {
			t.Fatalf("insecure rendezvous permissions: %s %v", path, err)
		}
	}
}

func TestManagedRexRejectsUnboundAndHeadlessContext(t *testing.T) {
	binary := rexWorkflowBinary(t)
	for _, mode := range []string{"unbound", "headless", "wrong-terminal", "wrong-capability"} {
		t.Run(mode, func(t *testing.T) {
			e := openFixture(t)
			template := Template{ID: "rex-context", Version: 1, Profile: "agent", Role: "director", Inputs: map[string]Contract{"workItem": {Type: "work-item", IssueType: "Story"}}}
			install(t, e, template)
			r, err := e.Create(t.Context(), CreateRequest{Template: template.Ref(), Inputs: Values{"workItem": "APP-10"}})
			if err != nil {
				t.Fatal(err)
			}
			x, err := e.ClaimStory(t.Context(), r.RunID, nodeName(), "fixture")
			if err != nil {
				t.Fatal(err)
			}
			location := RexLocation{Server: "unix:///fixture", SessionID: "session:fixture", WindowID: "window:fixture", BlockID: "block:fixture"}
			if mode != "unbound" {
				if err := e.bindRex(t.Context(), x, location); err != nil {
					t.Fatal(err)
				}
			}
			req := managedRequest{Store: e.Root, RunID: r.RunID, ExecutionID: x.ExecutionID, Token: x.Token, Rex: &location}
			if mode == "wrong-capability" {
				req.Token = "wrong-capability"
			}
			read, write, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer read.Close()
			defer write.Close()
			cmd := exec.Command(binary, "director", "--context-fd")
			cmd.Env = rexEnvironment(location)
			if mode == "wrong-terminal" {
				cmd.Env = append(cmd.Env, "REX_BLOCK=block:other")
			}
			if mode == "headless" {
				data, _ := json.Marshal(req)
				cmd = exec.Command(binary, "director", "--context-stdin")
				cmd.Stdin = bytes.NewReader(data)
			} else {
				cmd.ExtraFiles = []*os.File{read}
				if err := writeRexFrame(write, req); err != nil {
					t.Fatal(err)
				}
			}
			if output, err := cmd.CombinedOutput(); err == nil {
				t.Fatalf("invalid Rex context started: %s", output)
			}
			observed, _ := e.Execution(x.ExecutionID)
			if observed.PID != 0 {
				t.Fatal("rejected context gained actor authority")
			}
		})
	}
}

func TestRexResumeCannotSilentlyBecomeHeadless(t *testing.T) {
	e, _, old, target, _, _ := stoppedRuntimeFixture(t)
	if err := e.tx(t.Context(), func(d *database) error {
		x := d.Executions[old.ExecutionID]
		x.Rex = &RexLocation{Server: "unix:///fixture", SessionID: "session:fixture"}
		d.Executions[x.ExecutionID] = x
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	before, _ := e.read()
	var out, errout bytes.Buffer
	code := Main(t.Context(), []string{"--store", e.Root, "runtime", "resume", old.ExecutionID, "--run", target, "--restart-at", "review", "--runner", "/nonexistent"}, nil, &out, &errout)
	after, _ := e.read()
	if code == 0 || !strings.Contains(errout.String(), "requires --rex") || len(before.Executions) != len(after.Executions) || before.Claims["APP-10"] != after.Claims["APP-10"] {
		t.Fatalf("Rex recovery silently fell back: code=%d %s", code, errout.String())
	}
}
