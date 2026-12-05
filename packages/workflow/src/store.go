package workflow

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

type installed struct {
	Template Template `json:"template"`
	Digest   string   `json:"digest"`
}
type claim struct {
	ScopeHash   string `json:"scopeHash"`
	ExecutionID string `json:"executionID"`
	RunID       string `json:"runID"`
}
type database struct {
	Items      map[string]WorkItem  `json:"items"`
	Templates  map[string]installed `json:"templates"`
	Runs       map[string]Run       `json:"runs"`
	Executions map[string]Execution `json:"executions"`
	Claims     map[string]claim     `json:"claims"`
	Resources  map[string]string    `json:"resources"`
}
type Engine struct {
	Root string
	mu   sync.Mutex
}

func Open(root string) (*Engine, error) {
	if !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return nil, fmt.Errorf("store path must be absolute and canonical")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil || resolved != root {
		return nil, fmt.Errorf("symlink store path is not allowed")
	}
	return &Engine{Root: root}, nil
}
func fresh() database {
	return database{map[string]WorkItem{}, map[string]installed{}, map[string]Run{}, map[string]Execution{}, map[string]claim{}, map[string]string{}}
}
func digest(v any) string {
	b, _ := json.Marshal(v)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
func newID(prefix string) string { return prefix + rand.Text() }
func (e *Engine) unpublished() (bool, error) {
	for _, name := range []string{".lock", "engine.pending"} {
		if _, err := os.Lstat(filepath.Join(e.Root, name)); err == nil {
			return true, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return false, err
		}
	}
	return false, nil
}
func (e *Engine) read() (database, error) {
	deadline := time.Now().Add(3 * time.Second)
	for {
		busy, err := e.unpublished()
		if err != nil {
			return fresh(), err
		}
		if !busy {
			snapshot, readErr := e.readSnapshot()
			busy, err = e.unpublished()
			if err != nil {
				return fresh(), err
			}
			if !busy {
				return snapshot, readErr
			}
		}
		if time.Now().After(deadline) {
			return fresh(), fmt.Errorf("store busy or interrupted; publication is not authoritative")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
func (e *Engine) readSnapshot() (database, error) {
	d := fresh()
	path := filepath.Join(e.Root, "engine.json")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	if !info.Mode().IsRegular() {
		return d, fmt.Errorf("store must be a regular file")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return d, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&d); err != nil {
		return d, err
	}
	if err = dec.Decode(new(any)); err != io.EOF {
		return d, fmt.Errorf("invalid trailing store data")
	}
	if d.Items == nil || d.Templates == nil || d.Runs == nil || d.Executions == nil || d.Claims == nil || d.Resources == nil {
		return d, fmt.Errorf("invalid store: required record maps are missing")
	}
	for id, r := range d.Runs {
		if r.Children == nil {
			r.Children = map[string][]string{}
		}
		if r.RecoveryUsed == nil {
			r.RecoveryUsed = map[string]int{}
		}
		d.Runs[id] = r
	}
	return d, nil
}
func (e *Engine) tx(ctx context.Context, f func(*database) error) (returnErr error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	lock := filepath.Join(e.Root, ".lock")
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	for {
		err := os.Mkdir(lock, 0700)
		if err == nil {
			break
		}
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return fmt.Errorf("store busy or interrupted; no automatic lock takeover")
		case <-time.After(5 * time.Millisecond):
		}
	}
	defer func() { returnErr = errors.Join(returnErr, syscall.Rmdir(lock)) }()
	pending := filepath.Join(e.Root, "engine.pending")
	if _, err := os.Lstat(pending); err == nil {
		return fmt.Errorf("interrupted pending write; reconcile explicitly")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	d, err := e.readSnapshot()
	if err != nil {
		return err
	}
	before := digest(d)
	if err = f(&d); err != nil {
		return err
	}
	if before == digest(d) {
		return nil
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.OpenFile(pending, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(append(b, '\n'))
	syncErr := file.Sync()
	closeErr := file.Close()
	if err = errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	if err = os.Rename(pending, filepath.Join(e.Root, "engine.json")); err != nil {
		return err
	}
	dir, err := os.Open(e.Root)
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}
func (e *Engine) Run(id string) (Run, error) {
	d, err := e.read()
	if err != nil {
		return Run{}, err
	}
	r, ok := d.Runs[id]
	if !ok {
		return r, fmt.Errorf("unknown run %s", id)
	}
	return r, nil
}
func (e *Engine) Item(key string) (WorkItem, error) {
	d, err := e.read()
	if err != nil {
		return WorkItem{}, err
	}
	w, ok := d.Items[key]
	if !ok {
		return w, fmt.Errorf("unknown work item %s", key)
	}
	return w, nil
}
func (e *Engine) Execution(id string) (Execution, error) {
	d, err := e.read()
	if err != nil {
		return Execution{}, err
	}
	x, ok := d.Executions[id]
	if !ok {
		return x, fmt.Errorf("unknown execution")
	}
	return x, nil
}
func (e *Engine) Install(ctx context.Context, t Template) error {
	if err := ValidateTemplate(t); err != nil {
		return err
	}
	return e.tx(ctx, func(d *database) error {
		key := t.Ref().String()
		hash := digest(t)
		if old, ok := d.Templates[key]; ok && old.Digest != hash {
			return fmt.Errorf("immutable template version %s already exists", key)
		}
		d.Templates[key] = installed{t, hash}
		return nil
	})
}
func (e *Engine) PutItems(ctx context.Context, items map[string]WorkItem) error {
	return e.tx(ctx, func(d *database) error {
		for key, w := range items {
			if old, ok := d.Items[key]; ok && old.Status != w.Status {
				return fmt.Errorf("status changes require a guarded workflow transition")
			}
			d.Items[key] = w
		}
		return ValidateItems(d.Items)
	})
}
func (e *Engine) Authorize(id, token string) (Execution, error) {
	d, err := e.read()
	if err != nil {
		return Execution{}, err
	}
	return authorize(&d, id, token)
}
func authorize(d *database, id, token string) (Execution, error) {
	x, ok := d.Executions[id]
	if !ok || token == "" || x.Token != token || x.State != "in-progress" || (x.ProcessState != "starting" && x.ProcessState != "running") {
		return x, fmt.Errorf("invalid execution capability")
	}
	r, ok := d.Runs[x.RunID]
	if !ok {
		return x, fmt.Errorf("missing execution run")
	}
	if r.StoryKey != "" && x.Actor != "runtime" {
		owner, ok := d.Claims[r.StoryKey]
		if !ok {
			return x, fmt.Errorf("missing Story claim")
		}
		if owner.ScopeHash != scopeHash(encode(d.Items[r.StoryKey])) {
			return x, fmt.Errorf("Story scope changed; current authority requires reassessment")
		}
		cur := x
		for cur.ExecutionID != owner.ExecutionID {
			p, exists := d.Executions[cur.SupervisorExecutionID]
			if !exists {
				return x, fmt.Errorf("execution is not delegated by current Story owner")
			}
			if p.State != "in-progress" || (p.ProcessState != "starting" && p.ProcessState != "running") {
				return x, fmt.Errorf("supervising execution is no longer active")
			}
			cur = p
		}
	}
	return x, nil
}
func (e *Engine) ClaimStory(ctx context.Context, runID, node, supervisor string) (Execution, error) {
	var x Execution
	err := e.tx(ctx, func(d *database) error {
		r, ok := d.Runs[runID]
		if !ok || r.StoryKey == "" {
			return fmt.Errorf("Story run required")
		}
		if !validNode.MatchString(node) {
			return fmt.Errorf("valid node required")
		}
		if _, ok := d.Claims[r.StoryKey]; ok {
			return fmt.Errorf("Story %s already has an owner", r.StoryKey)
		}
		x = Execution{ExecutionID: newID("exec-"), RunID: runID, Actor: "director", Role: "director", Kind: "agent", Node: node, SupervisorExecutionID: supervisor, State: "in-progress", ProcessState: "starting", Token: newID("cap-")}
		d.Executions[x.ExecutionID] = x
		d.Claims[r.StoryKey] = claim{ExecutionID: x.ExecutionID, RunID: runID, ScopeHash: scopeHash(encode(d.Items[r.StoryKey]))}
		r.Node = node
		d.Runs[runID] = r
		return nil
	})
	return x, err
}
func (e *Engine) Runtime(ctx context.Context, runID, node string) (Execution, error) {
	var x Execution
	err := e.tx(ctx, func(d *database) error {
		r, ok := d.Runs[runID]
		if !ok || d.Templates[r.Template.String()].Template.Profile != "runtime" {
			return fmt.Errorf("runtime template required")
		}
		x = Execution{ExecutionID: newID("exec-"), RunID: runID, Actor: "runtime", Kind: "agent", Node: node, State: "in-progress", ProcessState: "running", Token: newID("cap-"), PID: os.Getpid()}
		d.Executions[x.ExecutionID] = x
		return nil
	})
	return x, err
}
