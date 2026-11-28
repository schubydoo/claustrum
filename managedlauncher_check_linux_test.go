//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/schubydoo/claustrum/internal/install"
)

// The launcherCheck rows of c9125eb8 on Linux: the supplies spawn, the refusal
// frames with launcherFault, and launcher.resolve with path and launcherCheck. The
// owner and mode facts come from the seam of internal/install: every path is
// root-owned 0755 on a local disk unless a row names it. So the tests run as any
// user, and the temp folder under /tmp passes the walk.

// fakeFacts installs the facts seam: the paths of over get their facts, every other
// path is root-owned 0755. The account that signs in is uid 1000.
func fakeFacts(t *testing.T, over map[string][2]uint32) {
	t.Helper()
	t.Cleanup(install.SetLauncherFactsForTest(func(p string) (uint32, uint32, string, error) {
		if f, ok := over[p]; ok {
			return f[0], f[1], "", nil
		}
		return 0, 0o755, "", nil
	}, 1000))
}

func sha256Hex(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func faultFrame(msg, fault string) string {
	return `{"jsonrpc":"2.0","id":1,"error":{"code":-32004,"message":"` + msg + `","data":{"launcherFault":"` + fault + `","reason":"launcher"}}}`
}

// TestSpawnSuppliesLauncher pins the supplies spawn (c9125eb8, measured on Linux):
// command "", the launcher gets the launcher args, then the args, and no CLI path.
// With no args it gets no args. The start line names the launcher, "which supplies
// Claude Code". A passing launcherCheck with a command runs <launcher> <command> <args>.
func TestSpawnSuppliesLauncher(t *testing.T) {
	logs := captureLogBuf(t)
	fakeFacts(t, nil)
	wrap, exe := wrapLauncherFixture(t)
	_, sock := newRunningServer(t)
	cl := dial(t, sock)
	// No digest: a race-built test binary can pass the 64 MiB limit of the digest.
	// TestCheckLauncherFileDigest pins the digest test.
	check := map[string]any{}
	echo := map[string]string{"CLAUSTRUM_TEST_HELPER": "echo"}
	ok := `{"jsonrpc":"2.0","id":1,"result":{"success":true}}`

	if got := string(cl.call(launchedSpawnReq(t, map[string]any{"id": "l1", "command": "", "args": []string{"--x", "y"}, "launcher": []string{wrap, "-a"}, "launcherSuppliesCli": true, "launcherCheck": check, "env": echo}))); got != ok {
		t.Fatalf("supplies spawn = %s\nwant %s", got, ok)
	}
	if got := streamBytes(t, cl.waitExit("l1"), "stdout"); got != "-a --x y\n" {
		t.Errorf("launcher argv %q, want %q", got, "-a --x y\n")
	}
	if want := "[process.Manager] Process l1 started, PID="; !strings.Contains(logs.String(), want) || !strings.Contains(logs.String(), ", via launcher "+wrap+", which supplies Claude Code\n") {
		t.Errorf("no supplies start line in:\n%s", logs.String())
	}
	if got := string(cl.call(launchedSpawnReq(t, map[string]any{"id": "l2", "command": "", "launcher": []string{wrap}, "launcherSuppliesCli": true, "launcherCheck": check, "env": echo}))); got != ok {
		t.Fatalf("no-args spawn = %s", got)
	}
	if got := streamBytes(t, cl.waitExit("l2"), "stdout"); got != "\n" {
		t.Errorf("no-args launcher argv %q, want none", got)
	}
	if got := string(cl.call(launchedSpawnReq(t, map[string]any{"id": "l6", "command": exe, "args": []string{"--x"}, "launcher": []string{wrap}, "launcherCheck": check, "env": echo}))); got != ok {
		t.Fatalf("checked spawn with a command = %s", got)
	}
	if got := streamBytes(t, cl.waitExit("l6"), "stdout"); got != exe+" --x\n" {
		t.Errorf("checked launcher argv %q, want %q", got, exe+" --x\n")
	}
}

// TestSpawnEnvOnlyIfSent pins that a name of envOnlyIfSent reaches the child only
// from the env of the request, for a supplies spawn (87375cc7 and 13047a51, measured
// on Linux) and for a checked launcher with launcherSuppliesCli false (13047a51,
// measured on Linux).
func TestSpawnEnvOnlyIfSent(t *testing.T) {
	fakeFacts(t, nil)
	t.Setenv("ONLY_SENT_PROBE", "daemon")
	wrap, exe := wrapLauncherFixture(t)
	_, sock := newRunningServer(t)
	cl := dial(t, sock)
	check := map[string]any{}
	env := map[string]string{"CLAUSTRUM_TEST_HELPER": "lookupenv"}
	cl.call(launchedSpawnReq(t, map[string]any{"id": "e1", "command": "", "args": []string{"ONLY_SENT_PROBE"}, "launcher": []string{wrap}, "launcherSuppliesCli": true, "launcherCheck": check, "envOnlyIfSent": []string{"ONLY_SENT_PROBE"}, "env": env}))
	if got := streamBytes(t, cl.waitExit("e1"), "stdout"); got != "ONLY_SENT_PROBE absent\n" {
		t.Errorf("not sent: %q, want the name absent", got)
	}
	env["ONLY_SENT_PROBE"] = "sent"
	cl.call(launchedSpawnReq(t, map[string]any{"id": "e2", "command": "", "args": []string{"ONLY_SENT_PROBE"}, "launcher": []string{wrap}, "launcherSuppliesCli": true, "launcherCheck": check, "envOnlyIfSent": []string{"ONLY_SENT_PROBE"}, "env": env}))
	if got := streamBytes(t, cl.waitExit("e2"), "stdout"); got != "ONLY_SENT_PROBE set sent\n" {
		t.Errorf("sent: %q, want the sent value", got)
	}
	wrapEnv := map[string]string{"CLAUSTRUM_TEST_HELPER": "wrap", "CLAUSTRUM_TEST_WRAP_NEXT": "lookupenv"}
	if got := string(cl.call(launchedSpawnReq(t, map[string]any{"id": "e3", "command": exe, "args": []string{"ONLY_SENT_PROBE"}, "launcher": []string{wrap}, "launcherSuppliesCli": false, "launcherCheck": check, "envOnlyIfSent": []string{"ONLY_SENT_PROBE"}, "env": wrapEnv}))); got != `{"jsonrpc":"2.0","id":1,"result":{"success":true}}` {
		t.Fatalf("checked launcher, supplies false: reply = %s", got)
	}
	if got := streamBytes(t, cl.waitExit("e3"), "stdout"); got != "ONLY_SENT_PROBE absent\n" {
		t.Errorf("checked launcher, not sent: %q, want the name absent", got)
	}
}

// TestSpawnLauncherCheckRefusals pins the -32004 frames of a checked spawn (c9125eb8,
// measured on Linux): the two prefixes, launcherFault before reason, the em dash
// text of an empty launcher, and the digest and owner faults. The owner text follows
// 4c111e86 (measured on Linux, on a FUSE mount). Each logs its failed-start line.
func TestSpawnLauncherCheckRefusals(t *testing.T) {
	logs := captureLogBuf(t)
	s := newTestServer(t)
	d, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	L := mkExec(t, filepath.Join(d, "bin", "launcher.sh"))
	bin := filepath.Join(d, "bin")
	cli := mkExec(t, filepath.Join(d, "cli"))
	writable := "`" + bin + "` can be changed by accounts other than its owner (mode 1777). Remove that write access."
	fakeFacts(t, map[string][2]uint32{bin: {0, 0o1777}})
	cases := []struct {
		row    string
		params map[string]any
		want   string
	}{
		{"supplies writable", map[string]any{"id": "p1", "command": "", "args": []string{"--x"}, "launcher": []string{L}, "launcherSuppliesCli": true, "launcherCheck": map[string]any{}}, faultFrame("the launcher cannot be used: "+writable, "writable")},
		{"command writable", map[string]any{"id": "p1", "command": cli, "args": []string{"--x"}, "launcher": []string{L}, "launcherCheck": map[string]any{"sha256": []string{strings.Repeat("0", 64)}}}, faultFrame("the managed launcher cannot be used: "+writable, "writable")},
		{"supplies empty launcher", map[string]any{"id": "p1", "command": "", "args": []string{"--x"}, "launcher": []string{}, "launcherSuppliesCli": true, "launcherCheck": map[string]any{}}, faultFrame("the launcher cannot be used: the value is set but contains no launcher \xe2\x80\x94 unset it to run without one, or set it to the absolute path of your launcher", "not_absolute")},
		{"relative", map[string]any{"id": "p1", "command": cli, "launcher": []string{"launcher.sh"}, "launcherCheck": map[string]any{}}, faultFrame("the managed launcher cannot be used: the launcher must be an absolute path, not a bare name resolved via PATH", "not_absolute")},
	}
	for _, c := range cases {
		if got := dispatchRaw(t, s, launchedSpawnReq(t, c.params)); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.row, got, c.want)
		}
	}
	fakeFacts(t, map[string][2]uint32{L: {1000, 0o755}})
	own := "`" + L + "` belongs to the account that signs in (uid 1000). Root must own the launcher and every folder above it."
	if got, want := dispatchRaw(t, s, launchedSpawnReq(t, map[string]any{"id": "p2", "command": cli, "launcher": []string{L}, "launcherCheck": map[string]any{}})), faultFrame("the managed launcher cannot be used: "+own, "owner"); got != want {
		t.Errorf("owner:\n got %s\nwant %s", got, want)
	}
	fakeFacts(t, nil)
	digest := "launcher `" + L + "` matches none of the SHA-256 digests in the policy. Run sha256sum on the host to see its digest."
	if got, want := dispatchRaw(t, s, launchedSpawnReq(t, map[string]any{"id": "p3", "command": cli, "launcher": []string{L}, "launcherCheck": map[string]any{"sha256": []string{strings.Repeat("0", 64)}}})), faultFrame("the managed launcher cannot be used: "+digest, "digest"); got != want {
		t.Errorf("digest:\n got %s\nwant %s", got, want)
	}
	for _, want := range []string{
		"[process.Manager] Failed to start process p1: the launcher cannot be used: " + writable + "\n",
		"[process.Manager] Failed to start process p3: the managed launcher cannot be used: " + digest + "\n",
	} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("missing log %q in:\n%s", want, logs.String())
		}
	}
}

// resolveCheckFrame sends a launcher.resolve with cliPath, path and launcherCheck.
func resolveCheckFrame(t *testing.T, s *server, path, check string) string {
	t.Helper()
	return dispatchRaw(t, s, authed(`{"jsonrpc":"2.0","id":1,"method":"launcher.resolve","params":{"cliPath":"/x/cli","path":`+jsonText(t, path)+`,"launcherCheck":`+check+`}}`))
}

// TestLauncherResolveCheck pins launcher.resolve with path and launcherCheck
// (c9125eb8, measured on Linux): the usable reply names path with no source, also
// when the policy names another file. The unusable reply has reason, fault and
// hostPolicySeen. Without path the reply is unusable with not_absolute (c9125eb8,
// measured on Linux). A refusal with the reason of the last answer logs no line, and
// a usable answer, another reason or none between makes it log again (4c111e86,
// measured on Linux). The -32602 reply between is no answer, so the next equal
// refusal stays silent (4c111e86, measured on Linux).
func TestLauncherResolveCheck(t *testing.T) {
	logs := captureLogBuf(t)
	fakeFacts(t, nil)
	dir := tempManagedSettingsDir(t)
	s := newTestServer(t)
	d, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	L := mkExec(t, filepath.Join(d, "ok", "launcher.sh"))
	other := mkExec(t, filepath.Join(d, "other", "launcher.sh"))
	base := filepath.Join(dir, managedSettingsBase)
	writeFileMode(t, base, []byte(pwSettings(t, other)), 0o644)
	usable := `{"jsonrpc":"2.0","id":1,"result":{"status":"usable","argv":["` + L + `"],"hostPolicySeen":false}}`
	if got := resolveCheckFrame(t, s, L, `{"sha256":["`+sha256Hex(t, L)+`"]}`); got != usable {
		t.Errorf("right digest:\n got %s\nwant %s", got, usable)
	}
	reason := "launcher `" + L + "` matches none of the SHA-256 digests in the policy. Run sha256sum on the host to see its digest."
	unusable := `{"jsonrpc":"2.0","id":1,"result":{"status":"unusable","reason":"` + reason + `","fault":"digest","hostPolicySeen":false}}`
	line := "[LauncherHandler] the launcher that the desktop names is refused: " + reason + "\n"
	noPathText := "the launcher must be an absolute path, not a bare name resolved via PATH"
	noPathLine := "[LauncherHandler] the launcher that the desktop names is refused: " + noPathText + "\n"
	noPath := `{"jsonrpc":"2.0","id":1,"result":{"status":"unusable","reason":"` + noPathText + `","fault":"not_absolute","hostPolicySeen":false}}`
	wrong := func() {
		t.Helper()
		if got := resolveCheckFrame(t, s, L, `{"sha256":["`+strings.Repeat("0", 64)+`"]}`); got != unusable {
			t.Errorf("wrong digest:\n got %s\nwant %s", got, unusable)
		}
	}
	counts := func(step string, want, wantNoPath int) {
		t.Helper()
		if n, m := strings.Count(logs.String(), line), strings.Count(logs.String(), noPathLine); n != want || m != wantNoPath {
			t.Errorf("%s: %d digest lines and %d not_absolute lines, want %d and %d:\n%s", step, n, m, want, wantNoPath, logs.String())
		}
	}
	wrong()
	wrong()
	counts("a repeat", 1, 0)
	dispatchRaw(t, s, authed(`{"jsonrpc":"2.0","id":1,"method":"launcher.resolve","params":{"cliPath":"/x/cli","path":`+jsonText(t, L)+`}}`))
	wrong()
	counts("after a -32602 reply", 1, 0)
	resolveCheckFrame(t, s, L, `{"sha256":["`+sha256Hex(t, L)+`"]}`)
	wrong()
	counts("after a usable answer", 2, 0)
	if got := dispatchRaw(t, s, authed(`{"jsonrpc":"2.0","id":1,"method":"launcher.resolve","params":{"cliPath":"/x/cli","launcherCheck":{}}}`)); got != noPath {
		t.Errorf("no path:\n got %s\nwant %s", got, noPath)
	}
	wrong()
	counts("after another reason", 3, 1)
	writeFileMode(t, base, []byte(`{"processWrapper":`+jsonText(t, other)+`,"x":1}`), 0o644)
	seen := `{"jsonrpc":"2.0","id":1,"result":{"status":"usable","argv":["` + L + `"],"hostPolicySeen":true}}`
	if got := resolveCheckFrame(t, s, L, `{}`); got != seen {
		t.Errorf("another key:\n got %s\nwant %s", got, seen)
	}
}

// launcherFrameFixture isolates the policy files and gives a server, a real temp
// folder and a CLI in it.
func launcherFrameFixture(t *testing.T) (s *server, d, cli string) {
	t.Helper()
	tempManagedSettingsDir(t)
	s = newTestServer(t)
	d, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s, d, mkExec(t, filepath.Join(d, "cli"))
}

// TestLauncherCheckLinksFrames pins the links frames of c9125eb8: a self loop gets
// launcherFault links in a spawn and fault links in a resolve. The frame shapes are
// measured on Linux with a right digest. The zero digest of the spawn and the {} of the
// resolve here are claustrum's own, not measured.
func TestLauncherCheckLinksFrames(t *testing.T) {
	s, d, cli := launcherFrameFixture(t)
	self := filepath.Join(d, "loopself")
	if err := os.Symlink(self, self); err != nil {
		t.Fatal(err)
	}
	fakeFacts(t, nil)
	links := "too many symbolic links (or a loop) lead to launcher `" + self + "`"
	if got, want := dispatchRaw(t, s, launchedSpawnReq(t, map[string]any{"id": "p1", "command": cli, "launcher": []string{self}, "launcherCheck": map[string]any{"sha256": []string{strings.Repeat("0", 64)}}})), faultFrame("the managed launcher cannot be used: "+links, "links"); got != want {
		t.Errorf("spawn self loop:\n got %s\nwant %s", got, want)
	}
	if got, want := resolveCheckFrame(t, s, self, `{}`), `{"jsonrpc":"2.0","id":1,"result":{"status":"unusable","reason":"`+links+`","fault":"links","hostPolicySeen":false}}`; got != want {
		t.Errorf("resolve self loop:\n got %s\nwant %s", got, want)
	}
}

// TestLauncherCheckServerFSFrames pins the FUSE frames of 4c111e86 (measured on Linux):
// a launcher in such a folder with launcherCheck {} gets writable.
func TestLauncherCheckServerFSFrames(t *testing.T) {
	s, d, cli := launcherFrameFixture(t)
	for _, fs := range []string{"FUSE or virtiofs", "SMB"} {
		mnt := filepath.Join(d, "mnt")
		L := mkExec(t, filepath.Join(mnt, "launcher.sh"))
		t.Cleanup(install.SetLauncherFactsForTest(func(p string) (uint32, uint32, string, error) {
			if p == mnt || p == L {
				return 0, 0o755, fs, nil
			}
			return 0, 0o755, "", nil
		}, 1000))
		text := "`" + mnt + "` is on " + fs + ", so who can change it can't be checked. Keep the launcher and every folder above it on a local disk, such as ext4 or XFS, or in a container's image."
		if got, want := dispatchRaw(t, s, launchedSpawnReq(t, map[string]any{"id": "p2", "command": cli, "launcher": []string{L}, "launcherCheck": map[string]any{}})), faultFrame("the managed launcher cannot be used: "+text, "writable"); got != want {
			t.Errorf("spawn %s:\n got %s\nwant %s", fs, got, want)
		}
		if got, want := resolveCheckFrame(t, s, L, `{}`), `{"jsonrpc":"2.0","id":1,"result":{"status":"unusable","reason":"`+text+`","fault":"writable","hostPolicySeen":false}}`; got != want {
			t.Errorf("resolve %s:\n got %s\nwant %s", fs, got, want)
		}
	}
}
