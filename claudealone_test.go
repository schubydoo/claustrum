package main

import (
	"strings"
	"testing"
)

// TestSocketClaudeAloneRefusals pins the envOnlyIfSent refusal of 13047a51 and its
// place among the other tests. Measured on Linux: a plain command, a pty object with a
// key and a linkBound object, each with a list and with or without the name in env,
// and a gitRead git with no env. Measured on Windows: a command named ccd-cli.exe, and
// the pty key text first. Measured on Linux and Windows: the gitRead combine text
// first. The place after "Command is required" and a Claude Code command with a
// linkBound object are claustrum's own, not measured. No row starts a child, so the frames hold
// on every OS.
func TestSocketClaudeAloneRefusals(t *testing.T) {
	logs := captureLogBuf(t)
	sock := startSocketServer(t)
	cl := dial(t, sock)
	const alone = `{"code":-32602,"message":"invalid process.spawn: envOnlyIfSent goes with a start of Claude Code alone, and not with pty or linkBound","data":{"reason":"other"}}`
	const combine = `{"code":-32602,"message":"gitRead needs the command \"git\" and a cwd, and cannot be combined with env, launcher, pty, linkBound, cliTempRoot, cliTempRootEnd or sessionFoldersOff","data":{"reason":"other"}}`
	const noKey = `{"code":-32602,"message":"A terminal needs a key of 32 bytes in hex"}`
	const noCommand = `{"code":-32602,"message":"Command is required"}`
	cmd, ccd, L := "/opt/x/cli", "/opt/x/cc/ccd-cli", "/opt/x/launcher.sh"
	list := []string{"FOO"}
	link := map[string]any{"unattendedSeconds": 60}
	cases := []struct {
		name   string
		params map[string]any
		want   string
	}{
		{"plain", map[string]any{"command": cmd, "envOnlyIfSent": list}, alone},
		{"plain, name sent", map[string]any{"command": cmd, "envOnlyIfSent": list, "env": map[string]string{"FOO": "req"}}, alone},
		{"two names", map[string]any{"command": cmd, "envOnlyIfSent": []string{"FOO", "BAR"}}, alone},
		{"ccd-cli.exe", map[string]any{"command": "/opt/x/cc/ccd-cli.exe", "envOnlyIfSent": list}, alone},
		{"plain, linkBound", map[string]any{"command": cmd, "envOnlyIfSent": list, "linkBound": link}, alone},
		{"ccd-cli, linkBound", map[string]any{"command": ccd, "envOnlyIfSent": list, "linkBound": link}, alone},
		{"gitRead git", map[string]any{"command": "git", "args": []string{"status"}, "cwd": t.TempDir(), "gitRead": true, "envOnlyIfSent": list}, alone},
		{"gitRead other command", map[string]any{"command": cmd, "cwd": t.TempDir(), "gitRead": true, "envOnlyIfSent": list}, combine},
		{"pty with no key", map[string]any{"command": ccd, "envOnlyIfSent": list, "pty": map[string]any{"cols": 80, "rows": 24}}, noKey},
		{"launcher, empty command", map[string]any{"command": "", "launcher": []string{L}, "launcherSuppliesCli": false, "envOnlyIfSent": list}, noCommand},
	}
	for i, c := range cases {
		c.params["id"] = "ca" + itoa(i+1)
		got := string(cl.call(launcherShapeReq(t, i+1, c.params)))
		if want := `{"jsonrpc":"2.0","id":` + itoa(i+1) + `,"error":` + c.want + `}`; got != want {
			t.Errorf("%s: reply = %s\nwant %s", c.name, got, want)
		}
	}
	out := logs.String()
	if want := "[process.Manager] Failed to start process ca1: invalid process.spawn: envOnlyIfSent goes with a start of Claude Code alone, and not with pty or linkBound\n"; !strings.Contains(out, want) {
		t.Errorf("no failed-start line %q in:\n%s", want, out)
	}
}

// TestSpawnClaudeAloneEmptyListKeepsEnv pins that an empty envOnlyIfSent list counts
// as absent: a plain command starts, and a daemon value reaches the child (13047a51,
// measured on Linux and macOS, claustrum's own on Windows).
func TestSpawnClaudeAloneEmptyListKeepsEnv(t *testing.T) {
	t.Setenv("ONLY_SENT_PROBE", "daemon")
	_, sock := newRunningServer(t)
	cl := dial(t, sock)
	exe, env := helperCommand(t, "lookupenv")
	got := string(cl.call(launcherShapeReq(t, 1, map[string]any{"id": "ce", "command": exe, "args": []string{"ONLY_SENT_PROBE"}, "env": env, "envOnlyIfSent": []string{}})))
	if want := `{"jsonrpc":"2.0","id":1,"result":{"success":true}}`; got != want {
		t.Fatalf("reply = %s\nwant %s", got, want)
	}
	if out := streamBytes(t, cl.waitExit("ce"), "stdout"); out != "ONLY_SENT_PROBE set daemon\n" {
		t.Errorf("child saw %q, want the daemon value", out)
	}
}
