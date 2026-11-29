//go:build windows

package git

import (
	"os"
	"path/filepath"
	"testing"
)

// The layout of the rows: baseRepo is <base>\H\repo with a plain folder H, and the
// gone leaf has no .claude folder above it. In the rows H is renamed right after the
// first rev-parse --show-toplevel, and a junction to a second repository takes its
// place. 13047a51 and 87375cc7 most often keep that ref and answer "branchKept":true
// (measured on Windows). This test renames H at the branch step (claustrum's own,
// a hook of the test). The rename passes,
// the move is seen, and the second repository stays whole. Mutation: in
// removeGoneWorktree, drop the closeRemoveHold call before the branch step (the
// rename fails).
func TestRemoveOfAGoneLeafWithAFolderAboveBaseRepoMoved(t *testing.T) {
	requireGit(t)
	base := resolveTestRoot(t, t.TempDir())
	h := filepath.Join(base, "H")
	a := filepath.Join(h, "repo")
	initTrustMain(t, a)
	runGit(t, a, "worktree", "add", "-q", "-b", "other", filepath.Join(a, "otherwt"))
	jtB := filepath.Join(base, "jtB")
	b := filepath.Join(jtB, "repo")
	initTrustMain(t, b)
	runGit(t, b, "worktree", "add", "-q", "-b", "w1", filepath.Join(b, ".claude", "worktrees", "w1"))
	resetUserExcludesCache(t)
	clearDaemonConfigEnv(t)
	atStep(t, "remove branch step", func() {
		if err := os.Rename(h, filepath.Join(base, "Hold")); err != nil {
			t.Errorf("rename of H at the branch step: %v", err)
			return
		}
		makeJunction(t, h, jtB)
	})
	t.Cleanup(func() { _ = os.Remove(h) })
	leaf := filepath.Join(a, ".claude", "worktrees", "w1")
	got := gitDispatch(t, newTestGitDeps(), rpcLine(t, "git.worktree_remove", map[string]any{
		"baseRepo": a, "worktreePath": leaf, "branchName": "w1"}))
	if want := `{"jsonrpc":"2.0","id":1,"result":{"success":true,"branchKept":true}}`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	for _, p := range []string{filepath.Join(b, ".claude", "worktrees", "w1", ".git"), filepath.Join(b, ".git", "worktrees", "w1", "HEAD")} {
		if !exists(p) {
			t.Errorf("%s of the second repository went", p)
		}
	}
	if out := gitOut(t, b, "for-each-ref", "refs/heads/w1"); out == "" {
		t.Error("the branch of the second repository went")
	}
	if !exists(filepath.Join(base, "Hold", "repo", ".git", "worktrees", "otherwt", "HEAD")) {
		t.Error("the other entry of the first repository went")
	}
}
