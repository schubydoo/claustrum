package git

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/schubydoo/claustrum/internal/logging"
	"github.com/schubydoo/claustrum/internal/sessiondirs"
	"github.com/schubydoo/claustrum/internal/sysproc"
)

// Git-invocation hardening. The call shape came from reference build 7d193f89, and
// the two lists and the variables are now those of 5fd08069, with an empty
// core.fsmonitor= of claustrum's own (see gitHardenLight and gitHardenHeavy). 7d193f89 stopped
// shelling out to plain `git <cmd>` and instead runs every git operation under a
// fixed set of `-c` config overrides plus a hardened environment, with any
// config-defined hooks pinned off first. The observable output is unchanged for an
// ordinary repository (the frame battery is byte-identical either way) — this is
// process-level hardening — but it changes behaviour on a repo carrying hooks,
// custom attributes, submodules, or a global excludes/credential config, and this
// project matches the reference as closely as possible even off the wire.
//
// The exact profiles and environment were captured with a logging
// `git` wrapper.

// gitHardenLight is the `-c` list of the calls of git.worktree_create and of the
// branch step. It is the list of 20 items that 5fd08069 sends, except that
// core.fsmonitor= is empty (claustrum's own, not measured). Measurements show it
// on Linux, macOS and Windows. The measured calls are `rev-parse
// --is-inside-work-tree`, `rev-parse --abbrev-ref HEAD`, `worktree add`,
// `read-tree`, `for-each-ref --count=10001`, `rev-list` and `update-ref`.
// `read-tree` and `rev-list` add their own items after the list. The last three
// calls are measured on Linux, macOS and Windows. With "shadowDirOff":true, a
// measurement shows the list on the calls of existingBranch, of sourceBranch and
// of the .worktreeinclude step (measured on Linux, macOS and Windows). A
// measurement shows it on the calls of worktreeRoot (measured on Linux and
// macOS).
//
// The advice.graftFileDeprecated item turns off git's graft-file hint: lines. So
// the failure texts of git.worktree_create do not start with that hint. Those of
// 5fd08069 do not either, and those of 89cb6289 start with 8 hint: lines
// (measured on Linux, macOS and Windows).
//
// With worktree.useRelativePaths=false a new worktree gets absolute paths, also
// where the user's config sets the key. 5fd08069 does the same, and 89cb6289 writes
// relative paths there (measured on macOS and Windows). With core.longpaths=true a
// create with a tree path of 270 characters succeeds on Windows, as on 5fd08069.
// 89cb6289 fails there (measured on Windows).
//
// The core.excludesFile entry is a placeholder. profileArgsWithExcludes puts the
// user's excludes file there (globalExcludesPath). On Windows 5fd08069 sends the
// user's ignore file there (measured). core.hooksPath is hooksNullDevice.
var gitHardenLight = []string{
	"core.hooksPath=" + hooksNullDevice,
	"core.fsmonitor=",
	"branch.autoSetupMerge=false",
	"fetch.bundleURI=",
	"http.saveCookies=false",
	"core.alternateRefsCommand=",
	"alias.remote-https=",
	"alias.remote-http=",
	"alias.remote-ssh=",
	"alias.remote-denied_by_claude_ssh.command=",
	"help.autocorrect=0",
	"core.excludesFile=/dev/null", // placeholder, see profileArgsWithExcludes
	"submodule.recurse=false",
	"fetch.recurseSubmodules=false",
	"push.recurseSubmodules=false",
	"gc.auto=0",
	"maintenance.auto=false",
	"advice.graftFileDeprecated=false",
	"worktree.useRelativePaths=false",
	"core.longpaths=true",
}

// gitHardenHeavy is the `-c` list of the calls of git.info, git.status and
// git.list_branches, and of each `rev-parse --absolute-git-dir`. It is the list of 28
// items that 5fd08069 sends on the same calls, except that core.fsmonitor= is empty
// (claustrum's own, not measured). Measurements show it on Linux, and for git.info and
// git.list_branches on macOS and Windows, with "shadowDirOff":true. On Windows 5fd08069
// sends /dev/null in core.attributesFile (measured). core.hooksPath is hooksNullDevice.
// 89cb6289 sends 13 items for git.info and git.list_branches, and 23 for git.status apart
// from its `rev-parse --show-toplevel` pair.
var gitHardenHeavy = []string{
	"core.fsmonitor=",
	"core.hooksPath=" + hooksNullDevice,
	"core.attributesFile=/dev/null",
	"core.excludesFile=/dev/null", // placeholder, see profileArgsWithExcludes
	"core.longpaths=true",
	"protocol.allow=never",
	"protocol.ext.allow=never",
	"protocol.fd.allow=never",
	"protocol.file.allow=never",
	"protocol.git.allow=never",
	"protocol.ssh.allow=never",
	"protocol.http.allow=never",
	"protocol.https.allow=never",
	"credential.helper=",
	"core.askPass=",
	"fetch.bundleURI=",
	"core.alternateRefsCommand=",
	"alias.remote-https=",
	"alias.remote-http=",
	"alias.remote-ssh=",
	"alias.remote-denied_by_claude_ssh.command=",
	"help.autocorrect=0",
	"submodule.recurse=false",
	"fetch.recurseSubmodules=false",
	"push.recurseSubmodules=false",
	"gc.auto=0",
	"maintenance.auto=false",
	"core.commitGraph=false",
}

// profileEnv is the part of the environment that the profile decides.
//
// The heavy profile has six variables. It forbids every protocol, clears the
// askpass helper, and turns off lazy fetch, replace objects and grafts. 5fd08069
// sends them in this order on Linux (measured, with "shadowDirOff":true). A
// measurement shows the same order on Linux and macOS, with that member. The
// Windows logs of 5fd08069 are sorted by name. They show the same six values and
// no order (measured, also with "shadowDirOff":true). 89cb6289 sends four: it has
// no GIT_NO_REPLACE_OBJECTS and no GIT_GRAFT_FILE there. So git.status of
// claustrum reads the real objects now, also where refs/replace names others.
// 5fd08069 answers the same, and 89cb6289 answers against the replacement
// (measured on Linux, macOS and Windows).
//
// The light profile sets the protocol gate and terminal prompt suppression, and
// turns off replace objects and grafts. git.worktree_create runs its hardened calls
// under the light profile, except the heavy rev-parse --absolute-git-dir, the heavy
// pair of gitDirWorkTreeToplevel, the calls of the settle step (settleCheckout) and
// the calls of the branch step (branchStepEnv).
// Its checkout thus uses the real blob and the real commit, even when refs/replace
// or info/grafts name others. That was measured side by side against f6010b97 on
// Linux. 5fd08069 sends the same four with "shadowDirOff":true (measured on Linux,
// macOS and Windows). Without that member its two rev-parse calls and its worktree
// add call carry the six values. Its read-tree keeps the four (measured on Linux).
// claustrum sends the six there in the state shadow (gitUse.profileEnv).
//
// With the graft variable set, git prints its graft-file deprecation hint: lines
// on stderr. The light list turns that hint off, and the heavy list does not. The
// status, rev-parse and diff-index calls of git.status print it on 5fd08069 and on
// claustrum. The repository there has no info/grafts file (measured on Linux and
// Windows). No reply line holds it (measured on Linux, macOS and Windows).
//
// The null device is os.DevNull: /dev/null, and NUL on Windows. 5fd08069 sets
// GIT_GRAFT_FILE=NUL on Windows (measured), and /dev/null on Linux and macOS.
func profileEnv(heavy bool) []string {
	if heavy {
		return []string{
			"GIT_NO_LAZY_FETCH=1",
			"GIT_NO_REPLACE_OBJECTS=1",
			"GIT_GRAFT_FILE=" + os.DevNull,
			"GIT_ALLOW_PROTOCOL=denied_by_claude_ssh",
			"GIT_ASKPASS=",
			"GIT_TERMINAL_PROMPT=0",
		}
	}
	return []string{
		"GIT_ALLOW_PROTOCOL=" + lightAllowProtocol(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_NO_REPLACE_OBJECTS=1",
		"GIT_GRAFT_FILE=" + os.DevNull,
	}
}

// precursorEnv is the environment of the configuration listing that runs before a hardened call:
// listingEnvBase (the daemon's own environment after gitChildEnv, without GIT_CONFIG,
// GIT_CONFIG_PARAMETERS, LC_ALL and LANGUAGE), the profile of the call that follows it, pin, and then
// LC_ALL=C and LANGUAGE=C as the last two entries. git then prints its listing errors in English
// whatever the daemon's locale (measured, TestListingLocaleEnv). It carries no hook pins, and the
// daemon's GIT_CONFIG_COUNT set is kept as it is. The heavy set comes before a heavy call and the light
// set before a light call (checkAlternation in TestHardenedGitCallShape). The call after the listing
// keeps the daemon's own LC_ALL, LANGUAGE and LANG in their places.
//
// pin is the GIT_COMMON_DIR pin of the git-directory trust check (commonDirPinEnv),
// or nil. gitUse.precursorEnv is this function with the profile of one request.
func precursorEnv(heavy bool, pin []string) []string {
	return precursorEnvWith(withSSHOff(profileEnv(heavy), true), pin)
}

// precursorEnvWith is precursorEnv with the profile given by the caller.
func precursorEnvWith(profile, pin []string) []string {
	env := append(withoutDaemonSSH(daemonPartFor(listingEnvBase(), pin), profile), profile...)
	env = append(env, pin...)
	return append(env, "LC_ALL=C", "LANGUAGE=C")
}

// sshOffEntry ends a profile that turns off the ssh command of git.
const sshOffEntry = "GIT_SSH_COMMAND=false"

// withSSHOff is profile with sshOffEntry at its end, when off is true and the
// profile holds GIT_NO_LAZY_FETCH=1 and GIT_ASKPASS=. Else it is profile.
// be1c1ca5 puts that entry after GIT_ASKPASS= (measured on Linux). A hardened
// call and a listing have it before the folder variables, and the branch step
// at its end. On Windows it ends the environment of such a call there
// (measured on Windows), and Go sorts the block of a child by name (D23). The
// calls with no GIT_ASKPASS= keep the daemon's own GIT_SSH_COMMAND, except
// the read-tree call of a shadow create (the ssh door) (measured on Linux). macOS is not measured: it follows Linux.
func withSSHOff(profile []string, off bool) []string {
	if !off || !slices.Contains(profile, "GIT_NO_LAZY_FETCH=1") || !slices.Contains(profile, "GIT_ASKPASS=") {
		return profile
	}
	return append(slices.Clone(profile), sshOffEntry)
}

// withoutDaemonSSH is daemon without its GIT_SSH_COMMAND entries when profile
// holds sshOffEntry, so that a call has one entry of that name. On Windows the
// name matches in any letter case (claustrum's own, not measured).
func withoutDaemonSSH(daemon, profile []string) []string {
	if !slices.Contains(profile, sshOffEntry) {
		return daemon
	}
	return slices.DeleteFunc(slices.Clone(daemon), func(kv string) bool {
		name := envName(kv)
		if gitEnvHere.windows {
			name = strings.ToUpper(name)
		}
		return name == "GIT_SSH_COMMAND"
	})
}

// withoutSkippedGitDir is env without its GIT_DIR entries when the daemon's
// GIT_DIR is skipped (daemonGitDirSkipped), and env itself otherwise. On Windows
// the name matches in any letter case (claustrum's own, not measured).
func withoutSkippedGitDir(env []string) []string {
	if !daemonGitDirSkipped() {
		return env
	}
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		name := envName(kv)
		if gitEnvHere.windows {
			name = strings.ToUpper(name)
		}
		return name == "GIT_DIR"
	})
}

// daemonPartFor is daemon, the daemon's part of the environment of a call with
// pin, without a skipped GIT_DIR (withoutSkippedGitDir) when pin names the copy
// of a request. A pinned call then has the GIT_DIR of its pin only, and a call
// with --git-dir= has none (87375cc7, measured on Windows). It goes too when the
// GIT_COMMON_DIR of a pin with no copy names another folder than that GIT_DIR, so
// that git finds the repository of the pin (claustrum's own, not measured).
//
// In the state fallback-git (fallbackStateNow) the GIT_DIR goes too while the
// requests ignore it (daemonVarsKept). 87375cc7 sends no daemon GIT_DIR on a
// repository call there, for a relative GIT_DIR and for one with a GIT_COMMON_DIR
// (measured on Windows). An absolute GIT_DIR alone is claustrum's own, not
// measured. The calls outside a repository keep their own rules.
func daemonPartFor(daemon, pin []string) []string {
	fallbackDrop := fallbackStateNow.Load() && !daemonVarsKept()
	if !pinNamesCopy(pin) && !pinNamesOtherGitDir(pin) && !fallbackDrop {
		return daemon
	}
	return withoutSkippedGitDir(daemon)
}

// fallbackStateNow is true while the settings control of the daemon has the
// state fallback-git. The gate sets it from the start test (ShadowHost.gate), and Close
// clears it.
var fallbackStateNow atomic.Bool

// pinNamesOtherGitDir reports whether pin sets GIT_COMMON_DIR to another folder
// than the common git directory of the daemon's GIT_DIR, as the trust check
// judges it (gitDirTrustFor). A daemon GIT_DIR of a linked-worktree entry has the
// main git directory there (claustrum's own, not measured).
func pinNamesOtherGitDir(pin []string) bool {
	v, ok := lookupExact(pin, "GIT_COMMON_DIR")
	if !ok || !daemonGitDirSkipped() {
		return false
	}
	gd := os.Getenv("GIT_DIR")
	common := judgeGitDir(realParentPath(gd), true).pinCommonDir
	if common == "" {
		common = gd
	}
	return !sameProbeFolder(v, common)
}

// pinNamesCopy reports whether pin holds GIT_OBJECT_DIRECTORY. Of the pins of a
// call only those of a copy set it (gitUse.commonVars, gitUse.gitDirPin, from the
// code).
func pinNamesCopy(pin []string) bool {
	return slices.ContainsFunc(pin, func(kv string) bool { return strings.HasPrefix(kv, "GIT_OBJECT_DIRECTORY=") })
}

// hardenedGitEnv builds the environment for a hardened git command: the daemon's
// own environment as a git child gets it (gitChildEnv), without GIT_CONFIG and
// GIT_CONFIG_PARAMETERS, less GIT_CONFIG_COUNT
// and every GIT_CONFIG_KEY_<digits> and GIT_CONFIG_VALUE_<digits>. Then come the
// profile, pin, and configPinEnv: the count, the inherited pairs and the hook pins of
// hooks (gitenv.go). TestHardenedGitEnvOrder tests the order. docs/protocol/git-rules-calls.md →
// "Variables that the git calls keep or drop" gives the rules of the daemon's variables.
//
// GIT_OPTIONAL_LOCKS=0 is not part of it. git.status adds it to its status, ls-files
// and diff-index calls only (gitstatus.go). The heavy `rev-parse --absolute-git-dir` of git.worktree_create and
// git.worktree_remove runs without it.
func hardenedGitEnv(heavy bool, pin, hooks []string) []string {
	return hardenedEnvFrom(gitChildEnv(), heavy, pin, hooks)
}

// hardenedEnvFrom is hardenedGitEnv with daemon as the daemon's environment. The
// light profile's GIT_ALLOW_PROTOCOL still comes from the process environment
// (lightAllowProtocol), not from daemon.
func hardenedEnvFrom(daemon []string, heavy bool, pin, hooks []string) []string {
	return hardenedEnvWith(daemon, withSSHOff(profileEnv(heavy), true), pin, hooks)
}

// hardenedEnvWith is hardenedEnvFrom with the profile part given by the caller.
func hardenedEnvWith(daemon, profile, pin, hooks []string) []string {
	base := dropConfigOverrides(withoutDaemonSSH(daemonPartFor(daemon, pin), profile))
	// A refused count gives 0 here.
	count, _ := inheritedConfigProblem(base)
	env := append(withoutConfigCountSet(base), profile...)
	env = append(env, pin...)
	return append(env, configPinEnv(base, count, hooks)...)
}

// branchStepEnv is the environment of the calls of the branch step (worktreebranch.go).
// After the daemon's own part come the light profile (profileEnv) without its
// GIT_ALLOW_PROTOCOL entry, pin, the count, the inherited pairs and the hook pins of
// hooks. Then come GIT_NO_LAZY_FETCH=1, GIT_ALLOW_PROTOCOL=denied_by_claude_ssh and
// GIT_ASKPASS=. 89cb6289 has that order on Linux, macOS and Windows (measured). sshOff
// adds GIT_SSH_COMMAND=false at the end (withSSHOff, gitUse.sshOff).
func branchStepEnv(pin, hooks []string, sshOff bool) []string {
	var profile []string
	for _, kv := range profileEnv(false) {
		if !strings.HasPrefix(kv, "GIT_ALLOW_PROTOCOL=") {
			profile = append(profile, kv)
		}
	}
	tail := withSSHOff([]string{"GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=denied_by_claude_ssh", "GIT_ASKPASS="}, sshOff)
	return append(hardenedEnvWith(withoutDaemonSSH(gitChildEnv(), tail), profile, pin, hooks), tail...)
}

// hardenedProfileArgs puts the profile's `-c` overrides before the git subcommand.
// There is no `-C dir`: every hardened call selects its repository by its working
// directory, as f6010b97 does on Linux, macOS and Windows. The profile's placeholder
// core.excludesFile is filled in with the user's resolved global excludes
// (globalExcludesPath) — 7d193f89 runs every git op with the user's
// ~/.config/git/ignore in force, not /dev/null, so that e.g. git.status classifies a
// globally-ignored file as ignored. On a host with no global excludes the resolver
// returns the null device, leaving the old behaviour.
func hardenedProfileArgs(heavy bool, args ...string) []string {
	return profileArgsWithExcludes(heavy, globalExcludesPath(), args...)
}

// profileArgsWithExcludes is hardenedProfileArgs with the core.excludesFile value
// given by the caller.
func profileArgsWithExcludes(heavy bool, excludes string, args ...string) []string {
	profile := gitHardenLight
	if heavy {
		profile = gitHardenHeavy
	}
	full := make([]string, 0, 2*len(profile)+len(args))
	for _, c := range profile {
		if strings.HasPrefix(c, "core.excludesFile=") {
			c = "core.excludesFile=" + excludes
		}
		full = append(full, "-c", c)
	}
	return append(full, args...)
}

// hookPrecursor runs the configuration listing the reference issues before every
// hardened command (`git config -z --list`, with dir as its working directory) and
// returns it. u gives the profile and the folder variables of the request
// (gitUse): in the state shadow the listing reads the daemon's copy of the
// settings, as the call after it does. The call after it pins off the hook names the listing shows
// (configPinEnv). heavy is the profile of the call that follows. A failure of this
// listing does not refuse the call, unless its time limit stopped it. See
// listingRun.hooks.
//
// The user's global excludes are resolved first. f6010b97 reads them before its
// first listing, measured on Linux and Windows.
func hookPrecursor(ctx context.Context, u gitUse, dir string, heavy bool) listingRun {
	globalExcludesPath()
	u.recheck(dir)
	return runListing(ctx, dir, "", u.precursorEnv(heavy, u.pin(dir)))
}

// hardenedGitCmd builds a hardened git command in dir. When pre is nil the config
// precursor runs first, and the call pins the hooks of that listing. pre is the
// listing of hostileConfigRefusal for the first call after it: that check is the
// listing f6010b97 runs before that call, so the call gets no second one. Measured on
// Linux, macOS and Windows.
//
// A call whose own listing runs here starts a git command, so it takes the form
// of the off switch at this moment (gitUse.atCommand).
func hardenedGitCmd(ctx context.Context, u gitUse, dir string, heavy bool, pre *configListing, args ...string) *exec.Cmd {
	var hooks []string
	if pre == nil {
		u.live.perCallGate()
		u = u.atCommand()
		hooks = hookPrecursor(ctx, u, dir, heavy).hooks()
	} else {
		if u.live != nil {
			u.live.ran.Store(true)
		}
		hooks = pre.hooks
	}
	cmd := gitCommandContext(ctx, withFront(u.front(dir), hardenedProfileArgs(heavy, args...))...)
	cmd.Dir = dir
	// The listing before the call was its build, so a folder of the copy that
	// went since then is not made again here. A gone record refuses the start
	// (holdRepoCopy). A folder removed from the disk with its record kept starts
	// git, which fails with its own error. On 5fd08069 no folder of a request
	// with a normal reply went between a listing and the call after it
	// (measured on Linux). On 87375cc7 a folder removed from the disk there
	// fails that call when it needs the repository (measured on macOS, three
	// runs).
	u.noRenew = true
	cmd.Env = u.hardenedGitEnv(heavy, u.pin(dir), hooks)
	return cmd
}

// hardenedGitContext runs a git subcommand under the hardening profile and
// environment, with the config precursor first. It returns stdout only.
func hardenedGitContext(ctx context.Context, u gitUse, dir string, heavy bool, args ...string) (string, bool) {
	return hardenedGitAnswer(ctx, u, dir, heavy, nil, args...)
}

// hardenedGitAnswer runs one hardened call and returns its stdout and whether it
// exited 0. Each caller parses the answer into a value or reads only the exit,
// and no caller puts the text in an error. stderr is not part of the answer.
// With a loader line on stderr, 5fd08069 answers "branch":"main" in git.info and
// creates the worktree (measured on Linux).
func hardenedGitAnswer(ctx context.Context, u gitUse, dir string, heavy bool, pre *configListing, args ...string) (string, bool) {
	out, err := gitOutput(ctx, hardenedGitCmd(ctx, u, dir, heavy, pre, args...))
	return strings.TrimRight(string(out), "\n"), err == nil
}

// hardenedGitFirst is gitUnderLimits for the first call after hostileConfigRefusal on
// the same dir. It runs no config precursor, because that check was its precursor,
// and it pins the hooks of that check's listing l.
func hardenedGitFirst(u gitUse, dir string, heavy bool, l configListing, args ...string) (string, bool) {
	return hardenedGitAnswer(u.stop.context(), u, dir, heavy, &l, args...)
}

// gitDirWorkTreeToplevel runs `git --git-dir=<gitDir> config -z --list`, then the heavy
// `git -c … --git-dir=<gitDir> --work-tree=<workTree> rev-parse --show-toplevel`. Both
// run in gitDir and carry pin. It returns the answer of the second call. 89cb6289
// runs this pair in git.info on Windows (measured) and in git.worktree_create after a
// mismatched admin record (measured on macOS).
//
// 5fd08069 sends the six heavy variables on both calls and the 28 items on the
// rev-parse call. With "shadowDirOff":true, a measurement shows it in git.status
// and in git.worktree_create (measured on Linux). A measurement shows it in the
// same two methods (measured on macOS). A measurement shows it in those two and in
// git.info (measured on Windows). A measurement has no such member and shows it in
// create (measured on macOS and Windows). A measurement shows it in
// git.worktree_remove, with "shadowDirOff":true (measured on Linux, macOS and
// Windows). 89cb6289 sends the light profile there.
//
// front are the `-c` items that come before the 28 items of the second call
// (gitUse.gitDirFront), or nil. s holds the time limits of the request, or is nil.
// sshOff is gitUse.sshOff of the request.
func gitDirWorkTreeToplevel(s *gitStop, sshOff bool, gitDir, workTree string, pin, front []string) (string, error) {
	return gitDirWorkTreeToplevelIn(s.context(), sshOff, gitDir, workTree, pin, front)
}

// gitDirWorkTreeToplevelIn is gitDirWorkTreeToplevel under ctx, the context of
// the request.
func gitDirWorkTreeToplevelIn(ctx context.Context, sshOff bool, gitDir, workTree string, pin, front []string) (string, error) {
	globalExcludesPath()
	profile := withSSHOff(profileEnv(true), sshOff)
	hooks := runListing(ctx, gitDir, gitDir, precursorEnvWith(profile, pin)).hooks()
	cmd := gitCommandContext(ctx, withFront(front, hardenedProfileArgs(true,
		"--git-dir="+gitDir, "--work-tree="+workTree, "rev-parse", "--show-toplevel"))...)
	cmd.Dir = gitDir
	cmd.Env = hardenedEnvWith(gitChildEnv(), profile, pin, hooks)
	out, err := gitOutput(ctx, cmd)
	return strings.TrimRight(string(out), "\r\n"), err
}

// gitUnderLimits is hardenedGitContext under the time limits of the request.
func gitUnderLimits(u gitUse, dir string, heavy bool, args ...string) (string, bool) {
	return hardenedGitContext(u.stop.context(), u, dir, heavy, args...)
}

// statusGitDirTempPrefix and checkoutIndexTempPrefix start the names of the
// temporary git dir of git.status and the temporary index directory of the
// git.worktree_create checkout. The status prefix has the length of the prefix
// in the f6010b97 argv and env, measured on Linux, macOS and Windows: 18 bytes.
// os.MkdirTemp adds a random decimal suffix, as f6010b97 does.
//
// The index prefix is the one of 4c111e86 (measured on Linux and macOS). Its
// folder has mode 0700. It is also in the GIT_INDEX_FILE
// of each read-tree there. c9125eb8 and 89cb6289 name it claude-ssh-index-<n>. The
// constant is the same on Windows, where 4c111e86 is not measured.
// The prefix of git.status is the one of 5fd08069 with "shadowDirOff":true
// (measured on Linux). In the state shadow both folders are in the folder of
// the daemon, with other names (gitUse.requestDir).
const (
	statusGitDirTempPrefix  = "claude-ssh-gitdir-"
	checkoutIndexTempPrefix = "claude-ssh-checkout-"
)

// worktreeCreateDrainCap bounds the post-exit pipe drain of git.worktree_create's
// read-tree checkout. Measured against 4534d86: when the checkout exits 0 and leaves a
// descendant (a smudge/hook filter, or something it backgrounds) holding one of the
// daemon's output pipes, the reference caps the drain at a FIXED ~5.0s from the checkout git's
// OWN exit — independent of the caller timeoutMs (measured 5.004 / 5.007 / 5.009s) —
// then answers (so the reply arrives at ~5s, not at the descendant's
// lifetime), and only then gates the reply on timeoutMs (measured against 4534d86).
//
// This is the drain-cap grace period of exec.Cmd.WaitDelay, whose timer for a
// pipe-drain overrun starts when the process itself exits — so the cap is measured
// from git-exit, matching the reference. (var, not const, so tests can shrink it.)
var worktreeCreateDrainCap = 5 * time.Second

// reapCheckoutGroup is the group kill of a read-tree call that the deadline stops
// (hardenedGitCheckout), whose drain overran its cap after an exit 0
// (runCheckoutPipes), that failed by itself on Linux (runCheckoutPipes), or that
// the watch of the private LFS store stops (lfsroom.go). A test replaces it.
var reapCheckoutGroup = sysproc.ReapProcessGroup

// checkoutStop is the state that the deadline stop of a read-tree call
// (deadlineStop) shares with runCheckoutPipes. gate closes after the exit of git
// and before its reap.
type checkoutStop struct {
	gate       sysproc.LeaderGate
	mu         sync.Mutex
	cancelled  bool
	drainFirst bool
}

func newCheckoutStop() *checkoutStop {
	return &checkoutStop{}
}

// begin marks the stop. It reports false when the drain runs before the reap:
// the stop then comes after the exit of git and does nothing.
func (s *checkoutStop) begin() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.drainFirst {
		return false
	}
	s.cancelled = true
	return true
}

// holdForDrain lets the drain run before the reap of git. It reports false
// when the stop ran first: then the wait comes first, as before.
func (s *checkoutStop) holdForDrain() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancelled {
		return false
	}
	s.drainFirst = true
	return true
}

// stopped reports that the stop ran.
func (s *checkoutStop) stopped() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cancelled
}

// deadlineStop is the cmd.Cancel of a read-tree call with a deadline. It marks
// the stop, sends the group kill through the gate of s, and kills git through
// its handle. The handle of a reaped git sends nothing. runCheckoutPipes closes
// the gate after the exit of git and before the wait (sysproc.AwaitExitStatus),
// as the LFS stop ends its watch. On Windows the gate closes right after the start, and
// the group kill is a no-op there. If the wait for the exit fails, for example
// on a kqueue that cannot be made on macOS, the gate stays open while git
// surely runs (sysproc.SurelyRuns).
//
// A stop during a drain that runs before the reap (holdForDrain) marks nothing
// and sends nothing. It returns os.ErrProcessDone. The wait of exec.Cmd then
// gets no error from the stop, as when the stop came after the reap.
func deadlineStop(cmd *exec.Cmd, s *checkoutStop) func() error {
	return func() error {
		if !s.begin() {
			return os.ErrProcessDone
		}
		s.gate.Do(func() { reapCheckoutGroup(cmd.Process) })
		_ = cmd.Process.Kill()
		return nil
	}
}

// hardenedGitCheckout runs the read-tree checkout of git.worktree_create under the
// hardening profile, in its OWN process group, with the post-exit output-pipe drain
// capped at worktreeCreateDrainCap when a deadline is armed. It is the only git exec
// path that caps the drain and reaps the process group, because it is the only path
// measured to need it: the read-tree checkout can run a smudge/hook filter that
// backgrounds a descendant which inherits the daemon's output pipes and outlives git.
//
// The call has the shape measured against f6010b97 and 90fca6e6 on Windows. Its
// working directory is the new worktree (leaf), it passes no -C, and its --git-dir is
// gitDir, the git dir of baseRepo. The index goes to indexFile through GIT_INDEX_FILE.
// The config precursor runs the same way: `--git-dir=<gitDir> config -z --list` with
// the leaf as its working directory, and the light precursorEnv. pin is the
// GIT_COMMON_DIR pin of baseRepo (commonDirPinEnv), or nil. Both calls carry it. args
// carries the -c pins and options after the hardening profile, and the read-tree
// subcommand itself. rule is the filter rule (gitfilter.go), or nil. For a create with
// a settings copy its plan comes from the output of the config precursor
// (filterRule.planFor). With no copy the scoped listing comes first
// (filterRule.scopedPlan), and a refusal of the plan comes right after the precursor
// (claustrum's own, not measured). The -c pairs come before the profile, as on
// 5fd08069 (measured on Linux and Windows).
//
// In the state shadow (u) the call differs in three points, as on 5fd08069
// without "shadowDirOff". The rows are measured on Linux, macOS and
// Windows.
//
//   - A second listing runs before the read-tree call. It has the argv of
//     the first one, and the variables of the read-tree call: the hook pins,
//     GIT_INDEX_FILE and LANGUAGE=C, and no added LC_ALL. claustrum reads its
//     output to the end and keeps none of it. A failure of it refuses the create (ownConfigListing). Then
//     come the cap of the filter rule (tooManyFiltersText) and the other
//     refusals of the plan. 5fd08069 has that order (measured on Linux). The
//     config read of the ssh door comes before this listing, and the listing
//     carries the five entries of the door too (c9125eb8, measured on Linux and
//     macOS, doorReadBeforeListing). On Windows 87375cc7 shows the mark,
//     GIT_SSH_COMMAND and GIT_SSH_VARIANT there (measured on Windows). The
//     other two entries on Windows are claustrum's own, not measured.
//   - The read-tree call has the item lfs.storage=<git directory>/lfs (Linux
//     and macOS: `<checkout folder>/lfs`) before the list of the profile. The
//     pairs of the filter rule come before that item (measured on Linux). For
//     a baseRepo that is a linked worktree the value is not measured:
//     claustrum names the git directory of the repository. A user
//     config that sets lfs.storage removes the item (measured on Linux, macOS
//     and Windows). On Linux and macOS the item names lfs.path, the store
//     `<checkout folder>/lfs` (measured on 4c111e86). The seed into it runs
//     right before the item (storeInCheckout, lfsstore.go). The moment of the
//     seed is claustrum's own, not measured.
//   - The read-tree call has LANGUAGE=C, and then the five entries of the
//     ssh door (sshDoorEnv, measured on Linux).
//
// Both calls keep the four values of the light profile in that state.
//
// It returns:
//   - stderr: stderr only, untrimmed. The failure frames quote it (worktreeGitText).
//     stdout goes to its own pipe, which the drain cap also covers unless
//     runCheckoutPipes skips it, and is not kept.
//   - drained: git EXITED 0 but a descendant held a pipe past the drain cap. Go
//     surfaces this as exec.ErrWaitDelay. The caller routes it to the timeoutMs
//     verdict (success if timeoutMs exceeded the drain, else timeout + rollback with
//     the "after the checkout finished" message) — NEVER to worktree_add_failed and
//     NEVER to "during the checkout". One case is apart: on Linux and macOS, an
//     index install that fails after a drain overrun answers worktree_add_failed
//     (runWorktreeCheckout, claustrum's choice, not measured);
//   - err: the underlying exec error — git's own "signal: killed" *ExitError when the
//     deadline killed a still-running git, exec.ErrWaitDelay on a drain overrun, or a
//     non-zero *ExitError otherwise, wrapped in checkoutFailedAlone when it failed by
//     itself before a deadline. nil when git exited 0.
//
// With no timeoutMs the drain ends gitDrainWait after git exited, and the
// descendant gets no signal. On 5fd08069 the reply comes 2.0 s after the
// read-tree call exited, and a child that holds its stderr runs on (measured on
// Linux). On Linux a git that failed by itself is apart: its group gets one
// kill (runCheckoutPipes). The read-tree call itself has no time limit
// (measured on Linux and macOS).
//
// No call runs after a stopped call of the request (gitRun). The first listing
// runs under the context of the request, not under ctx: the timeoutMs of the
// caller does not end it. On 5fd08069 a listing held for 10 s with a timeoutMs of
// 3000 runs to its end, and then the timeout frame comes (measured on Linux).
// checkoutListedSwap is gitUse.listedSwap. It is a variable so that a test on
// every system can drive the two answers of the Windows test.
var checkoutListedSwap = gitUse.listedSwap

func hardenedGitCheckout(ctx context.Context, u gitUse, leaf, gitDir, indexFile string, lfs privateStore, pin []string, rule *filterRule, args ...string) (stderr string, drained bool, err error) {
	if err := u.stop.halted(); err != nil {
		return "", false, err
	}
	if rule != nil && !rule.shadow {
		rule.scopedPlan(ctx, leaf, gitDir, pin)
	}
	pre := runListing(u.stop.context(), leaf, gitDir, precursorEnv(false, pin))
	// A listing that its limit stopped fails the checkout with the hooks
	// refusal, and the rollback of a failed checkout runs (measured on
	// Linux).
	if err := u.stop.halted(); err != nil {
		return "", false, err
	}
	// With a settings copy a listing that fails refuses the checkout, after one
	// `git version` (cannotRunText). No second listing
	// and no read-tree call follow, and the rollback of a failed checkout runs.
	// 5fd08069 answers so (measured on Linux and macOS). If that `git version`
	// fails too, its text replaces the hooks refusal (measured on Linux).
	// Without a copy the checkout goes on as before (not measured).
	//
	// A listing whose repository folder went refuses with its own text, and
	// no `git version` runs (from the code, not measured).
	if u.shadow() && copyGone(pre.err) {
		return "", false, checkoutRefusal(pre.err.Error())
	}
	if u.shadow() && pre.err != nil {
		if whole := cannotRunText(); whole != "" {
			return "", false, checkoutRefusal(whole)
		}
		return "", false, checkoutRefusal(hooksRefusalPrefix + pre.detail())
	}
	// On Windows the path of the git directory must still name the held folder
	// after the first listing (errGitDirChanged). A regular file at the path
	// goes on to the second listing (gitUse.listedSwap).
	fileSwap, changed := checkoutListedSwap(u)
	if changed {
		return "", false, errGitDirChanged
	}
	var filters filterPlan
	var room *lfsRoomWatch
	if rule != nil {
		if rule.shadow {
			rule.planFor(pre.out)
		}
		filters = rule.plan
		if !rule.shadow && filters.refusal != "" {
			return "", false, checkoutRefusal(filters.refusal)
		}
	}
	hooks := pre.hooks()
	env := append(hardenedGitEnv(false, pin, hooks), "GIT_INDEX_FILE="+indexFile)
	list := slices.Clone(filters.args)
	if u.shadow() {
		// The two additions of the read-tree call (the comment above).
		env = append(env, "LANGUAGE=C")
		// The config read of the ssh door (gitsshdoor.go), and the door in the
		// env of the read-tree call. The read comes before the second listing,
		// and that listing gets the door too (c9125eb8 and b3081b51, measured
		// on Linux and macOS, and 87375cc7 on Windows).
		readDoor := func() error {
			door, text := readSSHDoorSettings(u, leaf, gitDir, env)
			if err := u.stop.halted(); err != nil {
				return err
			}
			if text != "" {
				return checkoutRefusal(text)
			}
			env = sshDoorEnv(env, door)
			return nil
		}
		// On Windows a read that git refused still runs the second listing,
		// and a refusal of that listing comes first. 87375cc7 does so after a
		// `.git` file to a missing folder took the place of the git directory
		// (measured on Windows). A stopped read stops at once.
		var doorRefusal error
		if doorReadBeforeListing {
			if err := readDoor(); err != nil {
				if !doorRefusalAfterListing || u.stop.halted() != nil {
					return "", false, err
				}
				doorRefusal = err
			}
		}
		if text := ownConfigListing(leaf, gitDir, env); text != "" {
			return "", false, checkoutRefusal(text)
		}
		if doorRefusal != nil {
			return "", false, doorRefusal
		}
		if fileSwap {
			return "", false, errGitDirChanged
		}
		if filters.tooManyFilters {
			return "", false, checkoutRefusal(tooManyFiltersText)
		}
		if filters.refusal != "" {
			return "", false, checkoutRefusal(filters.refusal)
		}
		if !filters.userLfsStorage {
			storage := filepath.Join(u.gitDir, "lfs")
			if lfs.path != "" {
				storage = lfs.path
				// The stop of a download that leaves under a tenth of the free
				// space at the start (lfsroom.go).
				room = newLFSRoomWatch(filepath.Dir(lfs.path), lfs.path)
				short, copied, damaged := lfs.seed()
				if damaged != nil {
					// The file of a stopped or failed copy of the seed could
					// not be removed (seedObjects). 4c111e86 logs it and answers seedDamagedText
					// (measured on Linux). Claustrum's own, not measured: no
					// read-tree call runs.
					logging.Warnf("[GitHandler] git.worktree_create: a file the helper put in the checkout's private Git LFS folder"+
						" was replaced or damaged and could not be removed: %v", damaged)
					return "", false, checkoutRefusal(seedDamagedText(u.folder))
				}
				if rule != nil {
					rule.store = &storeUse{runDir: lfs.runDir, path: lfs.path, short: short, copied: copied}
				}
			}
			list = append(list, "-c", "lfs.storage="+storage)
		}
		// The items of the `config.worktree` file come after that item and
		// before the list of the profile (gitUse.checkoutFront).
		list = append(list, u.checkoutFront(gitDir)...)
		// doorReadBeforeListing is true on every system. This branch runs only
		// when the const is edited to false as a mutation (gitsshdoor_checkout_test.go).
		if !doorReadBeforeListing {
			if err := readDoor(); err != nil {
				return "", false, err
			}
		}
	}
	cmd := gitCommandContext(ctx, append(list, hardenedProfileArgs(false, args...)...)...)
	cmd.Dir = leaf
	cmd.Env = withShellPathGitFolder(env, cmd.Path)
	// Own process group so the teardown below can SIGKILL the whole group and reap a
	// descendant the checkout left holding the pipe.
	cmd.SysProcAttr = sysproc.NewSysProcAttr()
	_, deadlined := ctx.Deadline()
	var stop *checkoutStop
	if !deadlined {
		cmd.WaitDelay = gitDrainWait
	} else {
		// Cap the drain from git's OWN exit (WaitDelay's pipe-drain timer starts at
		// process exit), reproducing the reference's fixed post-exit cap.
		cmd.WaitDelay = worktreeCreateDrainCap
		// When the deadline fires, kill git immediately and, on Unix, tear down its whole
		// process group while git is not reaped (sysproc.LeaderGate), so a descendant is reaped too. cmd.Process.Kill() is what makes the
		// interrupt land on every OS: sysproc.ReapProcessGroup is a no-op on Windows, so without the
		// direct kill a Windows deadline would leave git running until the WaitDelay fallback
		// and answer the caller ~worktreeCreateDrainCap late. WaitDelay still bounds any
		// post-kill pipe drain. Returning nil marks the interrupt as successful; Wait still
		// prefers git's own "signal: killed" *ExitError, so the wire suffix is unchanged.
		stop = newCheckoutStop()
		cmd.Cancel = deadlineStop(cmd, stop)
	}
	var errBuf bytes.Buffer
	failedAlone := func(werr error) bool {
		var exitErr *exec.ExitError
		return failedCheckoutSkipsStdoutDrain && deadlined && !stop.stopped() && errors.As(werr, &exitErr)
	}
	// After the deadline stop, Windows skips the stdout drain too
	// (stoppedCheckoutSkipsStdoutDrain).
	skipOut := func(werr error) bool {
		return failedAlone(werr) || (stoppedCheckoutSkipsStdoutDrain && deadlined && stop.stopped())
	}
	// The keep while the read-tree call runs (keepTicker). Its ticks and the
	// keep that runs stop when runCheckoutPipes sees the exit of git, before
	// the drain (keepTicker.halt). It ends at the return, also after a panic,
	// so before the keep after the checkout. The wait for a keep of a tick
	// that runs then counts in lfs.tickWait.
	var keeper *keepTicker
	if room != nil {
		keeper = startKeepTicker(u, lfs.path)
	}
	endKeeper := func() {
		start := time.Now()
		keeper.end()
		if keeper != nil && lfs.tickWait != nil {
			*lfs.tickWait = time.Since(start)
		}
	}
	defer endKeeper()
	err = runHeld(cmd, func() error {
		return runCheckoutPipes(cmd, &errBuf, skipOut, room, stop, keeper.halt)
	})
	if failedAlone(err) {
		err = checkoutFailedAlone{err}
	}
	if room != nil && room.fired && err != nil {
		err = &lfsRoomStop{err: err, free: room.free}
	}
	// After an exit 0 with a deadline, runCheckoutPipes sends the group kill of a
	// drain overrun before the reap of git.
	drained = errors.Is(err, exec.ErrWaitDelay)
	return errBuf.String(), drained, err
}

// runCheckoutPipes runs the read-tree call with two output pipes of its own, so
// that Wait returns when git exits. stdout is read and dropped. stderr goes to
// errBuf. After the exit each pipe drains for at most cmd.WaitDelay, as
// exec.Cmd.WaitDelay does. An overrun after an exit 0 gives exec.ErrWaitDelay.
//
// If skipOut answers true for the error of Wait, the stdout pipe gets no drain.
// On Linux and macOS that is the case of a read-tree call with a timeoutMs that
// failed by itself. A failed smudge filter was measured there. With a child that
// holds only its stdout for 6 s, be1c1ca5 and b3081b51 answer the failure of git
// at once. They wait neither to the cap nor to the deadline. Other failures are
// claustrum's own, not measured. A child that holds stderr alone delays the reply
// until stderr closes or the cap ends (claustrum's own, not measured). With a child that
// holds both pipes past the deadline, the reply is still the failure of git
// (checkoutFailedAlone, b3081b51, measured on Linux and macOS). Also not measured: a
// failure with no timeoutMs (both pipes keep gitDrainWait), and Windows (it keeps
// the drain, failedCheckoutSkipsStdoutDrain). On Windows skipOut also answers
// true after the deadline stop (stoppedCheckoutSkipsStdoutDrain).
//
// On Linux a git that failed by itself gets one SIGKILL to its group after its
// exit. A member of the group that still runs dies. 4c111e86 sends it after a Git
// LFS download error or a failed smudge filter, also with a timeoutMs (measured on
// Linux). Other failures are claustrum's own, not measured. 4c111e86 sends it after git exits,
// claustrum before the reap, so the number of the group cannot be in use by
// another group. It sends it before the drain. It sends no own kill after a kill
// of the LFS watch or a deadline stop. macOS sends none (failedCheckoutKillsGroup).
//
// room is the watch of the private LFS store (lfsroom.go), or nil. It starts
// after a good start of git. It ends after git exited and before the wait for
// git reaps it (sysproc.AwaitExitStatus).
//
// stop is the state of the deadline stop (deadlineStop), or nil. Its gate
// closes at the same point as the watch ends, after the exit of git and before
// its reap.
//
// exited runs once the exit of git is seen, and at the latest before the
// drain. It stops the keep of the ticks (keepTicker.halt), so no keep of a
// tick runs on through a drain that a filter child holds open. nil runs
// nothing.
//
// With a stop, a git that exited 0 stays unreaped through the drain
// (sysproc.AwaitExitStatus gives the status before the wait). A drain that
// overruns its cap then sends one SIGKILL to the group of git, and the wait
// reaps git after it. A stop that ran first, a failed exit
// and a wait with no status keep the old order: the wait, then the drain. That
// order sends no kill after an overrun (claustrum's own, from the code). On
// Windows the wait has no status, and the group kill is a no-op there.
func runCheckoutPipes(cmd *exec.Cmd, errBuf *bytes.Buffer, skipOut func(error) bool, room *lfsRoomWatch, stop *checkoutStop, exited func()) error {
	if exited == nil {
		exited = func() {}
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		return err
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		_ = outR.Close()
		_ = outW.Close()
		return err
	}
	cmd.Stdout, cmd.Stderr = outW, errW
	startErr := cmd.Start()
	_ = outW.Close()
	_ = errW.Close()
	if startErr != nil {
		_ = outR.Close()
		_ = errR.Close()
		return startErr
	}
	if room != nil {
		room.start(cmd.Process)
	}
	outDone, errDone := make(chan struct{}), make(chan struct{})
	go func() { _, _ = io.Copy(io.Discard, outR); close(outDone) }()
	go func() { _, _ = io.Copy(errBuf, errR); close(errDone) }()
	seen, clean := true, false
	if room != nil || stop != nil || failedCheckoutKillsGroup {
		// The watch ends and the gate closes after the exit of git and before
		// its reap, so their group kills reach only a group that this call
		// still holds.
		seen, clean = leaderExitWait(cmd.Process.Pid)
		if seen {
			exited()
		}
	}
	if room != nil {
		room.end()
	}
	drainFirst := false
	if stop != nil {
		// A step that did not see the exit leaves the gate open while git
		// surely runs, so a deadline still sends its group kill.
		stop.gate.CloseAfterExit(cmd.Process, seen)
		drainFirst = clean && stop.holdForDrain()
	}
	if failedCheckoutKillsGroup && seen && !clean && !groupKillSent(room, stop) {
		// git failed by itself. Its exit is seen and it is not reaped, so the
		// group still has its number, and the kill reaches only the members
		// of this group.
		reapCheckoutGroup(cmd.Process)
	}
	var werr error
	if !drainFirst {
		werr = cmd.Wait()
		checkoutWaited(cmd)
	}
	// git has exited, or its exit was seen: the drain starts here.
	exited()
	limit := time.NewTimer(cmd.WaitDelay)
	defer limit.Stop()
	overrun := false
	waitFor := func(done <-chan struct{}) {
		if overrun {
			return
		}
		select {
		case <-done:
		case <-limit.C:
			overrun = true
		}
	}
	waitFor(errDone)
	if !skipOut(werr) {
		waitFor(outDone)
	}
	// Closing the read ends ends both copies, as exec.Cmd.WaitDelay does.
	_ = outR.Close()
	_ = errR.Close()
	<-outDone
	<-errDone
	if drainFirst {
		if overrun {
			// git exited 0 but a descendant held a pipe past the cap. Closing
			// the read ends killed nothing. git is not reaped yet, so the
			// group still has its number, and the kill reaches the descendants
			// in it.
			reapCheckoutGroup(cmd.Process)
		}
		werr = cmd.Wait()
		checkoutWaited(cmd)
	}
	if werr == nil && overrun {
		return exec.ErrWaitDelay
	}
	return werr
}

// groupKillSent reports that the watch of the private LFS store fired or that
// the deadline stop ran. Then the failed exit gets no own group kill. A stop
// that ran after the gate closed sent no group kill either, so that git gets
// none (claustrum's own, from the code).
func groupKillSent(room *lfsRoomWatch, stop *checkoutStop) bool {
	return (room != nil && room.fired) || (stop != nil && stop.stopped())
}

// checkoutWaited runs right after the wait for the read-tree call cmd. A test
// sets it to learn that git exited, or to run cmd.Cancel late.
var checkoutWaited = func(*exec.Cmd) {}

// leaderExitWait is the wait for the exit of the read-tree call
// (sysproc.AwaitExitStatus). The watch of the private LFS store ends after it,
// the gate of the deadline stop closes after it, and its status decides that
// the drain comes before the reap. On Linux its status also decides the group
// kill of a failed git. A wait that does not see the exit sends no such kill
// (claustrum's own). A test replaces it to see a wait that fails.
// On a system other than Linux and macOS it returns at once with no status.
// Windows makes no private LFS store (storeInCheckout), so no watch runs there.
// A wait that does not see the exit ends the watch before the exit, and the
// watch then sends no kill (claustrum's own, not measured).
var leaderExitWait = sysproc.AwaitExitStatus

// failedKeepForm is the form of the keep after the failed read-tree call err
// with the context ctx of the caller. A deadline of timeoutMs gives the copy
// form, as the deadline arm of the reply reads it (4c111e86, measured on
// Linux). Every other failure gives the hard link on Linux (claustrum's own,
// not measured), and the copy form on macOS (keepFailedByCopy).
func failedKeepForm(ctx context.Context, err error) keepForm {
	if keepFailedByCopy || (callerTimeoutFired(ctx) && !errors.As(err, new(checkoutFailedAlone))) {
		return keepAfterDeadline
	}
	return keepAfterFailure
}

// checkoutFailedAlone is the error of a read-tree call with a timeoutMs that
// failed by itself before the deadline (runCheckoutPipes). The create answers
// it as a failed checkout, also when the deadline expires during the drain.
type checkoutFailedAlone struct{ err error }

func (e checkoutFailedAlone) Error() string { return e.err.Error() }

func (e checkoutFailedAlone) Unwrap() error { return e.err }

// checkoutRefusal is a refusal of the checkout before the read-tree call. Its
// text follows `git worktree add failed (checkout): ` in the frame, and the
// rollback is that of a failed checkout.
type checkoutRefusal string

func (r checkoutRefusal) Error() string { return string(r) }

// ownConfigBound ends the second listing of the checkout. On 5fd08069 a listing
// held for 31 s ended at about 30 s, and one held for 29 s passed. That is
// measured on Linux and macOS. On Windows three measured cases are equal on
// both builds. It is a variable so that a test can shrink it.
var ownConfigBound = 30 * time.Second

// ownConfigStopText is the cause of a second listing that ownConfigBound ended
// (measured on Linux and macOS).
const ownConfigStopText = "git took too long: Claude stopped git config after 30 seconds; try again"

// ownConfigListing runs the second listing of the checkout under ownConfigBound
// and returns the refusal text of a listing that failed, or "". A listing that
// exits non-zero gives its exec error as the cause, for example `exit status 1`
// (measured on Linux, macOS and Windows). The stderr of git is not in the
// cause. That and the other kinds of failure are claustrum's own.
//
// The `timeoutMs` of the caller does not end the listing. With `timeoutMs`
// 2000 and a listing held 5 s, 5fd08069 sends no signal, the listing ends by
// itself, and then the cap or the timeout arm answers (measured on Linux). A
// listing that fails after the deadline of the caller gives this text too (not
// measured).
//
// The listing holds the repository folder of the copy (runHeld). A listing
// whose folder went gives its own text alone (from the code, not measured).
//
// The daemon reads the output of the listing to its end, so the read-tree call
// starts only when the pipe closes. A child that holds it gets no signal
// (measured on Linux). git is reaped at the end of that pipe (runToEOF). Both
// builds match (measured on Linux).
//
// ownConfigBound ends only a git that still runs. A git that exited before it
// counts by its exit status, however long a child holds stdout after it.
// 5fd08069 then runs the read-tree call and answers success (measured on
// Linux, 3 of 3 runs). A git that exits non-zero there gives its exit status,
// for example `exit status 1` (claustrum's own, not measured).
//
// A git that still runs at the bound gets the stop of stopThenKill: SIGTERM to
// its pid, and SIGKILL gitStopGrace later. 5fd08069 does so (measured on Linux, 3 of 3 runs) and
// (measured on macOS), with the end about 2 s after the SIGTERM. An strace shows the SIGKILL
// 2.002 s after the SIGTERM (measured on Linux). On Windows git ends at once (measured on
// Windows).
//
// The bound decides only the signals. The answer comes from how git ended. An
// exit 0 is a success, also after the SIGTERM (measured on Linux and macOS). A
// git that the signal ended gives ownConfigStopText. So does a git that exits
// 1 at the SIGTERM, on both builds (measured on Linux).
func ownConfigListing(leaf, gitDir string, env []string) string {
	cmd := gitCommand("--git-dir="+gitDir, "config", "-z", "--list")
	cmd.Dir = leaf
	cmd.Env = env
	cmd.Stdout = io.Discard
	var mu sync.Mutex
	done, stopped := false, false
	var bound, kill *time.Timer
	err := runHeld(cmd, func() error {
		return runToEOF(cmd, gitDrainWait, func() {
			bound = time.AfterFunc(ownConfigBound, func() {
				mu.Lock()
				defer mu.Unlock()
				if done || !gitStillRuns(cmd.Process) {
					return
				}
				var stopErr error
				kill, stopErr = stopThenKill(cmd.Process, &mu, &done)
				stopped = stopErr == nil
			})
		})
	})
	mu.Lock()
	done = true
	if bound != nil {
		bound.Stop()
	}
	if kill != nil {
		kill.Stop()
	}
	wasStopped := stopped
	mu.Unlock()
	cause := ""
	switch {
	case err == nil:
		return ""
	case copyGone(err):
		return err.Error()
	case wasStopped:
		cause = ownConfigStopText
	default:
		cause = err.Error()
	}
	return "Claude could not read your own git config on the remote machine (" + cause +
		"). Run git config --list there to see the problem."
}

// Two errors of the checkout of a create, for a git directory that is no
// longer the folder that the create holds. The Windows rows are of 5fd08069
// with a junction at `repo\.git` (measured with both forms of T, Windows, 3 of
// 3 runs). In both rows the leaf is gone at the reply, and the registration
// and the branch stay. claustrum answers both texts there (measured at points
// 10 and 12, Windows, 2 runs for each form).
//
//   - errGitDirChanged, on Windows: the junction was put there while the first
//     listing of the checkout ran (the call 11 of that build). No other call
//     follows. The text is `git worktree add failed (checkout): this
//     repository's git config cannot be used: …; and the undo could not finish
//     for <leaf>: the worktree registration and the branch remain; …`.
//   - errGitDirNotReal, on every system: the link was put there after the
//     read-tree call ended (the point 13 of that build). The registration gets
//     no index. The text is `git worktree add failed (checkout): ".git" is a
//     link or a file where Claude needs a real directory; …` with the same
//     undo text. With a symbolic link, 5fd08069 answers the same text and end
//     state and makes no git call after the read-tree call (measured on
//     Linux, 6 of 6 runs, and on
//     macOS, 11 of 11 runs).
//
// A regular file at `repo\.git` while the first listing runs does not give
// errGitDirChanged there. 5fd08069 then runs the second listing, which fails
// with exit 128. It answers the text of ownConfigListing with the undo text
// above (measured on Windows, 2 of 2 runs). A second listing that passes
// there gives errGitDirChanged, so no read-tree call runs (claustrum's own,
// not measured).
//
// A junction that is put there while the second listing runs gets no test:
// the read-tree call then runs and fails by itself (points 11 and 12). A
// second listing that fails there now gives the text of ownConfigListing (not
// measured).
// Linux and macOS are not measured at the first step and have no test there.
var (
	errGitDirChanged = errors.New("the git directory changed after the first listing of the checkout")
	errGitDirNotReal = errors.New("the git directory changed after the read-tree call")
)

// checkoutFolder is the working directory of the calls of the read-tree checkout. On
// Windows it is the resolved leaf of the checkpoint, so a junction that moves to a
// second repository right before a call that succeeds leaves that repository unchanged (87375cc7,
// measured on Windows). On Linux and macOS it stays the leaf as sent.
func checkoutFolder(leaf, resolved string) string {
	if stagedAddWindowsSteps && resolved != "" {
		return resolved
	}
	return leaf
}

// indexStepRefused reports whether the held git directory left its path before the
// index goes into its registration. A junction in baseRepo that moved to another
// folder is no refusal: 87375cc7 places the index in the held folder and then
// answers that the leaf no longer leads to its folder (measured on Windows).
func (u gitUse) indexStepRefused(step, repo string) bool {
	return u.swapped(step) && !u.accepted.behindMovedJunction(repo)
}

// runWorktreeCheckout is the read-tree checkout of git.worktree_create. It reads rev
// into a new index in a fresh temporary directory, fills leaf from it, and, when
// git exits 0, places that index in adminDir, the new worktree's registration
// (guardedInstallWorktreeIndex). The caller gets adminDir from createdRegistrationRefusal,
// or from absoluteAdminDir if rev-parse gave no answer. tested is the registration
// that the tests after the add accepted, or the zero value. The temporary directory is removed afterwards. stderr,
// drained and err are those of hardenedGitCheckout. The -c pins
// core.splitIndex=false and core.commitGraph=false follow the profile, as in the
// argv measured against f6010b97. workTree is the --work-tree value
// (checkoutWorkTree). The working directory is leaf (checkoutFolder). rule is the filter
// rule, or nil (hardenedGitCheckout).
//
// settle says whether the settle step runs (settleCheckout).
//
// installErr is the error of a placement that failed. The caller answers it as a
// failed checkout. On Windows it is nil unless the staging step moved the
// registration (installTestedWorktreeIndex).
//
// keepTook is the time of the keep after a checkout that exited 0, with the
// wait for the end of its ticks (keepWithinDeadline).
//
// repo is baseRepo, the folder of the calls of the seed (fillCheckoutStore).
// arrival is the start of the deadline of timeoutMs, the start of the bound
// of the seed too (seedContext).
func runWorktreeCheckout(ctx context.Context, u gitUse, leaf, workTree, gitDir, adminDir, repo string, tested testedRegistration, rev string, pin []string, rule *filterRule, settle bool, timeoutMs int, arrival time.Time) (stderr string, drained bool, keepTook time.Duration, err, installErr error) {
	idxDir, removeIdxDir, err := u.requestDir(checkoutDirPrefix, checkoutIndexTempPrefix)
	if err != nil {
		return "", false, 0, err, nil
	}
	// The remove runs once: a stop of the watch runs it before the reply too
	// (lfsRoomStop).
	removeIdxDir = sync.OnceFunc(removeIdxDir)
	// The index folder goes after the write of the reply of the create
	// (gitCall.runAtReply, rpc.Response.AfterWrite). 4c111e86 shows its
	// `.checkout-<n>` and its `claude-ssh-checkout-<n>` at the reply, and removes
	// each soon after it (measured on Linux). Two creates at once get two
	// such folders (measured). With no list of the request it goes at the end
	// of this step (claustrum's own).
	if u.atReply != nil {
		*u.atReply = append(*u.atReply, removeIdxDir)
	} else {
		defer removeIdxDir()
	}
	idx := filepath.Join(idxDir, "index")
	var lfs privateStore
	var tickWait time.Duration
	if storeInCheckout && u.shadow() && u.inFolder() {
		lfs.path, lfs.runDir = filepath.Join(idxDir, "lfs"), u.host.runDir
		u.keeps = &keepPass{}
		lfs.seed = func() (bool, time.Duration, error) {
			seedCtx, cancel := seedContext(ctx, timeoutMs, arrival)
			defer cancel()
			return fillCheckoutStore(seedCtx, u, repo, u.gitDir, rev, lfs.path)
		}
		lfs.tickWait = &tickWait
	}
	stderr, drained, err = hardenedGitCheckout(ctx, u, leaf, gitDir, idx, lfs, pin, rule,
		"-c", "core.splitIndex=false", "-c", "core.commitGraph=false",
		"--git-dir="+gitDir, "--work-tree="+workTree,
		"read-tree", "-u", "--reset", "--no-recurse-submodules", rev)
	readEnd := time.Now()
	keep := lfs.path != "" && (rule == nil || !rule.plan.userLfsStorage)
	// A stop of the watch runs no keep after the checkout. 4c111e86 frees the
	// space of the fetched files before the reply, also of a whole object
	// (measured on Linux).
	var room *lfsRoomStop
	if errors.As(err, &room) {
		room.fetched, room.runDir, room.removeStore = storeBytes(lfs.path), lfs.runDir, removeIdxDir
		keep = false
	}
	// After a failed or a stopped checkout the keep runs too (lfsstore.go).
	// 4c111e86 keeps a downloaded object after a deadline, and makes its shard
	// folders after a failed write of git (measured on Linux and macOS).
	// The reply reads what that keep left out (notKeptText).
	if err != nil && keep {
		left := returnDownloads(u, lfs.path, failedKeepForm(ctx, err))
		if rule != nil && rule.store != nil {
			rule.store.left = left
		}
	}
	if err == nil || drained {
		if u.indexStepRefused("index", repo) {
			return stderr, drained, 0, errGitDirNotReal, nil
		}
		// The settle step runs after a checkout that exited 0 in time, when
		// settle is set: in the state shadow (683cc6a9, Linux, macOS and
		// Windows), and with the member outside the state fallback-git
		// (c9125eb8 and b3081b51, measured on Linux, and 87375cc7 on Windows,
		// claustrum's own on macOS). In the state fallback-git without the
		// member it is set too (c9125eb8 and 4c111e86, measured on Linux,
		// claustrum's own on macOS and Windows). In the state fallback-git with the
		// member, and after a drain overrun, no call runs (claustrum's own, not
		// measured).
		if err == nil && settle {
			// The settle call names the private store as the read-tree call
			// named it (settleCheckout).
			storage := ""
			if keep {
				storage = lfs.path
			}
			settleCheckout(ctx, u, leaf, workTree, gitDir, idx, storage, pin, readEnd)
		}
		// The keep of the objects that git-lfs downloaded into the private
		// store (lfsstore.go). It runs after a checkout that exited 0, after the
		// settle step, and the reply waits for it. 4c111e86 starts its copy after
		// the settle call ends, and answers right after the copy ends or is cut
		// (measured on macOS). On Linux the object comes at the reply (measured),
		// and this order is claustrum's own, not measured. An object that the
		// settle call put into the private store is kept too (claustrum's own,
		// not measured).
		if err == nil && keep {
			start := time.Now()
			returnDownloads(u, lfs.path, keepAfterGood)
			// The wait for the end of the ticks counts as a time of the keep too.
			keepTook = tickWait + time.Since(start)
		}
		// The test of the held git directory runs again right before the
		// placement, so a swap during the settle step or the keep gets the same
		// answer (claustrum's own, not measured).
		if err == nil && settle && u.indexStepRefused("settled", repo) {
			return stderr, drained, keepTook, errGitDirNotReal, nil
		}
		if u.accepted != nil && tested.path == "" {
			// A create that holds its git directory, with no registration that
			// the tests after the add accepted (Windows): the index goes
			// through the held folder, and no error of that step is reported.
			u.accepted.installIndex(idx, adminDir)
		} else {
			installErr = guardedInstallWorktreeIndex(idx, adminDir, leaf, tested)
		}
	}
	return stderr, drained, keepTook, err, installErr
}

// guardedInstallWorktreeIndex is installWorktreeIndex behind a guard. The guard has
// two forms.
//
// With tested set, the tests after the add accepted the registration (Linux and macOS, when
// git answered `rev-parse --absolute-git-dir`), or the staging step moved it (Windows). The
// index then goes into that registration with no read of its gitdir record. 89cb6289 places
// the index too when the record is gone: in one measured case (on Linux and macOS) the
// record is removed after the read-tree: 89cb6289 answers success, and the registration
// holds the index. In another (measured on Linux and macOS) the record is removed and the
// registration gets mode 0500: 89cb6289 answers "openat w1/index: permission denied". One
// state places nothing: the folder at the path is no longer the folder that the tests
// accepted (replacedIn, D24). The placement tests that on the registrations folder that it
// opened (installTestedWorktreeIndex). The error text is claustrum's own, and the caller
// answers it as a failed checkout. No cell measured a replaced folder at the placement.
//
// With tested not set, the tests did not run. On Linux and macOS the
// index then goes into the registration adminDir only if its gitdir record can be read
// and names leaf (readAdminRecord). In every other state of a registration that
// can be reached, nothing is placed, and an index that is there keeps its bytes: a
// record that is missing, a FIFO or a folder, an empty or a relative record of
// another worktree, and the record of another path. The error text is claustrum's own (not measured). The path in it is
// adminDir, the registration folder. That is the path that the .git file of the
// leaf names, not the worktreePath of the request. On Windows no guard runs.
//
// The frame joins each text to the stderr of the checkout under the 512-byte rule
// (indexInstallText). After a long stderr the frame holds a part of the text, or
// none of it.
//
// One state is apart in both forms: a registration folder whose stat fails. No index of it can be
// reached then, and the placement runs and fails by itself. Its error is the measured
// text of a registration that is gone or of a registrations directory without the search
// permission (measured on macOS). With tested set, that directory gives the examine text
// of b3081b51 instead (registrationsExamineError, measured on macOS).
func guardedInstallWorktreeIndex(idx, adminDir, leaf string, tested testedRegistration) error {
	if tested.path != "" {
		return installTestedWorktreeIndex(idx, tested)
	}
	if adminRecordChecked {
		if _, err := os.Stat(adminDir); err == nil && readAdminRecord(adminDir, leaf) != recordNamesLeaf {
			return errors.New("the registration " + adminDir + " has no gitdir record that names this worktree")
		}
	}
	return installWorktreeIndex(idx, adminDir)
}

// indexInstallText is the text after "git worktree add failed (checkout): " when
// the placement of the index failed. The stderr of the checkout and the error are
// joined with nothing between them, and the rule of worktreeGitText then applies to
// the joined text. Measured against 89cb6289 on Linux:
//
//   - A stderr that ends with one newline gives one space before the error
//     (measured). With no final newline there is no space (measured), and with
//     two there are two.
//   - With no stderr, the text is the error alone
//     (measured).
//   - The stderrHeadCap cut covers the error too. A stderr of 478 bytes keeps the
//     whole error, 500 bytes keep its first 12 bytes, and 512 or 1509 bytes keep
//     none of it (measured).
func indexInstallText(stderr string, installErr error) string {
	return worktreeGitText(stderr+installErr.Error(), nil)
}

// worktreeBaseGitDir is the git directory of repo for git.worktree_create. answered
// reports that `rev-parse --absolute-git-dir` gave it. If git gave no answer, the
// directory is that of repoGitDir, which need not exist: a subfolder of a
// repository has no .git entry. err is the exec error of a call that failed. The
// answer is stdout only, as for hardenedGitAnswer (claustrum's own). printed is
// the answer as git printed it, or "".
func worktreeBaseGitDir(u gitUse, repo string) (gitDir, printed string, answered bool, err error) {
	ctx := u.stop.context()
	out, err := gitOutput(ctx, hardenedGitCmd(ctx, u, repo, true, nil, "rev-parse", "--absolute-git-dir"))
	if d := strings.TrimRight(string(out), "\n"); err == nil && d != "" {
		return filepath.Clean(filepath.FromSlash(d)), d, true, nil
	}
	return repoGitDir(repo), "", false, err
}

// repoGitDir is the git dir of repo when `rev-parse --absolute-git-dir` gives no
// answer: the admin dir that repo's .git file names, or <repo>/.git.
func repoGitDir(repo string) string {
	if admin := linkedGitDirOf(repo); admin != "" {
		if !filepath.IsAbs(admin) {
			admin = filepath.Join(repo, admin)
		}
		return admin
	}
	return filepath.Join(repo, ".git")
}

// hardenedGitStdout is gitUnderLimits but returns stdout only and the exec error,
// for callers that split a warning on stderr from a real failure (git.status,
// git.list_branches).
func hardenedGitStdout(u gitUse, dir string, heavy bool, args ...string) (string, error) {
	return hardenedGitRun(u, dir, heavy, nil, args...)
}

// hardenedGitStdin is hardenedGitStdout on the light profile, with stdin fed to
// git. The .worktreeinclude scan uses it for `git check-ignore --stdin`.
func hardenedGitStdin(u gitUse, dir, stdin string, args ...string) (string, error) {
	return hardenedGitRun(u, dir, false, strings.NewReader(stdin), args...)
}

func hardenedGitRun(u gitUse, dir string, heavy bool, stdin io.Reader, args ...string) (string, error) {
	return hardenedGitRunPre(u, dir, heavy, nil, stdin, args...)
}

// hardenedGitRunPre is hardenedGitRun with the precursor choice of hardenedGitCmd.
func hardenedGitRunPre(u gitUse, dir string, heavy bool, pre *configListing, stdin io.Reader, args ...string) (string, error) {
	return hardenedGitRunIn(u.stop.context(), u, dir, heavy, pre, stdin, args...)
}

// hardenedGitRunIn is hardenedGitRunPre under ctx, which gives the time limit of
// the call (withGitLimit).
func hardenedGitRunIn(ctx context.Context, u gitUse, dir string, heavy bool, pre *configListing, stdin io.Reader, args ...string) (string, error) {
	cmd := hardenedGitCmd(ctx, u, dir, heavy, pre, args...)
	cmd.Stdin = stdin
	out, err := gitOutput(ctx, cmd)
	return strings.TrimRight(string(out), "\n"), err
}

// gitEmptyTree is git's canonical empty-tree object (SHA-1). Passing it as
// --attr-source makes git read gitattributes from an empty tree — i.e. ignore a
// repository's in-repo .gitattributes.
const gitEmptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

var (
	// attrSourceMu guards the two values below. A probe that ends in "unknown"
	// stores nothing, so the next use runs it again.
	attrSourceMu   sync.Mutex
	attrSourceDone bool
	attrSourceOK   bool
)

// attrSourceArgs returns the `--attr-source=<empty-tree>` top-level git option when
// the runtime git supports it, else nil. git.status runs it (4534d86 does) so a
// repository's in-repo .gitattributes cannot influence the status: without it a
// .gitattributes clean filter runs during `git status` and can both flip a file's
// modified-ness (wire-visible) and execute an attacker-controlled command (measured
// against 4534d86). It is a no-op on a repo with no attribute rules, so status on
// an ordinary repo stays byte-identical.
//
// git added --attr-source in 2.40, so support is probed with a
// guard — `git --attr-source=<empty> version`, which errors on older git. The option
// is a top-level one, the first argument of the status call, as f6010b97 emits it.
//
// The probe has the filtered environment of the daemon (gitChildEnv) and adds no
// variable. f6010b97 adds none to it on Linux and Windows. It runs in
// gitVersionDir. It keeps "supported" and "not supported" for the life of the
// daemon, and "unknown" not (claustrum's own, not measured). See probeAttrSource.
func attrSourceArgs() []string {
	attrSourceMu.Lock()
	defer attrSourceMu.Unlock()
	if !attrSourceDone {
		ok, known := probeAttrSource()
		if !known {
			return nil
		}
		attrSourceDone, attrSourceOK = true, ok
	}
	if attrSourceOK {
		return []string{"--attr-source=" + gitEmptyTree}
	}
	return nil
}

// probeAttrSource runs the probe. Exit 0 is "supported". A run that exits with a
// code other than 0 runs `git version` with the folder and the environment of the
// probe (4c111e86, measured on Linux), and exit 0 there is "not supported".
// Every other failure is "unknown": known is false. That covers a run that did not
// start, a run that a signal ended and a failed `git version`.
//
// On Windows a daemon GIT_DIR does not go to the probe (daemonGitDirSkipped,
// 87375cc7, measured on Windows). The `git version` after it follows the probe
// (claustrum's own, not measured).
func probeAttrSource() (supported, known bool) {
	err := attrProbeCmd("--attr-source="+gitEmptyTree, "version").Run()
	if err == nil {
		return true, true
	}
	if !exitedWithCode(err) {
		return false, false
	}
	return false, attrProbeCmd("version").Run() == nil
}

// attrProbeCmd is the command of one call of probeAttrSource.
func attrProbeCmd(args ...string) *exec.Cmd {
	cmd := gitOutsideCmd(nil, args...)
	cmd.Env = withoutSkippedGitDir(cmd.Env)
	return cmd
}

var (
	// A mutex rather than a sync.Once, for two reasons. A test has to force a
	// re-resolve of the configured value, and clearing a Once means either
	// copying a lock (go vet copylocks) or writing the pair with no
	// synchronisation at all, which races any in-flight request goroutine.
	// The read itself runs outside the mutex. userExcludesGen counts the resets of
	// the test seam, so a read that began before a reset stores nothing.
	userExcludesMu     sync.Mutex
	userExcludesDone   bool
	userExcludesCached string
	userExcludesGen    int

	// The read of the time off number offExcludesRun of the check of session
	// folders (sessiondirs.OffRun). Run numbers start at 1.
	offExcludesRun   uint64
	offExcludesValue string
)

// excludesForCall reads the excludes again for one git call while no state is
// kept (liveSwitch.perCallGate): the read of the time off does not serve it, and
// the call after it uses the new read. A stored result still serves it.
func excludesForCall() {
	userExcludesMu.Lock()
	if !userExcludesDone {
		offExcludesRun = 0
	}
	userExcludesMu.Unlock()
	globalExcludesPath()
}

// globalExcludesPath resolves the user's global git excludes file: the configured
// core.excludesFile if it is an absolute path, else $XDG_CONFIG_HOME/git/ignore or
// $HOME/.config/git/ignore when that file exists, else the null device (os.DevNull:
// /dev/null, and NUL on Windows, as f6010b97 passes on Windows). This is the excludes
// path 7d193f89 passes as core.excludesFile on every git invocation (observed via a
// git-argv trace). hardenedProfileArgs substitutes it for every git op.
//
// A call that finds a stored result uses it. A call that finds none runs its own
// read, also while the read of another request runs, and stores its result when
// the read ends. 5fd08069 runs two reads for two git requests sent together, and
// one read for requests 200 to 500 ms apart (measured on Linux). Each call uses
// the result of its own read. A later result replaces an earlier one
// (claustrum's own, not measured).
//
// A read whose git did not start stores nothing, so the next request reads again.
// With only gits in session folders on PATH, 4c111e86 logs the passing-over line of a
// git that came after the first refused git.status (measured on Linux and macOS).
// The reread is how claustrum gives that line. On Windows 4c111e86 makes that one
// read after a git appears (measured).
//
// While the check of session folders is off, a read is kept for that time off only.
// The marks of each part are in the off switch section of
// docs/protocol/git-rules-session-folders.md. A stored result
// serves a time off too (4c111e86, measured on Linux).
func globalExcludesPath() string {
	userExcludesMu.Lock()
	if userExcludesDone {
		v := userExcludesCached
		userExcludesMu.Unlock()
		if v != "" {
			return v
		}
		return xdgExcludesPath()
	}
	gen := userExcludesGen
	// A read while the check of session folders is off is kept only until the check
	// is on again. A request after that reads again. 4c111e86 makes one more git run
	// after the time off (measured on Linux). That it is this read is from the code.
	// Claustrum's own, not measured: a later request of the same time off uses its
	// read, requests sent together each read as outside a time off, and a time off
	// that starts during the read keeps the read out of both stores.
	run, off := sessiondirs.OffRun()
	if off && run == offExcludesRun {
		v := offExcludesValue
		userExcludesMu.Unlock()
		if v != "" {
			return v
		}
		return xdgExcludesPath()
	}
	if off {
		gen-- // an older gen never matches, so the read is not stored for later
	}
	userExcludesMu.Unlock()
	v, started := excludesFromGlobalConfig()
	userExcludesMu.Lock()
	if now, _ := sessiondirs.OffRun(); now != run {
		gen = userExcludesGen - 1 // a time off began during the read
	}
	if gen == userExcludesGen && started {
		userExcludesDone, userExcludesCached = true, v
	}
	if off && started {
		offExcludesRun, offExcludesValue = run, v
	}
	userExcludesMu.Unlock()
	if v != "" {
		return v
	}
	return xdgExcludesPath()
}

// excludesFromGlobalConfig reads the configured core.excludesFile of the user: an
// absolute value, or "" when there is none. The read has the filtered environment
// of the daemon (gitChildEnv) and GIT_DIR=<null device>, and runs in
// gitVersionDir (claustrum's own, not measured). On Windows it drops the names
// of excludesReadDropped (measured, see there). f6010b97 adds GIT_DIR=NUL on
// Windows and runs it in the temporary directory on Linux and Windows.
//
// `config --includes --path` follows includes and expands a leading ~, matching the
// reference. It runs WITHOUT the hardening profile so git reports the real global
// setting, not the pin. The read is kept for the daemon, or under the off switch for
// that time off only (see globalExcludesPath and its marks). So it
// has no time limit of a request. GIT_DIR=<null device> makes it read only the
// user's global and system config, never a repo's own core.excludesFile. A repo
// must not be able to inject excludes. 683cc6a9 makes one read too and looks up the default file on each
// git.status call (measured on Linux and macOS). started is false when git did not
// start.
func excludesFromGlobalConfig() (v string, started bool) {
	windows := gitEnvHere.windows
	out, err := excludesReadCmd().Output()
	if err == nil {
		if p := strings.TrimSpace(string(out)); absoluteFor(p, windows) {
			return p, true
		}
	}
	return "", err == nil || errors.As(err, new(*exec.ExitError))
}

// excludesReadCmd is the command of the excludes read, with the environment of
// excludesReadEnv (excludesReadDropped).
func excludesReadCmd() *exec.Cmd {
	cmd := gitOutsideCmd([]string{"GIT_DIR=" + os.DevNull}, "config", "--includes", "--path", "core.excludesFile")
	cmd.Env = excludesReadEnv(cmd.Env, gitEnvHere)
	return cmd
}

// xdgExcludesPath looks up the default excludes file on each call. A regular
// file at <base>/git/ignore is the result, else the null device. A file that went
// or became a folder gives the null device. The lookup with XDG_CONFIG_HOME set is
// not measured.
func xdgExcludesPath() string {
	windows := gitEnvHere.windows
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" || relativeFor(base, windows) {
		base = ""
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			base = filepath.Join(home, ".config")
		}
	}
	if base == "" || relativeFor(base, windows) {
		return os.DevNull
	}
	if fi, err := os.Stat(filepath.Join(base, "git", "ignore")); err == nil && fi.Mode().IsRegular() {
		return filepath.Join(base, "git", "ignore")
	}
	return os.DevNull
}

// configVerdict is the outcome of hostileConfigRefusal.
type configVerdict struct {
	// refusal is the whole refusal text when the method refuses, else "".
	refusal string
	// noRepo is true when the method answers as if dir held no repository.
	noRepo bool
	// noRepoText is git's stderr through worktreeGitText when the listing itself said
	// "not a git repository", or gave the text of gitFileText. git.worktree_remove with
	// worktreeRoot quotes it.
	noRepoText string
	// gitFileText is set beside refusal when the listing failed with the text of git
	// 2.56 for a `.git` file that names no valid repository (saysGitFileNowhere). It is
	// the error of a failed call about the repository, with git's lines. The git methods
	// answer as for "not a git repository" (gitFileNowhereAsOlderGit), and a remove of a
	// gone worktree without worktreeRoot gets success (4c111e86, measured on Linux, macOS
	// and Windows with git 2.56.1). Without gitFileNowhereAsOlderGit they answer it, or
	// the refusal with "shadowDirOff":true, as 5fd08069 does (measured on Linux and
	// Windows, the refusal on Linux).
	gitFileText string
	// listing is the listing of a check that passed. The first hardened call after the
	// check pins its hooks (hardenedGitFirst).
	listing configListing
	// gone marks a refusal of a listing whose repository folder went (copyGone).
	// refusal then has its text alone.
	gone bool
}

// refused reports whether the method stops on this check, with a refusal or with the
// "no repository" answer.
func (c configVerdict) refused() bool {
	return c.refusal != "" || c.noRepo
}

// hostileConfigRefusal runs the configuration listing (`git config -z --list`) that
// comes first in a git method, and reads it. Callers phrase the method-specific frame
// (a -32603 for the read methods, an rpc.WorktreeReply for worktree_create, its own
// message for worktree_remove). The outcomes, in the order 89cb6289 takes them on
// Linux, macOS and Windows:
//
//  1. PATH holds no git: "no repository" (measured). A Linux test measured the other
//     methods, with removes without worktreeRoot.
//     git.worktree_remove with worktreeRoot does not come here with no git:
//     externalWorkTreeRefusal answers first.
//  2. The listing exits 128, names no git dir, and the daemon's own search finds no
//     usable git dir: "no repository". 89cb6289 tested the text "fatal: not a git
//     repository" instead. See listingRun.saysNoRepository.
//  3. Any other failure: `git version` runs. If it fails too, the refusal starts with
//     gitCannotRunPrefix, else with hooksRefusalPrefix (measured).
//  4. The listing succeeded but cannot be used: a key over configKeyMaxBytes
//     (measured), or hook names over hookNameMaxCount or hookNameMaxBytes. The key
//     refusal carries the listing prefix. The two hook refusals carry hooksPinPrefix
//     only.
//
// In git.info, git.list_branches, git.worktree_create and git.worktree_remove, this
// check is the first listing of the method, not an extra one. It stands in for the
// precursor of the method's first hardened call: dir is its working directory, and
// heavy is the profile of that call. f6010b97 makes one listing there, not two, on
// Linux, macOS and Windows. When the next call is on the same dir, the caller runs
// it with no precursor of its own (hardenedGitFirst).
//
// In a request with time limits the listing ends at configListingLimit. On
// 5fd08069 a listing held for 35 s gets SIGTERM at 30 s, and the method refuses
// with the hooks refusal and the stop text. One held for 25 s passes (measured
// on Linux, macOS and Windows).
//
// The check of the daemon's own GIT_CONFIG_COUNT (daemonCountRefusal) comes
// first. When it refuses, no listing runs, and a directory is refused with its text.
// A dir that does not exist, or is not a directory, is not refused by that check. See
// docs/protocol/git-rules-calls.md, "The daemon's own git environment".
func hostileConfigRefusal(u gitUse, dir string, heavy bool) configVerdict {
	if msg, bad := daemonCountRefusal(); bad {
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			return configVerdict{}
		}
		return configVerdict{refusal: msg}
	}
	return listingCheck(u, plainListing(u, dir, heavy), dir, heavy)
}

// plainListing runs the listing of hostileConfigRefusal in dir.
func plainListing(u gitUse, dir string, heavy bool) listingRun {
	return runListing(u.stop.context(), dir, "", u.precursorEnv(heavy, u.pin(dir)))
}

// listingCheck reads the listing r of hostileConfigRefusal, after the count check.
func listingCheck(u gitUse, r listingRun, dir string, heavy bool) configVerdict {
	if r.err == nil {
		l, reason := parseConfigListing(r.out)
		switch reason {
		case "":
			return configVerdict{listing: l}
		case listingReadRefusal:
			return configVerdict{refusal: hooksRefusalPrefix + reason}
		default:
			return configVerdict{refusal: hooksPinPrefix + reason}
		}
	}
	return failedListingCheck(u, r, dir, heavy)
}

// failedListingCheck sorts the failed listing r of dir into its class: outcomes 1 to
// 3 of hostileConfigRefusal. heavy is the profile of the listing.
func failedListingCheck(u gitUse, r listingRun, dir string, heavy bool) configVerdict {
	if copyGone(r.err) {
		return configVerdict{refusal: r.err.Error(), gone: true}
	}
	if r.gitNotOnPath() {
		return configVerdict{noRepo: true}
	}
	if r.saysNoRepository() {
		return configVerdict{noRepo: true, noRepoText: worktreeGitText(r.stderr, nil)}
	}
	// A failure to CHDIR into dir — it does not exist, is a non-directory, or a parent
	// is not traversable — is NOT a hostile config: git never reached a repo, so there
	// are no config-defined hooks to pin off. This is a fully client-controlled honest
	// input (a stale or mistyped path), so detect it with os.Stat, not from any git
	// text. The reference lets such an input fall through to its normal
	// not-a-repo shape (measured against 7d193f89: a nonexistent path/baseRepo answers
	// isRepo:false on the read methods, not_a_repo on worktree_create, and success on
	// worktree_remove — NOT this refusal). Only a config git CAN reach but cannot parse
	// (for example an `include.path` with no value) is refused here.
	//
	// 89cb6289 still runs `git version` after such a start failure, and its frames stay
	// the same (measured: a file and a folder of mode 0600). When that `git version`
	// fails for a dir that exists, the method refuses with the "cannot run" text and
	// the detail of the version call. 89cb6289 answers so for git.info on a regular
	// file and on a folder of mode 0000 (measured on Linux and macOS). It answers so
	// for git.list_branches, git.status and git.worktree_create too: on a regular file
	// (measured on Linux and macOS) and on a folder of mode 0000 (measured on Linux).
	// git.worktree_remove is not measured on a regular file there. A dir that does not
	// exist keeps its answer then (measured). Not measured: a path under a regular file
	// with a failing `git version`. claustrum keeps its answer. A path that does not
	// exist is measured on git.worktree_remove with worktreeRoot only for its calls.
	// 89cb6289 runs no `git version` there (measured), and that request does not come
	// here (externalWorkTreeRefusal).
	//
	// On Windows a dir that exists and is not a folder is not such an input: the start
	// error of the listing is a refusal there (see unenterableDir).
	if unenterableDir(dir, r.err) {
		if v := gitVersionRun(u, heavy); v.err != nil {
			if _, err := os.Stat(dir); err == nil {
				return configVerdict{refusal: gitCannotRunPrefix + v.detail()}
			}
		}
		return configVerdict{}
	}
	c := configVerdict{refusal: failedListingText(u, r, heavy)}
	if r.saysGitFileNowhere() {
		// The text names the folder that holds `.git`, as askGit does, also for a
		// subfolder (measured on Linux and Windows). A link spelling is not
		// measured.
		root, _ := gitWalkRoot(dir)
		if root == "" {
			root = dir
		}
		c.gitFileText = repoCheckFailedText(root, shadowRun{stderr: r.stderr, err: r.err}.allLines())
		c.noRepoText = worktreeGitText(r.stderr, nil)
	}
	return c
}

// unenterableDir reports whether the listing failed because git cannot start in dir:
// dir does not exist, is not a directory, or cannot be searched. err is the listing's
// exec error.
//
// With nonFolderStartRefuses (Windows), a dir that exists and is not a directory reports false, so the start
// error of the listing is a refusal. 89cb6289 answers so on Windows for a regular file and a file symlink: the
// hooks refusal that ends with `fork/exec <git.exe path>: The directory name is invalid.` (measured). The path
// NUL and the name of a file with one more dot at its end get the same refusal (measured). When `git version`
// fails too, it answers the "cannot run" text (measured). A path that does not exist, a path under a file and a
// junction whose target is gone keep their answer there (measured). A folder with a path of 296 characters gets
// the same refusal (measured). From the code: that folder passes os.Stat here, and the stat of "<dir>/." below
// passes too. On Windows a stat error that startNameRefuses reports is a refusal too (claustrum's own. git.info
// answers this error earlier, in gitInfo).
func unenterableDir(dir string, err error) bool {
	fi, statErr := os.Stat(dir)
	if statErr != nil {
		return !startNameRefuses(statErr)
	}
	if !fi.IsDir() {
		return !nonFolderStartRefuses
	}
	// Residual fallback for the one chdir failure os.Stat cannot see: dir exists and is
	// a directory, but git cannot start in it (dir itself lacks +x). The start then
	// fails with a *fs.PathError, before git runs. Only that case falls through. The
	// search test is a stat of "<dir>/.", which needs +x on dir. Any other start
	// failure keeps the refusal.
	var pe *fs.PathError
	if errors.As(err, &pe) {
		if _, serr := os.Stat(dir + string(os.PathSeparator) + "."); serr != nil {
			return true
		}
	}
	return false
}

// hooksRefusalPrefix starts the hooks refusal. The exec error and git's text follow.
const hooksRefusalPrefix = hooksPinPrefix + "listing the configuration in force: "

// stderrHeadCap is the byte cap 7d193f89 applies to captured git stderr before it
// reaches an error frame.
const stderrHeadCap = 512

// worktreeGitText makes the git text of the git.worktree_create failure frames: the
// checkout failure, the add failure, the killed checkout, and each of the two parts
// of the attach-fallback frame. The rule was measured against f6010b97 and 90fca6e6
// on macOS, and both builds agree:
//
//  1. Use stderr only. stdout is not quoted.
//  2. Keep the first stderrHeadCap bytes.
//  3. Drop every byte that is not valid UTF-8, anywhere in the text. The cap comes
//     first, so the bytes of a rune that the cap cuts are dropped too.
//  4. Replace each rune that is not printable with one space. Runs are not
//     collapsed, so "\r\n" gives two spaces.
//  5. Trim the spaces at both ends.
//  6. If the result is empty, use the exec error, for example "exit status 128" or
//     "signal: killed".
//
// Step 4 uses unicode.IsPrint. That is an inference from the measured payloads, not
// a proof: every sample fits it. The samples cover \r, \n, \t, NUL, \x01, \x1b, \x7f,
// U+0085, U+009B, U+00A0, U+200B and U+2028, which all became one space.
func worktreeGitText(stderr string, err error) string {
	s := stderr
	if len(s) > stderrHeadCap {
		s = s[:stderrHeadCap]
	}
	s = strings.ToValidUTF8(s, "")
	s = strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return ' '
	}, s)
	s = strings.Trim(s, " ")
	if s == "" && err != nil {
		s = err.Error()
	}
	return s
}

// noRepositoryAt reports whether the hardened `git rev-parse --absolute-git-dir`
// fails in dir, an existing directory. That covers a directory in which git finds
// no repository. A path that does not exist, or is not a directory, reports
// false: that input keeps its own answer on each method.
//
// It runs right after hostileConfigRefusal on dir, so it runs no precursor, and it
// pins the hooks of that check's listing l.
func noRepositoryAt(u gitUse, dir string, l configListing) bool {
	return repositoryCheckError(u, dir, &l) != nil
}

// repositoryCheckError is noRepositoryAt with the exec error of the failed call, for
// example "exit status 128". It answers nil where noRepositoryAt answers false.
//
// The call runs on the heavy profile, as f6010b97 runs it on Linux, macOS and
// Windows. pre is the listing of hostileConfigRefusal when this is the first call
// after it on dir, else nil (see hardenedGitCmd).
func repositoryCheckError(u gitUse, dir string, pre *configListing) error {
	_, err := repositoryGitDir(u, dir, pre)
	return err
}

// repositoryGitDir is repositoryCheckError with the answer of the call: the git
// directory that git names for dir. The answer is "" where repositoryCheckError
// answers nil without a call, and after a failed call.
func repositoryGitDir(u gitUse, dir string, pre *configListing) (string, error) {
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return "", nil
	}
	out, err := hardenedGitRunPre(u, dir, true, pre, nil, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}
	return strings.TrimRight(out, "\r\n"), nil
}

// statInsideDir looks at name inside dir through a handle on dir, without
// following a symlink at name. It reports nil when dir does not exist, and when
// name does not exist: those inputs keep their own answers. Any other failure is
// returned as is. A directory that can be opened but not searched (mode 0600)
// gives "statat <name>: permission denied". One that cannot be opened at all
// (mode 0000) gives "open <dir>: permission denied". A .claude that is a symlink,
// even to a place outside dir, passes. On Linux and macOS a dir that is a regular
// file reports nil too: b3081b51 answers success there (measured on Linux and
// macOS, removeGoneWorktree). Windows and other kinds of file are not measured and
// keep the error.
func statInsideDir(dir, name string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if fi, serr := os.Stat(dir); serr == nil && fi.Mode().IsRegular() && runtime.GOOS != "windows" {
			return nil
		}
		return err
	}
	defer func() { _ = root.Close() }()
	if _, err := root.Lstat(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
