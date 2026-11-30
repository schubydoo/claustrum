//go:build unix

package git

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// These tests cover a worktreeRoot that leads into the main checkout while baseRepo is
// a linked worktree of it, in the state shadow. Each row sends a create and then a
// remove of a worktree that plain git made. <P> is the folder <B>/P. The main checkout
// or the bare repository is in it, and <B>/tl is a link to <B>. A row of
// the first three tests with no mark is measured on Linux and macOS against 87375cc7 and
// edb2ad3a, in outcome and disk state.

const (
	mainRootLeads = "<R> leads into the repository <W> (at <M>)" + r0Tail
	mainRootHolds = "<R> would place worktrees in <M>, which contains the repository <W>; " +
		"choose a location the repository is not inside"
)

type mainRootRow struct {
	name string
	// layout is the repository: "" for a checkout at <P>/T, "flag" for that checkout
	// with core.bare=true, "sep" for one with a separate git directory, "linkgit" for
	// one whose `.git` is a link to <B>/real/.git, and "<P>/.git", "<P>/.bare" (with a
	// `.git` file in <P>) or "<P>/R.git" for a bare clone there.
	layout string
	// base is baseRepo, the linked worktree <P>/W when empty.
	base, root string
	// dir is the <directory> level, proj when empty.
	dir string
	// victim is "" for a registered worktree with an untracked file, or dirty, commit,
	// locked, empty, badgit or gone.
	victim string
	// off sends "shadowDirOff":true. removeOnly leaves the create out.
	off, removeOnly bool
	// env is the environment of the daemon at the remove.
	env map[string]string
	// want is the refusal after the verb, or "" for a success, and at is its <M>.
	want, at string
}

func (r mainRootRow) run(t *testing.T) {
	f := newR0Fixture(t)
	P := filepath.Join(f.B, "P")
	expand := func(s string) string { return strings.NewReplacer("<P>", P, "<B>", f.B).Replace(s) }
	main, gitDir := filepath.Join(P, "T"), filepath.Join(P, "T", ".git")
	if strings.HasPrefix(r.layout, "<P>") {
		gitDir = expand(r.layout)
		runGit(t, f.B, "clone", "-q", "--bare", f.T, gitDir)
		dropGroupWrite(t, gitDir)
		if strings.HasSuffix(r.layout, "/.bare") {
			writeFile(t, filepath.Join(P, ".git"), "gitdir: ./.bare\n", 0o644)
		}
	} else {
		r0Repo(t, main)
		dropGroupWrite(t, main)
	}
	dropGroupWrite(t, P)
	switch r.layout {
	case "flag":
		runGit(t, main, "config", "core.bare", "true")
	case "linkgit":
		gitDir = filepath.Join(f.B, "real", ".git")
		if err := os.Mkdir(filepath.Dir(gitDir), 0o755); err != nil {
			t.Fatal(err)
		}
		dropGroupWrite(t, filepath.Dir(gitDir))
		if err := os.Rename(filepath.Join(main, ".git"), gitDir); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(gitDir, filepath.Join(main, ".git")); err != nil {
			t.Fatal(err)
		}
	case "sep":
		gitDir = filepath.Join(f.B, "sep")
		runGit(t, main, "init", "-q", "--separate-git-dir="+gitDir, main)
	}
	base := expand("<P>/W")
	if r.base != "" {
		base = expand(r.base)
	}
	if base != main {
		runGit(t, gitDir, "worktree", "add", "-q", "-b", "lw", base)
		dropGroupWrite(t, base)
	}
	runGit(t, gitDir, "branch", "vict")
	if err := os.Symlink(f.B, filepath.Join(f.B, "tl")); err != nil {
		t.Fatal(err)
	}
	root, dir := expand(r.root), r.dir
	if dir == "" {
		dir = "proj"
	}
	victim := filepath.Join(root, dir, "victim")
	if err := os.MkdirAll(filepath.Dir(victim), 0o755); err != nil {
		t.Fatal(err)
	}
	dropGroupWrite(t, filepath.Dir(victim))
	if root != f.B && filepath.Base(root) != "tl" {
		dropGroupWrite(t, root)
	}

	d, _ := newSeededShadowDeps(t)
	send := func(verb, leaf, branch string) string {
		p := map[string]any{"baseRepo": base, "branchName": branch,
			"worktreePath": filepath.Join(root, dir, leaf), "worktreeRoot": root}
		if r.off {
			p["shadowDirOff"] = true
		}
		return gitDispatch(t, d, rpcLine(t, "git.worktree_"+verb, p))
	}
	refusal := func(verb string) string {
		return "refusing to " + verb + " worktree: " +
			strings.NewReplacer("<R>", root, "<W>", base, "<M>", expand(r.at)).Replace(r.want)
	}

	if !r.removeOnly {
		got := send("create", "w-new", "c1")
		made := exists(filepath.Join(root, dir, "w-new"))
		branch := exists(filepath.Join(gitDir, "refs", "heads", "c1"))
		if r.want == "" {
			if !strings.Contains(got, `"success":true`) || !made || !branch {
				t.Errorf("create = %s, leaf %v, branch %v; want a success", got, made, branch)
			}
		} else {
			want := `{"jsonrpc":"2.0","id":1,"result":{"success":false,"error":"` +
				jsonEscape(t, refusal("create")) + `","errorCode":"unsafe_path"}}`
			if got != want || made || branch {
				t.Errorf("create = %s, leaf %v, branch %v\nwant %s and nothing made", got, made, branch, want)
			}
		}
	}

	if r.victim == "empty" {
		if err := os.Mkdir(victim, 0o755); err != nil {
			t.Fatal(err)
		}
	} else {
		runGit(t, gitDir, "worktree", "add", "-q", victim, "vict")
		writeFile(t, filepath.Join(victim, "keep.txt"), "k\n", 0o644)
	}
	entry := filepath.Join(gitDir, "worktrees", "victim")
	gone := ""
	switch r.victim {
	case "dirty":
		writeFile(t, filepath.Join(victim, "a.txt"), "modified\n", 0o644)
	case "commit":
		runGit(t, victim, "add", "keep.txt")
		runGit(t, victim, "commit", "-q", "-m", "own")
	case "locked":
		runGit(t, gitDir, "worktree", "lock", victim)
	case "badgit":
		gone = entry
	case "gone":
		gone = victim
	}
	if gone != "" {
		if err := os.RemoveAll(gone); err != nil {
			t.Fatal(err)
		}
	}
	state := func() [4]bool {
		return [4]bool{exists(victim), exists(filepath.Join(victim, "keep.txt")), exists(entry),
			exists(filepath.Join(gitDir, "refs", "heads", "vict"))}
	}
	for k, v := range r.env {
		t.Setenv(k, expand(v))
	}
	before := state()
	got := send("remove", "victim", "vict")
	want, wantState := `{"jsonrpc":"2.0","id":1,"result":{"success":true}}`, [4]bool{}
	if r.want != "" {
		want, wantState = refusalFrame(t, refusal("remove")), before
	}
	if got != want {
		t.Errorf("remove =\n  %s\nwant\n  %s", got, want)
	}
	if after := state(); after != wantState {
		t.Errorf("leaf, file, entry and branch exist = %v, want %v", after, wantState)
	}
}

// With a linked worktree as baseRepo, a root in the main checkout is refused and the
// worktree in it stays. Before, the remove in the state shadow deleted it.
func TestWorktreeRootMainCheckoutOfLinkedBase(t *testing.T) {
	requireWorktreeListZ(t)
	const T, q = "<P>/T", "<P>/T/q"
	for _, r := range []mainRootRow{
		{name: "registered", root: q},
		{name: "dirty", root: q, victim: "dirty"},
		{name: "own commit", root: q, victim: "commit"},
		{name: "locked", root: q, victim: "locked"},
		{name: "empty", root: q, victim: "empty"},
		{name: "entry gone", root: q, victim: "badgit"},
		{name: "folder gone", root: q, victim: "gone"},
		{name: "root through a link", root: "<B>/tl/P/T/q"},
		{name: "root is the main checkout", root: T},
		{name: "baseRepo in the main checkout", base: "<P>/T/in/W", root: q},
		// Claustrum's own, not measured.
		{name: "shadowDirOff", root: q, off: true},
		{name: "daemon GIT_DIR and GIT_COMMON_DIR", root: q, removeOnly: true,
			env: map[string]string{"GIT_DIR": "<P>/T/.git", "GIT_COMMON_DIR": "<P>/T/.git"}},
		// The call names no copy, and the first entry of its listing counts too.
		{name: "daemon GIT_COMMON_DIR of another repository", root: "<B>/T/q", at: "<B>/T", removeOnly: true,
			env: map[string]string{"GIT_COMMON_DIR": "<B>/T/.git"}},
		{name: "main checkout below that variable", root: q, removeOnly: true,
			env: map[string]string{"GIT_COMMON_DIR": "<B>/T/.git"}},
		// git lists the folder behind the link as the main checkout.
		{name: "linked .git", layout: "linkgit", root: "<B>/real/q", at: "<B>/real"},
	} {
		r.want = mainRootLeads
		if r.at == "" {
			r.at = T
		}
		t.Run(r.name, r.run)
	}
}

// A bare first entry of `worktree list` counts as the main checkout.
func TestWorktreeRootBareFirstEntry(t *testing.T) {
	requireWorktreeListZ(t)
	for _, r := range []mainRootRow{
		{name: "core.bare", layout: "flag", root: "<P>/T/q", at: "<P>/T"},
		{name: "core.bare with shadowDirOff", layout: "flag", root: "<P>/T/q", at: "<P>/T", off: true}, // not measured
		{name: "bare P/.git", layout: "<P>/.git", root: "<P>/wts", at: "<P>"},
		{name: "bare P/.git and root P", layout: "<P>/.git", root: "<P>", at: "<P>"},
		{name: "bare R.git", layout: "<P>/R.git", root: "<P>/R.git/in", at: "<P>/R.git"},
	} {
		r.want = mainRootLeads
		t.Run(r.name, r.run)
	}
}

// A <directory> level that is the main checkout or holds it is refused.
func TestWorktreeRootDirectoryHoldsMain(t *testing.T) {
	requireWorktreeListZ(t)
	for _, r := range []mainRootRow{
		// The create of this row is not measured.
		{name: "is the main checkout", root: "<P>", dir: "T", at: "<P>/T"},
		{name: "is the main checkout, linked root", root: "<B>/tl/P", dir: "T", at: "<P>/T"},
		{name: "holds the main checkout", base: "<B>/W", root: "<B>", dir: "P", at: "<P>"},
		{name: "is a bare R.git", layout: "<P>/R.git", root: "<P>", dir: "R.git", at: "<P>/R.git"},
		{name: "holds a bare R.git", layout: "<P>/R.git", base: "<B>/W", root: "<B>", dir: "P", at: "<P>"},
		// The create of the core.bare rows is claustrum's own, not measured.
		{name: "is a core.bare main checkout", layout: "flag", root: "<P>", dir: "T", at: "<P>/T"},
		{name: "holds a core.bare main checkout", layout: "flag", base: "<B>/W", root: "<B>", dir: "P", at: "<P>"},
		// Claustrum's own, not measured.
		{name: "is the P of a bare P/.git", layout: "<P>/.git", base: "<B>/W", root: "<B>", dir: "P", at: "<P>"},
		{name: "holds P/.bare", layout: "<P>/.bare", base: "<B>/W", root: "<B>", dir: "P", at: "<P>"},
		{name: "holds the main checkout, linked root", base: "<B>/W", root: "<B>/tl", dir: "P", at: "<P>"},
		{name: "daemon GIT_COMMON_DIR of another repository", root: "<P>", dir: "T", at: "<P>/T", removeOnly: true,
			env: map[string]string{"GIT_COMMON_DIR": "<B>/T/.git"}},
		{name: "is a core.bare main checkout, shadowDirOff", layout: "flag", root: "<P>", dir: "T", at: "<P>/T", off: true},
	} {
		r.want = mainRootHolds
		t.Run(r.name, r.run)
	}
}

// A root outside the main checkout passes, also beside it or above it. The
// remove with a separate git directory is measured. The other rows are controls.
func TestWorktreeRootOutsideMainCheckoutPasses(t *testing.T) {
	requireWorktreeListZ(t)
	for _, r := range []mainRootRow{
		{name: "beside", root: "<P>/beside"},
		{name: "above", root: "<P>"},
		{name: "above through a link", root: "<B>/tl/P"},
		{name: "baseRepo is the main checkout", base: "<P>/T", root: "<P>"},
		{name: "directory with the name as a prefix", root: "<P>", dir: "T-wts"},
		{name: "directory named as the parent", root: "<B>/far", dir: "P"},
		{name: "core.bare, beside", layout: "flag", root: "<P>/beside"},
		{name: "bare P/.git, root outside", layout: "<P>/.git", root: "<B>/far"},
		{name: "bare R.git, root above", layout: "<P>/R.git", root: "<P>"},
		{name: "bare R.git, name as a prefix", layout: "<P>/R.git", root: "<P>/R.gitx"},
		// A main checkout with a separate git directory is not the first entry.
		{name: "separate git directory", layout: "sep", root: "<P>/T/q", removeOnly: true},
	} {
		t.Run(r.name, r.run)
	}
}

// A root in the folder of the settings copy is refused, also where the listing names no
// copy. A <directory> level that only holds the folder of the daemon passes. Both are
// claustrum's own, not measured.
func TestWorktreeRootInSettingsCopy(t *testing.T) {
	requireWorktreeListZ(t)
	for _, r := range []struct {
		name, commonDir string
		above           bool
	}{
		{name: "in the copy"},
		{name: "daemon GIT_COMMON_DIR of another repository", commonDir: "<T2>/.git"},
		{name: "above the copy", above: true},
	} {
		t.Run(r.name, func(t *testing.T) {
			f := newR0Fixture(t)
			withW(t, f)
			r0Repo(t, f.T2)
			base := f.expand("<B>/W")
			runGit(t, f.T, "branch", "vict")
			d, run := newSeededShadowDeps(t)
			// The first request makes the copy.
			gitDispatch(t, d, rpcLine(t, "git.worktree_remove", map[string]any{"baseRepo": base,
				"worktreePath": f.expand("<X>/proj/none"), "worktreeRoot": f.X}))
			copies, err := filepath.Glob(filepath.Join(run, "git-shadow", "*", shadowRepoName(filepath.Join(f.T, ".git"))))
			if err != nil || len(copies) != 1 {
				t.Fatalf("copies of the repository = %q, %v", copies, err)
			}
			root := filepath.Join(copies[0], "in")
			dir := filepath.Join(root, "proj")
			want := refusalFrame(t, "refusing to remove worktree: "+root+" leads into the repository "+base+" (at "+copies[0]+")"+r0Tail)
			if r.above {
				root, dir = filepath.Dir(run), run
				want = `{"jsonrpc":"2.0","id":1,"result":{"success":true}}`
			}
			victim := filepath.Join(dir, "victim")
			runGit(t, f.T, "worktree", "add", "-q", victim, "vict")
			if r.commonDir != "" {
				t.Setenv("GIT_COMMON_DIR", f.expand(r.commonDir))
			}
			got := gitDispatch(t, d, rpcLine(t, "git.worktree_remove", map[string]any{"baseRepo": base, "branchName": "vict",
				"worktreePath": victim, "worktreeRoot": root}))
			if got != want {
				t.Errorf("remove =\n  %s\nwant\n  %s", got, want)
			}
			state := [3]bool{exists(filepath.Join(victim, "a.txt")), exists(filepath.Join(f.T, ".git", "worktrees", "victim")), branchExists(t, f.T, "vict")}
			if state != [3]bool{!r.above, !r.above, !r.above} {
				t.Errorf("file, entry and branch exist = %v, want all %v", state, !r.above)
			}
		})
	}
}

// In the state shadow the main checkout comes from the git directory of each copy, and
// else from the listing. A git directory that is gone or a link by now still counts.
func TestWorktreeRootMainCheckoutPaths(t *testing.T) {
	b, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(b, "T", ".git")
	for _, dir := range []string{filepath.Dir(linked), filepath.Join(b, "other", ".git")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(b, "other", ".git"), linked); err != nil {
		t.Fatal(err)
	}
	for _, r := range []struct {
		name string
		use  gitUse
		want []string
	}{
		{"copy", gitUse{repoDir: "/s/c0", gitDir: "/gone/T/.git"}, []string{"/gone/T"}},
		{"linked git directory", gitUse{repoDir: "/s/c0", gitDir: linked}, []string{filepath.Join(b, "T"), filepath.Join(b, "other")}},
		{"copy of a later gate", gitUse{live: &liveSwitch{regated: &gitUse{repoDir: "/s/c1", gitDir: "/gone/R.git"}}}, []string{"/gone/R.git"}},
		{"no copy", gitUse{}, []string{"/first"}},
	} {
		t.Run(r.name, func(t *testing.T) {
			if got := r.use.mainCheckouts([]listedWorktree{{path: "/first"}}); !slices.Equal(got, r.want) {
				t.Errorf("main checkouts = %q, want %q", got, r.want)
			}
		})
	}
}
