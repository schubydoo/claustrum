//go:build linux

package supervisor

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// TestSpawnOfFileOpenForWriteIsBusy spawns a program file that this test holds open for
// a write. The spawn goes through the exec-child trampoline, and the exec of the target
// fails with ETXTBSY. The reason is busy, and the text is the one of a direct start.
// The file holds no valid program, so nothing runs if the hold has no effect.
func TestSpawnOfFileOpenForWriteIsBusy(t *testing.T) {
	dir := t.TempDir()
	prog := filepath.Join(dir, "held-prog")
	if err := os.WriteFile(prog, []byte("not a program\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	held, err := os.OpenFile(prog, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()

	m := newTestProcManager(t)
	m.RunDir = t.TempDir() // a run dir: the spawn goes through the trampoline
	_, err = m.Spawn(nil, "busy", prog, nil, dir, nil, false)
	if err == nil {
		t.Fatal("spawn of a file open for a write succeeded")
	}
	if want := "fork/exec " + prog + ": " + syscall.ETXTBSY.Error(); err.Error() != want {
		t.Errorf("spawn error = %q, want %q", err.Error(), want)
	}
	if got := ReasonForSpawnError(err, dir); got.Reason != "busy" {
		t.Errorf("reason = %q, want busy", got.Reason)
	}
}

// TestReadExecChildErrorKeepsErrno pins the errno that the exec-error pipe carries. The
// error matches its own errno and no other target, so EPERM does not turn into a
// permission reason here.
func TestReadExecChildErrorKeepsErrno(t *testing.T) {
	for _, tc := range []struct {
		errno  syscall.Errno
		reason string
	}{
		{syscall.ETXTBSY, "busy"},
		{syscall.ENOENT, "not_found"},
		{syscall.EACCES, "not_executable"},
		{syscall.EPERM, "other"},
		{syscall.ENOEXEC, "other"},
	} {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		text := "fork/exec /x: " + tc.errno.Error()
		_, _ = w.Write(execChildErrorBytes(tc.errno, text))
		_ = w.Close()
		got := ReadExecChildError(r)
		if got == nil || got.Error() != text {
			t.Fatalf("%v: error = %v, want %q", tc.errno, got, text)
		}
		if !errors.Is(got, tc.errno) {
			t.Errorf("%v: errors.Is(err, errno) = false", tc.errno)
		}
		if tc.errno == syscall.EPERM && errors.Is(got, fs.ErrPermission) {
			t.Errorf("EPERM matches fs.ErrPermission")
		}
		if r := ReasonForSpawnError(got, ""); r.Reason != tc.reason {
			t.Errorf("%v: reason = %q, want %q", tc.errno, r.Reason, tc.reason)
		}
	}
}

// TestReadExecChildErrorReadsOldText pins the text-only message of an older trampoline:
// its first byte is not 0, so the reader keeps the whole text and drops no bytes.
// Mutation: in ReadExecChildError, drop the first-byte test; the text then loses "fork".
func TestReadExecChildErrorReadsOldText(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	const text = "fork/exec /x: no such file or directory"
	_, _ = w.Write([]byte(text))
	_ = w.Close()
	got := ReadExecChildError(r)
	if got == nil || got.Error() != text {
		t.Fatalf("error = %v, want %q", got, text)
	}
	if r := ReasonForSpawnError(got, ""); r.Reason != "not_found" {
		t.Errorf("reason = %q, want not_found", r.Reason)
	}
}
