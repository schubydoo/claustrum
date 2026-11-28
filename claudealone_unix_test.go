//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSocketClaudeAlonePtyRefusal pins that a pty object with a key gets the
// envOnlyIfSent refusal on Linux and macOS (13047a51, measured on Linux for a plain
// command). For a command named ccd-cli it is claustrum's own, not measured. Windows
// refuses a keyed pty before this test (keyedPtyRefusal).
func TestSocketClaudeAlonePtyRefusal(t *testing.T) {
	sock := startSocketServer(t)
	cl := dial(t, sock)
	const alone = `{"code":-32602,"message":"invalid process.spawn: envOnlyIfSent goes with a start of Claude Code alone, and not with pty or linkBound","data":{"reason":"other"}}`
	pty := map[string]any{"cols": 80, "rows": 24, "key": strings.Repeat("ab", 32)}
	for i, command := range []string{"/opt/x/cli", "/opt/x/cc/ccd-cli"} {
		got := string(cl.call(launcherShapeReq(t, i+1, map[string]any{"id": "cp" + itoa(i+1), "command": command, "envOnlyIfSent": []string{"FOO"}, "pty": pty})))
		if want := `{"jsonrpc":"2.0","id":` + itoa(i+1) + `,"error":` + alone + `}`; got != want {
			t.Errorf("%s: reply = %s\nwant %s", command, got, want)
		}
	}
}

// TestSpawnClaudeAloneNameOnlyFromRequest pins the child env of an envOnlyIfSent list
// for a command named ccd-cli and for a launcher with no launcherCheck (13047a51,
// measured on Linux). A listed name reaches the child only from the env of the
// request, so a daemon value of it is dropped. macOS measured only that drop, for
// the launcher. A daemon
// value of a name that is not listed stays.
func TestSpawnClaudeAloneNameOnlyFromRequest(t *testing.T) {
	t.Setenv("ONLY_SENT_PROBE", "daemon")
	t.Setenv("KEPT_PROBE", "daemon")
	wrap, exe := wrapLauncherFixture(t)
	ccd := filepath.Join(t.TempDir(), "ccd-cli")
	if err := os.Symlink(exe, ccd); err != nil {
		t.Fatal(err)
	}
	_, sock := newRunningServer(t)
	cl := dial(t, sock)
	names := []string{"ONLY_SENT_PROBE", "KEPT_PROBE"}
	ok := `{"jsonrpc":"2.0","id":1,"result":{"success":true}}`
	for _, c := range []struct {
		row      string
		launched bool
		sent     bool
		want     string
	}{
		{"ccd", false, false, "ONLY_SENT_PROBE=\nKEPT_PROBE=daemon\n"},
		{"ccd-sent", false, true, "ONLY_SENT_PROBE=req\nKEPT_PROBE=daemon\n"},
		{"launcher", true, false, "ONLY_SENT_PROBE=\nKEPT_PROBE=daemon\n"},
		{"launcher-sent", true, true, "ONLY_SENT_PROBE=req\nKEPT_PROBE=daemon\n"},
	} {
		env := map[string]string{"CLAUSTRUM_TEST_HELPER": "printenvs"}
		if c.sent {
			env["ONLY_SENT_PROBE"] = "req"
		}
		params := map[string]any{"id": c.row, "command": ccd, "args": names, "env": env, "envOnlyIfSent": []string{"ONLY_SENT_PROBE"}}
		if c.launched {
			env["CLAUSTRUM_TEST_HELPER"], env["CLAUSTRUM_TEST_WRAP_NEXT"] = "wrap", "printenvs"
			params["command"], params["launcher"] = exe, []string{wrap}
		}
		if got := string(cl.call(launchedSpawnReq(t, params))); got != ok {
			t.Fatalf("%s: reply = %s\nwant %s", c.row, got, ok)
		}
		if got := streamBytes(t, cl.waitExit(c.row), "stdout"); got != c.want {
			t.Errorf("%s: child env\n%s\nwant\n%s", c.row, got, c.want)
		}
	}
}
