package git

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The answer of git.worktree_create when its `rev-parse --is-inside-work-tree`
// call exits 128 (87375cc7, measured on macOS, two runs).

// failRepoTest makes the `rev-parse --is-inside-work-tree` call of the git stub
// exit 128 with the stderr of a folder that is no repository.
func failRepoTest(t *testing.T) {
	t.Helper()
	failRepoTestWith(t, "128")
}

// failRepoTestWith is failRepoTest with the exit code code.
func failRepoTestWith(t *testing.T, code string) {
	t.Helper()
	t.Setenv("CLAUSTRUM_GITSTUB_MATCH", "rev-parse,--is-inside-work-tree")
	t.Setenv("CLAUSTRUM_GITSTUB_MODE", "fail")
	t.Setenv("CLAUSTRUM_GITSTUB_MS", "0")
	t.Setenv("CLAUSTRUM_GITSTUB_EXIT", code)
	t.Setenv("CLAUSTRUM_GITSTUB_STDERR", `fatal: not a git repository (or any of the parent directories): .git\n`)
}

// unusableCreateFrame is the create reply with the text of an unusable `.git`.
func unusableCreateFrame(t *testing.T, gitDir string) string {
	t.Helper()
	return `{"jsonrpc":"2.0","id":1,"result":{"success":false,"error":"` +
		jsonInner(t, fmt.Sprintf(unusableGitText, gitDir)) + `","errorCode":"worktree_add_failed"}}`
}

// A repository with a good `.git` folder whose repository test exits 128
// answers the unusable `.git` text, and nothing is made. Mutation: return ""
// at the top of failedRepoTestGitDir (the create answers not_a_repo).
func TestCreateRepoTestExitAnswersUnusableGitDir(t *testing.T) {
	f := newShadowFixture(t)
	failRepoTest(t)
	leaf := filepath.Join(f.repo, ".claude", "worktrees", "w1")
	raw, _ := f.call(t, "git.worktree_create", map[string]any{"baseRepo": f.repo, "branchName": "w1", "worktreePath": leaf})
	if want := unusableCreateFrame(t, f.gitDir); raw != want {
		t.Errorf("git.worktree_create = %s\nwant %s", raw, want)
	}
	sweptGone(t, leaf)
	sweptGone(t, filepath.Join(f.gitDir, "worktrees", "w1"))
	if branchThere(t, f.repo, "w1") {
		t.Error("the branch w1 stays")
	}
}

// The same answer when the copy folder goes from the disk right after the
// first listing, so the repository test exits 128 (87375cc7, measured on
// macOS). Mutation: as in TestCreateRepoTestExitAnswersUnusableGitDir.
func TestCreateRepoTestAfterACutAnswersUnusableGitDir(t *testing.T) {
	f := newShadowFixture(t)
	if raw, _ := f.call(t, "git.status", map[string]any{"path": f.wt, "baseRepo": f.repo}); !strings.Contains(raw, `"isRepo":true`) {
		t.Fatalf("the warm-up git.status = %s", raw)
	}
	fired := cutAfterListing(t, f, 1)
	leaf := filepath.Join(f.repo, ".claude", "worktrees", "w1")
	raw, calls := f.call(t, "git.worktree_create", map[string]any{"baseRepo": f.repo, "branchName": "w1", "worktreePath": leaf})
	if !fired() {
		t.Fatal("the folder was not cut")
	}
	if next := afterNthListing(calls, 1); !argvHas(next, "rev-parse", "--is-inside-work-tree") {
		t.Errorf("the call after the cut = %q, want rev-parse --is-inside-work-tree", next)
	}
	if want := unusableCreateFrame(t, f.gitDir); raw != want {
		t.Errorf("git.worktree_create = %s\nwant %s", raw, want)
	}
	sweptGone(t, leaf)
}

// A bare repository answers not_a_repo (87375cc7, measured on macOS). It has
// no `.git` at all. The forced exit here is claustrum's own. Mutation: drop the
// Lstat test in failedRepoTestGitDir (the bare repository answers the unusable
// text).
func TestCreateRepoTestExitInABareRepositoryKeepsNotARepo(t *testing.T) {
	f := newShadowFixture(t)
	bare := filepath.Join(resolveTestRoot(t, t.TempDir()), "bare.git")
	if out, err := exec.Command("git", "clone", "-q", "--bare", f.repo, bare).CombinedOutput(); err != nil {
		t.Fatalf("git clone --bare: %v\n%s", err, out)
	}
	failRepoTest(t)
	leaf := filepath.Join(t.TempDir(), "w1")
	raw, calls := f.call(t, "git.worktree_create", map[string]any{"baseRepo": bare, "branchName": "w1", "worktreePath": leaf})
	if !slices.ContainsFunc(calls, func(c envCall) bool { return argvHas(c.argv, "rev-parse", "--is-inside-work-tree") }) {
		t.Fatalf("no repository test ran: %s", raw)
	}
	want := `{"jsonrpc":"2.0","id":1,"result":{"success":false,"error":"not a git repository","errorCode":"not_a_repo"}}`
	if raw != want {
		t.Errorf("git.worktree_create = %s\nwant %s", raw, want)
	}
}

// notARepoFrame is the create reply of not_a_repo.
const notARepoFrame = `{"jsonrpc":"2.0","id":1,"result":{"success":false,"error":"not a git repository","errorCode":"not_a_repo"}}`

// Another exit of the repository test keeps not_a_repo (claustrum's own, not
// measured). Mutation: drop the ExitCode test in failedRepoTestGitDir (the
// create answers the unusable text).
func TestCreateRepoTestOtherExitKeepsNotARepo(t *testing.T) {
	f := newShadowFixture(t)
	failRepoTestWith(t, "1")
	leaf := filepath.Join(f.repo, ".claude", "worktrees", "w1")
	raw, _ := f.call(t, "git.worktree_create", map[string]any{"baseRepo": f.repo, "branchName": "w1", "worktreePath": leaf})
	if raw != notARepoFrame {
		t.Errorf("git.worktree_create = %s\nwant %s", raw, notARepoFrame)
	}
	sweptGone(t, leaf)
}

// A `.git` file that names a good git directory keeps not_a_repo after an exit
// 128 of the repository test (claustrum's own, not measured). Mutation: drop
// the IsDir test in failedRepoTestGitDir (the create names the `.git` file).
func TestCreateRepoTestExitWithAGitFileKeepsNotARepo(t *testing.T) {
	f := newShadowFixture(t)
	tmp := resolveTestRoot(t, t.TempDir())
	repo := filepath.Join(tmp, "repo")
	real := filepath.Join(tmp, "real.git")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main", "--separate-git-dir", real, repo},
		{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "c"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %q: %v\n%s", args, err, out)
		}
	}
	sweptThere(t, filepath.Join(repo, ".git"))
	failRepoTest(t)
	leaf := filepath.Join(repo, ".claude", "worktrees", "w1")
	raw, calls := f.call(t, "git.worktree_create", map[string]any{"baseRepo": repo, "branchName": "w1", "worktreePath": leaf})
	if !slices.ContainsFunc(calls, func(c envCall) bool { return argvHas(c.argv, "rev-parse", "--is-inside-work-tree") }) {
		t.Fatalf("no repository test ran: %s", raw)
	}
	if raw != notARepoFrame {
		t.Errorf("git.worktree_create = %s\nwant %s", raw, notARepoFrame)
	}
	sweptGone(t, leaf)
}
