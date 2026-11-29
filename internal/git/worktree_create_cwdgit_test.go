package git

import (
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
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

// enterCwdWithGit fills a new working folder with plant, makes it the working
// folder and sets PATH to path. The lookup of git there must give exec.ErrDot. It
// returns the folder and its names.
func enterCwdWithGit(t *testing.T, path string, plant func(cwd string)) (string, []string) {
	t.Helper()
	cwd := t.TempDir()
	plant(cwd)
	names := entryNames(t, cwd)
	t.Chdir(cwd)
	t.Setenv("PATH", path)
	if _, err := exec.LookPath("git"); !errors.Is(err, exec.ErrDot) {
		t.Fatalf("lookup of git = %v, want exec.ErrDot", err)
	}
	return cwd, names
}

// cwdGitReplies runs git.info, git.status, git.list_branches and git.worktree_remove
// as the measured rows send them, on a repository with a worktree w1 that the
// real git made. The daemon state is that of -serve, with PATH set to path and a
// working folder that plant fills with a git. It checks that the worktree, its
// registration, its branch and the working folder stay, and returns the replies.
func cwdGitReplies(t *testing.T, path string, plant func(cwd string)) (f wtFixture, replies []string) {
	t.Helper()
	f = newWTFixture(t, false)
	runGit(t, f.top, "worktree", "add", "-q", "-b", "w1", f.leaf())
	d, _ := newShadowDeps(t)
	cwd, names := enterCwdWithGit(t, path, plant)
	for _, c := range []struct {
		method string
		params map[string]any
	}{
		{"git.info", map[string]any{"path": f.top}},
		{"git.status", map[string]any{"path": f.leaf(), "baseRepo": f.top}},
		{"git.list_branches", map[string]any{"path": f.top}},
		{"git.worktree_remove", map[string]any{"baseRepo": f.top, "worktreePath": f.leaf(), "branchName": "w1"}},
	} {
		replies = append(replies, replyPart(t, gitDispatch(t, d, rpcLine(t, c.method, c.params))))
	}
	if !exists(f.leaf()) || !f.hasRef(t, "w1") || !slices.Equal(f.regs(t), []string{"w1"}) {
		t.Errorf("leaf %v, branch %v, registrations %q: want the leaf, the branch and [w1]", exists(f.leaf()), f.hasRef(t, "w1"), f.regs(t))
	}
	if got := entryNames(t, cwd); !slices.Equal(got, names) {
		t.Errorf("working folder holds %q, want %q", got, names)
	}
	return f, replies
}

// noGitReplies are the replies of cwdGitReplies when no git counts as found
// (87375cc7 and 13047a51, measured on Windows).
func noGitReplies(t *testing.T, leaf string) []string {
	t.Helper()
	return []string{
		`{"isRepo":false,"repoSlug":"","defaultBranch":""}`,
		`{"isRepo":false,"clean":false}`,
		`{"isRepo":false,"branches":[]}`,
		`{"success":false,"error":` + jsonQuoted(t, lockCheckRefusal(leaf)) + `}`,
	}
}

// createWithPathGit runs a create of w1, then git.info and git.status, as the
// measured rows send them, with PATH set to path and a working folder that plant
// fills with a git. That git must not run: the test fails on a new name in the
// working folder. It checks the create reply and that the worktree and branch
// were made.
func createWithPathGit(t *testing.T, path string, plant func(cwd string)) {
	t.Helper()
	f := newWTFixture(t, false)
	d, _ := newShadowDeps(t)
	cwd, names := enterCwdWithGit(t, path, plant)
	raw, _ := f.createWith(t, d, "w1", 0, nil)
	want := `{"success":true,"path":` + jsonQuoted(t, f.leaf()) + `,"sourceBranch":"main","branch":"w1"}`
	if got := replyPart(t, raw); got != want {
		t.Errorf("git.worktree_create = %s\nwant %s", got, want)
	}
	if !exists(f.leaf()) || !f.hasRef(t, "w1") {
		t.Errorf("leaf %v, branch %v: want both", exists(f.leaf()), f.hasRef(t, "w1"))
	}
	if got := replyPart(t, gitDispatch(t, d, rpcLine(t, "git.info", map[string]any{"path": f.top}))); !strings.HasPrefix(got, `{"isRepo":true,`) {
		t.Errorf("git.info = %s, want isRepo true", got)
	}
	if got := replyPart(t, gitDispatch(t, d, rpcLine(t, "git.status", map[string]any{"path": f.leaf(), "baseRepo": f.top}))); !strings.HasPrefix(got, `{"isRepo":true,`) {
		t.Errorf("git.status = %s, want isRepo true", got)
	}
	if got := entryNames(t, cwd); !slices.Equal(got, names) {
		t.Errorf("working folder holds %q, want %q: its git ran", got, names)
	}
}
