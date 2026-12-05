//go:build !linux

package workflow

import (
	"os"
	"testing"
)

func rexTestPTY(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	t.Skip("Rex fake-server PTY fixture currently requires Linux; use the opt-in live Rex test on this platform")
	return nil, nil
}
