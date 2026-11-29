package git

import (
	"path/filepath"
	"strings"
	"testing"
)

// A create under a daemon token with Administrators for deny only answers the
// local-drive refusal byte for byte, logs one network-path line, runs no start test
// and makes no worktree folder (87375cc7 and 13047a51, measured on Windows for a restricted (LUA)
// token, a SAFER token and a deny-only token). With the group enabled or absent the
// create goes on (measured for an elevated token and a standard account). The test
// turns the Windows test on and stands in for the token on every system. Mutation: drop the deniedTokenRefusal step of
// gitWorktreeCreateLocked, or answer "" in deniedTokenRefusal.
func TestCreateRefusesForADenyOnlyAdminsToken(t *testing.T) {
	requireGit(t)
	b := filepath.Join(realTempDir(t), "R")
	initTrustMain(t, b)
	oldOn, oldToken := networkLinkChecks, adminsDenyOnly
	t.Cleanup(func() { networkLinkChecks, adminsDenyOnly = oldOn, oldToken })
	networkLinkChecks = true
	adminsDenyOnly = func() bool { return true }
	buf := captureLogBuf(t)
	msg := "Claude couldn't check that `" + b + "` stays on a local drive because Windows didn't let your account open it or a folder above it, so git wasn't run. Give your account on the remote machine access to it and to the folders above it."
	wantCreateRefused(t, b, b, msg)
	if exists(filepath.Join(b, ".claude")) {
		t.Errorf("the create made %s", filepath.Join(b, ".claude"))
	}
	line := `[GitHandler] network-path check of "` + strings.ReplaceAll(b, `\`, `\\`) + `": could not determine where the path's links point: Access is denied.` + "\n"
	log := buf.String()
	if n := strings.Count(log, line); n != 1 {
		t.Errorf("got %d lines %q, want 1:\n%s", n, line, log)
	}
	if strings.Contains(log, shadowStateLine) {
		t.Errorf("the refused create ran the start test:\n%s", log)
	}
	adminsDenyOnly = func() bool { return false }
	r, _ := create(t, b)
	if strings.Contains(string(r.Result), "stays on a local drive") {
		t.Errorf("a token with the group got the refusal: %s", r.Result)
	}
	if n := strings.Count(buf.String(), "network-path check of"); n != 1 {
		t.Errorf("got %d network-path lines after the second create, want 1:\n%s", n, buf.String())
	}
}

// The token test runs only where the Windows network-path checks run. With them off,
// a deny-only token is not refused. Mutation: drop the networkLinkChecks gate of
// deniedTokenRefusal.
func TestCreateSkipsTheTokenTestWithoutTheWindowsChecks(t *testing.T) {
	requireGit(t)
	b := filepath.Join(realTempDir(t), "R")
	initTrustMain(t, b)
	oldOn, oldToken := networkLinkChecks, adminsDenyOnly
	t.Cleanup(func() { networkLinkChecks, adminsDenyOnly = oldOn, oldToken })
	networkLinkChecks = false
	adminsDenyOnly = func() bool { return true }
	r, _ := create(t, b)
	if strings.Contains(string(r.Result), "stays on a local drive") {
		t.Errorf("the token test ran without the Windows checks: %s", r.Result)
	}
}
