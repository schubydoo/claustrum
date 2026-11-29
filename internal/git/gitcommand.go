package git

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"

	"github.com/schubydoo/claustrum/internal/sessiondirs"
)

// gitCommand is exec.Command of git by its bare name, with a git in a session
// folder passed over (sessiondirs.PickGit). Every git call of the git methods
// starts through it or through gitCommandContext. A git that only the working
// folder holds runs no call (passOverDotGit). With no git on the PATH of
// the daemon it runs the git of the login-shell PATH (ShellPathGit).
func gitCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	passOverDotGit(cmd)
	useShellPathGit(cmd)
	sessiondirs.PickGit(cmd)
	return cmd
}

// gitCommandContext is gitCommand with ctx, as exec.CommandContext.
func gitCommandContext(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", args...)
	passOverDotGit(cmd)
	useShellPathGit(cmd)
	sessiondirs.PickGit(cmd)
	return cmd
}

// dotGitPassedOver is true where the lookup of git skips the daemon's working
// folder. With a git.exe or a .cmd file named git there, each call runs the git of
// a PATH folder, and the git in the working folder never runs. With no git in a
// PATH folder, git counts as not found, and the git methods give their replies
// with no git (87375cc7 and 13047a51, measured on Windows). Claustrum's own, not
// measured: git.status with a PATH git, the pick of the first absolute folder among
// several, a git in a relative PATH folder other than the working folder, and the
// lookup of Go on Linux and macOS. A test sets it.
var dotGitPassedOver = runtime.GOOS == "windows"

// lookGit is exec.LookPath of git with the rule of dotGitPassedOver.
func lookGit() (string, error) {
	p, err := exec.LookPath("git")
	if dotGitPassedOver && errors.Is(err, exec.ErrDot) {
		return gitPastWorkingFolder()
	}
	return p, err
}

// passOverDotGit makes cmd, a command of git by its bare name, follow lookGit
// when the lookup found a git in the working folder first (exec.ErrDot). Go gives
// that error also when a PATH folder holds a git.
func passOverDotGit(cmd *exec.Cmd) {
	if !dotGitPassedOver || !errors.Is(cmd.Err, exec.ErrDot) {
		return
	}
	p, err := gitPastWorkingFolder()
	if err != nil {
		p = "git"
	}
	cmd.Path, cmd.Err = p, err
}

// gitPastWorkingFolder is the git of the first absolute PATH folder that holds
// one (gitsOn), or the not-found error of exec.LookPath.
func gitPastWorkingFolder() (string, error) {
	if gits := gitsOn(os.Getenv("PATH")); len(gits) > 0 {
		return gits[0], nil
	}
	return "", &exec.Error{Name: "git", Err: exec.ErrNotFound}
}

// useShellPathGit makes cmd, a command of git by its bare name that the PATH of the
// daemon did not find, run the git of the login-shell PATH, when there is one.
func useShellPathGit(cmd *exec.Cmd) {
	if !errors.Is(cmd.Err, exec.ErrNotFound) {
		return
	}
	if p := ShellPathGit(); p != "" {
		cmd.Path, cmd.Err = p, nil
	}
}

// noGitStarts reports that a git call cannot start now: PATH finds no git that
// the daemon runs, or each git on it lies in a session folder
// (sessiondirs.NoOtherGitError). It starts no process but the `--exec-path`
// call of ShellPathGit.
func noGitStarts() bool {
	err := gitCommand("version").Err
	return errors.Is(err, exec.ErrNotFound) || errors.As(err, new(sessiondirs.NoOtherGitError))
}
