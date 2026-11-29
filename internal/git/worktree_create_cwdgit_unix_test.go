//go:build !windows

package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/schubydoo/claustrum/internal/sessiondirs"
)

// The mapping of the Windows rule, run here with dotGitPassedOver on. With PATH "."
// and a git in the working folder, the lookup gives exec.ErrDot. The git methods
// then give their replies with no git (87375cc7 and 13047a51, measured on Windows).
// With a git in an absolute PATH folder too, the create and git.info run the git of
// a PATH folder, and the git in the working folder does not run (measured on
// Windows). git.status there and the lookup of Go on Linux and macOS are
// claustrum's own, not measured. Mutation: make lookGit keep
// exec.ErrDot, and the rows with no PATH git answer worktree_add_failed or the text
// of the failed start test. Mutation: make passOverDotGit return at once, and the
// create of the last row answers worktree_add_failed with the exec.ErrDot text.
// Mutation: drop the removeNoGitRefusesLockCheck test in gitWorktreeRemoveLocked,
// and the remove answers the text of the failed start test.
func TestGitMethodsPassOverAGitInTheWorkingFolder(t *testing.T) {
	if dotGitPassedOver || removeNoGitRefusesLockCheck {
		t.Fatalf("dotGitPassedOver = %v, removeNoGitRefusesLockCheck = %v on %s, want both false", dotGitPassedOver, removeNoGitRefusesLockCheck, runtime.GOOS)
	}
	requireGit(t)
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	gitFolder := filepath.Dir(realGit)
	// The planted git writes a marker in the working folder and fails, so a run of
	// it shows.
	plant := func(cwd string) {
		writeFile(t, filepath.Join(cwd, "git"), "#!/bin/sh\necho x >> '"+filepath.Join(cwd, "marker")+"'\nexit 1\n", 0o755)
	}
	t.Run("create with none in the PATH folders", func(t *testing.T) {
		setDotGitPassedOver(t, true)
		if got := createWithGitInCwd(t, ".", plant); got != gitNotFoundCreate {
			t.Fatalf("reply = %s, want %s", got, gitNotFoundCreate)
		}
	})
	t.Run("the other methods with none in the PATH folders", func(t *testing.T) {
		setDotGitPassedOver(t, true)
		setRemoveNoGitRefusesLockCheck(t, true)
		setStatusNoGitRunsTest(t, true)
		f, got := cwdGitReplies(t, ".", plant)
		if want := noGitReplies(t, f.leaf()); !slices.Equal(got, want) {
			t.Fatalf("replies =\n%q\nwant\n%q", got, want)
		}
	})
	t.Run("one in a PATH folder", func(t *testing.T) {
		setDotGitPassedOver(t, true)
		createWithPathGit(t, "."+string(filepath.ListSeparator)+gitFolder, plant)
	})
}

func setDotGitPassedOver(t *testing.T, on bool) {
	t.Helper()
	old := dotGitPassedOver
	dotGitPassedOver = on
	t.Cleanup(func() { dotGitPassedOver = old })
}

func setRemoveNoGitRefusesLockCheck(t *testing.T, on bool) {
	t.Helper()
	old := removeNoGitRefusesLockCheck
	removeNoGitRefusesLockCheck = on
	t.Cleanup(func() { removeNoGitRefusesLockCheck = old })
}

// The git that passOverDotGit picks still goes through the session-folder check.
// With PATH "." and a session folder that holds a link to the real git, and a git
// in the working folder, git.info answers the cannot-run text of no other git
// (from the code). Mutation: run passOverDotGit after sessiondirs.PickGit in
// gitCommand, and the git of the session folder runs.
func TestPassedOverGitStillPassesTheSessionFolderCheck(t *testing.T) {
	requireGit(t)
	setDotGitPassedOver(t, true)
	t.Cleanup(sessiondirs.UseForTest(""))
	f := newShadowFixture(t)
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.Symlink(realGit, filepath.Join(bin, "git")); err != nil {
		t.Fatal(err)
	}
	_ = sessiondirs.Remember(bin)
	plant := func(cwd string) { writeFile(t, filepath.Join(cwd, "git"), "#!/bin/sh\nexit 1\n", 0o755) }
	enterCwdWithGit(t, "."+string(filepath.ListSeparator)+bin, plant)
	raw, _ := f.call(t, "git.info", map[string]any{"path": f.repo})
	want := `"message":"git cannot run on this host; git not run: ` + sessiondirs.NoOtherGitError{}.Error() + `"`
	if !strings.Contains(raw, want) {
		t.Errorf("git.info = %s\nwant %s", raw, want)
	}
}
