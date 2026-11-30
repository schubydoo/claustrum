package git

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

// A bind mount of the main checkout, or of the folder that holds it, as the <directory>
// level is refused too. This is claustrum's own, not measured. It runs only with
// mount rights, for example under `unshare -rm`, and skips in CI.
func TestWorktreeRootDirectoryBindMount(t *testing.T) {
	requireWorktreeListZ(t)
	for _, r := range []struct{ name, src, at, dir string }{
		{"directory T in a mount of P", "P", "b", "T"},
		{"mount of T", "P/T", "b/d", "d"},
		{"mount of P", "P", "b/d", "d"},
	} {
		t.Run(r.name, func(t *testing.T) {
			f := newR0Fixture(t)
			main, base := filepath.Join(f.B, "P", "T"), filepath.Join(f.B, "W")
			r0Repo(t, main)
			runGit(t, main, "worktree", "add", "-q", "-b", "lw", base)
			runGit(t, main, "branch", "vict")
			root, at := filepath.Join(f.B, "b"), filepath.Join(f.B, r.at)
			if err := os.MkdirAll(at, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := unix.Mount(filepath.Join(f.B, r.src), at, "", unix.MS_BIND, ""); err != nil {
				t.Skipf("bind mount: %v", err)
			}
			t.Cleanup(func() { _ = unix.Unmount(at, unix.MNT_DETACH) })
			dir := filepath.Join(root, r.dir)
			victim := filepath.Join(dir, "victim")
			runGit(t, base, "worktree", "add", "-q", victim, "vict")
			d, _ := newSeededShadowDeps(t)
			got := gitDispatch(t, d, rpcLine(t, "git.worktree_remove", map[string]any{"baseRepo": base,
				"branchName": "vict", "worktreePath": victim, "worktreeRoot": root}))
			want := refusalFrame(t, "refusing to remove worktree: "+root+" would place worktrees in "+dir+
				", which contains the repository "+base+"; choose a location the repository is not inside")
			if got != want {
				t.Errorf("remove =\n  %s\nwant\n  %s", got, want)
			}
			if !exists(filepath.Join(victim, "a.txt")) || !branchExists(t, main, "vict") {
				t.Error("the worktree or its branch is gone; a refusal deletes nothing")
			}
		})
	}
}
