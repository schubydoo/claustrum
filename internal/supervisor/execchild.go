package supervisor

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/schubydoo/claustrum/internal/sysproc"
)

// The names of the two identity markers of a child. On Linux and macOS the spawn sets
// both (execchild_unix.go). On Windows the spawn sets neither and removes both
// (execchild_other.go).
const (
	EnvChildMarker = "CLAUDE_SSH_CHILD"
	EnvRunDir      = "CLAUDE_SSH_RUN_DIR"
)

// DropMarkerEnv returns a copy of env with no CLAUDE_SSH_CHILD and no CLAUDE_SSH_RUN_DIR
// entry. The other entries keep their order. Only the exact names match. A name in
// another letter case is not measured.
func DropMarkerEnv(env []string) []string {
	return sysproc.RemoveEnvKey(sysproc.RemoveEnvKey(env, EnvChildMarker), EnvRunDir)
}

// ReadExecChildError consumes the exec-child trampoline's exec-error pipe after the
// wrapped command started: any bytes are the target's exec error (surfaced as the
// spawn error, matching a direct Start failure); EOF — the CLOEXEC close on a
// successful exec — means the target is running. It always closes the read end. The
// caller must close its own write end first, or this blocks past EOF. Cross-platform
// so spawn (in process.go) can call it unconditionally; off linux and darwin the trampoline
// is a no-op that returns no pipe, so this is never reached there.
//
// The bytes are the errno of the failed exec in execErrnoLen bytes, then the error text
// (execChildErrorBytes). The text is the whole Error() of the result. A shorter message
// is all text, and so is one whose first byte is not 0: an errno is far below 2^24, so
// that message comes from an older trampoline that wrote the text only (from the code).
func ReadExecChildError(r *os.File) error {
	defer r.Close()
	b, _ := io.ReadAll(r)
	if len(b) == 0 {
		return nil
	}
	if len(b) < execErrnoLen || b[0] != 0 {
		return errors.New(string(b))
	}
	errno := syscall.Errno(binary.BigEndian.Uint32(b[:execErrnoLen]))
	text := string(b[execErrnoLen:])
	if errno == 0 {
		return errors.New(text)
	}
	return &execChildError{text: text, errno: errno}
}

// execErrnoLen is the size of the errno at the start of the exec-error pipe bytes.
const execErrnoLen = 4

// execChildError is the exec error of a trampolined target. Its text is the text that
// the trampoline wrote. It matches its own errno in errors.Is, and nothing else, so
// the reason tests of ReasonForSpawnError see only that one errno. A wider match, for
// example fs.ErrPermission for EPERM, would change a reason that no row settles.
type execChildError struct {
	text  string
	errno syscall.Errno
}

func (e *execChildError) Error() string { return e.text }

// Is reports whether target is the errno of e.
func (e *execChildError) Is(target error) bool {
	t, ok := target.(syscall.Errno)
	return ok && t == e.errno
}

// ExecChildRunDir derives the run dir of the daemon from its socket path. The run dir
// is the folder of the socket path, cleaned lexically. It is not made absolute and no
// symlink is resolved. It is "" only for an empty socket path.
//
// The run dir is the CLAUDE_SSH_RUN_DIR value of a child, and the child records go to
// its children folder. Measured on Linux and macOS against 89cb6289: the socket
// <R>/b/s.sock gives <R>/b, the relative socket s.sock gives ".", and
// <R>//run/./c1/rpc.sock gives <R>/run/c1. The record of the child is in the children
// folder below that run dir in each row. No test of the socket shape decides it.
//
// A Linux abstract socket name (@name) gives the run dir "." here, with no special
// case. The start then ends at the chmod of the socket, as on `5fd08069` (measured
// on Linux).
func ExecChildRunDir(socket string) string {
	if socket == "" {
		return ""
	}
	return filepath.Dir(socket)
}
