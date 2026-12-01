package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

type boundedBuffer struct {
	bytes.Buffer
	max int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > b.max {
		return 0, fmt.Errorf("document exceeds size limit")
	}
	return b.Buffer.Write(p)
}
func LoadDocument(ctx context.Context, path string, to any) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return fmt.Errorf("document must be a regular file of at most 1 MiB")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out := &boundedBuffer{max: 8 << 20}
	cmd := exec.CommandContext(ctx, "yq", "-o=json", ".", path)
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if err = cmd.Run(); err != nil {
		return fmt.Errorf("parse YAML %s: %w", path, err)
	}
	dec := json.NewDecoder(bytes.NewReader(out.Bytes()))
	dec.DisallowUnknownFields()
	if err = dec.Decode(to); err != nil {
		return err
	}
	if err = dec.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected exactly one YAML document")
	}
	return nil
}
func LoadTemplate(ctx context.Context, path string) (Template, error) {
	var raw map[string]json.RawMessage
	if err := LoadDocument(ctx, path, &raw); err != nil {
		return Template{}, err
	}
	// The compatibility skill rubric may accompany the new workflow definition.
	// Its existing reader still enforces it for legacy agent-work sessions.
	for _, key := range []string{"skill", "mode", "activity", "specialty", "canonical", "common", "criteria", "finish", "command"} {
		delete(raw, key)
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return Template{}, err
	}
	var t Template
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&t); err != nil {
		return t, err
	}
	return t, ValidateTemplate(t)
}
