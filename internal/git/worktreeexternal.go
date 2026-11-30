package git

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/schubydoo/claustrum/internal/homeguard"
	"github.com/schubydoo/claustrum/internal/pathcanon"
	"github.com/schubydoo/claustrum/internal/rpc"
)

// External worktrees (the "Worktree location" capability, added by reference build
// 7d193f89): git.worktree_create / git.worktree_remove accept a worktreeRoot, and
// the session folder is then created OUTSIDE the repository, beneath that root, at
// exactly <worktreeRoot>/<directory>/<name> — two components below the root. When
// worktreeRoot is set the in-repo containment (worktreePathRefusal) is replaced by
// the checks here. Every message and the marker bytes below were measured
// byte-for-byte against 7d193f89.

// worktreeExternalSpellingRefusal and worktreeExternalShapeRefusal report the
// reference's refusal when an external worktreeRoot/worktreePath pair is not a valid
// location, or "" if it is. verb is "create" or "remove". Checks run in the
// reference's measured order:
//
//  1. worktreeRoot must be absolute and carry no ".." component — its refusals name
//     the root and use the "worktree location … beneath the filesystem root" wording;
//  2. worktreePath must be absolute (an empty path reads as relative) and carry no
//     ".." — same wording as the in-repo containment ("session folder");
//  3. worktreePath must be exactly <worktreeRoot>/<directory>/<name>.
//
// The ".." checks run on the raw path before any filepath.Clean, so a path that
// would clean back to a valid location is still refused — matching 7d193f89.
// worktreeExternalSpellingRefusal is steps 1 and 2. Both worktree methods check
// baseRepo between steps 2 and 3. On git.worktree_create that order is not measured.
//
// claustrum also refuses, after step 2, a worktreeRoot that is the file system root. For
// a root of "/" and a worktreePath of "/<name>", 89cb6289 sends the "is a filesystem
// root" text. The create sends it after 3 git calls, and the remove with no git call.
// That holds with the folder present or gone, and for a daemon that runs as root
// (measured on Linux). On macOS the create and the remove are measured with the folder
// gone and a normal user. Nothing changes on disk. The calls place it before `rev-parse
// --show-toplevel`. Not measured: its order against the baseRepo test and step 3. A root
// with a ".." component that cleans to "/" gets the ".." text (from the code, not
// measured).
//
// More cells ran against 89cb6289 on Linux and macOS. A root of "//" or "/." gets the
// same text, with the root as sent (measured). So does a worktreePath of
// "/<directory>/<name>" under a root of "/" (measured). A mount point that is not "/"
// is not refused: the create and the remove succeed (measured).
//
// On 5fd08069 a relative worktreePath wins over that text: a root of "/" with the
// path "x/y" gets the relative-path text (measured on Linux). A root with a
// component named .git or .claude-managed-worktrees, in any letter case, is refused
// with the name as sent. The cells measure .git and .GIT (measured). A component
// .claude-managed-worktrees is refused the same way (not measured). Its order
// against the worktreePath test is not measured.
func worktreeExternalSpellingRefusal(worktreeRoot, worktreePath, verb string) string {
	if !filepath.IsAbs(worktreeRoot) {
		return fmt.Sprintf("refusing to %s worktree: %s is a relative path; choose the "+
			"worktree location by its absolute path, without %q, beneath the filesystem root",
			verb, worktreeRoot, "..")
	}
	if pathHasDotDot(worktreeRoot) {
		return fmt.Sprintf("refusing to %s worktree: %s contains a %q component; choose the "+
			"worktree location by its absolute path, without %q, beneath the filesystem root",
			verb, worktreeRoot, "..", "..")
	}
	for _, name := range strings.Split(filepath.ToSlash(worktreeRoot), "/") {
		if reservedLocationName(name) {
			return fmt.Sprintf("refusing to %s worktree: %s has a component named %s, which is "+
				"reserved; choose the worktree location by its absolute path, without %q, beneath "+
				"the filesystem root", verb, worktreeRoot, name, "..")
		}
	}
	if msg := sessionFolderSpellingRefusal(worktreePath, verb); msg != "" {
		return msg
	}
	if homeguard.IsFilesystemRoot(worktreeRoot) {
		return fmt.Sprintf("refusing to %s worktree: %s is a filesystem root; choose the "+
			"worktree location by its absolute path, without %q, beneath the filesystem root",
			verb, worktreeRoot, "..")
	}
	return ""
}

// reservedLocationName reports whether name is .git or .claude-managed-worktrees, in
// any letter case. A name with trailing dots or blanks is not measured, and passes.
func reservedLocationName(name string) bool {
	return strings.EqualFold(name, ".git") || strings.EqualFold(name, managedWorktreesMarker)
}

// worktreeExternalShapeRefusal is step 3 of the checks listed above
// worktreeExternalSpellingRefusal. Callers run worktreeExternalSpellingRefusal first,
// so worktreePath is absolute and has no ".." component here. The text quotes both
// members as sent, with a "/./" or a final "/" kept (`5fd08069`, measured on Linux).
// Both verbs put the path in backticks (tickPath): remove (`b3081b51`, measured on
// Linux and macOS) and create (`b3081b51`, measured on macOS).
//
// Then the <directory> or the <name> of the path is refused when it is a reserved
// name, with the name as sent. The cells put it at the <directory> (measured). A
// reserved <name>, and the <directory> tested first, are not measured.
func worktreeExternalShapeRefusal(worktreeRoot, worktreePath, verb string) string {
	root := filepath.Clean(worktreeRoot)
	wp := filepath.Clean(worktreePath)
	if filepath.Dir(filepath.Dir(wp)) != root {
		return fmt.Sprintf("refusing to %s worktree: %s is not "+
			"<worktree location>/<directory>/<name> beneath %s", verb, tickPath(worktreePath), worktreeRoot)
	}
	for _, name := range []string{filepath.Base(filepath.Dir(wp)), filepath.Base(wp)} {
		if reservedLocationName(name) {
			return fmt.Sprintf("refusing to %s worktree: %s uses the reserved name %s for a "+
				"directory under the worktree location", verb, worktreePath, name)
		}
	}
	return ""
}

// repoFolderHoldsRepoRefusal refuses a <directory> level that is the repository or
// holds it, or answers "". The text names worktreeRoot, the <directory> level as the
// path spells it, and baseRepo as sent. Without resolve the test compares the
// cleaned paths. With resolve it compares them with their links followed. 5fd08069
// refuses so with no git call in the remove (measured on Linux). With a baseRepo
// through a link the create refuses after `worktree list` (measured). The remove
// refuses there too, after `worktree list` (measured). The folder in the text for a
// linked worktreeRoot is not measured.
func repoFolderHoldsRepoRefusal(worktreeRoot, worktreePath, baseRepo, repo, verb string, resolve bool) string {
	folder := filepath.Dir(filepath.Clean(worktreePath))
	f, r := folder, filepath.Clean(repo)
	if resolve {
		f, r = pathcanon.OfGone(folder), pathcanon.OfGone(repo)
	}
	if !samePath(r, f) && !pathStrictlyUnder(r, f) {
		return ""
	}
	return folderHoldsRepoText(worktreeRoot, folder, baseRepo, verb)
}

// folderHoldsRepoText is the text of repoFolderHoldsRepoRefusal.
func folderHoldsRepoText(worktreeRoot, folder, baseRepo, verb string) string {
	return fmt.Sprintf("refusing to %s worktree: %s would place worktrees in %s, which contains the "+
		"repository %s; choose a location the repository is not inside", verb, worktreeRoot, folder, baseRepo)
}

// repoFolderInWorktreeRefusal refuses a <directory> level that is a listed worktree
// of the repository or lies inside one, or answers "". The test compares the cleaned
// path with each listed path as git lists it. 5fd08069 refuses so (measured on
// Linux). A bare entry is skipped, and so is a listed folder that is gone. A remove
// then answers that the root is not reachable, as on 89cb6289 (measured).
//
// Before that, a <directory> level that is or holds the main checkout (mainCheckouts)
// gets the text of repoFolderHoldsRepoRefusal, with the links of the level
// followed. 87375cc7 and edb2ad3a refuse so in a create and a remove, through a linked
// root too, and in a remove also with core.bare=true. They refuse so for a level that is
// or holds a bare R.git (measured on Linux and macOS). A create with core.bare=true, a
// level that holds the main checkout below a linked root, a bare repository below a
// linked root, a bare <P>/.bare and the <P> of a bare <P>/.git, with a baseRepo outside
// the level, a separate git directory, a bind mount and a case variant of the level,
// and "shadowDirOff":true are claustrum's own, not measured. So is the create of a level
// that is the main checkout below a root through no link.
func repoFolderInWorktreeRefusal(u gitUse, worktreeRoot, worktreePath, baseRepo string, listed []listedWorktree, verb string) string {
	folder := filepath.Dir(filepath.Clean(worktreePath))
	for _, main := range u.mainCheckouts(listed) {
		if folderHoldsMain(folder, main) {
			return folderHoldsRepoText(worktreeRoot, pathcanon.OfGone(folder), baseRepo, verb)
		}
	}
	for _, w := range listed {
		if w.bare || !samePath(folder, w.path) && !pathStrictlyUnder(folder, w.path) {
			continue
		}
		if _, err := os.Lstat(w.path); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		return fmt.Sprintf("refusing to %s worktree: %s would place worktrees in %s, which is (or is "+
			"inside) %s, a worktree of the repository %s; a worktree location must be outside the "+
			"repository's checkouts", verb, worktreeRoot, folder, w.path, baseRepo)
	}
	return ""
}

// worktreeRootInRepoRefusal is the refusal of a worktreeRoot that is baseRepo or lies
// beneath it, or "" when the root passes. The test cleans both paths and compares
// whole components. It resolves no symlink and runs no git. The text names
// worktreeRoot and baseRepo as sent. Both verbs put the root in backticks
// (tickPath): remove (`b3081b51`, measured on Linux and macOS) and create
// (`b3081b51`, measured on macOS). verb is "create" or "remove". f6010b97 and
// 89cb6289 send the same frames on Linux and macOS:
//   - Refused: the repository T, T/.claude, T/.claude/ with its slash kept in the
//     text, T/.claude/worktrees, T/sub and a missing T/missing. These
//     are measured on Linux and
//     macOS.
//   - Passed: a root that holds the repository, and B/Tx beside B/T (measured
//     on Linux).
func worktreeRootInRepoRefusal(worktreeRoot, baseRepo, verb string) string {
	if !samePath(worktreeRoot, baseRepo) && !pathStrictlyUnder(worktreeRoot, baseRepo) {
		return ""
	}
	return fmt.Sprintf("refusing to %s worktree: %s is the repository %s or inside it; "+
		"a worktree location must be outside the repository", verb, tickPath(worktreeRoot), baseRepo)
}

// folderHoldsMain reports whether folder is the main checkout main or holds it. It
// compares main and each folder above it with folder by file identity.
func folderHoldsMain(folder, main string) bool {
	fi, err := os.Stat(folder)
	if err != nil {
		return false
	}
	for at := main; ; at = filepath.Dir(at) {
		if mi, err := os.Stat(at); err == nil && os.SameFile(fi, mi) {
			return true
		}
		if filepath.Dir(at) == at {
			return false
		}
	}
}

// listedWorktree is one entry of `git worktree list --porcelain`, with or without -z.
// It holds the
// path as git lists it, and whether the entry has a "bare" line.
type listedWorktree struct {
	path string
	bare bool
}

// worktreeListTwice runs worktreeListCall with -z. After a failure it runs the call
// once more without -z. It answers the entries in list order and the error of the
// last call. 5fd08069 makes the second call in a
// create (measured on Linux) and 89cb6289 in a remove (measured on Linux). After a
// call that its time limit stopped the second call does not start, and its error is
// the stop (gitRun).
func worktreeListTwice(u gitUse, repo string) (listed []listedWorktree, err error) {
	listed, err = worktreeListCall(u, repo, true)
	if err == nil {
		return listed, nil
	}
	return worktreeListCall(u, repo, false)
}

// worktreeListCall runs a light `git worktree list --porcelain` in repo, with its
// listing. With nul it adds -z, and a NUL byte ends each line of the output. Without
// nul a LF ends each line. It returns the entries and its exec error.
func worktreeListCall(u gitUse, repo string, nul bool) (list []listedWorktree, err error) {
	ctx := u.stop.context()
	args, sep := []string{"worktree", "list", "--porcelain"}, "\n"
	if nul {
		args, sep = append(args, "-z"), "\x00"
	}
	b, err := gitOutput(ctx, hardenedGitCmd(ctx, u, repo, false, nil, args...))
	if err != nil {
		return nil, err
	}
	out := strings.TrimRight(string(b), "\n")
	for _, line := range strings.Split(out, sep) {
		switch {
		case strings.HasPrefix(line, "worktree "):
			list = append(list, listedWorktree{path: strings.TrimPrefix(line, "worktree ")})
		case len(list) == 0:
		case line == "bare":
			list[len(list)-1].bare = true
		}
	}
	return list, nil
}

// copyForms are the forms of u that name a copy of the repository: u itself and the
// form of a later gate of the request (liveSwitch).
func (u gitUse) copyForms() (forms []gitUse) {
	if u.shadow() {
		forms = append(forms, u)
	}
	if u.live != nil && u.live.regated != nil && u.live.regated.shadow() {
		forms = append(forms, *u.live.regated)
	}
	return forms
}

// mainCheckouts are the paths that the location tests take as the main checkout: the
// first entry of listed. In the state shadow git lists the folder of the copy first,
// because the call names the copy in GIT_COMMON_DIR. The paths then come from the git
// directory of each copy (copyForms), with no second trust check: its path with no final
// "/.git", and its real path in that form, which git lists for that directory. So a
// `.git` that is gone or a link by now still gives the checkout of the gate, and so does
// a listing that names no copy, as under a daemon GIT_COMMON_DIR (claustrum's own, not
// measured).
func (u gitUse) mainCheckouts(listed []listedWorktree) (paths []string) {
	for _, f := range u.copyForms() {
		dirs := []string{f.gitDir}
		if real, err := filepath.EvalSymlinks(f.gitDir); err == nil && real != f.gitDir {
			dirs = append(dirs, real)
		}
		for _, dir := range dirs {
			paths = append(paths, strings.TrimSuffix(dir, string(filepath.Separator)+".git"))
		}
	}
	if len(paths) == 0 && len(listed) > 0 {
		paths = append(paths, listed[0].path)
	}
	return paths
}

// parentStepPrefix starts every failure of the parent step of git.worktree_create.
const parentStepPrefix = "failed to create parent directory: "

// worktreeListRefusalPrefix starts the refusal of git.worktree_remove with
// worktreeRoot when git cannot list the worktrees of baseRepo.
const worktreeListRefusalPrefix = "failed to remove worktree: cannot list the repository's worktrees: "

// worktreeListForRemove is the `worktree list` step of git.worktree_remove with
// worktreeRoot. It answers the entries, or a refusal, and then nothing is deleted.
//
// In a measurement on Linux, `worktree list --porcelain -z` exits 128 on
// 89cb6289. It then runs one more listing and `worktree list --porcelain` with no -z.
// That call exits 128 too, and the answer is worktreeListRefusalPrefix with that exec
// error. The worktree and its entry stay. The repository of that row has a valid HEAD,
// and its `.git/commondir` is a dangling relative symlink. claustrum takes the same
// steps after every failure of the first call.
//
// Not measured: a second call that succeeds. claustrum then reads its output line by line
// and goes on. A path with a newline in it is not measured in that form. A git older
// than 2.36, which has no `worktree list -z`, takes that path.
//
// A baseRepo that does not exist runs no call here, and the removal goes on. In a
// measurement, and L13wb-g (measured on Linux) the excludes read is the only git
// call, on 89cb6289 and on claustrum. The later git calls of claustrum for that
// baseRepo do not start: the working directory does not exist.
func worktreeListForRemove(u gitUse, repo string) (listed []listedWorktree, refusal string) {
	if _, err := os.Stat(repo); errors.Is(err, fs.ErrNotExist) {
		return nil, ""
	}
	listed, err := worktreeListTwice(u, repo)
	if err != nil {
		return nil, worktreeListRefusalPrefix + err.Error()
	}
	return listed, ""
}

// repoCheckouts holds what the location tests compare a folder with: the folders of
// the repository and its listed worktrees. baseRepo is the text of the request.
type repoCheckouts struct {
	baseRepo string
	folders  []os.FileInfo
	listed   []listedWorktree
}

// newRepoCheckouts reads the folders of the repository at repo. They are topLevel,
// the answer of `rev-parse --show-toplevel`, the git directory that the trust check
// pinned (pruneGitDir), the main checkout (mainCheckouts) and the first entry of the
// listing. A folder that cannot be read is left out. A bare main entry counts too. With
// core.bare=true on a main checkout it names that checkout, and for a bare <P>/.git it
// names <P>.
// 87375cc7 and edb2ad3a refuse a root in such a folder, for a create and a remove
// (measured on Linux and macOS). For a bare repository R.git it names R.git, the git
// directory itself, and for a separate git directory that directory. A remove of a
// worktree in the main checkout then passes, as on 87375cc7 and edb2ad3a (measured).
// The folder of the settings copy counts too, also where the listing names no copy
// (claustrum's own, not measured).
func newRepoCheckouts(u gitUse, repo, baseRepo, topLevel string, listed []listedWorktree) repoCheckouts {
	c := repoCheckouts{baseRepo: baseRepo, listed: listed}
	paths := append([]string{topLevel, pruneGitDir(repo)}, u.mainCheckouts(listed)...)
	if len(listed) > 0 {
		paths = append(paths, listed[0].path)
	}
	for _, f := range u.copyForms() {
		paths = append(paths, f.repoDir)
	}
	for _, p := range paths {
		if p == "" {
			continue
		}
		if fi, err := os.Stat(p); err == nil {
			c.folders = append(c.folders, fi)
		}
	}
	return c
}

// refusalAt is the refusal of a worktreeRoot that passes through the folder at, or
// "". The repository form comes first: at is the same file (device and inode) as one
// of the folders of the repository. Then the linked form: at is, as a string, the
// path of a listed worktree other than the first. A listed path that does not exist
// counts only with keepGone, and gone then holds that path and the identity of its
// parent at this test. verb is "create" or "remove".
func (c repoCheckouts) refusalAt(worktreeRoot, at, verb string, keepGone bool) (msg string, gone goneWorktree) {
	if fi, err := os.Stat(at); err == nil {
		for _, f := range c.folders {
			if os.SameFile(fi, f) {
				return fmt.Sprintf("refusing to %s worktree: %s leads into the repository %s (at %s); "+
					"a worktree location must be outside the repository", verb, worktreeRoot, c.baseRepo, at), goneWorktree{}
			}
		}
	}
	for i, w := range c.listed {
		if i == 0 || !samePath(at, w.path) {
			continue
		}
		if _, err := os.Lstat(w.path); errors.Is(err, fs.ErrNotExist) {
			if !keepGone {
				continue
			}
			gone.path = w.path
			if goneIdentityStep != nil {
				goneIdentityStep()
			}
			// Lstat, so a parent that is a link here never matches the root that
			// makeGoneWorktreeFolder opens.
			gone.parent, _ = os.Lstat(filepath.Dir(w.path))
		}
		return fmt.Sprintf("refusing to %s worktree: %s leads into %s, a worktree of the repository %s (at %s); "+
			"a worktree location must be outside the repository's checkouts", verb, worktreeRoot, w.path, c.baseRepo, w.path), gone
	}
	return "", goneWorktree{}
}

// goneWorktree is the folder of a listed worktree that is gone, and the identity of
// its parent when the checkout test ran. The zero value is no such folder.
type goneWorktree struct {
	path   string
	parent os.FileInfo
}

// goneIdentityStep runs right before refusalAt takes the identity of the parent, and
// goneFolderStep right before makeGoneWorktreeFolder opens the parent. Tests set them
// to change the parent after the checkout test.
var goneIdentityStep, goneFolderStep func()

// makeGoneWorktreeFolder makes the folder of g with mode 0700, through a root at its
// parent. The parent must still be the folder that the checkout test saw, by
// identity. The identity comes from an lstat of the parent, so a parent that is a
// link at that moment or later leads nowhere, and nothing is made. Two windows are
// not covered. A real folder put at the parent between the owner and mode tests of
// the ancestor walk and that lstat gets the folder with no owner or mode test. A
// folder above the parent that becomes a link between the resolve of the checkout
// test and that lstat leads the folder behind the link. Each makes one empty 0700
// folder and deletes nothing. A failure makes nothing and is not answered (not
// measured).
func makeGoneWorktreeFolder(g goneWorktree) {
	if goneFolderStep != nil {
		goneFolderStep()
	}
	if g.path == "" || g.parent == nil {
		return
	}
	root, err := os.OpenRoot(filepath.Dir(g.path))
	if err != nil {
		return
	}
	defer func() { _ = root.Close() }()
	if fi, err := root.Stat("."); err != nil || !os.SameFile(fi, g.parent) {
		return
	}
	_ = root.Mkdir(filepath.Base(g.path), 0o700)
}

// worktreeRootCheckoutRefusal is the refusal of a worktreeRoot that passes
// worktreeRootInRepoRefusal but leads into a checkout of the repository, or "" when
// the root passes. It resolves the root as pathcanon.OfGone does and tests each
// folder of that path from "/" down with refusalAt. The first folder that fails
// decides. The text names that folder, and worktreeRoot and baseRepo as sent.
// f6010b97 and 89cb6289 send the same frames on Linux and macOS:
//   - A symlinked root, or one under a symlinked prefix that does not exist
//     (measured on Linux and macOS).
//   - A baseRepo below the top level, such as T/sub (measured on Linux).
//   - A linked worktree W as baseRepo with the root in the main checkout T. The text
//     names T (measured). The root in W itself names W (measured).
//   - A path that is the same file under another spelling: a bind mount (measured
//     on Linux), a firmlink (measured on macOS) and a case variant (measured on
//     macOS). macOS /tmp gives "/private/tmp" (measured). With baseRepo in a linked
//     worktree, a bind mount (measured on Linux) or a case variant (measured on
//     macOS) of the main checkout matches too. The main checkout is the outer
//     folder.
//   - The linked form (measured). Of two nested
//     worktrees, the outer one is named (measured). It passes w0 listed through a
//     symlinked spelling (measured), a case variant of w0 (measured on macOS), a
//     bind mount of w0 (measured on Linux) and a root that holds w0.
//
// 5fd08069 refuses a root in a separate git directory of the repository with the
// repository form (measured on Linux). It names a linked worktree that holds the
// main checkout before that checkout (measured). In a create it refuses a root in
// a listed worktree whose folder is gone, and it makes that folder first
// (measured). keepGone is true for a create, and gone is then the folder to make
// (makeGoneWorktreeFolder). In a remove such a worktree passes, as on 89cb6289
// (measured). Any other error of the lstat keeps the entry (not measured).
func worktreeRootCheckoutRefusal(worktreeRoot string, c repoCheckouts, verb string, keepGone bool) (msg string, gone goneWorktree) {
	var chain []string
	for at := pathcanon.OfGone(worktreeRoot); ; at = filepath.Dir(at) {
		chain = append([]string{at}, chain...)
		if filepath.Dir(at) == at {
			break
		}
	}
	for _, at := range chain {
		if msg, gone := c.refusalAt(worktreeRoot, at, verb, keepGone); msg != "" {
			return msg, gone
		}
	}
	return "", goneWorktree{}
}

// worktreeRootMissingRefusal is the refusal of git.worktree_remove for a
// worktreeRoot that cannot be reached, or "" when it resolves. It comes after
// worktreeRootCheckoutRefusal, before any later step of the removal, and nothing is
// deleted. The first slot is worktreeRoot as sent. The reason:
//   - A root with missing folders gets "<path> does not exist". 89cb6289 and
//     f6010b97 send that for a deleted linked worktree (measured) and for two
//     missing levels. 5fd08069 follows the links of the existing prefix and drops a
//     final slash (measured on Linux and macOS).
//   - A prefix that is not a folder: "<prefix>: not a directory" (`5fd08069`,
//     measured). A root that is itself a file is not measured, and goes on.
//   - A symlink that does not resolve gives the error of filepath.EvalSymlinks, for
//     example "lstat <target>: no such file or directory" (measured).
//
// Any other error of the lstat keeps the old answer. For "permission denied" that
// answer has the frame of the references (measured on Linux).
func worktreeRootMissingRefusal(worktreeRoot string) string {
	prefix := filepath.Clean(worktreeRoot)
	var missing []string
	for {
		_, err := os.Lstat(prefix)
		if err == nil {
			break
		}
		up := filepath.Dir(prefix)
		if !isGoneErr(err) || up == prefix {
			return ""
		}
		missing = append([]string{filepath.Base(prefix)}, missing...)
		prefix = up
	}
	var reason string
	resolved, err := filepath.EvalSymlinks(prefix)
	switch {
	case err != nil:
		reason = err.Error()
	case len(missing) == 0:
		return ""
	case notADir(os.Stat(resolved)):
		reason = resolved + ": not a directory"
	default:
		reason = filepath.Join(append([]string{resolved}, missing...)...) + " does not exist"
	}
	return fmt.Sprintf("failed to remove worktree: the worktree location %s is not reachable (%s); "+
		"nothing was removed — retry once it is available, or remove the worktree by hand", worktreeRoot, reason)
}

// recheckLocation runs the three location calls of a create with worktreeRoot
// again in repo: a light `rev-parse --show-toplevel`, a heavy `rev-parse
// --absolute-git-dir` and a light `worktree list --porcelain -z`, each with its
// listing. In the state shadow c9125eb8 and 4c111e86 run them after the call
// about the repository that follows the add, and again after the settle step
// (measured on Linux). The answers are not used. A call that its time limit
// stops stops the request, so no later git call of it starts (gitstop.go). Any
// other failure changes nothing (claustrum's own, not measured). So is the
// absence of the calls in the other states. After an add of a commit id the
// first run follows an ask right after the add (claustrum's own place;
// 4c111e86 and c9125eb8 make the same counts, measured on Linux).
func recheckLocation(u gitUse, repo string) {
	_ = repoTopLevel(u, repo, nil)
	_ = repositoryCheckError(u, repo, nil)
	_, _ = worktreeListTwice(u, repo)
}

// repoTopLevel is the answer of a light `rev-parse --show-toplevel` in repo, or ""
// when the call fails. pre is nil when the call gets its own listing, else the
// listing it pins (see hardenedGitCmd).
func repoTopLevel(u gitUse, repo string, pre *configListing) string {
	top, _ := repoTopLevelCall(u, repo, pre)
	return top
}

// repoTopLevelCall is repoTopLevel with the exec error of a failed call.
func repoTopLevelCall(u gitUse, repo string, pre *configListing) (top string, err error) {
	ctx := u.stop.context()
	b, err := gitOutput(ctx, hardenedGitCmd(ctx, u, repo, false, pre, "rev-parse", "--show-toplevel"))
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\n"), nil
}

// sessionLocationRefusal is the refusal of a create whose worktreeRoot lies in a
// session worktree, or "". It resolves the root as pathcanon.OfGone does and
// tests each folder of that path from "/" down. The first folder below a folder
// with a .claude-managed-worktrees file, or below .claude/worktrees, decides. A
// folder that exists gets the "leads into" text, and a missing one the "would be
// made" text. Then a root that holds that file itself is refused. 5fd08069 refuses
// so (measured on Linux). A .claude/worktrees folder above the root is not
// measured. The "leads into" and "is itself" texts show the root in backticks
// (4c111e86 and c9125eb8, measured on Linux, and 4c111e86, measured on macOS).
// The "would be made" text is not measured.
func sessionLocationRefusal(worktreeRoot string) string {
	const tail = "; beneath .claude/worktrees, or beneath a directory holding a .claude-managed-worktrees " +
		"marker); a worktree location must be outside every session's worktree"
	resolved := pathcanon.OfGone(worktreeRoot)
	var chain []string
	for at := resolved; ; at = filepath.Dir(at) {
		chain = append([]string{at}, chain...)
		if filepath.Dir(at) == at {
			break
		}
	}
	for _, at := range chain {
		if !belowSessionFolder(at) {
			continue
		}
		if _, err := os.Lstat(at); err == nil {
			return fmt.Sprintf("refusing to create worktree: %s leads into a session worktree (at %s%s", tickPath(worktreeRoot), at, tail)
		}
		return fmt.Sprintf("refusing to create worktree: %s would be made inside a session worktree or its "+
			"per-repository directory (at %s%s", worktreeRoot, at, tail)
	}
	if holdsManagedMarker(resolved) {
		return fmt.Sprintf("refusing to create worktree: %s is itself a per-repository worktree directory "+
			"(it holds a .claude-managed-worktrees marker); choose the directory above it, or another location", tickPath(worktreeRoot))
	}
	return ""
}

// belowSessionFolder reports whether a folder above p holds a
// .claude-managed-worktrees entry, or is a worktrees folder in a .claude folder.
// For the "leads into" text of an existing root, a file, a folder or a link with no
// target counts (4c111e86, measured on Linux and macOS). Another link counts too,
// and so does a folder or a link above a missing root for the "would be made" text
// (claustrum's own, not measured). Windows never reaches this
// test: externalWorktreeUnsupportedRefusal refuses every worktreeRoot there first.
func belowSessionFolder(p string) bool {
	for at := filepath.Dir(p); ; at = filepath.Dir(at) {
		if _, err := os.Lstat(filepath.Join(at, managedWorktreesMarker)); err == nil ||
			filepath.Base(at) == worktreesSubdir && filepath.Base(filepath.Dir(at)) == claudeDirName {
			return true
		}
		if filepath.Dir(at) == at {
			return false
		}
	}
}

// holdsManagedMarker reports whether dir holds a .claude-managed-worktrees entry that
// is not a folder. The "is itself" test of sessionLocationRefusal uses it. A folder or
// a dangling link there gets no refusal (claustrum's own, not measured).
func holdsManagedMarker(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, managedWorktreesMarker))
	return err == nil && !fi.IsDir()
}

// worktreeExternalDirSymlinkRefusal reports 7d193f89's refusal when the <directory>
// level (filepath.Dir(worktreePath)) is a symbolic link, or "" if it is a real
// directory (or absent). The worktreeRoot itself MAY be a symlink — only the
// per-repository directory beneath it must be real, so a repo cannot plant a link
// that carries the create out of the chosen location. verb is "create" or "remove"
// (create carries errorCode unsafe_path; remove carries none). Measured against
// 7d193f89: this runs after the ownership/writability checks on create, and before
// the registration checks on remove. The <directory> comes
// from the cleaned path, so a worktreePath that ends in a slash names its real
// parent (see externalWorktreeDirNotEmptyRefusal).
func worktreeExternalDirSymlinkRefusal(worktreePath, verb string) string {
	dir := filepath.Dir(filepath.Clean(worktreePath))
	if fi, err := os.Lstat(dir); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Sprintf("refusing to %s worktree: %s is a symbolic link; the directory "+
			"under the worktree location must be a real directory", verb, dir)
	}
	return ""
}

// verifyGitDir is the git directory whose worktrees directory git.worktree_remove
// reads. It is the repository git directory that the trust check pinned for baseRepo
// (pruneGitDir). For a linked worktree used as baseRepo, that is the git directory of
// the main repository. Its own `.git` is a file, so <baseRepo>/.git/worktrees never
// exists. When the pin is <baseRepo>/.git itself, the path keeps the spelling of
// baseRepo as given, so the transient text does not change.
//
// f6010b97 reads the worktrees directory of that repository git directory. Measured
// on Linux with worktreeRoot set:
//   - A linked worktree as baseRepo removes a worktree that the main repository
//     registered. The worktree, its entry and its branch go, and the answer is
//     {"success":true} (measured).
//   - The same holds when the main repository carries a stray commondir (measured).
//     The check judges the git directory of baseRepo, which is the entry of the
//     linked worktree. The main repository's git directory is only the pin, and the
//     check does not judge it again.
//   - A subdirectory of a repository and a submodule as baseRepo also remove a
//     registered worktree (measured).
//   - With a daemon GIT_DIR that names another repository X, the transient text
//     names X/.git/worktrees (measured).
func verifyGitDir(baseRepo string) string {
	asGiven := filepath.Join(baseRepo, ".git")
	g := pruneGitDir(baseRepo)
	if pathcanon.Canonical(g) == pathcanon.Canonical(asGiven) {
		return asGiven
	}
	return g
}

// workTreeUnknownPrefix starts each refusal of git.worktree_remove with worktreeRoot
// that comes before the registration check, except the one of gitDirUnknownPrefix.
// See externalWorkTreeRefusal.
const workTreeUnknownPrefix = "failed to remove worktree: cannot determine the repository's work tree: "

// externalWorkTreeRefusal is the check of git.worktree_remove with worktreeRoot that
// comes after the containment checks and before the dir-symlink check. It answers ""
// when the removal goes on. Otherwise it answers workTreeUnknownPrefix and a reason,
// and nothing is deleted. It runs before the "already gone" test, so a missing
// worktree gets the same answer. The reasons, in order:
//
//  1. Git cannot start in baseRepo (unenterableBaseListing). The reason is the hooks
//     refusal with the start error (measured).
//  2. The trust check refuses the git directory of baseRepo. The reason is the
//     trust refusal text (measured, also with a plain folder).
//  3. The trust check finds no repository. The reason is "exit status 128"
//     (measured). On Linux and macOS a listing that fails there gives its refusal
//     text as the reason (`89cb6289`, measured). A `.git` file with a gone target
//     that is not an entry goes on to reason 4 (measured).
//  4. The configuration cannot be listed. The reason is the refusal text of
//     hostileConfigRefusal (measured). When the listing says git finds no
//     repository, the reason is "git finds no repository here: " and git's text
//     (`89cb6289`, measured on Linux and macOS).
//  5. baseRepo is itself a git directory. The reason is "exit status 128"
//     (measured). A work tree whose own repository has core.bare set still passes
//     (measured).
//  6. The hardened `git rev-parse --absolute-git-dir` fails in baseRepo. The reason
//     is the exec error, for example "exit status 128" (measured). A failed listing
//     before it, or two answers that name another git directory, get their own
//     prefix (gitDirCheckRefusal).
//
// A baseRepo that does not exist skips every reason, and no git call runs here. That
// holds with git on PATH and without it (`89cb6289`, measured on Linux). The removal
// then goes on. A baseRepo that fails os.Stat with any other error keeps every
// reason. Only the GIT_CONFIG_COUNT check does not run for it. Every other row, and
// the order against the containment and dir-symlink checks, was measured side by
// side against f6010b97 on Linux.
//
// Before these reasons comes the check of the daemon's own GIT_CONFIG_COUNT, for a
// baseRepo that os.Stat reads. When it refuses, the reason is the trust refusal text if the
// trust check refuses, the text of a failed start test in a repository, and else the count
// refusal. See docs/protocol/git-rules-calls.md, "The daemon's own git environment".
//
// Then, with no git on PATH, the reason is the exec error alone: `exec: "git":
// executable file not found in $PATH`. It comes before the six reasons, so it also
// answers a git directory that the trust check refuses. 89cb6289 and f6010b97 answer
// so on Linux in these rows:
//   - a repository, with the worktree folder present and gone
//   - a regular file and a repository folder of mode 0600
//   - a `.git` file to nowhere and a plain folder
//   - a git directory with a stray commondir that reads "x"
//   - a chain of 45 symlinks to a repository
//
// Not measured with no git: the place of the GIT_CONFIG_COUNT check (claustrum keeps
// it first when os.Stat reads baseRepo), other commondir contents, and the other
// shapes of reason 3.
//
// After reason 3 and before the listing of reason 4 comes the daemon's own read of
// the repository's config (repoConfigGate). Its refusal text is the reason.
// 5fd08069 answers so with format version `2` and with a config of 20 MiB, and
// removes nothing (measured on Linux and macOS). Each state ran for a worktree
// that exists and for a folder that is missing. An info/exclude of 20 MiB and a
// syntax error in the config get the same frame (measured on macOS). The place of
// the read among the reasons is not measured: those cells have a repository that
// passes reasons 1 to 3. off is the `shadowDirOff` member of the request. With it
// and a config of 20 MiB, 5fd08069 removes the worktree (measured on macOS).
//
// Its second answer is the git top level of baseRepo when the removal goes on, or ""
// when git cannot give it. worktreeRootCheckoutRefusal uses it.
//
// That read is a part of the settings gate of the request (settingsGateRefusal).
// After the gate the calls of the request name the copy of the repository in the
// state shadow. On 5fd08069 the 8 calls of a remove with worktreeRoot carry the
// four folder variables there, and 14 with branchName (measured on Linux). The
// calls before the gate have no copy.
func externalWorkTreeRefusal(req *gitCall, repo string, off rpc.JSONTrueSwitch) (string, string) {
	u := gitUse{}
	// Only "does not exist" skips the reasons. Any other stat error keeps them. A
	// baseRepo behind a symlink chain that the kernel does not follow still resolves in
	// the trust check. If the reasons are skipped for it, the removal deletes its
	// worktree.
	_, statErr := os.Stat(repo)
	if errors.Is(statErr, fs.ErrNotExist) {
		return "", ""
	}
	if statErr == nil {
		if msg, bad := daemonCountRefusal(); bad {
			// In a repository b3081b51 runs the start test of the settings copy first.
			// Its listing of the config fails under the daemon's pair, and the text of
			// that failed test is the reason (measured on Linux and macOS, with a root
			// outside the repository). On Windows the worktreeRoot refusal comes first,
			// so no remove reaches this case there.
			switch t := requestGitDirTrust(repo, false); {
			case t.verdict == gitDirRefused:
				msg = t.refusal
			case t.verdict == gitDirTrusted && t.pinCommonDir != "":
				if failed := req.shadow.gate(bool(off)); failed != "" {
					msg = failed
				}
			}
			return workTreeUnknownPrefix + msg, ""
		}
	}
	if err := gitLookupError(); err != nil {
		return workTreeUnknownPrefix + err.Error(), ""
	}
	if msg := unenterableBaseListing(repo); msg != "" {
		return workTreeUnknownPrefix + msg, ""
	}
	t := requestGitDirTrust(repo, false)
	switch t.verdict {
	case gitDirRefused:
		return workTreeUnknownPrefix + t.refusal, ""
	case gitDirNoRepo:
		if !goneNonEntryGitFile(repo) {
			// The call log of 89cb6289 shows a light listing and `rev-parse
			// --show-toplevel` here, both with GIT_DIR=<null device>. The rev-parse
			// exits 128 (measured on Linux). claustrum makes the two calls and does not read the answer of the
			// rev-parse. A listing that fails gives its refusal text as the reason (measured on Linux and
			// macOS). Windows refuses a worktreeRoot before this check. Without the entry of t.noRepoPinned the
			// reason stays "exit status 128", as before. A daemon GIT_DIR that names a regular file is such a
			// state. Not measured here. git 2.56 fails the listing of a gone entry with its gitfile text.
			// 5fd08069 answers "exit status 128" there, as with older gits (measured on Linux).
			c := hostileConfigRefusal(u, repo, false)
			if c.refusal != "" && t.noRepoPinned() && c.gitFileText == "" {
				return workTreeUnknownPrefix + c.refusal, ""
			}
			if !c.refused() {
				_ = repoTopLevel(u, repo, &c.listing)
			}
			return workTreeUnknownPrefix + "exit status 128", ""
		}
	}
	// The daemon's own read of the repository's config (measured on Linux and
	// macOS). The call that it makes to git on a refusal is the light `rev-parse
	// --show-toplevel` that follows the listing below. A bad answer of git about
	// the repository is not measured with worktreeRoot. Its text is the reason,
	// and git's own refusal gets the reason of a folder with no repository.
	if msg, noRepo := req.settingsGateRefusal(t, off, repo); msg != "" {
		return workTreeUnknownPrefix + msg, ""
	} else if req.goneCopyText != "" {
		// A missing daemon GIT_DIR: b3081b51 answers its open error (measured on Linux, with
		// a worktreeRoot outside the repository).
		return workTreeUnknownPrefix + repoFilePrefix + (&fs.PathError{Op: "open", Path: t.pinCommonDir, Err: syscall.ENOENT}).Error(), ""
	} else if noRepo {
		return workTreeUnknownPrefix + "exit status 128", ""
	}
	// The later git commands follow the off switch, as without worktreeRoot
	// (removeGate). With worktreeRoot that is not measured.
	req.keepLiveForm(bool(off), t, repo)
	u = req.use
	// This listing is light, and the rev-parse below runs its own heavy one. That is
	// the order of the listings of f6010b97 here (measured on Linux).
	c := hostileConfigRefusal(u, repo, false)
	// With git 2.56 a `.git` file to a gone target fails the listing with the gitfile
	// text. On Linux and macOS 4c111e86 then answers git's text as for "not a git
	// repository", also for a subfolder and with "shadowDirOff":true (measured on Linux
	// and macOS with git 2.56.1).
	if c.gitFileText != "" {
		return workTreeUnknownPrefix + noRepositoryHerePrefix + c.noRepoText, ""
	}
	if c.refusal != "" {
		return workTreeUnknownPrefix + c.refusal, ""
	}
	if c.noRepo {
		return workTreeUnknownPrefix + noRepositoryHerePrefix + c.noRepoText, ""
	}
	// The call after that light listing is `rev-parse --show-toplevel` in baseRepo,
	// on f6010b97 (measured on Linux). Its answer does not decide the reasons
	// below. worktreeRootCheckoutRefusal compares the root with it.
	topLevel := repoTopLevel(u, repo, &c.listing)
	if baseIsGitDir(repo) {
		return workTreeUnknownPrefix + "exit status 128", ""
	}
	if msg := gitDirCheckRefusal(u, repo, t); msg != "" {
		return msg, ""
	}
	return "", topLevel
}

// gitDirUnknownPrefix starts the refusal of git.worktree_remove with worktreeRoot when
// the listing before `rev-parse --absolute-git-dir` fails, or two answers that name
// another git directory (gitDirCheckRefusal).
const gitDirUnknownPrefix = "failed to remove worktree: cannot determine the repository's git directory: "

// gitDirCheckRefusal is reason 6 of externalWorkTreeRefusal: the heavy listing, then
// the hardened `rev-parse --absolute-git-dir` in repo, as hardenedGitCmd runs them. It
// answers "" when the removal goes on. If that listing exits with an error, the answer
// is gitDirUnknownPrefix and the text of failedListingText, and no rev-parse runs.
// b3081b51 refuses so on Linux and macOS, also with a `git version` that fails
// (measured). A listing whose repository folder went and one that says git finds no
// repository go on to the rev-parse, as before (claustrum's own, not measured). A
// repo that is not a folder runs no call.
//
// An answer of the rev-parse that names another git directory than the trust
// verdict t gets one more call, with its listing (gitDirAgain). A wrong second
// answer gives gitDirUnknownPrefix and the "disagree" text after 6 calls, and
// nothing is deleted (c9125eb8, measured on macOS). These parts are claustrum's
// own, not measured: Linux, a right second answer, which goes on, and a failed
// second call, which gives the text of reason 6.
func gitDirCheckRefusal(u gitUse, repo string, t gitDirTrust) string {
	if fi, err := os.Stat(repo); err != nil || !fi.IsDir() {
		return ""
	}
	u = u.atCommand()
	r := hookPrecursor(u.stop.context(), u, repo, true)
	if r.err != nil && !copyGone(r.err) && !r.saysNoRepository() {
		return gitDirUnknownPrefix + failedListingText(u, r, true)
	}
	answered, err := repositoryGitDir(u, repo, &configListing{hooks: r.hooks()})
	if err != nil {
		return workTreeUnknownPrefix + err.Error()
	}
	_, disagree, err := gitDirAgain(u, repo, t, answered)
	if err != nil {
		return workTreeUnknownPrefix + err.Error()
	}
	if disagree != "" {
		return gitDirUnknownPrefix + disagree
	}
	return ""
}

// noRepositoryHerePrefix starts the reason of git.worktree_remove with worktreeRoot when
// the listing says git finds no repository (externalWorkTreeRefusal).
const noRepositoryHerePrefix = "git finds no repository here: "

// unenterableBaseListing covers a baseRepo that exists but that git cannot start in:
// a regular file, or a directory without search permission (mode 0600). It then runs
// the configuration listing with baseRepo as the working directory and returns the
// refusal text with the start error. Go names the git that PATH resolves, for example
// "fork/exec /usr/bin/git: permission denied" or "fork/exec /usr/bin/git: not a
// directory". The frame matches f6010b97, measured side by side on Linux. It returns
// "" for every other baseRepo that os.Stat reads, and runs nothing then.
//
// A third case is a baseRepo that os.Stat cannot follow and filepath.EvalSymlinks
// resolves. For a chain of 45 relative symlinks, 89cb6289 and f6010b97 answer the
// hooks refusal on Linux. Its text ends with "chdir <baseRepo>: too many levels of
// symbolic links". They delete nothing (rows LNKb-g and LNKr-g: a bare repository
// and a work tree). Not measured: chain lengths other than 5 and 45, absolute link
// targets, a chain to a plain folder and a chain to nothing. Nor are a chain with a
// locked or marked worktree, and a path that is too long for the kernel.
//
// `git version` runs after the failed listing, as on 89cb6289 (measured on Linux).
// When it fails too, the text starts with gitCannotRunPrefix (see
// failedListingText). That case is not measured here. This `git version` gets the
// light environment, as on 89cb6289 (measured on Linux). In the symlink-chain rows
// LNKb-g and LNKr-g, the call log of 89cb6289 shows the read of the user excludes
// and no `git version` (measured on Linux). claustrum does the same.
//
// The caller answers a PATH with no git before it calls this function.
func unenterableBaseListing(repo string) string {
	fi, err := os.Stat(repo)
	switch {
	case err != nil:
		// The kernel cannot follow baseRepo, but the daemon's own walk resolves it. A
		// chain of more symlinks than the kernel follows is one case.
		if _, werr := filepath.EvalSymlinks(repo); werr != nil {
			return ""
		}
	case fi.IsDir():
		if _, err := os.Lstat(filepath.Join(repo, ".git")); !errors.Is(err, fs.ErrPermission) {
			return ""
		}
	}
	// This listing does not use precursorEnv. Git never starts here, so its
	// environment never reaches git, and only the Go start error reaches the frame.
	r := runListing(context.Background(), repo, "", append(gitChildEnv(), "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=https:ssh"))
	var ee *exec.ExitError
	if r.err != nil && !errors.As(r.err, &ee) {
		if err != nil {
			// The symlink chain. The one git call of 89cb6289 is the read of the user
			// excludes, and no `git version` runs (rows LNKb-g and LNKr-g on Linux,
			// LNKb-g on macOS).
			globalExcludesPath()
			return hooksRefusalPrefix + r.detail()
		}
		return failedListingText(gitUse{}, r, false)
	}
	return ""
}

// goneNonEntryGitFile reports whether the walk of the trust check found a `.git` file
// whose target is gone and is not shaped like a linked-worktree entry. The trust check
// answers "no repository" there. f6010b97 instead runs git, whose configuration
// listing fails, and answers the hooks refusal. A gone entry under .git/worktrees
// still answers "exit status 128". Measured side by side against f6010b97 on Linux. A
// daemon GIT_DIR skips the walk, so it reports false then.
func goneNonEntryGitFile(repo string) bool {
	if os.Getenv("GIT_DIR") != "" {
		return false
	}
	start, err := filepath.EvalSymlinks(repo)
	if err != nil {
		return false
	}
	if start, err = filepath.Abs(start); err != nil {
		return false
	}
	g, _, ok := findGitDir(start)
	if !ok {
		return false
	}
	_, err = os.Lstat(g)
	return errors.Is(err, fs.ErrNotExist) && !isWorktreeEntry(g)
}

// baseIsGitDir reports whether the walk of the trust check finds repo itself as the
// git directory, as for a bare repository or a .git directory. A daemon GIT_DIR skips
// the walk, so it reports false then. A directory inside a git directory is not
// measured, so it is not covered.
func baseIsGitDir(repo string) bool {
	if os.Getenv("GIT_DIR") != "" {
		return false
	}
	start, err := filepath.EvalSymlinks(repo)
	if err != nil {
		return false
	}
	if start, err = filepath.Abs(start); err != nil {
		return false
	}
	g, _, ok := findGitDir(start)
	return ok && g == start
}

// externalWorktreeDirNotEmptyRefusal reports 7d193f89's refusal when the
// <directory> level (filepath.Dir(worktreePath)) already exists, carries no
// .claude-managed-worktrees marker, and is not empty — the per-repository directory
// under a worktree location must start out empty (or already be a managed one) so a
// create cannot silently graft a worktree into a directory of unrelated files.
// Returns "" when the directory is absent, empty, or already marked. The example
// filename is the first entry in os.ReadDir's sorted order — wire-visible, measured
// byte-for-byte against 7d193f89.
//
// The <directory> comes from the cleaned path. For "R/proj/w1/", filepath.Dir of
// the raw path is "R/proj/w1", not "R/proj". f6010b97 and 90fca6e6 refuse that
// create and name "R/proj" (measured on Linux and macOS).
//
// The text names the <directory> through externalPathSpelling. With a worktreeRoot
// behind a symlink, 89cb6289 names it with the link resolved (measured on Linux
// and macOS).
func externalWorktreeDirNotEmptyRefusal(worktreePath string) string {
	dir := filepath.Dir(filepath.Clean(worktreePath))
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		return ""
	}
	for _, e := range entries {
		if e.Name() == managedWorktreesMarker {
			return ""
		}
	}
	return fmt.Sprintf("refusing to create worktree: %s already exists, is not marked as a "+
		"worktree directory, and holds other files (for example %q); the per-repository "+
		"directory under a worktree location must start out empty — remove it, restore "+
		"its .claude-managed-worktrees file if you deleted it, or choose another location",
		externalPathSpelling(dir), entries[0].Name())
}

// managedWorktreesMarkerBody is the exact content 7d193f89 writes into a
// .claude-managed-worktrees marker on an external create (285 bytes,
// sha256 45da7f8a…). A client can read it via files.read, so the bytes are part of
// the observable contract and are reproduced verbatim — like the version spoof, this
// is measured reference OUTPUT, not copied source.
const managedWorktreesMarkerBody = "This directory holds Claude Code session worktrees placed here by the\n" +
	"claude-ssh daemon (the \"Worktree location\" setting). Its subdirectories are\n" +
	"managed checkouts; open the repository itself, not one of them, as a\n" +
	"session folder. Safe to delete once the directory is otherwise empty.\n"

// placeWorktreesMarker writes the marker into dir, the <directory> level of
// an external worktree with the symlinks of its root resolved. claustrum writes it
// after the parent step and before `git worktree add`. The directory is then
// tagged as managed before git runs.
//
// It creates the marker only when no entry of that name exists. An existing entry
// of any kind keeps its content and its mode, and a failed add keeps the marker.
// Any other open error stops the create with "cannot mark <dir> as a worktree
// location: openat .claude-managed-worktrees: <errno>". f6010b97 does the same on
// Linux and macOS. A failed write keeps the create going. On
// Linux a failed close stops the create with "cannot mark <dir> as a worktree
// location: close <name>: <errno>", and the marker stays. c9125eb8 and 4c111e86
// do both on Linux (measured). The name of the file is that of openMarkerFile.
// Not measured: a close that fails after the open on macOS. The
// create goes on there (markerCloseStops).
func placeWorktreesMarker(dir string) error {
	f, release, err := openMarkerFile(dir)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		return fmt.Errorf("cannot mark %s as a worktree location: openat %s: %w", dir, managedWorktreesMarker, err)
	}
	defer release()
	_, _ = f.WriteString(managedWorktreesMarkerBody)
	if err := closeMarkerFile(f); err != nil && markerCloseStops {
		return fmt.Errorf("cannot mark %s as a worktree location: %w", dir, err)
	}
	return nil
}

// closeMarkerFile closes the new marker. A test sets it to fail the close.
var closeMarkerFile = (*os.File).Close
