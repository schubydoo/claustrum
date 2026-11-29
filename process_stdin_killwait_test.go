package main

import (
	"encoding/base64"
	"encoding/json"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/schubydoo/claustrum/internal/rpc"
	"github.com/schubydoo/claustrum/internal/supervisor"
)

// Tests for the process-side wire surface added by the reference daemon in
// 7c2f88d: the process.stdin.offset idempotency contract (stdin "applied"/
// "duplicate" + reattach "stdinApplied"), process.killAndWait (and its
// timeoutMs/escalate params via supervisor.ClampKillWaitMs), and the server.capabilities
// "features" array that advertises them. See docs/protocol/process-stdin.md,
// docs/protocol/process-killandwait.md, docs/protocol/process-reattach.md and
// the "Features" section of the server.* page under docs/protocol/.

// rpcEnvelope is a minimal reply decoder shared by the 7c2f88d wire-surface tests
// (also used by killandwait_unix_test.go).
type rpcEnvelope struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func decodeReply(t *testing.T, raw []byte, out any) *rpcEnvelope {
	t.Helper()
	var env rpcEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("unmarshal reply %s: %v", raw, err)
	}
	if out != nil && env.Result != nil {
		if err := json.Unmarshal(env.Result, out); err != nil {
			t.Fatalf("unmarshal result %s: %v", env.Result, err)
		}
	}
	return &env
}

// spawnReqArgs builds a process.spawn request line (auth embedded) for the given
// helper mode with explicit args — spawnReq hardcodes an empty arg list.
func spawnReqArgs(t *testing.T, id int, procID, mode string, args ...string) string {
	t.Helper()
	exe, env := helperCommand(t, mode)
	if args == nil {
		args = []string{}
	}
	b, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": id, "method": "process.spawn", "auth": testToken,
		"params": map[string]any{"id": procID, "command": exe, "args": args, "env": env},
	})
	if err != nil {
		t.Fatalf("marshal spawn request: %v", err)
	}
	return string(b)
}

// server.capabilities advertises process.killAndWait (between kill and reattach),
// the features in the reference's order, and — since 4534d86 — a per-boot instanceId
// and startedAt plus the server.instance_id feature.
func TestCapabilitiesAdvertisesNewSurface(t *testing.T) {
	s := newTestServer(t)
	raw := dispatchRaw(t, s, rpcLine(t, "server.capabilities", map[string]any{}))
	var got rpc.CapabilitiesReply
	decodeReply(t, []byte(raw), &got)

	joined := strings.Join(got.Methods, ",")
	if !strings.Contains(joined, "process.kill,process.killAndWait,process.reattach") {
		t.Errorf("methods missing killAndWait in the right slot: %v", got.Methods)
	}
	if !strings.Contains(joined, "git.worktree_remove,launcher.resolve,process.spawn") {
		t.Errorf("methods missing launcher.resolve between git.worktree_remove and process.spawn: %v", got.Methods)
	}
	wantFeatures := []string{"process.stdin.offset", "process.spawn.refuses_given_up_id", "process.spawn.unattended_seconds", "process.spawn.unattended_leaves_group", "process.kill.farewell", "files.extract_tar.execBit", "files.list.includeDotNames", "files.list.junctionsAsDirs", "git.status.baseRepo", "git.info.discovered_root", "git.worktree_create.timeoutMs", "git.worktree_create.existingBranch", "git.worktree_create.verified_config", "git.worktree_create.verify_error_codes", "git.worktree_remove.unpushedGuard", "process.spawn.shellAgentSocket", "process.spawn.failure_reason", "process.spawn.git_read", "server.line_end", "launcher.managed", "launcher.non_string_refused", "launcher.supplies_cli", "process.spawn.env_only_if_sent", "server.peer_check", "server.peer_check.out_of_resources", "server.peer_check.absence_shown", "git.outside_session_folders", "git.worktree_create.unusable_git_refused", "git.worktree_create.not_found_codes", "git.shadow_dir", "git.hooks_null_device", "git.status.own_lfs_store", "files.read.real", "files.mkdir.verified_parent", "git.worktree.external_root", "process.spawn.link_bound", "git.worktree_create.another_account_code", "git.worktree_create.own_lfs_store", "git.worktree_create.lfs_error_codes", "process.spawn.cli_temp_root", "process.spawn.cli_temp_root_end", "server.instance_id"}
	if runtime.GOOS == "linux" {
		// 4c111e86 lists two launcher features before server.instance_id on Linux, and
		// 13047a51 a third.
		last := len(wantFeatures) - 1
		wantFeatures = append(wantFeatures[:last:last], "launcher.checked_by_handle", "launcher.local_kinds_only", "launcher.in_managed_folder", wantFeatures[last])
	}
	if runtime.GOOS == "windows" {
		// external_root is gated off on Windows (capfeatures_windows.go), matching the
		// reference, which drops the feature from its Windows capabilities frame.
		// git.worktree_create.timeoutMs, .existingBranch, git.worktree_remove.unpushedGuard
		// process.spawn.shellAgentSocket and launcher.managed are present on every OS
		// (89cb6289 lists launcher.managed on Windows too). Only Windows lists
		// files.realpath.how_far (87375cc7).
		wantFeatures = []string{"process.stdin.offset", "process.spawn.refuses_given_up_id", "process.spawn.unattended_seconds", "process.spawn.unattended_leaves_group", "process.kill.farewell", "files.extract_tar.execBit", "files.list.includeDotNames", "files.list.junctionsAsDirs", "git.status.baseRepo", "git.info.discovered_root", "git.worktree_create.timeoutMs", "git.worktree_create.existingBranch", "git.worktree_create.verified_config", "git.worktree_create.verify_error_codes", "git.worktree_remove.unpushedGuard", "process.spawn.shellAgentSocket", "process.spawn.failure_reason", "process.spawn.git_read", "server.line_end", "launcher.managed", "launcher.non_string_refused", "launcher.supplies_cli", "process.spawn.env_only_if_sent", "server.peer_check", "server.peer_check.out_of_resources", "server.peer_check.absence_shown", "git.outside_session_folders", "git.worktree_create.unusable_git_refused", "git.worktree_create.not_found_codes", "git.shadow_dir", "git.hooks_null_device", "git.status.own_lfs_store", "files.read.real", "files.realpath.how_far", "server.instance_id"}
	}
	if runtime.GOOS != "windows" {
		// 87375cc7 lists launcher.exit_ends_group last on Linux and macOS, and 13047a51
		// lists process.cli_exit_ends_group after it. 13047a51 lists
		// server.unattended_limit before them on Linux only.
		if runtime.GOOS == "linux" {
			wantFeatures = append(wantFeatures, hostLimitFeature)
		}
		wantFeatures = append(wantFeatures, launcherExitFeature, cliExitFeature)
	}
	// 13047a51 lists process.spawn.host_creds_pipe last on Linux.
	wantFeatures = append(wantFeatures, hostCredsFeatures...)
	if strings.Join(got.Features, ",") != strings.Join(wantFeatures, ",") {
		t.Errorf("features = %v, want %v", got.Features, wantFeatures)
	}
	if got.InstanceID != testInstanceID {
		t.Errorf("instanceId = %q, want %q", got.InstanceID, testInstanceID)
	}
	if got.StartedAt != testStartedAt {
		t.Errorf("startedAt = %d, want %d", got.StartedAt, testStartedAt)
	}
}

// The process.stdin.offset contract: applied advances by fresh bytes; a wholly
// covered write is a no-op flagged duplicate; a partial overlap applies only the
// fresh tail; an offset ahead of applied is a gap error; reattach reports the
// cumulative stdinApplied. Only the fresh bytes reach the child (cat).
func TestSocketProcessStdinOffset(t *testing.T) {
	sock := startSocketServer(t)
	cl := dial(t, sock)
	cl.send(spawnReq(t, 1, "CAT", "cat"))
	cl.waitResponses(1)

	stdin := func(id int, data string, offset *int) rpcEnvelope {
		p := map[string]any{"id": "CAT", "data": base64.StdEncoding.EncodeToString([]byte(data))}
		if offset != nil {
			p["offset"] = *offset
		}
		body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": "process.stdin", "params": p})
		raw := cl.call(authed(string(body)))
		var sr rpc.StdinReply
		env := decodeReply(t, raw, &sr)
		if env.Error == nil {
			env.Result, _ = json.Marshal(sr) // canonicalize field order for string compare
		}
		return *env
	}
	off := func(n int) *int { return &n }

	if env := stdin(2, "AAA\n", nil); string(env.Result) != `{"success":true,"applied":4}` {
		t.Errorf("stdin no-offset result = %s", env.Result)
	}
	if env := stdin(3, "BBB\n", off(4)); string(env.Result) != `{"success":true,"applied":8}` {
		t.Errorf("stdin offset==applied result = %s", env.Result)
	}
	if env := stdin(4, "DUP\n", off(4)); string(env.Result) != `{"success":true,"applied":8,"duplicate":true}` {
		t.Errorf("stdin duplicate result = %s", env.Result)
	}
	if env := stdin(5, "PART\n", off(6)); string(env.Result) != `{"success":true,"applied":11}` {
		t.Errorf("stdin partial result = %s", env.Result)
	}
	if env := stdin(6, "GAP\n", off(99)); env.Error == nil || env.Error.Code != rpc.CodeStdinOffsetGap {
		t.Errorf("stdin gap = %+v, want code %d", env.Error, rpc.CodeStdinOffsetGap)
	}

	// Only the fresh bytes were echoed by cat: AAA + BBB + RT (never DUP/PART-head/
	// GAP). Assert this on the live stream BEFORE any reattach — a reattach would
	// replay these same frames and duplicate them in cl.fr, breaking the match.
	cl.wait(func() bool {
		var got []byte
		for _, f := range cl.fr {
			if f.ProcessID == "CAT" && f.Stream == "stdout" {
				b, _ := base64.StdEncoding.DecodeString(f.Data)
				got = append(got, b...)
			}
		}
		return string(got) == "AAA\nBBB\nRT\n"
	})

	// stdinApplied is checked on a SEPARATE connection so its replay doesn't
	// pollute cl's frames.
	b := dial(t, sock)
	var ra rpc.ReattachReply
	decodeReply(t, b.call(authed(`{"jsonrpc":"2.0","id":7,"method":"process.reattach","params":{"id":"CAT","fromSeq":0}}`)), &ra)
	if ra.StdinApplied != 11 {
		t.Errorf("reattach stdinApplied = %d, want 11", ra.StdinApplied)
	}

	// The reattach above TRANSFERRED the frame stream to b, so the exit frame
	// arrives there and not on cl. Measured at 5db5e4a: after a reattach the
	// previously attached connection stops receiving.
	//
	// Since 90fca6e6 the transfer also CLOSES cl, so the kill goes out on b. This
	// line used to use cl and started failing with a broken pipe the moment the
	// supersede landed, which is the change being observable in an existing test
	// rather than only in a new one.
	b.send(authed(`{"jsonrpc":"2.0","id":8,"method":"process.kill","params":{"id":"CAT","signal":"KILL"}}`))
	b.waitExit("CAT")
}

// process.killAndWait: missing id is an error; an unknown id is a non-error
// {found:false,died:false}; an already-exited process reports alreadyExited; a
// live process is signalled and reported died (no escalation for a cooperative
// child). Grace/escalate params (timeoutMs, escalate:false) need a stubborn child
// and are covered in killandwait_unix_test.go.
func TestSocketProcessKillAndWait(t *testing.T) {
	sock := startSocketServer(t)
	cl := dial(t, sock)

	if env := decodeReply(t, cl.call(authed(`{"jsonrpc":"2.0","id":1,"method":"process.killAndWait","params":{}}`)), nil); env.Error == nil {
		t.Error("killAndWait without id = no error, want Process ID is required")
	}

	var kw rpc.KillAndWaitReply
	decodeReply(t, cl.call(authed(`{"jsonrpc":"2.0","id":2,"method":"process.killAndWait","params":{"id":"ghost"}}`)), &kw)
	if kw.Found || kw.Died {
		t.Errorf("killAndWait unknown = %+v, want found:false died:false", kw)
	}

	// already-exited: echo exits immediately; wait for its exit, then killAndWait.
	cl.send(spawnReq(t, 3, "Q", "echo"))
	cl.waitExit("Q")
	kw = rpc.KillAndWaitReply{}
	decodeReply(t, cl.call(authed(`{"jsonrpc":"2.0","id":4,"method":"process.killAndWait","params":{"id":"Q"}}`)), &kw)
	if !kw.Found || !kw.Died || !kw.AlreadyExited {
		t.Errorf("killAndWait already-exited = %+v, want found&died&alreadyExited", kw)
	}

	// live process: the sleep helper responds to the default SIGTERM and dies well
	// within the grace window, so no escalation. call() waits for the spawn reply
	// before we kill, so the process is registered.
	cl.call(spawnReqArgs(t, 5, "SL", "sleep", "30"))
	kw = rpc.KillAndWaitReply{}
	decodeReply(t, cl.call(authed(`{"jsonrpc":"2.0","id":6,"method":"process.killAndWait","params":{"id":"SL"}}`)), &kw)
	if !kw.Found || !kw.Died || kw.AlreadyExited || kw.Escalated {
		t.Errorf("killAndWait live = %+v, want found&died only", kw)
	}
}

// TestSocketStdinOffsetUint64Edges pins the W2 typing contract: on the reference
// a negative value is a decode failure (-32602), not an accepted offset, and
// 2^64-1 is a legal value that lands in the offset-gap path (-32003).
//
// claustrum used *int / int, which silently ACCEPTED offset:-1 (applying the
// data as if no offset were given) and rejected 2^64-1 as invalid params —
// inverting the reference on both ends of the range.
func TestSocketStdinOffsetUint64Edges(t *testing.T) {
	const maxU64 = "18446744073709551615" // 2^64-1

	sock := startSocketServer(t)
	cl := dial(t, sock)
	// sleep, not cat: a process that never writes keeps the reattach reply's
	// firstSeq/lastSeq deterministically 0, with no stream frames racing.
	cl.call(spawnReqArgs(t, 1, "U64", "sleep", "30"))

	data := base64.StdEncoding.EncodeToString([]byte("hello\n")) // 6 bytes
	stdin := func(id int, offset string) string {
		off := ""
		if offset != "" {
			off = `,"offset":` + offset
		}
		return authed(`{"jsonrpc":"2.0","id":` + strconv.Itoa(id) +
			`,"method":"process.stdin","params":{"id":"U64","data":"` + data + `"` + off + `}}`)
	}
	reattach := func(id int, fromSeq string) string {
		return authed(`{"jsonrpc":"2.0","id":` + strconv.Itoa(id) +
			`,"method":"process.reattach","params":{"id":"U64","fromSeq":` + fromSeq + `}}`)
	}

	got := []json.RawMessage{
		cl.call(stdin(2, "-1")),      // negative offset -> -32602, NOT accepted
		cl.call(reattach(3, "-1")),   // negative fromSeq -> -32602
		cl.call(stdin(4, maxU64)),    // 2^64-1 is valid and ahead of applied=0 -> -32003
		cl.call(stdin(5, "")),        // no offset: appends, applied=6
		cl.call(stdin(6, "0")),       // offset 0 with applied=6 -> wholly duplicate
		cl.call(stdin(7, maxU64)),    // still a gap now that applied=6
		cl.call(reattach(8, maxU64)), // valid; nothing buffered to replay
		cl.call(reattach(9, "0")),    // control: same shape, ordinary fromSeq
	}
	assertGolden(t, "socket_stdin_uint64_edges.golden.json", encodeGolden(t, got))
}

// TestSocketStdinBackpressureError pins the -32002 wire contract: once the async
// stdin queue is full, process.stdin returns {code:-32002,"stdin backpressure:
// queue full"} instead of blocking the request. Measured against 4534d86: the
// reference rejects once the queue exceeds 16 MiB. Here the cap is shrunk so the
// queue fills without moving megabytes.
func TestSocketStdinBackpressureError(t *testing.T) {
	old := supervisor.SetStdinQueueCapForTest(8)
	defer func() { supervisor.SetStdinQueueCapForTest(old) }()

	sock := startSocketServer(t)
	cl := dial(t, sock)
	// sleep never reads its stdin, so the writer parks on the child's pipe and the
	// queue backs up behind it.
	cl.call(spawnReqArgs(t, 1, "BP", "sleep", "30"))

	stdin := func(id, n int) *rpcEnvelope {
		data := base64.StdEncoding.EncodeToString(make([]byte, n))
		raw := cl.call(authed(`{"jsonrpc":"2.0","id":` + strconv.Itoa(id) +
			`,"method":"process.stdin","params":{"id":"BP","data":"` + data + `"}}`))
		var sr rpc.StdinReply
		return decodeReply(t, raw, &sr)
	}

	// One chunk larger than the OS pipe buffer parks the writer inside the pipe
	// write; then small writes accumulate in the queue. One must be rejected with
	// -32002, and no call blocks (the fix returns immediately on a full queue).
	stdin(2, 256*1024)
	gotCode, gotMsg, found := 0, "", false
	for i := 0; i < 200 && !found; i++ {
		if env := stdin(100+i, 8); env.Error != nil {
			gotCode, gotMsg, found = env.Error.Code, env.Error.Message, true
		}
	}
	if !found {
		t.Fatal("process.stdin never returned a backpressure error under a full queue")
	}
	if gotCode != rpc.CodeStdinBackpressure {
		t.Errorf("backpressure code = %d, want %d", gotCode, rpc.CodeStdinBackpressure)
	}
	if gotMsg != "stdin backpressure: queue full" {
		t.Errorf("backpressure message = %q, want %q", gotMsg, "stdin backpressure: queue full")
	}
}

// TestSocketStdinExitedProcessPrecedence pins that process.stdin evaluates the
// offset idempotency verdict BEFORE the running check (decode → exists → offset →
// running), matching 4534d86 (measured). On an EXITED process a gap still returns
// -32003 and a wholly-duplicate write still returns success{duplicate:true}; only
// a write that would enqueue fresh bytes reports "Process not running". claustrum
// previously checked running first and answered "Process not running" for all
// three.
func TestSocketStdinExitedProcessPrecedence(t *testing.T) {
	sock := startSocketServer(t)
	cl := dial(t, sock)
	cl.call(spawnReqArgs(t, 1, "EX", "sleep", "30"))

	stdin := func(id int, data, offset string) *rpcEnvelope {
		off := ""
		if offset != "" {
			off = `,"offset":` + offset
		}
		raw := cl.call(authed(`{"jsonrpc":"2.0","id":` + strconv.Itoa(id) +
			`,"method":"process.stdin","params":{"id":"EX","data":"` + data + `"` + off + `}}`))
		return decodeReply(t, raw, nil)
	}
	four := base64.StdEncoding.EncodeToString([]byte("AAAA")) // 4 bytes → applied=4
	xyz := base64.StdEncoding.EncodeToString([]byte("xyz"))   // 3 bytes

	// While running: applied advances to 4.
	if env := stdin(2, four, ""); env.Error != nil {
		t.Fatalf("initial stdin errored: %+v", env.Error)
	}
	// Kill and wait for exit; stdinApplied stays 4 on the exited process.
	var kw rpc.KillAndWaitReply
	decodeReply(t, cl.call(authed(`{"jsonrpc":"2.0","id":3,"method":"process.killAndWait","params":{"id":"EX"}}`)), &kw)
	if !kw.Died && !kw.AlreadyExited {
		t.Fatalf("killAndWait did not confirm exit: %+v", kw)
	}

	// gap on the EXITED process → -32003, NOT "Process not running".
	if env := stdin(10, xyz, "99"); env.Error == nil || env.Error.Code != rpc.CodeStdinOffsetGap {
		t.Errorf("exited gap = %+v, want code %d", env.Error, rpc.CodeStdinOffsetGap)
	}
	// wholly-duplicate on the EXITED process → success{applied:4,duplicate:true}.
	env := stdin(11, xyz, "0")
	if env.Error != nil {
		t.Fatalf("exited duplicate errored: %+v, want success", env.Error)
	}
	var sr rpc.StdinReply
	if err := json.Unmarshal(env.Result, &sr); err != nil {
		t.Fatalf("decode duplicate result: %v", err)
	}
	if !sr.Duplicate || sr.Applied != 4 {
		t.Errorf("exited duplicate result = %+v, want {applied:4,duplicate:true}", sr)
	}
	// a fresh write on the EXITED process → -32602 "Process not running".
	if env := stdin(12, xyz, ""); env.Error == nil || env.Error.Message != "Process not running" {
		t.Errorf("exited fresh = %+v, want Process not running", env.Error)
	}
}

// TestSocketStdinEmptyAtAppliedIsDuplicate pins measured cases (`5fd08069`,
// measured on Linux and macOS). A request with no bytes and an offset equal to
// applied answers duplicate, on a live and on an exited process. Without an
// offset the live process answers plain success and the exited one -32602.
func TestSocketStdinEmptyAtAppliedIsDuplicate(t *testing.T) {
	sock := startSocketServer(t)
	cl := dial(t, sock)
	cl.call(spawnReqArgs(t, 1, "E1", "sleep", "30"))
	cl.call(spawnReqArgs(t, 2, "E0", "sleep", "30"))

	next := 10
	stdin := func(proc, data, offset string) *rpcEnvelope {
		off := ""
		if offset != "" {
			off = `,"offset":` + offset
		}
		next++
		raw := cl.call(authed(`{"jsonrpc":"2.0","id":` + strconv.Itoa(next) +
			`,"method":"process.stdin","params":{"id":"` + proc + `","data":"` + data + `"` + off + `}}`))
		return decodeReply(t, raw, nil)
	}
	wantResult := func(what string, env *rpcEnvelope, want string) {
		t.Helper()
		if env.Error != nil || string(env.Result) != want {
			t.Errorf("%s: result %s, error %+v, want %s", what, env.Result, env.Error, want)
		}
	}
	four := base64.StdEncoding.EncodeToString([]byte("AAAA"))

	wantResult("empty data, no offset", stdin("E1", "", ""), `{"success":true,"applied":0}`)
	wantResult("write", stdin("E1", four, ""), `{"success":true,"applied":4}`)
	wantResult("offset 4 while live", stdin("E1", "", "4"), `{"success":true,"applied":4,"duplicate":true}`)

	for i, id := range []string{"E1", "E0"} {
		var kw rpc.KillAndWaitReply
		decodeReply(t, cl.call(authed(`{"jsonrpc":"2.0","id":`+strconv.Itoa(3+i)+
			`,"method":"process.killAndWait","params":{"id":"`+id+`","signal":"KILL"}}`)), &kw)
		if !kw.Died && !kw.AlreadyExited {
			t.Fatalf("killAndWait %s did not confirm the exit: %+v", id, kw)
		}
	}
	wantResult("offset 4 after the exit", stdin("E1", "", "4"), `{"success":true,"applied":4,"duplicate":true}`)
	wantResult("offset 0 after the exit", stdin("E0", "", "0"), `{"success":true,"applied":0,"duplicate":true}`)
	if env := stdin("E0", "", ""); env.Error == nil || env.Error.Code != rpc.CodeInvalidParam || env.Error.Message != "Process not running" {
		t.Errorf("no offset after the exit: result %s, error %+v, want -32602 Process not running", env.Result, env.Error)
	}
}

// A daemon with jobs on lists process.stdin.offset to server.instance_id, then
// process.spawn.job. With jobs off the list has no job name (`52d82f0a`, measured on
// Windows). The jobs of -keep-children list the name too (claustrum's own). The job
// state is set by hand here, so the rule is pinned on every system.
func TestCapabilitiesListTheJobNameOnlyWithJobs(t *testing.T) {
	s := &server{procs: &supervisor.Manager{}}
	if got := s.featuresFor(); slices.Contains(got, jobFeature) {
		t.Errorf("jobs off: features = %v, want no %s", got, jobFeature)
	}
	want := append(slices.Clone(s.featuresFor()), jobFeature)
	for _, jobs := range []supervisor.ChildJobs{supervisor.JobsOn, supervisor.JobsKeep} {
		s.procs.Jobs = jobs
		if got := s.featuresFor(); !slices.Equal(got, want) {
			t.Errorf("jobs %d: features = %v, want %v", jobs, got, want)
		}
	}
	// The shared list has spare capacity, so an append without slices.Clip would write
	// the job name there. Read up to the capacity, not the length.
	if slices.Contains(capabilityFeatures[:cap(capabilityFeatures)], jobFeature) {
		t.Error("featuresFor wrote into the spare capacity of the shared list")
	}
}

// A start test of the jobs that is pending or failed puts process.spawn.job_pending or
// process.spawn.job_unavailable in the last place, where process.spawn.job goes
// (measured on Windows against 4c111e86). A daemon with the jobs off lists neither.
func TestCapabilitiesListTheJobTestState(t *testing.T) {
	s := &server{procs: &supervisor.Manager{}}
	base := s.featuresFor()
	for _, tc := range []struct {
		jobs  supervisor.ChildJobs
		state supervisor.JobTestState
		want  []string
	}{
		{supervisor.JobsOn, supervisor.JobTestPending, append(slices.Clone(base), jobPendingFeature)},
		{supervisor.JobsOn, supervisor.JobTestFailed, append(slices.Clone(base), jobUnavailableFeature)},
		{supervisor.JobsKeep, supervisor.JobTestFailed, append(slices.Clone(base), jobUnavailableFeature)},
		{supervisor.JobsOn, supervisor.JobTestPassed, append(slices.Clone(base), jobFeature)},
		{supervisor.JobsOff, supervisor.JobTestFailed, base},
	} {
		s.procs.Jobs, s.procs.JobTest = tc.jobs, supervisor.NewJobTestForTest(tc.state)
		if got := s.featuresFor(); !slices.Equal(got, tc.want) {
			t.Errorf("jobs %d state %d: features = %v, want %v", tc.jobs, tc.state, got, tc.want)
		}
	}
}
