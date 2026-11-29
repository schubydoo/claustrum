//go:build windows

package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// cwdGitPlants are the gits in the daemon's working folder: a git.exe and a .cmd
// file named git. Each fails, and the .cmd file writes a marker
// in the working folder, so a run of it shows.
func cwdGitPlants(t *testing.T) []struct {
	name  string
	plant func(cwd string)
} {
	return []struct {
		name  string
		plant func(cwd string)
	}{
		{"git.exe", func(cwd string) { writeFile(t, filepath.Join(cwd, "git.exe"), "MZ", 0o755) }},
		{"git.cmd", func(cwd string) {
			writeFile(t, filepath.Join(cwd, "git.cmd"), "@echo x>>\""+filepath.Join(cwd, "marker.txt")+"\"\r\n@exit /b 1\r\n", 0o755)
		}},
	}
}

// searchWorkingFolder makes Windows search the working folder for a program, as
// it does with NoDefaultCurrentDirectoryInExePath unset.
func searchWorkingFolder(t *testing.T) {
	t.Helper()
	t.Setenv("NoDefaultCurrentDirectoryInExePath", "")
	if err := os.Unsetenv("NoDefaultCurrentDirectoryInExePath"); err != nil {
		t.Fatal(err)
	}
}

// With no git in the PATH folders and a git.exe or a .cmd file named git in the daemon's
// working folder only, a create answers git_not_found and makes no
// worktree (87375cc7 and 13047a51, measured on Windows). Mutation: make lookGit
// keep exec.ErrDot, and each row answers worktree_add_failed.
func TestCreateWithGitOnlyInTheWorkingFolderAnswersGitNotFound(t *testing.T) {
	searchWorkingFolder(t)
	for _, row := range cwdGitPlants(t) {
		t.Run(row.name, func(t *testing.T) {
			if got := createWithGitInCwd(t, t.TempDir(), row.plant); got != gitNotFoundCreate {
				t.Fatalf("reply = %s, want %s", got, gitNotFoundCreate)
			}
		})
	}
}

// In that state git.info, git.status, git.list_branches and git.worktree_remove
// give their replies with no git, and nothing is removed (87375cc7 and 13047a51,
// measured on Windows with a .cmd file named git; the git.exe row is claustrum's own
// for git.status, git.list_branches and git.worktree_remove). Mutation: make lookGit keep exec.ErrDot, and the replies
// differ. Mutation: drop the removeNoGitRefusesLockCheck
// test in gitWorktreeRemoveLocked, and the remove answers the text of the failed
// start test.
func TestGitMethodsWithGitOnlyInTheWorkingFolderFindNoGit(t *testing.T) {
	searchWorkingFolder(t)
	for _, row := range cwdGitPlants(t) {
		t.Run(row.name, func(t *testing.T) {
			f, got := cwdGitReplies(t, t.TempDir(), row.plant)
			if want := noGitReplies(t, f.leaf()); !slices.Equal(got, want) {
				t.Fatalf("replies =\n%q\nwant\n%q", got, want)
			}
		})
	}
}

// With a git in the working folder and the real git in a PATH folder, the calls
// run the git of a PATH folder: the create makes the worktree and branch, and
// git.info answers the repository. The git in the working folder does not run
// (87375cc7 and 13047a51, measured on Windows). git.status there is claustrum's
// own, not measured. Mutation: make
// passOverDotGit return at once, and the create answers worktree_add_failed.
func TestGitMethodsRunThePathGitPastTheWorkingFolder(t *testing.T) {
	requireGit(t)
	searchWorkingFolder(t)
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range cwdGitPlants(t) {
		t.Run(row.name, func(t *testing.T) {
			createWithPathGit(t, filepath.Dir(realGit), row.plant)
		})
	}
}

// Both switches are on for Windows.
func TestWorkingFolderGitSwitchesOnWindows(t *testing.T) {
	if !dotGitPassedOver || !removeNoGitRefusesLockCheck {
		t.Errorf("dotGitPassedOver = %v, removeNoGitRefusesLockCheck = %v, want both true", dotGitPassedOver, removeNoGitRefusesLockCheck)
	}
}
