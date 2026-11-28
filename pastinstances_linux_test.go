//go:build linux

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/schubydoo/claustrum/internal/rpc"
	"github.com/schubydoo/claustrum/internal/wirelog"
)

// TestPastInstancesReadKinds covers the kinds of retired.json beside the socket (13047a51,
// measured on Linux). No file, a folder, a folder with a file, a FIFO and mode 0000 give
// no list. Any link gives none, also an absolute, a relative or a two-step link to a good
// file. A hard link, mode 0400 and exactly 64 KiB are read, and one byte more is not.
func TestPastInstancesReadKinds(t *testing.T) {
	good := pastFile(t, goodPast(1), goodPast(2))
	cases := []struct {
		name string
		make func(t *testing.T, dir, path string)
		want []string
	}{
		{"good file", func(t *testing.T, _, path string) { writeTestFile(t, path, good, 0o600) }, hexIDs(1, 2)},
		{"no file", func(*testing.T, string, string) {}, nil},
		{"folder", func(t *testing.T, _, path string) { mkdirTest(t, path) }, nil},
		{"folder with a file", func(t *testing.T, _, path string) {
			mkdirTest(t, path)
			writeTestFile(t, filepath.Join(path, "inner"), good, 0o600)
		}, nil},
		{"link to KEEP", func(t *testing.T, dir, path string) {
			writeTestFile(t, filepath.Join(dir, "rtarget"), []byte("KEEP"), 0o600)
			symlinkTest(t, filepath.Join(dir, "rtarget"), path)
		}, nil},
		{"link to a good file", func(t *testing.T, dir, path string) {
			writeTestFile(t, filepath.Join(dir, "rtarget"), good, 0o600)
			symlinkTest(t, filepath.Join(dir, "rtarget"), path)
		}, nil},
		{"relative link to a good file", func(t *testing.T, dir, path string) {
			writeTestFile(t, filepath.Join(dir, "rtarget"), good, 0o600)
			symlinkTest(t, "rtarget", path)
		}, nil},
		{"link to a link to a good file", func(t *testing.T, dir, path string) {
			writeTestFile(t, filepath.Join(dir, "rtarget"), good, 0o600)
			symlinkTest(t, filepath.Join(dir, "rtarget"), filepath.Join(dir, "mid"))
			symlinkTest(t, filepath.Join(dir, "mid"), path)
		}, nil},
		{"hard link", func(t *testing.T, dir, path string) {
			writeTestFile(t, filepath.Join(dir, "rtarget"), good, 0o600)
			if err := os.Link(filepath.Join(dir, "rtarget"), path); err != nil {
				t.Fatal(err)
			}
		}, hexIDs(1, 2)},
		{"mode 0400", func(t *testing.T, _, path string) { writeTestFile(t, path, good, 0o400) }, hexIDs(1, 2)},
		{"dangling link", func(t *testing.T, dir, path string) { symlinkTest(t, filepath.Join(dir, "nothing-here"), path) }, nil},
		{"fifo", func(t *testing.T, _, path string) {
			if err := syscall.Mkfifo(path, 0o600); err != nil {
				t.Fatal(err)
			}
		}, nil},
		{"fifo with a writer", func(t *testing.T, _, path string) {
			// The write end stays open with a good body in the pipe, so only a kind test
			// keeps the read from a wait.
			if err := syscall.Mkfifo(path, 0o600); err != nil {
				t.Fatal(err)
			}
			w, err := os.OpenFile(path, os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = w.Close() })
			if _, err := w.Write(good); err != nil {
				t.Fatal(err)
			}
		}, nil},
		{"exactly 64 KiB", func(t *testing.T, _, path string) {
			body := append(append([]byte(nil), good...), strings.Repeat(" ", hostLimitMaxSize-len(good))...)
			writeTestFile(t, path, body, 0o600)
		}, hexIDs(1, 2)},
		{"too large", func(t *testing.T, _, path string) {
			// 65537 bytes. Spaces after the object keep it valid JSON, so only the size
			// test drops it.
			writeTestFile(t, path, append(append([]byte(nil), good...), strings.Repeat(" ", hostLimitMaxSize+1-len(good))...), 0o600)
		}, nil},
	}
	if os.Geteuid() != 0 {
		cases = append(cases, struct {
			name string
			make func(t *testing.T, dir, path string)
			want []string
		}{"mode 0000", func(t *testing.T, _, path string) { writeTestFile(t, path, good, 0) }, nil})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			sock := filepath.Join(dir, "rpc.sock")
			tc.make(t, dir, filepath.Join(dir, retiredName))
			done := make(chan []rpc.PastInstance, 1)
			go func() { done <- readPastInstancesAtStart(sock) }()
			var got []rpc.PastInstance
			select {
			case got = <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("the read did not end within 10 s")
			}
			if tc.want == nil {
				if got != nil {
					t.Fatalf("got %+v, want no list", got)
				}
				return
			}
			if ids := pastIDs(got); !reflect.DeepEqual(ids, tc.want) {
				t.Fatalf("got %v, want %v", ids, tc.want)
			}
		})
	}
}

func writeTestFile(t *testing.T, path string, b []byte, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func mkdirTest(t *testing.T, path string) {
	t.Helper()
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
}

func symlinkTest(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

// capabilitiesTail boots a daemon by newServerOnSocket on a socket in dir and gives the
// bytes of its server.capabilities reply after the peerCheck member.
func capabilitiesTail(t *testing.T, dir string) string {
	t.Helper()
	sock := filepath.Join(dir, "rpc.sock")
	s, err := newServerOnSocket(sock, testToken, "", wirelog.Options{}, false, false)
	if err != nil {
		t.Fatalf("newServerOnSocket: %v", err)
	}
	t.Cleanup(func() { s.procs.KillAll() })
	t.Cleanup(func() { s.signalShutdown(); _ = s.ln.Close() })
	s.startAcceptLoops()
	reply := string(dial(t, sock).call(authed(`{"jsonrpc":"2.0","id":1,"method":"server.capabilities"}`)))
	_, tail, ok := strings.Cut(reply, `"peerCheck":"off"`)
	if !ok {
		t.Fatalf("the reply has no peerCheck member: %s", reply)
	}
	return tail
}

// TestSocketCapabilitiesPastInstances follows a frame of 13047a51 (measured on
// Linux). endedInstances comes after peerCheck here. It holds the good entries of the old
// retired.json, in the order of the file (claustrum's own order). The daemon of this test reads no host settings file, so the reply
// has no unattendedLimitMinutes, as 13047a51 with no such file. With no retired.json the
// reply has no endedInstances.
func TestSocketCapabilitiesPastInstances(t *testing.T) {
	dir, err := os.MkdirTemp("", "cl")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	writeTestFile(t, filepath.Join(dir, retiredName), pastFile(t, goodPast(1), pastEntry(2, "other", 15, 1000002), goodPast(3)), 0o600)
	want := `,"endedInstances":[{"instanceId":"00000000000000000000000000000001","reason":"unattended_limit","limitMinutes":15,"at":1000001},` +
		`{"instanceId":"00000000000000000000000000000003","reason":"unattended_limit","limitMinutes":15,"at":1000003}]}}`
	if got := capabilitiesTail(t, dir); got != want {
		t.Errorf("the reply ends with\n%s\nwant\n%s", got, want)
	}

	none, err := os.MkdirTemp("", "cl")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(none) })
	if got := capabilitiesTail(t, none); got != "}}" {
		t.Errorf("with no retired.json the reply ends with %s, want }}", got)
	}
}
