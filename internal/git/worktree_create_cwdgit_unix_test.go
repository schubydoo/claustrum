//go:build !windows

package git

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The mapping of the Windows rule, run here with createDotGitIsNone on: with
// PATH "." and a git in the working folder, the lookup gives exec.ErrDot and the
// create answers git_not_found (87375cc7 and 13047a51, measured on Windows).
// With a git in an absolute PATH folder too, the lookup still gives exec.ErrDot,
// and the create does not answer git_not_found (claustrum's own, not measured).
// Mutation: test gitLookupError in place of createGitLookupError in
// gitWorktreeCreateLocked, and the first row answers worktree_add_failed.
func TestCreateCountsAGitOnlyInTheWorkingFolderAsNone(t *testing.T) {
	if createDotGitIsNone {
		t.Fatalf("createDotGitIsNone = true on %s, want false", runtime.GOOS)
	}
	requireGit(t)
	plant := func(cwd string) { writeFile(t, filepath.Join(cwd, "git"), "#!/bin/sh\nexit 1\n", 0o755) }
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	gitFolder := filepath.Dir(realGit)
	t.Run("none in the PATH folders", func(t *testing.T) {
		setCreateDotGitIsNone(t, true)
		if got := createWithGitInCwd(t, ".", plant); got != gitNotFoundCreate {
			t.Fatalf("reply = %s, want %s", got, gitNotFoundCreate)
		}
	})
	t.Run("one in a PATH folder", func(t *testing.T) {
		setCreateDotGitIsNone(t, true)
		if got := createWithGitInCwd(t, "."+string(filepath.ListSeparator)+gitFolder, plant); strings.Contains(got, "git_not_found") {
			t.Fatalf("reply = %s, want no git_not_found", got)
		}
	})
}

func setCreateDotGitIsNone(t *testing.T, on bool) {
	t.Helper()
	old := createDotGitIsNone
	createDotGitIsNone = on
	t.Cleanup(func() { createDotGitIsNone = old })
}
