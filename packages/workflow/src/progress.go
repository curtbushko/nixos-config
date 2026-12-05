package workflow

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"
)

// actorConsole serializes coordination messages with the Director's planning UI.
// It retains no output; the terminal is the only display buffer.
type actorConsole struct {
	mu sync.Mutex
	io.Writer
}

func (c *actorConsole) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Writer.Write(p)
}

// Observe published engine state from the Director terminal (or the launching
// terminal for headless delivery). Diagnostics stay separate from JSON results.
func reportDelivery(e *Engine, owner Execution, out io.Writer, deliver func() (Run, error)) (Run, error) {
	seen := map[string]bool{}
	seenCommands := map[string]bool{}
	if d, err := e.read(); err == nil {
		for key := range progressCommands(&d, owner.RunID) {
			seenCommands[key] = true
		}
		for id, x := range d.Executions {
			if !executionDescends(&d, id, owner.ExecutionID) {
				seen[id] = true
				continue
			}
			if x.ProcessState == "exited" {
				seen[id] = true
			}
		}
	}
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		sample := func() {
			d, err := e.read()
			if err != nil {
				// Busy/unpublished state is not progress evidence.
				return
			}
			ids := make([]string, 0, len(d.Executions))
			for id := range d.Executions {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			for _, id := range ids {
				x := d.Executions[id]
				if seen[id] || (x.Actor != "director" && x.Actor != "sub-agent") || !executionDescends(&d, id, owner.ExecutionID) {
					continue
				}
				seen[id] = true
				r := d.Runs[x.RunID]
				phase := "Running"
				if x.ProcessState == "starting" {
					phase = "Launching"
				}
				if x.ProcessState == "exited" {
					phase = "Finished"
				}
				fmt.Fprintf(out, "%s %s %s\n", phase, oneLine(x.Role), progressItem(&d, r))
			}
			commands := progressCommands(&d, owner.RunID)
			keys := make([]string, 0, len(commands))
			for key := range commands {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				if !seenCommands[key] {
					seenCommands[key] = true
					fmt.Fprintln(out, commands[key])
				}
			}
		}
		sample()
		for {
			select {
			case <-ticker.C:
				sample()
			case <-stop:
				sample()
				return
			}
		}
	}()
	r, err := deliver()
	close(stop)
	<-done
	story := r.StoryKey
	if story == "" {
		if original, readErr := e.Run(owner.RunID); readErr == nil {
			story = original.StoryKey
		}
	}
	if err != nil {
		fmt.Fprintf(out, "Story %s unverified: %s\n", oneLine(story), oneLine(err.Error()))
	} else {
		fmt.Fprintf(out, "Story %s %s (%s)", oneLine(story), oneLine(r.State), oneLine(string(r.Outcome)))
		if r.Reason != "" {
			fmt.Fprintf(out, ": %s", oneLine(r.Reason))
		}
		fmt.Fprintln(out)
	}
	return r, err
}

// Commands have no separate actor terminal; include checks and integration from
// their published step state. Existing results are seeded on resume, not replayed.
func progressCommands(d *database, root string) map[string]string {
	messages := map[string]string{}
	for id, r := range d.Runs {
		if !progressRunWithin(d, id, root) {
			continue
		}
		for _, step := range d.Templates[r.Template.String()].Template.Steps {
			result := r.Steps[step.ID]
			if step.Kind != "command" || result.State == "" || result.State == "pending" {
				continue
			}
			phase := "Running"
			if result.State != "in-progress" {
				phase = "Finished"
			}
			key := id + "/" + step.ID + "/" + result.InputDigest
			messages[key] = fmt.Sprintf("%s %s %s", phase, oneLine(step.ID), progressItem(d, r))
		}
	}
	return messages
}

func progressRunWithin(d *database, id, root string) bool {
	seen := map[string]bool{}
	for id != "" && !seen[id] {
		if id == root {
			return true
		}
		seen[id] = true
		id = d.Runs[id].ParentRunID
	}
	return false
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func progressItem(d *database, r Run) string {
	key := groupKey(r.Inputs["workItem"])
	if key == "" {
		key = r.StoryKey
	}
	item := d.Items[key]
	if item.Summary == "" {
		return oneLine(key)
	}
	return oneLine(key + " — " + item.Summary)
}
