package git

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// The tests of a repository folder that goes from the disk while the daemon
// keeps its record. VM runs cut the folder right after the k-th config
// listing of one request (87375cc7, measured on macOS, three runs).

// copyListing matches a config listing that names the copy, and not a read of
// a config text on standard input.
func copyListing(args []string) bool {
	return gitSubcommand(args) == "config" && argvHas(args, "-z", "--list") && !argvHas(args, "--file")
}

// cutAfterListing removes the repository folder of the repository of f from the
// disk right after the n-th config listing of the next request, and keeps the
// record of the daemon. The returned func reports whether the cut ran.
func cutAfterListing(t *testing.T, f shadowFixture, n int) func() bool {
	t.Helper()
	folder := filepath.Join(daemonFolder(t, f.run), shadowRepoName(filepath.Join(f.repo, ".git")))
	sweptThere(t, folder)
	var mu sync.Mutex
	seen, cut := 0, false
	old := afterRepoDrop
	afterRepoDrop = func(args []string) {
		mu.Lock()
		defer mu.Unlock()
		if cut || !copyListing(args) {
			return
		}
		if seen++; seen != n {
			return
		}
		cut = true
		if err := os.RemoveAll(folder); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(func() { afterRepoDrop = old })
	return func() bool {
		mu.Lock()
		defer mu.Unlock()
		return cut
	}
}

// afterNthListing is the argv of the call that follows the n-th listing of
// calls that copyListing accepts, or nil.
func afterNthListing(calls []envCall, n int) []string {
	seen := 0
	for i, c := range calls {
		if !copyListing(append([]string{"git"}, c.argv...)) {
			continue
		}
		if seen++; seen == n && i+1 < len(calls) {
			return calls[i+1].argv
		}
	}
	return nil
}

// git.status with the folder cut right after its third listing. The call
// after the cut is the `hash-object` of the empty tree, whose failure changes
// no answer. The reply is normal, and the folder is there again at the end
// (87375cc7, measured on macOS). The build of a later call makes it whole
// again (claustrum's own). Mutation: return nil in
// renewRepo for a complete record with no folder on the disk (exit status 128).
func TestCopyCutStatusAfterThirdListing(t *testing.T) {
	f := newShadowFixture(t)
	params := map[string]any{"path": f.wt, "baseRepo": f.repo}
	control, _ := f.call(t, "git.status", params)
	if !strings.Contains(control, `"isRepo":true`) {
		t.Fatalf("the warm-up git.status = %s", control)
	}
	fired := cutAfterListing(t, f, 3)
	raw, calls := f.call(t, "git.status", params)
	if !fired() {
		t.Fatal("the folder was not cut")
	}
	if next := afterNthListing(calls, 3); !argvHas(next, "hash-object") {
		t.Errorf("the call after the cut = %q, want the hash-object call", next)
	}
	if raw != control {
		t.Errorf("git.status after the cut = %s\nwant %s", raw, control)
	}
	sweptThere(t, filepath.Join(daemonFolder(t, f.run), shadowRepoName(filepath.Join(f.repo, ".git")), "config"))
}

// git.worktree_create with the folder cut right after its second listing. The
// call after the cut is `rev-parse --abbrev-ref HEAD`, whose failure the create
// does not answer. The create succeeds, and the folder is there again at the
// end (87375cc7, measured on macOS). The build of a later call makes it whole
// again (claustrum's own). Mutation: as in
// TestCopyCutStatusAfterThirdListing (the create answers "cannot locate").
func TestCopyCutCreateAfterSecondListing(t *testing.T) {
	f := newShadowFixture(t)
	if raw, _ := f.call(t, "git.status", map[string]any{"path": f.wt, "baseRepo": f.repo}); !strings.Contains(raw, `"isRepo":true`) {
		t.Fatalf("the warm-up git.status = %s", raw)
	}
	fired := cutAfterListing(t, f, 2)
	leaf := filepath.Join(f.repo, ".claude", "worktrees", "w1")
	raw, calls := f.call(t, "git.worktree_create", map[string]any{"baseRepo": f.repo, "branchName": "w1", "worktreePath": leaf})
	if !fired() {
		t.Fatal("the folder was not cut")
	}
	if next := afterNthListing(calls, 2); !argvHas(next, "rev-parse", "--abbrev-ref", "HEAD") {
		t.Errorf("the call after the cut = %q, want rev-parse --abbrev-ref HEAD", next)
	}
	want := `{"jsonrpc":"2.0","id":1,"result":{"success":true,"path":"` + jsonInner(t, leaf) + `","branch":"w1"}}`
	if raw != want {
		t.Errorf("git.worktree_create after the cut = %s\nwant %s", raw, want)
	}
	sweptThere(t, filepath.Join(leaf, ".git"))
	sweptThere(t, filepath.Join(daemonFolder(t, f.run), shadowRepoName(filepath.Join(f.repo, ".git")), "config"))
}

// A cut right before a call that needs the repository and runs on the env of
// its listing fails that call, as on 87375cc7 (measured on macOS). The call
// after a listing gets no remake (claustrum's own). Mutation: drop `u.noRenew = true` in
// hardenedGitCmd (each request succeeds).
func TestCopyCutBeforeACallThatNeedsTheRepository(t *testing.T) {
	cannotLocate := `{"jsonrpc":"2.0","id":1,"result":{"success":false,"error":"git worktree add failed: cannot locate the repository's git directory: exit status 128","errorCode":"worktree_add_failed"}}`
	for _, c := range []struct {
		name   string
		method string
		n      int
		next   []string
		want   string
	}{
		{"status after listing 1", "git.status", 1, []string{"rev-parse", "--absolute-git-dir"}, `"isRepo":false`},
		{"status after listing 2", "git.status", 2, []string{"rev-parse", "--show-toplevel"}, `"isRepo":false`},
		{"create after listing 3", "git.worktree_create", 3, []string{"rev-parse", "--absolute-git-dir"}, cannotLocate},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newShadowFixture(t)
			params := map[string]any{"path": f.wt, "baseRepo": f.repo}
			if raw, _ := f.call(t, "git.status", params); !strings.Contains(raw, `"isRepo":true`) {
				t.Fatalf("the warm-up git.status = %s", raw)
			}
			leaf := filepath.Join(f.repo, ".claude", "worktrees", "w1")
			if c.method == "git.worktree_create" {
				params = map[string]any{"baseRepo": f.repo, "branchName": "w1", "worktreePath": leaf}
			}
			fired := cutAfterListing(t, f, c.n)
			raw, calls := f.call(t, c.method, params)
			if !fired() {
				t.Fatal("the folder was not cut")
			}
			if next := afterNthListing(calls, c.n); !argvHas(next, c.next...) {
				t.Errorf("the call after the cut = %q, want %q", next, c.next)
			}
			if !strings.Contains(raw, c.want) {
				t.Errorf("%s after the cut = %s\nwant %s", c.method, raw, c.want)
			}
			if c.method == "git.worktree_create" {
				sweptGone(t, leaf)
				if branchThere(t, f.repo, "w1") {
					t.Error("the branch w1 stays")
				}
			}
		})
	}
}
