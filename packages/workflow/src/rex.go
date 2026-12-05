package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// RexLocation is terminal placement, not execution authority. Generated launch
// capabilities use a private pipe, not Rex arguments or launcher output.
type RexLocation struct {
	Server    string `json:"server"`
	SessionID string `json:"sessionID"`
	WindowID  string `json:"windowID"`
	BlockID   string `json:"blockID"`
}

type rexWindow struct {
	WindowID string   `json:"window_id"`
	BlockIDs []string `json:"block_ids"`
}
type rexCreated struct {
	SessionID      string      `json:"session_id"`
	InitialWindows []rexWindow `json:"initial_windows"`
	rexWindow
}

func rexJSON(ctx context.Context, server string, args []string, result any) error {
	prefix := []string{"--autostart=false", "--timeout=10s"}
	if server != "" {
		prefix = append(prefix, "--server", server)
	}
	cmd := exec.Command("rex", append(prefix, args...)...)
	output := &boundedGitOutput{}
	cmd.Stdout = output
	cmd.WaitDelay = 250 * time.Millisecond
	code, err := runGroup(ctx, cmd)
	if err != nil {
		return fmt.Errorf("Rex request: %w", err)
	}
	if code != 0 {
		return fmt.Errorf("Rex request failed (exit %d); no request retry or agent relaunch", code)
	}
	if result == nil {
		return nil
	}
	if err := json.Unmarshal([]byte(output.String()), result); err != nil {
		return fmt.Errorf("invalid Rex response: %w", err)
	}
	return nil
}

func discoverRex(ctx context.Context) (*RexLocation, error) {
	var who struct {
		Endpoint  string `json:"endpoint"`
		Principal struct {
			Transport string `json:"transport"`
			UID       *int   `json:"uid"`
		} `json:"principal"`
	}
	if err := rexJSON(ctx, "", []string{"whoami", "--json"}, &who); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(who.Endpoint, "unix:///") || who.Principal.Transport != "unix" || who.Principal.UID == nil || *who.Principal.UID != os.Getuid() {
		return nil, fmt.Errorf("Rex requires a local Unix server owned by the current user")
	}
	return &RexLocation{Server: who.Endpoint}, nil
}

func (e *Engine) bindRex(ctx context.Context, x Execution, location RexLocation) error {
	return e.tx(ctx, func(d *database) error {
		current, err := authorize(d, x.ExecutionID, x.Token)
		if err != nil {
			return err
		}
		if current.ProcessState != "starting" || current.Rex != nil {
			return fmt.Errorf("Rex execution already placed or started")
		}
		if current.Actor == "sub-agent" {
			parent := d.Executions[current.SupervisorExecutionID]
			if parent.Actor != "director" || parent.Rex == nil || parent.Rex.Server != location.Server || parent.Rex.SessionID != location.SessionID {
				return fmt.Errorf("worker Rex session differs from its Director")
			}
		}
		current.Rex = &location
		d.Executions[x.ExecutionID] = current
		return nil
	})
}

type rexSession struct {
	SessionID string `json:"session_id"`
	Label     string `json:"label"`
}

func (s *rexSession) UnmarshalJSON(data []byte) error {
	var required struct {
		SessionID *string `json:"session_id"`
		Label     *string `json:"label"`
	}
	if err := json.Unmarshal(data, &required); err != nil {
		return err
	}
	if required.SessionID == nil || *required.SessionID == "" || required.Label == nil {
		return fmt.Errorf("Rex session listing requires string session_id and label; refusing to create a duplicate")
	}
	s.SessionID, s.Label = *required.SessionID, *required.Label
	return nil
}

func (l *LocalExecutor) storyRexSession(ctx context.Context, e *Engine, run Run) (string, error) {
	var response struct {
		Sessions json.RawMessage `json:"sessions"`
	}
	if err := rexJSON(ctx, l.Rex.Server, []string{"ls", "--json"}, &response); err != nil {
		return "", err
	}
	// session.list explicitly allows a null collection as the empty-list encoding;
	// missing/top-level-null responses and missing/null entry fields are not valid.
	var sessions []rexSession
	if len(response.Sessions) == 0 || json.Unmarshal(response.Sessions, &sessions) != nil {
		return "", fmt.Errorf("invalid Rex session listing; refusing to create a duplicate")
	}
	d, err := e.read()
	if err != nil {
		return "", err
	}
	owned := map[string]bool{}
	for _, prior := range d.Executions {
		if prior.Actor == "director" && prior.Node == l.Node && prior.Rex != nil && prior.Rex.Server == l.Rex.Server && d.Runs[prior.RunID].StoryKey == run.StoryKey {
			owned[prior.Rex.SessionID] = true
		}
	}
	var known, named []string
	for _, session := range sessions {
		if session.SessionID == "" {
			return "", fmt.Errorf("invalid Rex session ID; refusing to create a duplicate")
		}
		if l.RexSession != "" && session.SessionID == l.RexSession {
			if !owned[session.SessionID] && session.Label != run.StoryKey {
				return "", fmt.Errorf("selected Rex session does not belong to Story %s", run.StoryKey)
			}
			return session.SessionID, nil
		}
		if owned[session.SessionID] {
			known = append(known, session.SessionID)
		}
		if session.Label == run.StoryKey {
			named = append(named, session.SessionID)
		}
	}
	if l.RexSession != "" {
		return "", fmt.Errorf("selected Rex session is unavailable; no new session created")
	}
	// An explicit recovery operand identifies its previous Director unambiguously,
	// even when older launcher versions left multiple sessions with this label.
	for _, id := range known {
		if id == l.Rex.SessionID {
			return id, nil
		}
	}
	candidates := known
	if len(candidates) == 0 {
		candidates = named
	}
	if len(candidates) > 1 {
		return "", fmt.Errorf("multiple Rex sessions for Story %s; choose --rex-session FULL_ID from %s; no new session created", run.StoryKey, strings.Join(candidates, ", "))
	}
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	return "", nil
}

func (l *LocalExecutor) launchRex(ctx context.Context, e *Engine, runID string, x Execution, director bool) error {
	if x.Node != l.Node {
		return fmt.Errorf("Rex placement requires Runtime on the assigned Director node")
	}
	run, err := e.Run(runID)
	if err != nil {
		return err
	}
	var source Revision
	if err := convert(run.Inputs["sourceRevision"], &source); err != nil {
		return err
	}
	if !filepath.IsAbs(source.Repository) || !gitObjectID(source.Commit) {
		return fmt.Errorf("Rex requires an absolute prepared checkout and bound commit")
	}
	workspace, err := l.storyCheckout(ctx, Task{RunID: runID}, source)
	if err != nil {
		return err
	}
	binary := l.Binary
	if binary == "" {
		binary, err = os.Executable()
	}
	if err != nil {
		return err
	}
	if !filepath.IsAbs(binary) {
		return fmt.Errorf("Rex requires an absolute workflow binary")
	}
	terminal, err := newRexListener()
	if err != nil {
		return err
	}
	defer terminal.close()
	setup, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	stop := context.AfterFunc(setup, func() { _ = terminal.listener.Close() })
	defer stop()
	sessionID := l.Rex.SessionID
	if director {
		sessionID, err = l.storyRexSession(setup, e, run)
		if err != nil {
			return err
		}
	} else if sessionID == "" {
		return fmt.Errorf("worker requires its Director's Rex session")
	}
	newSession := director && sessionID == ""
	label := x.Role + " " + x.ExecutionID
	args := []string{"new", run.StoryKey, "--window", label}
	if !newSession {
		focus := "--focus=false"
		if director {
			focus = "--focus=true"
		}
		args = []string{"window", "new", "-s", sessionID, label, focus}
	}
	// Retain the bridge only until our wait/quiescence observation; the deferred
	// cleanup then closes it explicitly, even after a quick actor failure.
	args = append(args, "-c", workspace, "--shell=none", "--keep-open", "--json", "--", binary, "rex-terminal", terminal.path)
	var created rexCreated
	if err := rexJSON(setup, l.Rex.Server, args, &created); err != nil {
		return err
	}
	location := RexLocation{Server: l.Rex.Server, SessionID: sessionID}
	window := created.rexWindow
	if newSession {
		if created.SessionID == "" || len(created.InitialWindows) != 1 {
			return fmt.Errorf("Rex did not return one initial Director window")
		}
		location.SessionID = created.SessionID
		window = created.InitialWindows[0]
	}
	if window.WindowID == "" || len(window.BlockIDs) != 1 || window.BlockIDs[0] == "" {
		return fmt.Errorf("Rex did not return a single actor terminal")
	}
	location.WindowID, location.BlockID = window.WindowID, window.BlockIDs[0]
	canClose := true // No actor has been started yet.
	defer func() {
		if !canClose {
			return
		}
		cleanup, cancelCleanup := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancelCleanup()
		if err := closeRexTerminal(cleanup, location); err != nil {
			// UI cleanup cannot revoke delivery or relaunch a stopped actor.
			fmt.Fprintf(os.Stderr, "workflow: could not close Rex terminal %s: %v\n", location.BlockID, err)
		}
	}()
	conn, tty, err := terminal.accept(setup, location)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer tty.Close()
	if err := e.bindRex(setup, x, location); err != nil {
		return err
	}
	if err := writeRexFrame(conn, rexReady{Ready: true}); err != nil {
		return err
	}
	stop()
	actorCtx, stopActor := context.WithCancel(ctx)
	defer stopActor()
	// EOF, tab closure, Ctrl-C or any unexpected bridge input cancels the real
	// owned process. A terminal disappearing is never an exit observation.
	watcher := make(chan struct{})
	go func() { defer close(watcher); var b [1]byte; _, _ = conn.Read(b[:]); stopActor() }()
	req := managedRequest{Store: e.Root, RunID: runID, ExecutionID: x.ExecutionID, Token: x.Token, Model: l.Model, Runner: l.AgentRunner, Rex: &location}
	mode := "worker"
	if director {
		mode = "director"
	}
	cmd := exec.Command(binary, mode, "--context-fd")
	cmd.Dir = workspace
	cmd.Env = rexEnvironment(location)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	read, write, err := os.Pipe()
	if err != nil {
		_ = conn.Close()
		<-watcher
		return err
	}
	cmd.ExtraFiles = []*os.File{read}
	written := make(chan error, 1)
	go func() { written <- writeRexFrame(write, req) }()
	fmt.Fprintf(tty, "\x1b]0;%s\x07workflow: %s %s\n", label, x.Role, x.ExecutionID)
	canClose = false // Only a reconciled physical exit may enable cleanup now.
	code, runErr := runGroup(actorCtx, cmd)
	// The private context pipe doubles as a parent-death lifeline. No Rex
	// daemon inherits its writer; a lost supervisor cancels the managed actor.
	_ = write.Close()
	_ = read.Close()
	runErr = errors.Join(runErr, <-written)
	exitErr := managedExit(ctx, e, x, code, runErr, cmd.Process != nil)
	// The controller's own group can be gone while an owned descendant remains
	// unknown. Reconcile engine completion before reporting terminal quiescence.
	quiet := !errors.Is(exitErr, ErrUncertain)
	// Keep the quiescent Director result readable. Workers remain ephemeral;
	// retaining a terminal never retains ownership or a live actor process.
	canClose = quiet && !director
	if quiet {
		fmt.Fprintf(tty, "\x1b]0;%s (finished)\x07", label)
	}
	_ = writeRexFrame(conn, rexExit{Code: code, Quiescent: quiet})
	_ = conn.Close()
	<-watcher
	return exitErr
}

func closeRexTerminal(ctx context.Context, location RexLocation) error {
	// Close only our pane: a user may have added unrelated panes to this tab.
	closeErr := rexJSON(ctx, location.Server, []string{"block", "close", "-s", location.SessionID, location.BlockID}, nil)
	if closeErr == nil {
		return nil
	}
	// Manual tab/session closure is already the requested terminal state.
	var response struct {
		Sessions json.RawMessage `json:"sessions"`
		Blocks   json.RawMessage `json:"blocks"`
	}
	if err := rexJSON(ctx, location.Server, []string{"ls", "--json"}, &response); err != nil {
		return closeErr
	}
	var sessions []struct {
		SessionID string `json:"session_id"`
	}
	if len(response.Sessions) == 0 || json.Unmarshal(response.Sessions, &sessions) != nil {
		return closeErr
	}
	found := false
	for _, session := range sessions {
		if session.SessionID == "" {
			return closeErr
		}
		if session.SessionID == location.SessionID {
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	response.Blocks = nil
	if err := rexJSON(ctx, location.Server, []string{"block", "ls", "-s", location.SessionID, "--json"}, &response); err != nil {
		return closeErr
	}
	var blocks []struct {
		BlockID string `json:"block_id"`
	}
	if len(response.Blocks) == 0 || json.Unmarshal(response.Blocks, &blocks) != nil {
		return closeErr
	}
	for _, block := range blocks {
		if block.BlockID == "" {
			return closeErr
		}
		if block.BlockID == location.BlockID {
			return closeErr
		}
	}
	return nil
}

func rexEnvironment(location RexLocation) []string {
	env := os.Environ()
	filtered := make([]string, 0, len(env)+2)
	for _, value := range env {
		if !strings.HasPrefix(value, "REX_SESSION=") && !strings.HasPrefix(value, "REX_BLOCK=") {
			filtered = append(filtered, value)
		}
	}
	return append(filtered, "REX_SESSION="+location.SessionID, "REX_BLOCK="+location.BlockID)
}

// A framed request followed by an open pipe supplies both capability context
// and supervisor liveness without putting secrets in a command or a disk file.
func managedRexContext(ctx context.Context) (context.Context, managedRequest, func(), error) {
	syscall.CloseOnExec(3)
	pipe := os.NewFile(3, "workflow-context")
	if pipe == nil {
		return ctx, managedRequest{}, func() {}, fmt.Errorf("missing generated context pipe")
	}
	var req managedRequest
	if err := readRexFrame(pipe, &req); err != nil {
		_ = pipe.Close()
		return ctx, req, func() {}, err
	}
	if req.Rex == nil || req.Rex.SessionID != os.Getenv("REX_SESSION") || req.Rex.BlockID != os.Getenv("REX_BLOCK") {
		_ = pipe.Close()
		return ctx, req, func() {}, fmt.Errorf("managed Rex terminal context mismatch")
	}
	child, cancel := context.WithCancel(ctx)
	go func() { var b [1]byte; _, _ = pipe.Read(b[:]); cancel() }()
	return child, req, func() { cancel(); _ = pipe.Close() }, nil
}
