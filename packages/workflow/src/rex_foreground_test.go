package workflow

import (
	"context"
	"io"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestRexForegroundReturnsToSupervisor(t *testing.T) {
	if os.Getenv("WORKFLOW_TEST_FOREGROUND") == "1" {
		cmd := exec.Command("true")
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Foreground: true, Ctty: 0}
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
		if err := restoreActorForeground(os.Stdin); err != nil {
			t.Fatal(err)
		}
		var foreground int32
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, os.Stdin.Fd(), syscall.TIOCGPGRP, uintptr(unsafe.Pointer(&foreground)))
		if errno != 0 || int(foreground) != syscall.Getpgrp() {
			t.Fatalf("supervisor cannot receive Ctrl-C: %d %v", foreground, errno)
		}
		return
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	master, terminal := rexTestPTY(t)
	defer master.Close()
	defer terminal.Close()
	go func() { _, _ = io.Copy(io.Discard, master) }()
	cmd := exec.Command(binary, "-test.run=^TestRexForegroundReturnsToSupervisor$")
	cmd.Env = append(os.Environ(), "WORKFLOW_TEST_FOREGROUND=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = terminal, terminal, terminal
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	code, err := runGroup(ctx, cmd)
	if err != nil || code != 0 {
		t.Fatalf("foreground recovery: %d %v", code, err)
	}
}
