package workflow

import (
	"bytes"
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

type commandExit struct{ Code int }

func (e commandExit) Error() string { return fmt.Sprintf("command exited %d", e.Code) }
func git(ctx context.Context, repo string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false", "-C", repo}, args...)...)
	output := &boundedGitOutput{}
	cmd.Stdout = output
	cmd.WaitDelay = 250 * time.Millisecond
	code, err := runGroup(ctx, cmd)
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	if code != 0 {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), commandExit{Code: code})
	}
	return strings.TrimSpace(output.String()), nil
}
func cleanRevision(ctx context.Context, repo string) (string, error) {
	canonical, err := canonicalCheckout(ctx, repo)
	if err != nil {
		return "", err
	}
	root, err := git(ctx, canonical, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	if root != canonical {
		return "", fmt.Errorf("prepared Story checkout differs from the actual Git worktree root")
	}
	head, err := git(ctx, repo, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	dirty, err := git(ctx, repo, "status", "--porcelain", "--untracked-files=all")
	if err != nil {
		return "", err
	}
	if dirty != "" {
		return "", fmt.Errorf("source must be clean and committed")
	}
	return head, nil
}
func targetRevision(ctx context.Context, value Values) (Revision, error) {
	var target Target
	if err := convert(value, &target); err != nil {
		return Revision{}, err
	}
	head, err := cleanRevision(ctx, target.Repository)
	if err != nil {
		return Revision{}, err
	}
	branch, err := git(ctx, target.Repository, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		return Revision{}, err
	}
	if branch != target.Branch {
		return Revision{}, fmt.Errorf("integration target branch changed")
	}
	return Revision{Repository: target.Repository, Commit: head}, nil
}

type LocalExecutor struct {
	Engine      *Engine
	Skills      string
	Model       string
	AgentRunner string
	Node        string
	Binary      string
	Rex         *RexLocation
	RexSession  string // Explicit operator selection; never a new actor capability.
	console     *actorConsole
}

// Agents and checks share the Story checkout, so local role dispatch is serial.
func (l *LocalExecutor) Parallelism() int { return 1 }

func (l *LocalExecutor) Execute(ctx context.Context, task Task) (Result, error) {
	if task.Execution.Node != l.Node {
		return Result{}, fmt.Errorf("worker placement differs from Director node")
	}
	var revision Revision
	hasSource := task.Inputs["sourceRevision"] != nil
	if hasSource {
		if err := convert(task.Inputs["sourceRevision"], &revision); err != nil {
			return Result{}, err
		}
	}
	workspace := ""
	if hasSource {
		if !filepath.IsAbs(revision.Repository) || !gitObjectID(revision.Commit) {
			return Result{}, fmt.Errorf("source revision needs absolute repository and commit")
		}
		var err error
		workspace, err = l.storyCheckout(ctx, task, revision)
		if err != nil {
			return Result{}, err
		}
		// Control actions inspect the current Story target themselves; inherited
		// initial source inputs are not a request to rewind its checkout.
		if task.Step.Action.Command == "workflow-integrate" || task.Step.Action.Command == "workflow-snapshot" {
			return l.command(ctx, task, revision)
		}
		head, err := cleanRevision(ctx, workspace)
		if err != nil {
			return Result{}, err
		}
		if head != revision.Commit {
			return Result{}, fmt.Errorf("workspace is not bound to assigned revision")
		}
	}
	task.Workspace = workspace
	if task.Step.Kind == "command" {
		return l.command(ctx, task, revision)
	}
	if task.Step.Action.Skill == "" {
		return Result{}, fmt.Errorf("only assigned skill actions may execute locally")
	}
	if workspace == "" {
		return Result{}, fmt.Errorf("agent needs a bound source revision in the prepared Story checkout")
	}
	dir := filepath.Join(l.Engine.Root, "assignments")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return Result{}, err
	}
	assignment := filepath.Join(dir, task.Execution.ExecutionID+"-"+task.Step.ID+".json")
	resultPath := filepath.Join(dir, task.Execution.ExecutionID+"-"+task.Step.ID+".result.json")
	if _, err := os.Lstat(resultPath); err == nil {
		return Result{}, fmt.Errorf("existing submission; execution cannot be replayed")
	} else if !errors.Is(err, os.ErrNotExist) {
		return Result{}, err
	}
	b, err := json.MarshalIndent(task, "", "  ")
	if err != nil {
		return Result{}, err
	}
	if err = os.WriteFile(assignment, b, 0600); err != nil {
		return Result{}, err
	}
	var command *exec.Cmd
	if l.AgentRunner != "" {
		info, err := os.Lstat(l.AgentRunner)
		if err != nil || !info.Mode().IsRegular() {
			return Result{}, fmt.Errorf("agent runner must be a regular file")
		}
		command = exec.Command("bash", l.AgentRunner)
	} else {
		if l.Model == "" {
			return Result{}, fmt.Errorf("agent model is required")
		}
		skill := filepath.Join(l.Skills, task.Step.Action.Skill, "SKILL.md")
		if info, err := os.Stat(skill); err != nil || !info.Mode().IsRegular() {
			return Result{}, fmt.Errorf("assigned skill unavailable")
		}
		prompt := fmt.Sprintf("Read %s and %s. Perform only this assignment in %s. You are role %s on node %s. Do not launch agents, change workflow state, merge/push/deploy, or approve your own implementation. Declared command steps after your work are engine-owned; that does not prohibit focused, non-mutating verification of the frozen candidate during review. A reviewEvidence field, when present in your assignment, separates producerClaims (reported assertions, not independent proof) from checks (already completed engine-run results bound to the candidate). Assess that evidence independently against source and the assigned rubrics; do not assume a producer claim is true or demand transcript/history retention. Missing evidence remains unverified. Submit a JSON Result with state completed, outcome pass/fail/unverified, outputs, concise reason and source/scenario evidence via workflow submit FILE. Builder pass means clean committed candidate submitted, not accepted. Reviewers inspect the supplied revision independently; fail needs findings. Use workflow assignment for context. Do not use legacy agent-work/agent-coordinate commands for this run. No transcripts or activity logs.", assignment, skill, workspace, task.Execution.Role, task.Execution.Node)
		command, err = l.piCommand(skill, prompt)
		if err != nil {
			return Result{}, err
		}
	}
	command.Dir = workspace
	binary := l.Binary
	if binary == "" {
		binary, err = os.Executable()
		if err != nil {
			return Result{}, err
		}
	}
	command.Env = append(os.Environ(), "WORKFLOW_BIN="+binary, "WORKFLOW_STORE="+l.Engine.Root, "WORKFLOW_ASSIGNMENT="+assignment, "WORKFLOW_EXECUTION_ID="+task.Execution.ExecutionID, "WORKFLOW_STEP_ID="+task.Step.ID, "WORKFLOW_TOKEN="+task.Execution.Token, "WORKFLOW_RESULT="+resultPath, "WORKFLOW_WORKSPACE="+workspace)
	var code int
	if l.Rex != nil {
		if l.console != nil {
			// Only Pi owns rendering while its native UI is active. Coordinator
			// messages wait until the planning UI has shut down cleanly.
			l.console.mu.Lock()
			defer l.console.mu.Unlock()
		}
		command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
		command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Foreground: true, Ctty: 0}
		code, err = runGroup(ctx, command)
		if !errors.Is(err, ErrUncertain) {
			err = errors.Join(err, restoreActorForeground(os.Stdin))
		}
	} else {
		code, err = runProcess(ctx, command)
	}
	if err != nil {
		return Result{}, err
	}
	if code != 0 {
		return Result{}, fmt.Errorf("agent exited unsuccessfully (%d); no output log retained", code)
	}
	info, err := os.Lstat(resultPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return Result{}, fmt.Errorf("missing/invalid bounded agent submission")
	}
	data, err := os.ReadFile(resultPath)
	if err != nil {
		return Result{}, err
	}
	var result Result
	if err = json.Unmarshal(data, &result); err != nil {
		return result, err
	}
	if hasSource {
		head, err := cleanRevision(ctx, workspace)
		if err != nil {
			return result, err
		}
		if task.Execution.Role != "builder" && head != revision.Commit {
			return result, fmt.Errorf("reviewer changed assessed source")
		}
		if task.Execution.Role == "builder" && result.Outcome == "pass" {
			if result.Outputs == nil {
				result.Outputs = Values{}
			}
			result.Outputs["revision"] = encode(Revision{Repository: revision.Repository, Commit: head})
		}
	}
	return result, nil
}
func (l *LocalExecutor) command(ctx context.Context, task Task, revision Revision) (Result, error) {
	result := Result{State: "completed", Outcome: "pass", Outputs: Values{}}
	if task.Step.Action.Command == "workflow-snapshot" {
		revision, err := targetRevision(ctx, asValues(task.Inputs["integrationTarget"]))
		if err != nil {
			return result, err
		}
		result.Outputs["revision"] = encode(revision)
		return result, nil
	}
	if task.Step.Action.Command == "workflow-integrate" {
		var target Target
		if err := convert(task.Inputs["integrationTarget"], &target); err != nil {
			return result, err
		}
		if target.Repository == "" || target.Branch == "" {
			return result, fmt.Errorf("integration target required")
		}
		base, err := cleanRevision(ctx, target.Repository)
		if err != nil {
			return result, err
		}
		branch, err := git(ctx, target.Repository, "symbolic-ref", "--short", "HEAD")
		if err != nil {
			return result, err
		}
		if branch != target.Branch {
			return result, fmt.Errorf("integration target branch changed")
		}
		if _, err = git(ctx, target.Repository, "merge-base", "--is-ancestor", base, revision.Commit); err != nil {
			var exit commandExit
			if !errors.As(err, &exit) || exit.Code != 1 {
				return result, err
			}
			return Result{State: "completed", Outcome: "fail", Reason: "candidate must be rebuilt on current Story source", Outputs: Values{"findings": []any{"integration target advanced; prepare and re-review a new candidate"}, "targetRevision": encode(Revision{Repository: target.Repository, Commit: base})}}, nil
		}
		if _, err = git(ctx, target.Repository, "merge", "--ff-only", revision.Commit); err != nil {
			return result, err
		}
		head, err := cleanRevision(ctx, target.Repository)
		if err != nil {
			return result, err
		}
		if head != revision.Commit {
			return result, fmt.Errorf("integration changed the reviewed candidate")
		}
		result.Outputs["revision"] = encode(Revision{Repository: target.Repository, Commit: head})
		return result, nil
	}
	command := strings.Fields(task.Step.Action.Command)
	if len(command) != 2 || command[0] != "task" || !regexpTaskTarget(command[1]) {
		return result, fmt.Errorf("command checks require an exact root task target; no shell evaluation")
	}
	if task.Workspace == "" {
		return result, fmt.Errorf("command check needs an assigned source revision")
	}
	found := false
	for _, name := range []string{"Taskfile.yml", "Taskfile.yaml", "Taskfile", "Taskfile.dist.yml", "Taskfile.dist.yaml", "Taskfile.dist"} {
		if info, err := os.Stat(filepath.Join(task.Workspace, name)); err == nil && info.Mode().IsRegular() {
			found = true
		}
	}
	if !found {
		return result, fmt.Errorf("root Taskfile is missing")
	}
	cmd := exec.Command("task", command[1], "--")
	cmd.Dir = task.Workspace
	code, err := runProcess(ctx, cmd)
	if err != nil {
		return result, err
	}
	if code != 0 {
		result.Outcome = "fail"
		result.Reason = fmt.Sprintf("%s exited %d", task.Step.Action.Command, code)
		result.Outputs["findings"] = []any{Values{"reason": result.Reason, "revision": revision.Commit}}
	}
	head, err := cleanRevision(ctx, task.Workspace)
	if err != nil {
		return result, fmt.Errorf("post-command source validation: %w", err)
	}
	if head != revision.Commit {
		return result, fmt.Errorf("check changed its bound source")
	}
	result.Outputs["result"] = Values{"exitCode": code, "revision": revision.Commit}
	result.Evidence = []string{task.Step.Action.Command + " against " + revision.Commit}
	return result, nil
}
func gitObjectID(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func regexpTaskTarget(s string) bool {
	if s == "" || s[0] == '-' {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == ':' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

// Commands cannot hand off detached writers as successful work. Normal shell
// exit with a surviving process group is uncertain, not permission to release
// ownership. This is process-group supervision, not a same-user OS sandbox.
func runProcess(ctx context.Context, cmd *exec.Cmd) (code int, returnErr error) {
	if err := ctx.Err(); err != nil {
		return -1, err
	}
	if cmd.Stdin == nil {
		cmd.Stdin = strings.NewReader("")
	}
	discard, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return -1, err
	}
	defer func() { returnErr = errors.Join(returnErr, discard.Close()) }()
	cmd.Stdout, cmd.Stderr = discard, discard
	return runGroup(ctx, cmd)
}

type boundedGitOutput struct{ buffer bytes.Buffer }

func (b *boundedGitOutput) String() string { return b.buffer.String() }
func (b *boundedGitOutput) Write(value []byte) (int, error) {
	if b.buffer.Len()+len(value) > 4<<20 {
		return 0, fmt.Errorf("Git output exceeds bounded capture")
	}
	return b.buffer.Write(value)
}
func runGroup(ctx context.Context, cmd *exec.Cmd) (int, error) {
	if err := ctx.Err(); err != nil {
		return -1, err
	}
	if cmd.Stdin == nil {
		cmd.Stdin = strings.NewReader("")
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	}
	if err := cmd.Start(); err != nil {
		return -1, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if cmd.ProcessState == nil {
			return -1, fmt.Errorf("%w: missing process wait observation", ErrUncertain)
		}
		code := cmd.ProcessState.ExitCode()
		if alive, probeErr := groupAlive(cmd.Process.Pid); alive || probeErr != nil {
			return code, fmt.Errorf("%w: process group %d remains after leader exit", ErrUncertain, cmd.Process.Pid)
		}
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			return code, err
		}
		return code, nil
	case <-ctx.Done():
		termErr := signalGroup(cmd.Process.Pid, syscall.SIGTERM)
		timer := time.NewTimer(250 * time.Millisecond)
		defer timer.Stop()
		waited := false
		select {
		case <-done:
			waited = true
		case <-timer.C:
		}
		killErr := signalGroup(cmd.Process.Pid, syscall.SIGKILL)
		if !waited {
			select {
			case <-done:
			case <-time.After(time.Second):
				return -1, fmt.Errorf("%w: process wait did not finish after cancellation", ErrUncertain)
			}
		}
		alive, probeErr := groupAlive(cmd.Process.Pid)
		if alive || probeErr != nil || termErr != nil || killErr != nil {
			return -1, fmt.Errorf("%w: cancellation could not establish group quiescence", ErrUncertain)
		}
		return -1, ctx.Err()
	}
}
func groupAlive(pid int) (bool, error) {
	err := syscall.Kill(-pid, 0)
	if errors.Is(err, syscall.ESRCH) {
		return false, nil
	}
	return err == nil, err
}
func signalGroup(pid int, signal syscall.Signal) error {
	err := syscall.Kill(-pid, signal)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}
