package rpc

// Result structs with fields in the exact order the real binary emits them, so
// serialized frames are byte-compatible (Go marshals struct fields in declaration
// order; a map would sort keys alphabetically and diverge).
//
// Field order is chosen; the string CONTENTS of these fields are not. Invalid
// UTF-8, NUL, and `< > &` are all rewritten by encoding/json on the way out, and
// that formatting reaches the wire unmediated by any claustrum code. See
// docs/ARCHITECTURE.md → "Inherited wire bytes" for the register, and
// inherited_encoding_test.go for the assertions that keep it from drifting.

type PongReply struct {
	Pong bool `json:"pong"`
}

type CapabilitiesReply struct {
	Version string   `json:"version"`
	Methods []string `json:"methods"`
	// InstanceID and StartedAt were added by the reference daemon in 4534d86 and
	// sit BETWEEN methods and features. InstanceID is a 32-hex per-boot identity;
	// StartedAt is the boot time in unix milliseconds. Both are omitempty (a live
	// daemon always populates them, so the fields always appear; omitempty only
	// keeps a zero-value test struct byte-identical to the pre-4534d86 shape).
	InstanceID string `json:"instanceId,omitempty"`
	StartedAt  int64  `json:"startedAt,omitempty"`
	// Features advertises optional protocol extensions the client may rely on. The
	// list, its order and its per-OS history live with capabilityFeatures. The array
	// field itself is always present (never omitempty), on every OS.
	Features []string `json:"features"`
	// PeerCheck comes directly after features. 5fd08069 has the member there in
	// every measured frame (measured on Linux, macOS and Windows). PeerCheckBy
	// comes last, only when the peer check runs (measured on Linux). The values
	// live in peercheck.go.
	PeerCheck   string   `json:"peerCheck"`
	PeerCheckBy []string `json:"peerCheckBy,omitempty"`
	// Limit is the unattended limit in minutes that the host settings file sets. It
	// comes after peerCheck, and only while a limit is set (13047a51, measured on
	// Linux). Its place after peerCheckBy is claustrum's own, not measured.
	Limit int `json:"unattendedLimitMinutes,omitempty"`
	// Past lists the ended instances of retired.json in the run folder. It comes after
	// unattendedLimitMinutes, and with no file it is absent (13047a51, measured on Linux).
	// Its place after peerCheckBy is claustrum's own, not measured.
	Past []PastInstance `json:"endedInstances,omitempty"`
}

// PastInstance is one item of endedInstances, with its members in the order of
// 13047a51 (measured on Linux).
type PastInstance struct {
	ID      string `json:"instanceId"`
	Reason  string `json:"reason"`
	Minutes int    `json:"limitMinutes"`
	At      int64  `json:"at"`
}

type StatReply struct {
	Exists bool   `json:"exists"`
	IsDir  bool   `json:"isDir"`
	Size   int64  `json:"size"`
	Mode   string `json:"mode"`
}

type DirItem struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"isDir"`
}

type ListReply struct {
	Entries []DirItem `json:"entries"`
}

type ReadReply struct {
	Content string `json:"content"`
	Exists  bool   `json:"exists"`
	Real    string `json:"real,omitempty"`
}

// RealpathReply is the files.realpath result. Real and WouldBe are never both
// set. Measured on build 683cc6a9 (measured on Linux, macOS and Windows).
type RealpathReply struct {
	Exists   bool   `json:"exists"`
	Real     string `json:"real,omitempty"`
	WouldBe  string `json:"wouldBe,omitempty"`
	Dangling bool   `json:"dangling,omitempty"`
}

// MkdirReply is the files.mkdir result. Errno is set for a code that an OS
// error gave (c9125eb8, measured on Linux and macOS).
type MkdirReply struct {
	Code  string `json:"code"`
	Errno int    `json:"errno,omitempty"`
}

// FindReply is the files.find result, in the member order of 4c111e86
// (measured on Linux and macOS). Cut is absent when Whole is true. The three
// lists are never null.
type FindReply struct {
	Paths      []string   `json:"paths"`
	Whole      bool       `json:"whole"`
	Cut        string     `json:"cut,omitempty"`
	PassedOver []string   `json:"passedOver"`
	Links      []FindLink `json:"links"`
}

// FindLink is one link that a files.find walk met and did not follow.
type FindLink struct {
	Path    string `json:"path"`
	LeadsTo string `json:"leadsTo"`
}

type ValidateReply struct {
	Valid bool   `json:"valid"`
	IsDir bool   `json:"isDir"`
	Error string `json:"error,omitempty"`
}

type ExtractReply struct {
	Success         bool   `json:"success"`
	FileCount       int    `json:"fileCount"`
	AlreadyComplete bool   `json:"alreadyComplete,omitempty"`
	Error           string `json:"error,omitempty"`
}

type SuccessReply struct {
	Success bool `json:"success"`
}

// ShutdownReply is server.shutdown's reply. See the methodShutdown case in methods_server.go.
type ShutdownReply struct {
	OK bool `json:"ok"`
}

// AdoptEnvReply is the reply of a good server.adoptEnv: {"ok":true} (c9125eb8).
type AdoptEnvReply struct {
	OK bool `json:"ok"`
}

// SpawnReply is process.spawn's reply. It is deliberately distinct from the
// StdinReply of process.stdin and the KillReply: the CT-1 opt-in
// ("wantPid":true) adds pid + startTime here only, so those fields can never
// leak into a stdin/kill reply. Both are omitempty, so without the opt-in the
// frame is byte-identical to the old {"success":true}. startTime is an opaque
// daemon token (epoch seconds), not an OS-comparable start time — see
// supervisor.Proc.startTime.
type SpawnReply struct {
	Success bool `json:"success"`
	// OutsideJob answers "outsideJob":true on Windows for a child in no job because the
	// start test of the jobs had not passed. The frame {"success":true,"outsideJob":true}
	// is measured on Windows against 4c111e86. Its place before the other members is
	// claustrum's own.
	OutsideJob bool `json:"outsideJob,omitempty"`
	// CLITempRoot answers a spawn with "cliTempRoot":true on Linux and macOS. It is
	// nil when the daemon has nothing to say, so the frame stays {"success":true}.
	// Its place before the CT-1 members is claustrum's own.
	CLITempRoot *CLITempRoot `json:"cliTempRoot,omitempty"`
	Pid         int          `json:"pid,omitempty"`
	StartTime   float64      `json:"startTime,omitempty"`
}

// CLITempRoot is the cliTempRoot member of a spawn reply. Refused names the kind of
// the unfit claude-<uid> entry. Name is the private folder that the child got, and
// WhyNot says why no folder was given. Name and WhyNot never come together. Gone
// lists the last 16 folders that the daemon found lost, oldest first, in each later
// reply (4c111e86, measured on macOS after refused and name). The place of Gone
// after WhyNot is claustrum's own, not measured.
type CLITempRoot struct {
	Refused string              `json:"refused,omitempty"`
	Name    string              `json:"name,omitempty"`
	WhyNot  string              `json:"whyNot,omitempty"`
	Gone    []GoneTempRootEntry `json:"lost,omitempty"`
}

// GoneTempRootEntry is one entry of the lost list of a cliTempRoot member: the folder
// name, why, and the seconds since the loss (4c111e86, measured on macOS).
type GoneTempRootEntry struct {
	Name       string `json:"name"`
	Why        string `json:"why"`
	AgoSeconds int64  `json:"agoSeconds"`
}

type GitInfoReply struct {
	IsRepo bool `json:"isRepo"`
	// Repo is the base name of Root. It is omitted when that name starts with "-" or
	// "+" (infoRepoName).
	Repo string `json:"repo,omitempty"`
	// Branch is omitted when git cannot name it (for example, a HEAD git cannot resolve). Never
	// empty otherwise: an unborn branch has its name, a detached HEAD "detached:<sha>".
	Branch string `json:"branch,omitempty"`
	// Root is the absolute repo top-level, the repo root even when path points at a
	// subdirectory: the folder where the trust check's walk found the repository
	// (gitWalkRoot), and on Windows git's confirmation of it (gitInfoRoot). Added by
	// the reference daemon in 7cbfa471 (the 8de85faa baseline omitted it).
	Root string `json:"root"`
	// RepoSlug and DefaultBranch were added by the reference daemon in 7c2f88d.
	// Both are always present (never omitempty), empty when undeterminable.
	// RepoSlug is the "owner/repo" parsed from remote.origin.url, .git and
	// userinfo stripped. Populated only when the host is github.com, the path is
	// exactly two segments (a subgroup like group/sub/proj yields ""), and both
	// segments pass their charset rules — see parseRepoSlug, and the rules
	// in docs/protocol/git-info.md. The host gate is not optional: describing this
	// as the segment count alone would admit gitlab.com/acme/gizmo.
	// DefaultBranch is what refs/remotes/origin/HEAD points to (empty when unset).
	RepoSlug      string `json:"repoSlug"`
	DefaultBranch string `json:"defaultBranch"`
	// SettingsControl is the last member of the result. 5fd08069 sends it as
	// "shadow", "fallback-git" or "off-switch" (measured on Linux, macOS and
	// Windows). It is absent while the daemon has no state (git.ShadowHost.control). No
	// other method has it.
	SettingsControl string `json:"settingsControl,omitempty"`
}

type GitStatusReply struct {
	IsRepo  bool     `json:"isRepo"`
	Clean   bool     `json:"clean"`
	Changes []string `json:"changes,omitempty"`
}

type BranchesReply struct {
	IsRepo   bool     `json:"isRepo"`
	Branches []string `json:"branches"`
}

// Field order: success, path, error, errorCode, sourceBranch. No input populates
// sourceBranch together with error/errorCode, so the order of those two groups is
// claustrum's own, not probe-measured.
// WorktreeRemoveReply is git.worktree_remove's reply. On some failures the
// reference emits an `error` field beside `success`. The lenient cases still
// answer a bare {"success":true}: removing a nonexistent worktree, or naming a
// branch that the branch step finds absent. A kept branch adds "branchKept":true.
//
// Every refusal and failure branch of gitWorktreeRemoveLocked populates `error`.
// Two of those branches are:
//
//	git refused AND the daemon's own cleanup also failed  (matches the reference)
//	worktreePath is/contains the home directory           (claustrum-only)
//
// The last one is a frame the reference cannot emit: at 5db5e4a it deleted a home
// directory.
//
// ⚠️ This comment used to add "all are confined to pathological paths;
// every reference-reachable reply is still the bare {"success":true}". That is
// wrong. Row one is reference-reachable BY ITS OWN DESCRIPTION and
// populates error. What the goldens
// pin is the bare {"success":true} on the inputs the battery exercises — not a
// property of every reachable input.
type WorktreeRemoveReply struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
	// BranchKept is true when the branch step kept the branch (89cb6289). That is
	// every outcome except a delete, an absent branch, or a skipped name. It follows
	// success, or error when error is present. It is only ever true, and absent
	// otherwise (measured on Linux, macOS and Windows).
	BranchKept bool `json:"branchKept,omitempty"`
}

type WorktreeReply struct {
	Success      bool   `json:"success"`
	Path         string `json:"path,omitempty"`
	Error        string `json:"error,omitempty"`
	ErrorCode    string `json:"errorCode,omitempty"`
	SourceBranch string `json:"sourceBranch,omitempty"`
	// Branch is the branch the new worktree checks out — the created branchName, or
	// the attached existingBranch (19f30c46). It follows sourceBranch on the wire and
	// is present on every success. Absent (omitempty) on failure, where success:false
	// carries error/errorCode instead. Measured against 19f30c46.
	Branch string `json:"branch,omitempty"`
	// BranchKept is true when a rollback kept the branch because it holds commits that
	// no other ref reaches (89cb6289). It follows errorCode (measured). No measured
	// frame with it has sourceBranch or branch. Its place after them is claustrum's
	// choice (not measured).
	BranchKept bool `json:"branchKept,omitempty"`
}

type ReattachReply struct {
	Found    bool   `json:"found"`
	Running  bool   `json:"running"`
	FirstSeq uint64 `json:"firstSeq"`
	LastSeq  uint64 `json:"lastSeq"`
	// StdinApplied is the cumulative count of stdin bytes applied to the process,
	// added by the reference daemon in 7c2f88d. A reconnecting client uses it to
	// resume stdin from the right offset (see the process.stdin.offset contract).
	// Always present (never omitempty); 0 when no process was found.
	StdinApplied uint64 `json:"stdinApplied"`
	// Pid/StartTime are the CT-1 opt-in fields ("wantPid":true), appended last so
	// the default reply stays byte-identical. omitempty drops them when the opt-in
	// is absent (or no process was found). startTime is an opaque daemon token
	// (epoch seconds), not an OS-comparable start time — see supervisor.Proc.startTime.
	Pid       int     `json:"pid,omitempty"`
	StartTime float64 `json:"startTime,omitempty"`
}

// StdinReply is process.stdin's reply. Before 7c2f88d it was the bare
// {"success":true}; the reference now always reports the cumulative applied byte
// count, and flags a wholly-duplicate write (offset already covered) so an
// idempotent client can resume stdin across reconnects. Applied is never
// omitempty (the reference emits it unconditionally, even at 0); Duplicate is
// dropped when false.
type StdinReply struct {
	Success   bool   `json:"success"`
	Applied   uint64 `json:"applied"`
	Duplicate bool   `json:"duplicate,omitempty"`
}

// KillAndWaitReply is process.killAndWait's reply. Found reports whether the id
// was known; Died whether the process is now gone. AlreadyExited flags a process
// that had already exited before the signal (no kill needed); Escalated flags one
// that ignored the graceful signal and had to be SIGKILL'd after the grace
// window. Both bools are omitempty, so a plain running-process kill is
// {"found":true,"died":true} and an unknown id is {"found":false,"died":false}.
type KillAndWaitReply struct {
	Found         bool `json:"found"`
	Died          bool `json:"died"`
	AlreadyExited bool `json:"alreadyExited,omitempty"`
	Escalated     bool `json:"escalated,omitempty"`
	// FarewellEnd is the end of a farewell, the last member (measured on Linux,
	// build 52d82f0a). Absent when the request asks for no farewell.
	FarewellEnd string `json:"farewellEnd,omitempty"`
}

// KillReply is process.kill's reply: success, then farewellEnd (measured on
// Linux, build 52d82f0a). Without a farewell it is {"success":true}.
type KillReply struct {
	Success     bool   `json:"success"`
	FarewellEnd string `json:"farewellEnd,omitempty"`
}

// NotRepoReply is the git.info body for non-repository paths. Since 7c2f88d the
// reference emits {"isRepo":false,"repoSlug":"","defaultBranch":""} — the two new
// fields are always present (empty for a non-repo) just as in GitInfoReply.
//
// SettingsControl is the last member, as in GitInfoReply. 5fd08069 sends
// {"isRepo":false,"repoSlug":"","defaultBranch":"","settingsControl":"shadow"}
// after its start test (measured on Linux, macOS and Windows), and no such
// member before it.
type NotRepoReply struct {
	IsRepo          bool   `json:"isRepo"`
	RepoSlug        string `json:"repoSlug"`
	DefaultBranch   string `json:"defaultBranch"`
	SettingsControl string `json:"settingsControl,omitempty"`
}

// ManagedLauncherReply is the launcher.resolve reply (89cb6289). One struct makes
// all four shapes, because each shape keeps the fields in this order and drops the
// empty ones. Measured on Linux and macOS:
//
//	{"status":"none"}
//	{"status":"usable","argv":[…],"source":"<file>"}
//	{"status":"unusable","source":"<file>","reason":"<text>"}
//	{"status":"unreadable","reason":"<text>","path":"<file or folder>"}
//
// On macOS a missing launcher, a folder or a file that cannot run adds fault missing
// after reason, a bare name adds not_absolute and a processWrapper of 5 adds other
// (4c111e86, measured on macOS). Any other value that is not a string adds other, and
// other refusals add none (claustrum's own, not measured):
//
//	{"status":"unusable","source":"<file>","reason":"<text>","fault":"<fault>"}
type ManagedLauncherReply struct {
	Status string   `json:"status"`
	Argv   []string `json:"argv,omitempty"`
	Source string   `json:"source,omitempty"`
	Reason string   `json:"reason,omitempty"`
	Fault  string   `json:"fault,omitempty"`
	Path   string   `json:"path,omitempty"`
}

// LauncherCheckReply is the launcher.resolve reply to a request with a launcherCheck
// (c9125eb8). The usable shape is measured on Linux, the unusable one on Linux and
// macOS:
//
//	{"status":"usable","argv":["<path>"],"hostPolicySeen":<bool>}
//	{"status":"unusable","reason":"<text>","fault":"<fault>","hostPolicySeen":<bool>}
//
// Checked names the launcher of the managed-settings folder after an orManagedFolder
// check of it, last in both shapes (13047a51, measured on Linux).
type LauncherCheckReply struct {
	Status         string   `json:"status"`
	Argv           []string `json:"argv,omitempty"`
	Reason         string   `json:"reason,omitempty"`
	Fault          string   `json:"fault,omitempty"`
	HostPolicySeen bool     `json:"hostPolicySeen"`
	Checked        string   `json:"checked,omitempty"`
}
