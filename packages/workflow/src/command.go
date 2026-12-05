package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const usage = `workflow: versioned actor workflows and Jira-shaped work items
Usage: workflow [--store ABSOLUTE_PATH] COMMAND
Default store: .workflow/ at the Git repository root, including from subdirectories.
Overrides: --store ABSOLUTE_PATH, then WORKFLOW_STORE. No global home-directory store.
  template install FILE...     Install immutable versioned YAML templates
  template list                List installed template versions
  template bootstrap           Install built-in workflows and configured skill templates
  options [FIELD]              List standard field choices and extension policy
  item put FILE                Import work items (single object or array)
  item show KEY                Show a work item
  run create FILE              Prepare a run with typed inputs/pinned bindings
  run show RUN                 Show current progress and outcomes
  runtime start RUN [--model PROVIDER/MODEL] [--runner FILE] [--rex] [--rex-session ID]
                               Launch and supervise the assigned Director
  runtime resume EXEC --run RUN --restart-at NODE --model PROVIDER/MODEL [--rex] [--rex-session ID]
                               Explicit same-run, same-node recovery after known stop
  runtime release STORY --execution EXEC
                               Release known-stopped ownership for an explicit new run
  epic status KEY --from STATUS --to STATUS
                               Explicit human-owned Epic status change
  assignment                   Read this agent's own assignment
  submit FILE                  Submit this agent's result, not issue acceptance

Nodes must use the same owner-controlled shared store. Runtime uses SSH for a
remote Director; the remote node must have workflow, Pi, and the skills installed.
--rex requires a same-user local Unix Rex server and Runtime on the assigned
Director node. It reuses the Story session or creates one if none exists;
--rex-session ID selects an existing session explicitly when matches are ambiguous.
closing a tab requests cancellation, never delivery or proof of quiescence.
No automatic takeover, restart, Jira synchronization, deployment or activation.
`

func Main(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer) int {
	err := command(ctx, args, in, out, errOut)
	if err != nil {
		fmt.Fprintln(errOut, "workflow:", err)
		if errors.Is(err, ErrNotDelivered) {
			return 2
		}
		return 1
	}
	return 0
}
func dump(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
func command(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "help" {
		_, err := io.WriteString(out, usage)
		return err
	}
	if args[0] == "rex-terminal" {
		return rexTerminal(ctx, args)
	}
	if args[0] == "director" || args[0] == "worker" {
		return managed(ctx, args, in, out)
	}
	flags := flag.NewFlagSet("workflow", flag.ContinueOnError)
	flags.SetOutput(errOut)
	root := flags.String("store", os.Getenv("WORKFLOW_STORE"), "authoritative shared store path (default: repository-root .workflow)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	args = flags.Args()
	if len(args) == 0 {
		return fmt.Errorf("command required; use --help")
	}
	if args[0] == "options" {
		if os.Getenv("WORKFLOW_EXECUTION_ID") != "" {
			return fmt.Errorf("assigned agents may only read their assignment and submit their own result")
		}
		if len(args) == 1 {
			return dump(out, StandardFieldOptions())
		}
		if len(args) != 2 {
			return fmt.Errorf("options accepts at most one field")
		}
		options, err := fieldOptions(args[1])
		if err != nil {
			return err
		}
		return dump(out, options)
	}
	if *root == "" {
		repository, err := git(ctx, ".", "rev-parse", "--show-toplevel")
		if err != nil {
			return fmt.Errorf("default store requires a Git repository; use --store outside a checkout: %w", err)
		}
		canonical, err := filepath.EvalSymlinks(repository)
		if err != nil {
			return fmt.Errorf("resolve repository root: %w", err)
		}
		*root = filepath.Join(canonical, ".workflow")
	}
	e, err := Open(*root)
	if err != nil {
		return err
	}
	if id := os.Getenv("WORKFLOW_EXECUTION_ID"); id != "" {
		x, authErr := e.Authorize(id, os.Getenv("WORKFLOW_TOKEN"))
		if authErr != nil {
			return authErr
		}
		if x.Actor == "director" && len(args) == 3 && args[0] == "item" && args[1] == "show" {
			run, err := e.Run(x.RunID)
			if err != nil {
				return err
			}
			item, err := e.Item(args[2])
			if err != nil {
				return err
			}
			if item.Key != run.StoryKey && !(item.IssueType == "Sub-task" && item.Parent == run.StoryKey) {
				return fmt.Errorf("item is outside this Director's Story")
			}
			return dump(out, item)
		}
		if args[0] != "assignment" && args[0] != "submit" {
			return fmt.Errorf("assigned agents may only read their assignment and submit their own result")
		}
	}
	switch args[0] {
	case "assignment":
		id := os.Getenv("WORKFLOW_EXECUTION_ID")
		if id == "" {
			return fmt.Errorf("generated assignment context required")
		}
		if _, err = e.Authorize(id, os.Getenv("WORKFLOW_TOKEN")); err != nil {
			return err
		}
		stepID := os.Getenv("WORKFLOW_STEP_ID")
		if !validID(stepID) {
			return fmt.Errorf("generated step context required")
		}
		path := filepath.Join(e.Root, "assignments", id+"-"+stepID+".json")
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = out.Write(b)
		return err
	case "submit":
		if len(args) != 2 {
			return fmt.Errorf("submit requires a result file")
		}
		id := os.Getenv("WORKFLOW_EXECUTION_ID")
		x, err := e.Authorize(id, os.Getenv("WORKFLOW_TOKEN"))
		if err != nil {
			return err
		}
		if x.Actor != "director" && x.Actor != "sub-agent" {
			return fmt.Errorf("only assigned agents submit assessments")
		}
		var submitted struct {
			State    string   `json:"state"`
			Outcome  Outcome  `json:"outcome"`
			Reason   string   `json:"reason,omitempty"`
			Outputs  Values   `json:"outputs,omitempty"`
			Evidence []string `json:"evidence,omitempty"`
		}
		if err = LoadDocument(ctx, args[1], &submitted); err != nil {
			return err
		}
		if !validOutcome(string(submitted.Outcome)) || submitted.State != "completed" && submitted.State != "blocked" {
			return fmt.Errorf("invalid submission state/outcome")
		}
		stepID := os.Getenv("WORKFLOW_STEP_ID")
		if !validID(stepID) {
			return fmt.Errorf("generated step context required")
		}
		run, err := e.Run(x.RunID)
		if err != nil {
			return err
		}
		if run.Steps[stepID].State != "in-progress" {
			return fmt.Errorf("step is not accepting a submission")
		}
		path := filepath.Join(e.Root, "assignments", id+"-"+stepID+".result.json")
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		writeErr := json.NewEncoder(file).Encode(submitted)
		return errorsJoinClose(writeErr, file)
	case "template":
		if len(args) < 2 {
			return fmt.Errorf("template install/list required")
		}
		if args[1] == "bootstrap" {
			count := 0
			for _, template := range BuiltinTemplates() {
				if err := e.Install(ctx, template); err != nil {
					return err
				}
				count++
			}
			var paths []string
			if root := os.Getenv("WORKFLOW_SKILL_ROOT"); root != "" {
				files, err := filepath.Glob(filepath.Join(root, "*", "*.template.yaml"))
				if err != nil {
					return err
				}
				if len(files) == 0 {
					return fmt.Errorf("configured skill root has no templates: %s", root)
				}
				paths = files
			}
			for _, path := range paths {
				var header Values
				if err := LoadDocument(ctx, path, &header); err != nil {
					return err
				}
				if header["id"] == nil {
					continue
				}
				template, err := LoadTemplate(ctx, path)
				if err != nil {
					return err
				}
				if err = e.Install(ctx, template); err != nil {
					return err
				}
				count++
			}
			return dump(out, Values{"installed": count})
		}
		if args[1] == "list" {
			d, err := e.read()
			if err != nil {
				return err
			}
			return dump(out, sortedKeys(d.Templates))
		}
		if args[1] != "install" || len(args) < 3 {
			return fmt.Errorf("template install requires files")
		}
		for _, path := range args[2:] {
			t, err := LoadTemplate(ctx, path)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			if err = e.Install(ctx, t); err != nil {
				return err
			}
		}
		return dump(out, Values{"installed": len(args) - 2})
	case "item":
		if len(args) != 3 {
			return fmt.Errorf("item put FILE or item show KEY required")
		}
		if args[1] == "show" {
			w, err := e.Item(args[2])
			if err != nil {
				return err
			}
			return dump(out, w)
		}
		if args[1] != "put" {
			return fmt.Errorf("unknown item command")
		}
		var raw json.RawMessage
		if err = LoadDocument(ctx, args[2], &raw); err != nil {
			return err
		}
		items := map[string]WorkItem{}
		if len(raw) > 0 && raw[0] == '[' {
			var list []WorkItem
			if err = strictJSON(raw, &list); err != nil {
				return err
			}
			for _, w := range list {
				if _, exists := items[w.Key]; exists {
					return fmt.Errorf("duplicate work-item key")
				}
				items[w.Key] = w
			}
		} else {
			var w WorkItem
			if err = strictJSON(raw, &w); err != nil {
				return err
			}
			items[w.Key] = w
		}
		if err = e.PutItems(ctx, items); err != nil {
			return err
		}
		return dump(out, Values{"imported": len(items)})
	case "run":
		if len(args) != 3 {
			return fmt.Errorf("run create FILE or run show ID required")
		}
		if args[1] == "show" {
			r, err := e.Run(args[2])
			if err != nil {
				return err
			}
			return dump(out, r)
		}
		if args[1] != "create" {
			return fmt.Errorf("unknown run command")
		}
		var req CreateRequest
		if err = LoadDocument(ctx, args[2], &req); err != nil {
			return err
		}
		r, err := e.Create(ctx, req)
		if err != nil {
			return err
		}
		return dump(out, r)
	case "runtime":
		return runtimeCommand(ctx, e, args[1:], out, errOut)
	case "epic":
		return epicCommand(ctx, e, args[1:], out, errOut)
	default:
		return fmt.Errorf("unknown command %q; use --help", args[0])
	}
}
func errorsJoinClose(err error, f *os.File) error {
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
func strictJSON(b []byte, to any) error {
	var raw any
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	buffer := bytes.NewReader(b)
	dec := json.NewDecoder(buffer)
	dec.DisallowUnknownFields()
	return dec.Decode(to)
}
func managed(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	if len(args) != 2 || (args[1] != "--context-stdin" && args[1] != "--context-fd") {
		return fmt.Errorf("managed execution requires generated private context")
	}
	var req managedRequest
	if args[1] == "--context-fd" {
		child, request, closeContext, err := managedRexContext(ctx)
		if err != nil {
			return err
		}
		defer closeContext()
		ctx, req = child, request
	} else {
		data, err := io.ReadAll(io.LimitReader(in, (1<<20)+1))
		if err != nil {
			return err
		}
		if len(data) > 1<<20 {
			return fmt.Errorf("managed context exceeds bounded size")
		}
		if err := strictJSON(data, &req); err != nil {
			return err
		}
		if req.Rex != nil {
			return fmt.Errorf("Rex actors require a generated context pipe and terminal")
		}
	}
	e, err := Open(req.Store)
	if err != nil {
		return err
	}
	actor := "sub-agent"
	if args[0] == "director" {
		actor = "director"
	}
	node := nodeName()
	if err = e.beginManaged(ctx, req.ExecutionID, req.Token, node, actor, req.RunID, req.Rex); err != nil {
		return errors.Join(err, e.rejectStart(ctx, req.ExecutionID, req.Token, err))
	}
	local := &LocalExecutor{Engine: e, Skills: os.Getenv("WORKFLOW_SKILL_ROOT"), Model: req.Model, AgentRunner: req.Runner, Node: node, Rex: req.Rex}
	deliver := func() (Run, error) {
		var r Run
		var driveErr error
		for {
			r, driveErr = e.Drive(ctx, req.RunID, req.ExecutionID, req.Token, local)
			if driveErr != nil || (r.State != "pending" && r.State != "in-progress") {
				break
			}
			select {
			case <-ctx.Done():
				driveErr = ctx.Err()
			case <-time.After(250 * time.Millisecond):
			}
			if driveErr != nil {
				break
			}
		}
		endErr := e.endManaged(context.WithoutCancel(ctx), req.ExecutionID, req.Token, driveErr)
		return r, errors.Join(driveErr, endErr)
	}
	if req.Rex != nil && actor == "director" {
		owner, err := e.Execution(req.ExecutionID)
		if err != nil {
			return err
		}
		local.console = &actorConsole{Writer: out}
		_, err = reportDelivery(e, owner, local.console, deliver)
		return err
	}
	r, err := deliver()
	if err != nil || req.Rex != nil {
		return err // Actor terminals display Pi, not internal run JSON.
	}
	return dump(out, r)
}
