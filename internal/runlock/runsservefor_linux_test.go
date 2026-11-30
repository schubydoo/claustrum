package runlock

import (
	"net"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestServeSocketArgsForms pins the four flag forms of a -socket value and the two
// forms of -serve.
func TestServeSocketArgsForms(t *testing.T) {
	serve, named := serveSocketArgs([]string{"--serve", "-socket=/a", "--socket=/b", "--socket", "/c", "-socket"})
	if !serve {
		t.Fatal("serve = false, want true")
	}
	if want := []string{"/a", "/b", "/c"}; !reflect.DeepEqual(named, want) {
		t.Errorf("named = %q, want %q", named, want)
	}
	if serve, _ := serveSocketArgs([]string{"-socket", "/a"}); serve {
		t.Error("serve = true with no -serve flag")
	}
}

// TestRunsServeForRefusals pins the arms that give false: a pid with no cmdline, a
// -socket value that cannot be stat'ed, and a value that names another file.
func TestRunsServeForRefusals(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "s.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatalf("unix socket: %v", err)
	}
	defer ln.Close()
	other := filepath.Join(dir, "other")
	if err := os.WriteFile(other, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if RunsServeFor(4194305, sock) {
		t.Error("a pid with no /proc entry passed")
	}
	pid := os.Getpid()
	for _, argv := range [][]string{
		{"d", "-serve", "-socket", filepath.Join(dir, "gone.sock")},
		{"d", "-serve", "-socket", other},
		{"d", "-serve"},
	} {
		if argvServesFor(pid, argv, sock) {
			t.Errorf("argv %q passed", argv)
		}
	}
	link := filepath.Join(dir, "link.sock")
	if err := os.Symlink(sock, link); err != nil {
		t.Fatal(err)
	}
	if !argvServesFor(pid, []string{"d", "-serve", "--socket=" + link}, sock) {
		t.Error("a link to the socket did not pass")
	}
}
