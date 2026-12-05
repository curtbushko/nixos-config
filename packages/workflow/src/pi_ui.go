package workflow

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func (l *LocalExecutor) piCommand(skill, prompt string) (*exec.Cmd, error) {
	args := []string{"--no-extensions", "--no-mcp", "--no-session"}
	if l.Rex != nil {
		lifecycle := filepath.Join(filepath.Dir(l.Skills), "agent-contracts", "pi-actor-ui.mjs")
		info, err := os.Stat(lifecycle)
		if err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("managed Pi UI lifecycle extension unavailable: %s", lifecycle)
		}
		// A real foreground TTY selects Pi's native UI. Regular mode preserves its
		// visible planning/tool output when Pi exits and the Director resumes driving.
		args = append(args, "--extension", lifecycle, "--tui-mode", "regular")
	} else {
		args = append(args, "--print")
	}
	args = append(args, "--no-skills", "--skill", skill, "--tools", "read,edit,write,bash", "--model", l.Model, "--thinking", "medium", "--", prompt)
	return exec.Command("pi", args...), nil
}
