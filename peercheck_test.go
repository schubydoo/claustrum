package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/schubydoo/claustrum/internal/conn"
)

// The tests of the peerCheck member of server.capabilities and of the
// CLAUDE_SSH_PEER_CHECK variable. Each test sets the variable with t.Setenv, so none
// of them runs in parallel.

// wantPeerCheckLine is the line of a start with CLAUDE_SSH_PEER_CHECK=1, as the
// daemon log holds it. The text of macOS and Windows is the one of 4c111e86
// (measured on macOS and Windows). The Linux text is the one of 5fd08069 too
// (measured on Linux), with the own text of this host.
func wantPeerCheckLine() string {
	if own, _ := daemonNSText(); own.names() {
		return "INFO  [Server] serving only callers in \"" + own.String() + "\"\n"
	}
	return "WARN  [Server] found no namespaces to compare: cannot tell callers in a sandbox from others, serving all\n"
}

// wantCapabilityFeatures is the features array in the order of the frame. Windows
// lists no git.worktree.external_root, process.spawn.link_bound,
// process.spawn.cli_temp_root or process.spawn.cli_temp_root_end. Only Linux lists launcher.checked_by_handle,
// launcher.local_kinds_only and launcher.in_managed_folder. Only Windows lists files.realpath.how_far (87375cc7). Linux
// and macOS list launcher.exit_ends_group (87375cc7) and process.cli_exit_ends_group
// (13047a51) after server.instance_id. Only Linux lists server.unattended_limit between
// them (13047a51). Linux lists process.spawn.host_creds_pipe last (13047a51).
func wantCapabilityFeatures() string {
	const head = `"process.stdin.offset","process.spawn.refuses_given_up_id","process.spawn.unattended_seconds","process.spawn.unattended_leaves_group","process.kill.farewell","files.extract_tar.execBit","files.list.includeDotNames","files.list.junctionsAsDirs","git.status.baseRepo","git.info.discovered_root","git.worktree_create.timeoutMs","git.worktree_create.existingBranch","git.worktree_create.verified_config","git.worktree_create.verify_error_codes","git.worktree_remove.unpushedGuard","process.spawn.shellAgentSocket","process.spawn.failure_reason","process.spawn.git_read","server.line_end","launcher.managed","launcher.non_string_refused","launcher.supplies_cli","process.spawn.env_only_if_sent","server.peer_check","server.peer_check.out_of_resources","server.peer_check.absence_shown","git.outside_session_folders","git.worktree_create.unusable_git_refused","git.worktree_create.not_found_codes","git.shadow_dir","git.hooks_null_device","git.status.own_lfs_store","files.read.real",`
	if runtime.GOOS == "windows" {
		return head + `"files.realpath.how_far","server.instance_id"`
	}
	const unix = `"files.mkdir.verified_parent","git.worktree.external_root","process.spawn.link_bound","git.worktree_create.another_account_code","git.worktree_create.own_lfs_store","git.worktree_create.lfs_error_codes","process.spawn.cli_temp_root","process.spawn.cli_temp_root_end",`
	if runtime.GOOS == "linux" {
		return head + unix + `"launcher.checked_by_handle","launcher.local_kinds_only","launcher.in_managed_folder","server.instance_id","server.unattended_limit","launcher.exit_ends_group","process.cli_exit_ends_group","process.spawn.host_creds_pipe"`
	}
	return head + unix + `"server.instance_id","launcher.exit_ends_group","process.cli_exit_ends_group"`
}

// wantCapabilityMethods is the methods array text of the server. Windows has no
// files.mkdir (c9125eb8) and no files.find (4c111e86), measured on Windows.
func wantCapabilityMethods() string {
	const head = `"server.ping","server.capabilities","server.shutdown","server.adoptEnv","files.list","files.validate","files.stat","files.read","files.extract_tar","git.info","git.status","git.list_branches","git.worktree_create","git.worktree_remove","launcher.resolve","process.spawn","process.stdin","process.kill","process.killAndWait","process.reattach","plugins.prune",`
	if runtime.GOOS == "windows" {
		return head + `"files.realpath"`
	}
	return head + `"files.find","files.mkdir","files.realpath"`
}

// wantCapabilitiesFrame is the whole frame of a test server, byte for byte. by is
// the peerCheckBy array text, or empty for no member.
func wantCapabilitiesFrame(peerCheck, by string) string {
	tail := `"peerCheck":"` + peerCheck + `"`
	if by != "" {
		tail += `,"peerCheckBy":` + by
	}
	return `{"jsonrpc":"2.0","id":1,"result":{"version":"` + Version + `","methods":[` + wantCapabilityMethods() + `],"instanceId":"` + testInstanceID + `","startedAt":1700000000000,"features":[` + wantCapabilityFeatures() + `],` + tail + `}}`
}

// stubDaemonNSText gives the daemons of one test the own text t.
func stubDaemonNSText(t *testing.T, own nsText) {
	t.Helper()
	old := readDaemonNSText
	t.Cleanup(func() { readDaemonNSText = old })
	readDaemonNSText = func() (nsText, error) { return own, nil }
}

// measuredOwn is the own text of 5fd08069 (measured on Linux).
var measuredOwn = nsText{user: "user:[4026531837]", net: "net:1", pidfd: true}

// TestPeerCheckValueTable: only the exact value 1 of CLAUDE_SSH_PEER_CHECK changes
// the peerCheck member, and only that value writes the line. The frame is compared
// byte for byte, so the test also holds the member order and the features order.
func TestPeerCheckValueTable(t *testing.T) {
	cases := []struct {
		name, value string
		unset       bool
		want        string
	}{
		{name: "no variable", unset: true, want: "off"},
		{name: "empty", value: "", want: "off"},
		{name: "0", value: "0", want: "off"},
		{name: "off", value: "off", want: "off"},
		{name: "true", value: "true", want: "off"},
		{name: "yes", value: "yes", want: "off"},
		{name: "on", value: "on", want: "off"},
		{name: "2", value: "2", want: "off"},
		{name: "01", value: "01", want: "off"},
		{name: "space then 1", value: " 1", want: "off"},
		{name: "1", value: "1", want: "on"},
	}
	stubDaemonNSText(t, measuredOwn)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(peerCheckEnv, tc.value)
			if tc.unset {
				if err := os.Unsetenv(peerCheckEnv); err != nil {
					t.Fatal(err)
				}
			}
			logs := captureLogBuf(t)
			s := newTestServer(t)
			s.peerCheck = startPeerCheck()
			by := ""
			if tc.want == "on" {
				by = `["network","pidfd"]`
			}
			for _, params := range []string{``, `,"params":{}`} {
				got := dispatchRaw(t, s, `{"jsonrpc":"2.0","id":1,"method":"server.capabilities"`+params+`,"auth":"`+testToken+`"}`)
				if want := wantCapabilitiesFrame(tc.want, by); got != want {
					t.Errorf("frame with %q =\n%s\nwant\n%s", params, got, want)
				}
			}
			wantLines := 0
			if tc.want == "on" {
				wantLines = 1
			}
			const line = "INFO  [Server] serving only callers in \"user:[4026531837] net:1 pidfd\"\n"
			if n := strings.Count(logs.String(), line); n != wantLines {
				t.Errorf("the peer check line appears %d times, want %d. Log:\n%s", n, wantLines, logs.String())
			}
			if l := logs.String(); wantLines == 0 && (strings.Contains(l, "[Server] serving only callers") || strings.Contains(l, "serving all")) {
				t.Errorf("a start with the value %q logs a peer check line:\n%s", tc.value, logs.String())
			}
		})
	}
}

// TestPeerCheckNoOwnTextLine: a start with the value 1 and no own text writes the
// WARN line of 4c111e86 once (measured on Windows), on every system.
func TestPeerCheckNoOwnTextLine(t *testing.T) {
	t.Setenv(peerCheckEnv, "1")
	stubDaemonNSText(t, nsText{})
	logs := captureLogBuf(t)
	startPeerCheck()
	const line = "WARN  [Server] found no namespaces to compare: cannot tell callers in a sandbox from others, serving all\n"
	if n := strings.Count(logs.String(), line); n != 1 {
		t.Errorf("the peer check line appears %d times, want 1. Log:\n%s", n, logs.String())
	}
}

// TestPeerCheckStartServesEveryCaller: a daemon that starts with the value 1 writes
// the line once and serves a caller in its own process. Over the socket it answers
// the state of the own text of this host: "unavailable" with no peerCheckBy on
// macOS and Windows, and the parts of the kernel on Linux.
func TestPeerCheckStartServesEveryCaller(t *testing.T) {
	t.Setenv(peerCheckEnv, "1")
	logs := captureLogBuf(t)
	s, sock := bootLineServer(t, false)
	t.Cleanup(func() { s.signalShutdown(); s.closeAll(sock) })
	if n := strings.Count(logs.String(), wantPeerCheckLine()); n != 1 {
		t.Errorf("the peer check line appears %d times in the start, want 1. Log:\n%s", n, logs.String())
	}
	own, _ := daemonNSText()
	if runtime.GOOS != "linux" && own.names() {
		t.Errorf("own text = %q on %s, want none", own.String(), runtime.GOOS)
	}
	// The list ends with process.cli_exit_ends_group on Linux and macOS. On Windows it ends
	// with server.instance_id, or with the job name on a daemon with jobs on.
	features := s.featuresFor()
	tail := `"` + features[len(features)-1] + `"],"peerCheck":"` + own.state() + `"`
	if by := own.by(); by != nil {
		tail += `,"peerCheckBy":["` + strings.Join(by, `","`) + `"]`
	}
	cl := dial(t, sock)
	caps := string(cl.call(authed(`{"jsonrpc":"2.0","id":1,"method":"server.capabilities"}`)))
	if !strings.HasSuffix(caps, tail+"}}") {
		t.Errorf("server.capabilities = %s, want it to end with %s}}", caps, tail)
	}
	if pong := string(cl.call(authed(`{"jsonrpc":"2.0","id":2,"method":"server.ping"}`))); pong != `{"jsonrpc":"2.0","id":2,"result":{"pong":true}}` {
		t.Errorf("server.ping = %s, want the pong frame", pong)
	}
	if n := s.peerCheck.refused.Load(); n != 0 {
		t.Errorf("the daemon refused %d callers, want 0", n)
	}
}

// TestPeerCheckFailedRemovalLogsOneLine: a removal that fails does not stop the
// start. The daemon logs one WARN line that names the variable, and the answer
// stays the one of the value that it read.
func TestPeerCheckFailedRemovalLogsOneLine(t *testing.T) {
	t.Setenv(peerCheckEnv, "0")
	old := unsetenv
	t.Cleanup(func() { unsetenv = old })
	unsetenv = func(string) error { return errors.New("no removal") }
	logs := captureLogBuf(t)
	if startPeerCheck() != nil {
		t.Error("startPeerCheck() gives a gate for the value 0")
	}
	want := "WARN  [Server] cannot remove CLAUDE_SSH_PEER_CHECK from the daemon environment (no removal): child processes inherit it"
	if n := strings.Count(logs.String(), want); n != 1 {
		t.Errorf("log holds the line %d times, want 1:\n%s", n, logs.String())
	}
}

// TestPeerCheckOwnTextAndStates: the own text joins its parts with one space, as
// 5fd08069 logs it (measured on Linux). A text with no user part shows no pidfd
// part (4c111e86, measured on Linux). All parts give "on" with
// ["network","pidfd"] (measured). The other states are claustrum's own names.
func TestPeerCheckOwnTextAndStates(t *testing.T) {
	cases := []struct {
		own         nsText
		text, state string
		by          []string
	}{
		{measuredOwn, "user:[4026531837] net:1 pidfd", "on", []string{"network", "pidfd"}},
		{nsText{net: "net:1", pidfd: true}, "net:1", "network_only", []string{"network", "pidfd"}},
		{nsText{user: "user:[4026531837]", net: "net:1"}, "user:[4026531837] net:1", "by_pid", []string{"network"}},
		{nsText{user: "user:[4026531837]", pidfd: true}, "user:[4026531837] pidfd", "on", []string{"pidfd"}},
		{nsText{pidfd: true}, "", "unavailable", nil},
		{nsText{}, "", "unavailable", nil},
	}
	for _, tc := range cases {
		if got := tc.own.String(); got != tc.text {
			t.Errorf("text of %+v = %q, want %q", tc.own, got, tc.text)
		}
		if got := tc.own.state(); got != tc.state {
			t.Errorf("state of %q = %q, want %q", tc.text, got, tc.state)
		}
		if got := tc.own.by(); strings.Join(got, ",") != strings.Join(tc.by, ",") || (got == nil) != (tc.by == nil) {
			t.Errorf("by of %q = %#v, want %#v", tc.text, got, tc.by)
		}
	}
}

// TestPeerCheckStateFrames: the members of each state, byte for byte. An
// "unavailable" daemon has no peerCheckBy member.
func TestPeerCheckStateFrames(t *testing.T) {
	cases := []struct {
		own       nsText
		state, by string
	}{
		{nsText{net: "net:7"}, "network_only", `["network"]`},
		{nsText{user: "user:[1]", net: "net:7"}, "by_pid", `["network"]`},
		{nsText{}, "unavailable", ""},
	}
	for _, tc := range cases {
		t.Setenv(peerCheckEnv, "1")
		stubDaemonNSText(t, tc.own)
		captureLogBuf(t)
		s := newTestServer(t)
		s.peerCheck = startPeerCheck()
		got := dispatchRaw(t, s, `{"jsonrpc":"2.0","id":1,"method":"server.capabilities","auth":"`+testToken+`"}`)
		if want := wantCapabilitiesFrame(tc.state, tc.by); got != want {
			t.Errorf("frame of %q =\n%s\nwant\n%s", tc.own.String(), got, want)
		}
	}
}

// TestPeerRefusalLineBytes: the refusal frame of each reason, byte for byte, with
// "id":null and the newline (measured on Linux).
func TestPeerRefusalLineBytes(t *testing.T) {
	for _, reason := range []string{"other_namespace", "unreadable", "lookup_failed"} {
		want := `{"jsonrpc":"2.0","id":null,"error":{"code":-32006,"message":"Refused: this server could not confirm that the caller is in its own namespaces","data":{"reason":"` + reason + `"}}}` + "\n"
		want = string(conn.StampEnd([]byte(want), 0)) // the end member is pinned by TestPeerRefusalLineCarriesEndMember
		if got := string(peerRefusalLine(reason)); got != want {
			t.Errorf("refusal line =\n%q\nwant\n%q", got, want)
		}
	}
}

// TestPeerRefusalLoggedNumbers: refusals 1 to 10 get a log line, and 11 and 12 do
// not (measured).
func TestPeerRefusalLoggedNumbers(t *testing.T) {
	for n := int64(1); n <= 12; n++ {
		want := n <= 10
		if got := peerRefusalLogged(n); got != want {
			t.Errorf("peerRefusalLogged(%d) = %v, want %v", n, got, want)
		}
	}
}

// TestJudgePeerReasons: the reason and the detail of each lookup outcome.
func TestJudgePeerReasons(t *testing.T) {
	denied := &fs.PathError{Op: "readlink", Path: "/proc/2308/ns/user", Err: syscall.EACCES}
	// The text of ENOENT differs by OS, so the detail comes from the error itself.
	gone := &fs.PathError{Op: "readlink", Path: "/proc/9/ns/user", Err: syscall.ENOENT}
	cases := []struct {
		name           string
		peer           nsText
		err            error
		reason, detail string
	}{
		{"same", measuredOwn, nil, "", ""},
		{"other user", nsText{user: "user:[4026532385]", net: "net:1", pidfd: true}, nil, "other_namespace", `"user:[4026532385] net:1 pidfd"`},
		{"permission", nsText{}, denied, "unreadable", "readlink /proc/2308/ns/user: permission denied"},
		{"exited", nsText{}, errPeerExited, "lookup_failed", "the caller has exited"},
		{"gone", nsText{}, gone, "lookup_failed", gone.Error()},
		// The rows of 4c111e86 (measured on Linux).
		{"pidfd ENFILE", nsText{}, fmt.Errorf("caller %d: %w", 9, syscall.ENFILE), "out_of_resources", "caller 9: " + syscall.ENFILE.Error()},
		{"cookie ENOMEM", nsText{}, syscall.ENOMEM, "out_of_resources", syscall.ENOMEM.Error()},
		{"own ENFILE", nsText{}, ownNamingError{&fs.PathError{Op: "readlink", Path: "/proc/self/ns/user", Err: syscall.ENFILE}}, "out_of_resources", "cannot name this server's own namespaces: readlink /proc/self/ns/user: " + syscall.ENFILE.Error()},
		{"own EACCES", nsText{}, ownNamingError{&fs.PathError{Op: "readlink", Path: "/proc/self", Err: syscall.EACCES}}, "lookup_failed", "cannot name this server's own namespaces: readlink /proc/self: permission denied"},
		{"no user part", nsText{net: "net:1", pidfd: true}, nil, "out_of_resources", `"net:1"`},
	}
	for _, tc := range cases {
		reason, detail := judgePeer(measuredOwn, tc.peer, tc.err)
		if reason != tc.reason || detail != tc.detail {
			t.Errorf("%s: judgePeer = (%q, %q), want (%q, %q)", tc.name, reason, detail, tc.reason, tc.detail)
		}
	}
}

// refusalLines is the text of the refusal lines in the log capture. The capture
// is shared with the late lines of daemons of earlier tests, so a test reads only
// these lines.
func refusalLines(logs *syncBuffer) string {
	var b strings.Builder
	for _, l := range strings.SplitAfter(logs.String(), "\n") {
		if strings.HasPrefix(l, "WARN  [Server] refused caller number ") {
			b.WriteString(l)
		}
	}
	return b.String()
}

// peerAdmitOnce runs admit on one end of a pipe and returns its answer and the
// bytes that the other end read until EOF.
func peerAdmitOnce(t *testing.T, g *peerGate) (bool, string) {
	t.Helper()
	srv, cli := net.Pipe()
	t.Cleanup(func() { _ = cli.Close(); _ = srv.Close() })
	got := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(cli)
		got <- string(b)
	}()
	ok := g.admit(srv)
	if ok {
		_ = srv.Close()
	}
	select {
	case b := <-got:
		return ok, b
	case <-time.After(10 * time.Second):
		t.Fatal("the caller end read no EOF within 10 s")
		return ok, ""
	}
}

// TestPeerGateRefusalLinesAndCount: each refused caller gets the frame and an EOF.
// The log has lines for the refusals 1 to 10 only (measured), and the line
// (measured on Linux). A caller that exited gets the frame with lookup_failed and
// no line, and it counts (measured, the count is claustrum's own). A caller with
// the own text is served and reads nothing.
func TestPeerGateRefusalLinesAndCount(t *testing.T) {
	other := nsText{user: "user:[4026532385]", net: "net:1", pidfd: true}
	var exited bool
	old := lookupPeerOf
	t.Cleanup(func() { lookupPeerOf = old })
	lookupPeerOf = func(net.Conn, nsText) (nsText, bool, error) {
		if exited {
			return nsText{}, true, errPeerExited
		}
		return other, false, nil
	}
	logs := captureLogBuf(t)
	g := &peerGate{own: measuredOwn}
	frame := string(peerRefusalLine("other_namespace"))
	for i := 1; i <= 12; i++ {
		if ok, b := peerAdmitOnce(t, g); ok || b != frame {
			t.Fatalf("caller %d: admit = %v, read %q, want false and %q", i, ok, b, frame)
		}
	}
	line := func(n int) string {
		return "WARN  [Server] refused caller number " + strconv.Itoa(n) + ` (other_namespace): "user:[4026532385] net:1 pidfd"; this server's namespaces are "user:[4026531837] net:1 pidfd"` + "\n"
	}
	var want strings.Builder
	for n := 1; n <= 10; n++ {
		want.WriteString(line(n))
	}
	if got := refusalLines(logs); got != want.String() {
		t.Errorf("refusal lines =\n%s\nwant\n%s", got, want.String())
	}
	// The number 5 gets a line for a caller that did not exit.
	g.refused.Store(4)
	exited = true
	if ok, b := peerAdmitOnce(t, g); ok || b != string(peerRefusalLine("lookup_failed")) {
		t.Errorf("exited caller: admit = %v, read %q", ok, b)
	}
	if got := refusalLines(logs); got != want.String() {
		t.Errorf("an exited caller wrote a line:\n%s", got)
	}
	if n := g.refused.Load(); n != 5 {
		t.Errorf("refused = %d, want 5", n)
	}
	lookupPeerOf = func(net.Conn, nsText) (nsText, bool, error) { return measuredOwn, false, nil }
	if ok, b := peerAdmitOnce(t, g); !ok || b != "" {
		t.Errorf("a caller with the own text: admit = %v, read %q, want true and nothing", ok, b)
	}
	if n := g.refused.Load(); n != 5 {
		t.Errorf("refused = %d after a served caller, want 5", n)
	}
}

// TestPeerGateWithNoOwnTextServesAll: a gate that names no namespace, and no gate,
// serve every caller without a lookup.
func TestPeerGateWithNoOwnTextServesAll(t *testing.T) {
	old := lookupPeerOf
	t.Cleanup(func() { lookupPeerOf = old })
	lookupPeerOf = func(net.Conn, nsText) (nsText, bool, error) {
		t.Error("a lookup ran")
		return nsText{}, false, errPeerExited
	}
	var none *peerGate
	for _, g := range []*peerGate{none, {own: nsText{pidfd: true}}} {
		if ok, b := peerAdmitOnce(t, g); !ok || b != "" {
			t.Errorf("gate %+v: admit = %v, read %q", g, ok, b)
		}
	}
}

// The refusal is the first line of its connection, so its end member has at 0
// (build 52d82f0a, measured on Linux).
func TestPeerRefusalLineCarriesEndMember(t *testing.T) {
	want := `{"jsonrpc":"2.0","id":null,"error":{"code":-32006,"message":"Refused: this server could not confirm that the caller is in its own namespaces","data":{"reason":"unreadable"}},"end":{"at":0,"len":173}}` + "\n"
	if got := string(peerRefusalLine("unreadable")); got != want {
		t.Errorf("peerRefusalLine = %q, want %q", got, want)
	}
}

// TestPeerGateStartNamingFailure: a start whose own naming fails logs one line and
// refuses every caller (4c111e86, measured on Linux). ENFILE gives
// out_of_resources and EACCES gives lookup_failed. The line of each refusal shows
// the own text "". Each connection reads the own namespaces again (measured). A
// read that works then logs the serving line after the refusal lines and serves
// the caller (measured on Linux). The single line is claustrum's own, not measured.
func TestPeerGateStartNamingFailure(t *testing.T) {
	t.Setenv(peerCheckEnv, "1")
	enfile := ownNamingError{&fs.PathError{Op: "readlink", Path: "/proc/self/ns/user", Err: syscall.ENFILE}}
	eacces := ownNamingError{&fs.PathError{Op: "readlink", Path: "/proc/self/ns/user", Err: syscall.EACCES}}
	nameErr := error(enfile)
	reads := 0
	old := readDaemonNSText
	t.Cleanup(func() { readDaemonNSText = old })
	readDaemonNSText = func() (nsText, error) {
		reads++
		if nameErr != nil {
			return nsText{}, nameErr
		}
		return measuredOwn, nil
	}
	oldLook := lookupPeerOf
	t.Cleanup(func() { lookupPeerOf = oldLook })
	lookupPeerOf = func(net.Conn, nsText) (nsText, bool, error) { return measuredOwn, false, nil }
	logs := captureLogBuf(t)
	g := startPeerCheck()
	start := "WARN  [Server] refusing every caller for now: " + enfile.Error() + "\n"
	if n := strings.Count(logs.String(), start); n != 1 {
		t.Errorf("the start line appears %d times, want 1. Log:\n%s", n, logs.String())
	}
	if ok, b := peerAdmitOnce(t, g); ok || b != string(peerRefusalLine("out_of_resources")) {
		t.Errorf("first caller: admit = %v, read %q", ok, b)
	}
	nameErr = eacces
	if ok, b := peerAdmitOnce(t, g); ok || b != string(peerRefusalLine("lookup_failed")) {
		t.Errorf("second caller: admit = %v, read %q", ok, b)
	}
	want := "WARN  [Server] refused caller number 1 (out_of_resources): " + enfile.Error() + "; this server's namespaces are \"\"\n" +
		"WARN  [Server] refused caller number 2 (lookup_failed): " + eacces.Error() + "; this server's namespaces are \"\"\n"
	if got := refusalLines(logs); got != want {
		t.Errorf("refusal lines =\n%s\nwant\n%s", got, want)
	}
	serving := `INFO  [Server] serving only callers in "user:[4026531837] net:1 pidfd"` + "\n"
	if strings.Contains(logs.String(), serving) {
		t.Errorf("the serving line came before a good read. Log:\n%s", logs.String())
	}
	nameErr = nil
	if ok, b := peerAdmitOnce(t, g); !ok || b != "" {
		t.Errorf("caller after a good read: admit = %v, read %q, want true and nothing", ok, b)
	}
	if ok, _ := peerAdmitOnce(t, g); !ok || reads != 4 {
		t.Errorf("caller after the good read: admit = %v and %d reads, want true and 4", ok, reads)
	}
	out := logs.String()
	if n := strings.Count(out, serving); n != 1 {
		t.Errorf("the serving line appears %d times, want 1. Log:\n%s", n, out)
	}
	if got := g.ownText(); got != measuredOwn {
		t.Errorf("own text after the good read = %q, want %q", got.String(), measuredOwn.String())
	}
}
