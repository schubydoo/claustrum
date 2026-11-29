package git

import (
	"errors"
	"io/fs"
	"path/filepath"
	"syscall"
	"testing"
)

// TestAsParentMkdiratNamesTheFolder pins the Windows parent-step text of a denied
// mkdir. The errors are injected, because a test cannot easily deny a create on
// Windows. The function has no OS code, so it runs on every system.
func TestAsParentMkdiratNamesTheFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "R", ".claude")
	denied := &fs.PathError{Op: "mkdir", Path: dir, Err: syscall.EACCES}
	if got, want := asParentMkdirat(denied).Error(), "mkdirat .claude: "+syscall.EACCES.Error(); got != want {
		t.Fatalf("denied mkdir: got %q, want %q", got, want)
	}
	notDir := &fs.PathError{Op: "mkdir", Path: dir, Err: syscall.ENOTDIR}
	if got := asParentMkdirat(notDir); got != error(notDir) {
		t.Fatalf("a file in the path: got %v, want the MkdirAll error", got)
	}
	other := errors.New("other")
	if got := asParentMkdirat(other); got != other {
		t.Fatalf("a plain error: got %v", got)
	}
	if got := asParentMkdirat(nil); got != nil {
		t.Fatalf("no error: got %v", got)
	}
}
