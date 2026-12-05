package workflow

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

// Pi owns a foreground process group while its UI runs. Once it has exited,
// restore the supervisor so Ctrl-C still cancels checks/coordination. Like a
// shell, the supervisor ignores SIGTTOU while taking its own terminal back.
func restoreActorForeground(terminal *os.File) error {
	signal.Ignore(syscall.SIGTTOU)
	group := int32(syscall.Getpgrp())
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, terminal.Fd(), syscall.TIOCSPGRP, uintptr(unsafe.Pointer(&group)))
	if errno != 0 {
		return fmt.Errorf("restore supervisor foreground terminal: %w", errno)
	}
	return nil
}

type rexHello struct {
	SessionID string `json:"sessionID"`
	BlockID   string `json:"blockID"`
}
type rexReady struct {
	Ready bool `json:"ready"`
}
type rexExit struct {
	Code      int  `json:"code"`
	Quiescent bool `json:"quiescent"`
}
type rexListener struct {
	listener  *net.UnixListener
	path, dir string
}

func newRexListener() (*rexListener, error) {
	// Unix socket paths are short even when the repository/store path is long.
	dir, err := os.MkdirTemp("", "workflow-rex-")
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "terminal.sock")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		_ = os.Remove(dir)
		return nil, err
	}
	if err := os.Chmod(path, 0600); err != nil {
		_ = listener.Close()
		_ = os.Remove(dir)
		return nil, err
	}
	return &rexListener{listener: listener, path: path, dir: dir}, nil
}
func (r *rexListener) close() { _ = r.listener.Close(); _ = os.Remove(r.dir) }

func (r *rexListener) accept(ctx context.Context, expected RexLocation) (*net.UnixConn, *os.File, error) {
	if deadline, ok := ctx.Deadline(); ok {
		_ = r.listener.SetDeadline(deadline)
	}
	conn, err := r.listener.AcceptUnix()
	if err != nil {
		return nil, nil, err
	}
	fail := func(err error) (*net.UnixConn, *os.File, error) { _ = conn.Close(); return nil, nil, err }
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	var data [1]byte
	control := make([]byte, syscall.CmsgSpace(4))
	n, oob, flags, _, err := conn.ReadMsgUnix(data[:], control)
	if err != nil {
		return fail(err)
	}
	messages, err := syscall.ParseSocketControlMessage(control[:oob])
	if err != nil {
		return fail(err)
	}
	var descriptors []int
	for _, message := range messages {
		fds, err := syscall.ParseUnixRights(&message)
		if err != nil {
			for _, fd := range descriptors {
				_ = syscall.Close(fd)
			}
			return fail(err)
		}
		descriptors = append(descriptors, fds...)
	}
	if n != 1 || data[0] != 1 || flags&syscall.MSG_CTRUNC != 0 || len(descriptors) != 1 {
		for _, fd := range descriptors {
			_ = syscall.Close(fd)
		}
		return fail(fmt.Errorf("invalid Rex terminal descriptor handoff"))
	}
	syscall.CloseOnExec(descriptors[0])
	terminal := os.NewFile(uintptr(descriptors[0]), "rex-terminal")
	var hello rexHello
	if err := readRexFrame(conn, &hello); err != nil {
		_ = terminal.Close()
		return fail(err)
	}
	// Initial terminals on some Rex versions have REX_BLOCK but no REX_SESSION.
	// The creation response supplies that block's authoritative session binding.
	if (hello.SessionID != "" && hello.SessionID != expected.SessionID) || hello.BlockID != expected.BlockID {
		_ = terminal.Close()
		return fail(fmt.Errorf("Rex terminal differs from returned placement"))
	}
	info, err := terminal.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		_ = terminal.Close()
		return fail(fmt.Errorf("Rex did not hand off a terminal device"))
	}
	if err := conn.SetDeadline(time.Time{}); err != nil {
		_ = terminal.Close()
		return fail(err)
	}
	return conn, terminal, nil
}

func writeRexFrame(w io.Writer, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(data) > 1<<20 {
		return fmt.Errorf("Rex context exceeds bounded size")
	}
	if err := binary.Write(w, binary.BigEndian, uint32(len(data))); err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}
func readRexFrame(r io.Reader, value any) error {
	var size uint32
	if err := binary.Read(r, binary.BigEndian, &size); err != nil {
		return err
	}
	if size == 0 || size > 1<<20 {
		return fmt.Errorf("invalid bounded Rex context size")
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(r, data); err != nil {
		return err
	}
	return strictJSON(data, value)
}

// rexTerminal hands the actual terminal device to the engine, then waits for
// the engine's wait/group observation. It never launches agents or holds their
// capabilities. The actors remain direct children of their engine supervisor.
func rexTerminal(ctx context.Context, args []string) error {
	if len(args) != 2 || !filepath.IsAbs(args[1]) {
		return fmt.Errorf("generated Rex terminal socket required")
	}
	dialer := net.Dialer{Timeout: 10 * time.Second}
	raw, err := dialer.DialContext(ctx, "unix", args[1])
	if err != nil {
		return err
	}
	conn := raw.(*net.UnixConn)
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return err
	}
	// Relinquish the Rex helper's controlling tty before the engine-owned actor
	// acquires it in its own session. Ignore only the helper's self-induced HUP;
	// real actors are spawned by the engine and retain their signal handlers.
	signal.Ignore(syscall.SIGHUP)
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, os.Stdin.Fd(), syscall.TIOCNOTTY, 0); errno != 0 {
		return fmt.Errorf("release Rex controlling terminal: %w", errno)
	}
	_, _, err = conn.WriteMsgUnix([]byte{1}, syscall.UnixRights(int(os.Stdin.Fd())), nil)
	if err != nil {
		return err
	}
	if err := writeRexFrame(conn, rexHello{SessionID: os.Getenv("REX_SESSION"), BlockID: os.Getenv("REX_BLOCK")}); err != nil {
		return err
	}
	var ready rexReady
	if err := readRexFrame(conn, &ready); err != nil {
		return err
	}
	if !ready.Ready {
		return fmt.Errorf("Rex actor launch was not authorized")
	}
	if err := conn.SetDeadline(time.Time{}); err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() {
		// Request cancellation but keep the bridge open for physical exit evidence.
		_ = conn.SetWriteDeadline(time.Now().Add(time.Second))
		_, _ = conn.Write([]byte{1})
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	})
	defer stop()
	var result rexExit
	if err := readRexFrame(conn, &result); err != nil {
		return fmt.Errorf("%w: Rex supervisor disconnected before exit observation: %v", ErrUncertain, err)
	}
	if !result.Quiescent {
		return fmt.Errorf("%w: Rex actor process group is not verified stopped", ErrUncertain)
	}
	if result.Code != 0 {
		return errors.Join(ctx.Err(), commandExit{Code: result.Code})
	}
	return nil
}
