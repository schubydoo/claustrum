//go:build windows

package git

import (
	"os"
	"path/filepath"
	"testing"
)

// With no git in the PATH folders and a git.exe or a command script named git in the daemon's
// working folder only, a create answers git_not_found and makes no
// worktree (87375cc7 and 13047a51, measured on Windows). Mutation: test
// gitLookupError in place of createGitLookupError in gitWorktreeCreateLocked,
// and each row answers worktree_add_failed with the exec.ErrDot text.
func TestCreateWithGitOnlyInTheWorkingFolderAnswersGitNotFound(t *testing.T) {
	// With this variable set, Windows searches no working folder for a program.
	t.Setenv("NoDefaultCurrentDirectoryInExePath", "")
	if err := os.Unsetenv("NoDefaultCurrentDirectoryInExePath"); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		name  string
		plant func(cwd string)
	}{
		{"git.exe", func(cwd string) { writeFile(t, filepath.Join(cwd, "git.exe"), "MZ", 0o755) }},
		{"git.cmd", func(cwd string) { writeFile(t, filepath.Join(cwd, "git.cmd"), "@exit /b 1\r\n", 0o755) }},
	} {
		t.Run(row.name, func(t *testing.T) {
			if got := createWithGitInCwd(t, t.TempDir(), row.plant); got != gitNotFoundCreate {
				t.Fatalf("reply = %s, want %s", got, gitNotFoundCreate)
			}
		})
	}
}
