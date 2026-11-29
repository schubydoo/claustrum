package git

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"unicode"
)

// The configuration listing that runs before every hardened git call, and what the
// daemon reads from it. 89cb6289 lists keys and values (`config -z --list`), and its
// hardened calls pin off every hook name the listings show. gitlisting_test.go tests
// the rules, and docs/protocol/git-rules-calls.md → "Hook pins" gives them for a reader. Each rule was measured side by side against 89cb6289 on
// Linux, macOS and Windows, unless its comment says otherwise. The locale rule (an English listing error under a German locale) is from Linux
// only.

const (
	// gitCannotRunPrefix starts the refusal of a failed listing after which `git
	// version` also fails (measured).
	gitCannotRunPrefix = "git cannot run on this host; git not run: "
	// configKeyMaxBytes is the longest key that the listing reads. A key of 1048576
	// bytes passes, and one of 1048577 bytes is refused (measured). The value has no
	// such cap: a 2 MiB value passes (measured). A value cap above 2 MiB is not
	// measured.
	configKeyMaxBytes = 1 << 20
	// hookNameMaxCount is the most hook names that the daemon pins. 1024 names pass,
	// and 1025 are refused (measured).
	hookNameMaxCount = 1024
	// hookNameMaxBytes bounds the sum of the bytes of the hook names. 64 names of 1024
	// bytes pass (measured), so no overhead per name counts. 63 names of 1024 bytes and
	// one of 1025 are refused (measured). A sum of 65537 made only of names of at most
	// 1024 bytes is not measured. The refusal text names an aggregate bound, so the
	// daemon counts a sum.
	hookNameMaxBytes = 1 << 16
	// notARepoHead starts the stderr of git where it finds no repository. Only
	// statusNoRepoCalls still reads it.
	notARepoHead = "fatal: not a git repository"
	// gitFileNowhereHead starts the stderr of git 2.56 for a `.git` file that names no
	// valid repository. Older gits print notARepoHead there.
	gitFileNowhereHead = "fatal: gitfile does not point to a valid repository"
)

// configListing is what the daemon takes from one listing that succeeded: the hook
// names, in the order the listing first shows each one.
type configListing struct {
	hooks []string
}

// listingReadRefusal is the reason text of a listing that the daemon cannot read.
const listingReadRefusal = "a configuration key is longer than the listing reads"

// parseConfigListing reads the output of `git config -z --list`. Each record ends with
// a NUL byte. A record is the key, a LF and the value, or the key alone for a key
// with no value (`[x] flag`). The key ends at the first LF of the record, and the
// value, LFs included, is never read as a key (measured).
//
// A key of the section `hook` with at least three parts names a hook. The name is the
// text between the first and the last dot of the key. It can be empty (`hook..x`) and
// can hold dots (`hook.a.b.x`). A key of two parts (`hook.x`) names none. Each name
// counts once, compared byte for byte (measured).
//
// Not measured: which variable names under hook.<name>. make a name (only command and
// event were used), whether two names that differ only in letter case are one name
// (git keeps a subsection's case, so claustrum pins both), and whether a repeated
// name counts twice toward the limits (claustrum counts it once).
//
// It returns the refusal reason, without prefix, when the listing cannot be used.
func parseConfigListing(out []byte) (configListing, string) {
	var l configListing
	seen := map[string]bool{}
	size := 0
	for len(out) > 0 {
		rec := out
		if i := bytes.IndexByte(out, 0); i >= 0 {
			rec, out = out[:i], out[i+1:]
		} else {
			out = nil
		}
		key := rec
		if i := bytes.IndexByte(rec, '\n'); i >= 0 {
			key = rec[:i]
		}
		if len(key) > configKeyMaxBytes {
			return configListing{}, listingReadRefusal
		}
		name, ok := hookNameOf(string(key))
		if !ok || seen[name] {
			continue
		}
		seen[name] = true
		size += len(name)
		l.hooks = append(l.hooks, name)
	}
	// The count is tested before the byte sum. With both limits exceeded, which one
	// 89cb6289 names is not measured.
	if len(l.hooks) > hookNameMaxCount {
		return configListing{}, "too many configured hooks to pin"
	}
	if size > hookNameMaxBytes {
		return configListing{}, "configured hook names exceed the aggregate pin byte bound"
	}
	return l, ""
}

// hookNameOf returns the hook name of a configuration key, if the key names one.
func hookNameOf(key string) (string, bool) {
	rest, ok := strings.CutPrefix(key, "hook.")
	if !ok {
		return "", false
	}
	last := strings.LastIndexByte(rest, '.')
	if last < 0 {
		return "", false
	}
	return rest[:last], true
}

// listingRun is the raw outcome of one listing.
type listingRun struct {
	out    []byte
	stderr string
	err    error
	// dir, gitDir and env are the call that ran: its folder, the --git-dir= option and
	// its environment. saysNoRepository reads them.
	dir, gitDir string
	env         []string
}

// runListing runs `git [--git-dir=<gitDir>] config -z --list` in dir with env. gitDir
// is "" for the plain form. In a request with time limits the listing ends at
// configListingLimit (gitRun). The daemon reads its output to the end
// (untilPipeEOF). The command has no SysProcAttr, so a dir that does not exist
// fails the start in os.StartProcess before any process starts
// (missingPathListing).
func runListing(ctx context.Context, dir, gitDir string, env []string) listingRun {
	ctx = untilPipeEOF(withGitLimit(ctx, listingLimit))
	args := []string{"config", "-z", "--list"}
	if gitDir != "" {
		args = append([]string{"--git-dir=" + gitDir}, args...)
	}
	cmd := gitCommandContext(ctx, args...)
	cmd.Dir = dir
	cmd.Env = env
	// Stderr is set before Output, so (*exec.ExitError).Stderr stays empty. Read
	// listingRun.stderr, never ee.Stderr.
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	out, err := gitOutput(ctx, cmd)
	return listingRun{out: out, stderr: errBuf.String(), err: err, dir: dir, gitDir: gitDir, env: env}
}

// hooks is the listing's hook names, or none when the listing failed or cannot be
// used. A later listing of a method that fails, or that exceeds a limit, is not a
// refusal: the call after it gets the two base pins only, as before. Every measured
// failure hit the first listing of a method, so this choice is not measured.
//
// Each hardened call takes its pins from the listing right before it. That choice is
// not measured: only configurations that stay the same during a request were run.
func (r listingRun) hooks() []string {
	if r.err != nil {
		return nil
	}
	l, reason := parseConfigListing(r.out)
	if reason != "" {
		return nil
	}
	return l.hooks
}

// saysNoRepository reports the "no repository" verdict of a failed listing. 5fd08069
// tested the text: exit status 128, and stderr that starts with "fatal: not a git
// repository".
//
// claustrum ignores the text. The listing must end with exit code 128 and name no
// git dir: no --git-dir= option, no GIT_DIR= entry in its environment. Then claustrum
// searches for a git dir upward from the folder (listingFindsNoRepository). That rule
// is claustrum's own, not measured. In a folder with no repository the listing
// carries GIT_DIR=<null device>. c8e2f083 then takes the generic path on exit 128
// (measured on Linux and Windows).
//
// One text still counts: for the gitfile text of git 2.56 (saysGitFileNowhere) this
// verdict is false. The callers answer that text (gitFileText).
func (r listingRun) saysNoRepository() bool {
	var ee *exec.ExitError
	if !errors.As(r.err, &ee) || ee.ExitCode() != 128 || listingNamesGitDir(r.gitDir, r.env) ||
		r.saysGitFileNowhere() {
		return false
	}
	return listingFindsNoRepository(r.dir)
}

// saysGitFileNowhere reports whether the listing failed with the text of git 2.56 for
// a `.git` file that names no valid repository. Exit 128 and the exact text were
// measured on Linux. The rule of white space and letter case is that of
// saysNoRepository (not measured).
func (r listingRun) saysGitFileNowhere() bool {
	return r.exit128Says(gitFileNowhereHead)
}

// exit128Says reports whether the listing exited 128 with stderr that starts with
// head once leading white space is dropped, compared without regard to letter case.
func (r listingRun) exit128Says(head string) bool {
	var ee *exec.ExitError
	if !errors.As(r.err, &ee) || ee.ExitCode() != 128 {
		return false
	}
	s := strings.TrimLeftFunc(r.stderr, unicode.IsSpace)
	return len(s) >= len(head) && strings.EqualFold(s[:len(head)], head)
}

// gitNotOnPath reports whether the listing did not start because PATH holds no git.
// No process starts then (measured).
func (r listingRun) gitNotOnPath() bool {
	return errors.Is(r.err, exec.ErrNotFound)
}

// gitLookupError is the exec error that a git call gets when PATH holds no git
// and the login-shell PATH holds no git that the daemon uses (ShellPathGit), or nil.
// It starts no process but the `--exec-path` call of ShellPathGit.
func gitLookupError() error {
	if _, err := exec.LookPath("git"); errors.Is(err, exec.ErrNotFound) && ShellPathGit() == "" {
		return err
	}
	return nil
}

// createDotGitIsNone is true where git.worktree_create counts a git that only the
// working folder holds as no git. With no git in the PATH folders and a git.exe or
// a command script named git in the daemon's working folder, the create answers git_not_found and
// makes no worktree (87375cc7 and 13047a51, measured on Windows). Linux and macOS keep
// gitLookupError (claustrum's own, not measured there).
var createDotGitIsNone = runtime.GOOS == "windows"

// createGitLookupError is gitLookupError for git.worktree_create. Where
// createDotGitIsNone holds, a lookup that finds git only relative to the working
// folder (exec.ErrDot) while no absolute PATH folder holds a git counts as no git.
// With a git in a PATH folder too, the create goes on and fails at its first git call
// with Go's refusal text. Only the create uses this test: the other git methods keep
// gitLookupError (both claustrum's own, not measured).
func createGitLookupError() error {
	if err := gitLookupError(); err != nil {
		return err
	}
	if !createDotGitIsNone {
		return nil
	}
	if _, err := exec.LookPath("git"); errors.Is(err, exec.ErrDot) && len(gitsOn(os.Getenv("PATH"))) == 0 {
		return err
	}
	return nil
}

// detail is the text that follows the listing prefix in a refusal: the exec error,
// then ": " and git's stderr through worktreeGitText when that text is not empty.
func (r listingRun) detail() string {
	var stderr string
	var ee *exec.ExitError
	if errors.As(r.err, &ee) {
		// Not trimmed here. worktreeGitText cuts the raw stderr at 512 bytes first and
		// trims after that, so leading white space counts toward the cap.
		stderr = r.stderr
	}
	// The refusal text is the hooks prefix, then `listing the configuration in force: `,
	// then the exec error, then `: ` and git's text.
	// git's text goes through worktreeGitText, the rule of the git.worktree_create
	// failure frames. f6010b97 applies the whole rule in this frame. A stub git on
	// Windows gave multi-line, CRLF, over-512-byte, invalid UTF-8 and control byte
	// payloads. 40 newlines and 40 spaces before a long text showed that the cap comes
	// before the trim (measured).
	d := r.err.Error()
	if text := worktreeGitText(stderr, nil); text != "" {
		d += ": " + text
	}
	return d
}

// listingEnvBase is the daemon's own environment as the listing gets it: without
// GIT_CONFIG and GIT_CONFIG_PARAMETERS (gitenv.go), and without every entry named
// LC_ALL or LANGUAGE (measured). LANG and every other entry stay in place. Other
// LC_* variables, such as LC_MESSAGES, stay too. Only LC_ALL, LANGUAGE and LANG were
// measured. The names match exactly, also on Windows (not measured). The base is the
// daemon's environment as a git child gets it (gitChildEnv).
func listingEnvBase() []string {
	return listingEnvOf(gitChildEnv())
}

// listingEnvOf is listingEnvBase with daemon as the daemon's environment.
// shadowDaemonEnv gives it sessionCutDaemonEnv, with no cleaning.
func listingEnvOf(daemon []string) []string {
	env := dropConfigOverrides(daemon)
	out := env[:0]
	for _, kv := range env {
		if n := envName(kv); n != "LC_ALL" && n != "LANGUAGE" {
			out = append(out, kv)
		}
	}
	return out
}

// noRepoCalls runs the configuration listing in dir, a folder in which the trust check
// finds no repository, and returns the refusal text of a listing that refuses, or "".
// After a listing that passed it runs the call args in dir. heavy is the profile of both
// calls, and u their form. With a broken GIT_CONFIG_KEY_<n> in the daemon's environment
// git fails that listing, and 89cb6289 then refuses git.info, git.list_branches and
// git.worktree_create. Measurements show that on Linux and macOS. Measurements show it
// on Windows too. The call log of 89cb6289 shows the listing with the folder as its
// working directory, also with no GIT_CONFIG_* entry. On Linux and macOS a folder that
// git cannot start in keeps its answer (measured with mode 0000). On Windows a folder
// that git cannot start in refuses (measured, see unenterableDir).
//
// Without the entry of t.noRepoPinned, no listing runs and the answer is "". One such
// state is a daemon GIT_DIR that names a regular file on Linux and macOS (t.noGit).
// 89cb6289 answers the "no repository" frame of git.info there, on a plain folder and
// on a repository, and its call log shows no listing. That holds with and without a
// broken GIT_CONFIG_KEY_0 (measured on Linux and macOS). On Windows that GIT_DIR does
// not come here: the trust check pins it, and the daemon's own read of the config
// refuses it (readRepoConfig, measured). The other states are a daemon GIT_COMMON_DIR
// and a `.git` file that names a regular file. Both are not measured. A `.git` file
// that names a git dir that is gone gets the listing. With git older than 2.56, git
// answers "not a git repository" there, so the frame stays (measured on Linux and
// macOS).
//
// git 2.56 answers its gitfile text there (saysGitFileNowhere). The frame stays then
// too (gitFileNowhereAsOlderGit), with and without "shadowDirOff":true, also for the
// reply to the first git request of a daemon, for a gone entry under .git/worktrees and
// for a missing relative or absolute path (4c111e86, measured on Linux, macOS and
// Windows with git 2.56.1). Without gitFileNowhereAsOlderGit a gone entry gets "no
// repository", and any other gone git dir the error of the call about the repository,
// also as the first git request (5fd08069, measured on Linux and Windows), or with off
// the listing refusal (5fd08069, measured on Linux).
//
// Not measured: a listing that passes and exceeds a limit of parseConfigListing, and
// a `.git` file with no gitdir line. claustrum answers them by hostileConfigRefusal.
func noRepoCalls(t gitDirTrust, u gitUse, dir string, heavy, off bool, args ...string) string {
	if !t.noRepoPinned() {
		return ""
	}
	c := hostileConfigRefusal(u, dir, heavy)
	if c.gitFileText != "" {
		switch {
		case gitFileNowhereAsOlderGit, !goneNonEntryGitFile(dir):
			return ""
		case off:
			return c.refusal
		}
		return c.gitFileText
	}
	if !c.refused() {
		hardenedGitFirst(u, dir, heavy, c.listing, args...)
	}
	return c.refusal
}

// noRepoInfoCalls is noRepoCalls for git.info. After a listing that passed,
// 5fd08069 runs the heavy `rev-parse --git-dir` in the folder, with GIT_DIR=<null
// device> and the hook pins of the listing. The call exits 128. The reply is the
// "no repository" answer, as without the call. The rows are a folder with no
// repository and a repository with a HEAD that is no ref, with and without
// "shadowDirOff" (measured on Linux, macOS and Windows). The Linux and macOS call
// logs of those measurements do not keep the order of the variables. claustrum does
// not read the answer.
//
// git.list_branches makes the same two calls. On 5fd08069 a git.list_branches on
// a repository whose HEAD has mode 000 makes the listing and then that heavy
// `rev-parse --git-dir`, with GIT_DIR=<null device> and exit 128 (measured on
// Linux). A folder with no `.git` entry is not measured for git.list_branches:
// it gets the call too.
func noRepoInfoCalls(t gitDirTrust, s *gitStop, dir string, off bool) string {
	return noRepoCalls(t, gitUse{stop: s}, dir, true, off, "rev-parse", "--git-dir")
}

// missingPathListing is the listing of noRepoInfoCalls for a git.info on dir, a
// path that does not exist. It takes the steps of that listing, with its pin and
// its walk, and returns the error of the start. os.StartProcess, which
// exec.Cmd.Start calls, tests the folder of a command with no SysProcAttr before
// it starts a process, on Linux, macOS and Windows (from the code of Go). So the
// start fails on the missing folder, and no process starts. 5fd08069 starts none
// there either: no clone, fork, execve or chdir follows the request (measured on
// Linux). A folder that appears before the start gets the listing, and git.info
// does not read it (claustrum's own, not measured). The listing has its own stop
// state, so a listing that its time limit stops there does not change the reply.
func missingPathListing(dir string) error {
	u := gitUse{stop: &gitStop{}}
	return runListing(u.stop.context(), dir, "", u.precursorEnv(true, u.pin(dir))).err
}

// noRepoCreateCalls is noRepoCalls for git.worktree_create. On 5fd08069 a create on a repository whose HEAD has mode 000 makes
// the listing and then the light `rev-parse --is-inside-work-tree`, with
// GIT_DIR=<null device>, the hook pins and exit 128. Both calls carry the six
// values of gitUse.profileEnv in its order, in a daemon that has no state yet
// (measured on Linux). The reply is the "not a git repository" answer, as without the call.
//
// six is true for a request without the member of a daemon with a run folder.
// With the member and with no run folder the two calls keep the four light
// values (not measured). A folder with no `.git` entry is not measured: it
// gets the call too.
func noRepoCreateCalls(t gitDirTrust, s *gitStop, six, off bool, dir string) string {
	return noRepoCalls(t, gitUse{lightSix: six, stop: s}, dir, false, off, "rev-parse", "--is-inside-work-tree")
}

// gitVersionRun runs the plain `git version` that 89cb6289 runs after a listing that
// failed for any reason other than "no repository" (measured). It has no -c option.
// Its working directory is gitVersionDir. heavy is the profile of the failed
// listing. After the listing of unenterableBaseListing, this call gets the light
// environment, as on 89cb6289 (measured on Linux). In the symlink-chain rows LNKb-g
// and LNKr-g, 89cb6289 runs no `git version` (measured on Linux), and claustrum runs
// none there.
//
// The call gets no GIT_CONFIG_COUNT and no GIT_CONFIG_KEY_<digits> or
// GIT_CONFIG_VALUE_<digits>. The call log of 89cb6289 shows none of the three entries
// of the daemon on it (Linux, macOS and Windows, each row with an empty
// GIT_CONFIG_KEY_0). A leading-zero name such as GIT_CONFIG_KEY_01 is not measured.
//
// The call gets no GIT_CONFIG_GLOBAL either. With a GIT_CONFIG_GLOBAL that names a file git
// cannot parse, the `git version` of 89cb6289 has no such entry and exits 0, and the answer
// is the hooks refusal of the listing (measured on Linux and macOS: git.info on a plain
// folder and on a repository, and git.worktree_create). Measurements show the same on
// Windows.
//
// The names that go are those of gitVersionEnv (claustrum's own, not
// measured). They include GIT_CONFIG_SYSTEM. GIT_CONFIG_NOSYSTEM of the daemon stays.
// The base is the filtered environment of the daemon (gitChildEnv) without
// GIT_CONFIG and GIT_CONFIG_PARAMETERS, then the profile. The LC_ALL and LANGUAGE
// of the daemon stay, which the listing drops: 4c111e86 keeps both on this run
// after a failed listing of git.info (measured on Linux). The run for any other
// method, and on macOS and Windows, is claustrum's own, not measured.
// The names match by exact letter case, also on Windows, where the names of the
// environment have no case. So a lower-case git_config_count or git_config_global
// of the daemon stays on the call there.
func gitVersionRun(u gitUse, heavy bool) listingRun {
	cmd := gitCommand("version")
	cmd.Dir = gitVersionDir
	profile := u.profileEnv(heavy)
	cmd.Env = gitVersionEnv(append(withoutDaemonSSH(dropConfigOverrides(gitChildEnv()), profile), profile...))
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	err := gitRun(u.stop.context(), cmd)
	return listingRun{stderr: errBuf.String(), err: err}
}

// failedListingText is the refusal text of a listing that failed for any reason other
// than "no repository". When `git version` also fails, git cannot run on this host
// (measured). Else the text is the listing refusal, as before (measured), with the
// listing's detail.
//
// The "cannot run" text carries the detail of the version call: its exec error, then
// ": " and its stderr through worktreeGitText. 89cb6289 answers `git cannot run on
// this host; git not run: exit status 1: <stderr of git version>` after a listing
// that exits 128. A measurement with a `git version` that fails shows that on Linux,
// macOS and Windows. One stderr line was measured, so the text rule is claustrum's
// choice.
//
// Every caller of this function gets that text. Three callers have no row with a
// `git version` that fails: the two later listings of git.status (statusWorkTreeProbe
// and statusRun.git) and unenterableBaseListing.
func failedListingText(u gitUse, r listingRun, heavy bool) string {
	// A listing that its time limit stopped refuses with the hooks refusal and the
	// stop text (gitStopped), and no `git version` follows (measured on Linux,
	// macOS and Windows).
	//
	// A listing whose repository folder went refuses with its own text: the
	// listing form (`listingInForcePrefix` + `repoCopyGoneText`), or the text of
	// a failed remake (copyGone). No `git version` follows (from the code, not
	// measured).
	if isGitStop(r.err) || copyGone(r.err) {
		return r.err.Error()
	}
	if v := gitVersionRun(u, heavy); v.err != nil {
		return gitCannotRunPrefix + v.detail()
	}
	return hooksRefusalPrefix + r.detail()
}
