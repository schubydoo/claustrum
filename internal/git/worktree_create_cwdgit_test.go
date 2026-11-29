package git

import (
	"errors"
	"os"
	"os/exec"
	"testing"
)

// createWithGitInCwd runs a create of a good baseRepo in the daemon state of
// -serve, with PATH set to path and a working folder that plant fills with a git.
// The lookup of git there must give exec.ErrDot, or the test fails before the
// create. It checks that no leaf and no branch was made, and returns the reply.
func createWithGitInCwd(t *testing.T, path string, plant func(cwd string)) string {
	t.Helper()
	f := newWTFixture(t, false)
	d, _ := newShadowDeps(t)
	cwd := t.TempDir()
	plant(cwd)
	t.Chdir(cwd)
	t.Setenv("PATH", path)
	if _, err := exec.LookPath("git"); !errors.Is(err, exec.ErrDot) {
		t.Fatalf("lookup of git = %v, want exec.ErrDot", err)
	}
	raw, _ := f.createWith(t, d, "w1", 0, nil)
	if _, err := os.Lstat(f.leaf()); !os.IsNotExist(err) {
		t.Errorf("leaf: %v, want none", err)
	}
	if f.hasRef(t, "w1") {
		t.Error("refs/heads/w1 was made, want none")
	}
	return replyPart(t, raw)
}
