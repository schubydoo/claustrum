//go:build linux

package hostsweep

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The root of an accepted CLAUDE_SSH_RUN_FROM place. 13047a51 measured on Linux: a daemon
// at /opt/<p>/srv/<rev>/server, started with that place and a socket under another root,
// runs its pass. 87375cc7 logs "host cleaning off" there. The pass of 13047a51 ends an
// orphaned Claude Code group whose program is /opt/<p>/ccd-cli/2.0.1, with SIGTERM only.

// TestDeriveRootsTakesTheRootOfThePlace: the own executable under the root of the place
// keeps the cleaner on. With no place, the same executable turns it off with the line of
// the socket root.
func TestDeriveRootsTakesTheRootOfThePlace(t *testing.T) {
	const socket = "/home/u/.claude/remote/run/c1/rpc.sock"
	const place = "/opt/p/srv/0123456789abcdef0123456789abcdef01234567/server"
	r, err := deriveRoots(socket, place, true, place)
	if err != nil {
		t.Fatalf("deriveRoots with the place: %v", err)
	}
	if !slices.Equal(r.extra, []string{"/opt/p"}) || !slices.Equal(r.roots, []string{"/home/u/.claude/remote"}) {
		t.Errorf("roots = %v, extra = %v, want the socket root and /opt/p", r.roots, r.extra)
	}
	_, err = deriveRoots(socket, place, true, "")
	want := `executable "` + place + `" is not a deployed daemon under /home/u/.claude/remote/srv`
	if err == nil || err.Error() != want {
		t.Errorf("deriveRoots with no place = %v, want %q", err, want)
	}
	if r, err := deriveRoots(socket, "", false, "relative/srv/x/server"); err != nil || r.extra != nil {
		t.Errorf("a relative place gave extra %v, %v, want none", r.extra, err)
	}
	if r, err := deriveRoots(socket, "", false, "/opt/p/notsrv/x/server"); err != nil || r.extra != nil {
		t.Errorf("a place with no srv folder gave extra %v, %v, want none", r.extra, err)
	}
}

// TestPassEndsAnOrphanOfTheCLIOfThePlace: an orphan whose program sits in the ccd-cli of the
// root of the place gets the SIGTERM of its group and the CLI line (13047a51, measured on
// Linux). The pass has no SIGKILL for a group that ends on SIGTERM.
func TestPassEndsAnOrphanOfTheCLIOfThePlace(t *testing.T) {
	f := hcNewPassFixture(t)
	place := filepath.Join(t.TempDir(), "opt")
	f.c.roots.extra = []string{place}
	const hc = noSuchPid + 51
	hcFakeDaemonUID(t, f.proot, f.mk, f.link, hc, filepath.Join(place, "ccd-cli", "2.0.1"),
		[]string{"claude", "--output-format", "stream-json", "--verbose"}, true, "1", f.uid)
	hcPipeStdio(f.link, hc)
	buf := captureLogBuf(t)

	sum := f.c.Pass()

	if len(f.group) != 1 || f.group[0] != hc || len(f.single) != 0 || len(f.held) != 0 {
		t.Errorf("signals: group=%v single=%v held=%+v, want the group %d only", f.group, f.single, f.held, hc)
	}
	if want := fmt.Sprintf("[hostclean] ending orphaned Claude Code process group %d (its daemon is gone): SIGTERM\n", hc); !strings.Contains(buf.String(), want) {
		t.Errorf("log = %q, want %q", buf.String(), want)
	}
	if sum.orphanSignalled != 1 {
		t.Errorf("orphans signalled = %d, want 1", sum.orphanSignalled)
	}
}

// TestPassLeavesADaemonOfThePlace: a stranded daemon whose program sits in the srv of the
// root of the place gets no signal (13047a51, measured on Linux). Only the socket roots name
// a daemon binary for a signal.
func TestPassLeavesADaemonOfThePlace(t *testing.T) {
	f := hcNewPassFixture(t)
	place := filepath.Join(t.TempDir(), "opt")
	f.c.roots.extra = []string{place}
	const hs = noSuchPid + 52
	exe := filepath.Join(place, "srv", "v2", "server")
	hcFakeDaemonUID(t, f.proot, f.mk, f.link, hs, exe,
		[]string{exe, "-serve", "-socket", filepath.Join(f.runRoot, "gone-hs", rpcSockBasename)}, true, "1", f.uid)
	hcPipeStdio(f.link, hs)

	f.c.Pass()

	if len(f.held) != 0 || len(f.single) != 0 || len(f.group) != 0 {
		t.Errorf("signals: held=%+v single=%v group=%v, want none", f.held, f.single, f.group)
	}
}

// TestDeriveRootsTakesNoPlaceRootOffLinux: with the darwin answer of hcPlaceRoots, the
// place gives no extra root, and the executable there turns the cleaner off as on main.
func TestDeriveRootsTakesNoPlaceRootOffLinux(t *testing.T) {
	old := hcPlaceRoots
	t.Cleanup(func() { hcPlaceRoots = old })
	hcPlaceRoots = false
	const place = "/opt/p/srv/0123456789abcdef0123456789abcdef01234567/server"
	r, err := deriveRoots("/home/u/.claude/remote/run/c1/rpc.sock", place, true, place)
	if err == nil || r != nil {
		t.Errorf("deriveRoots = %+v, %v, want the executable refusal", r, err)
	}
}

// TestPassSparesTheseNearThePlace: with the root of the place, each process here is 31 min
// old and gets no signal (13047a51, measured on Linux). Only a stream-json orphan directly in
// the ccd-cli of the own root or of the place root gets the group SIGTERM.
func TestPassSparesTheseNearThePlace(t *testing.T) {
	const p = noSuchPid + 61
	stream := []string{"claude", "--output-format", "stream-json", "--verbose"}
	ticks := fmt.Sprint((100000 - 31*60) * 100)
	cases := []struct {
		name string
		exe  func(place, other string) string
		argv []string
	}{
		{"a binary one folder deeper", func(place, _ string) string { return filepath.Join(place, "ccd-cli", "2.0.3", "claude") }, stream},
		{"a binary with no stream-json", func(place, _ string) string { return filepath.Join(place, "ccd-cli", "2.0.1") }, []string{"claude", "--verbose"}},
		{"another folder of the place", func(place, _ string) string { return filepath.Join(place, "by", "idle") }, stream},
		{"the ccd-cli of another root", func(_, other string) string { return filepath.Join(other, "ccd-cli", "2.0.1") }, stream},
		{"an unrelated path", func(_, other string) string { return filepath.Join(other, "2.0.1") }, stream},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := hcNewPassFixture(t)
			place := filepath.Join(t.TempDir(), "opt")
			other := filepath.Join(t.TempDir(), "q")
			f.c.roots.extra = []string{place}
			hcFakeDaemonUID(t, f.proot, f.mk, f.link, p, tc.exe(place, other), tc.argv, true, ticks, f.uid)
			hcPipeStdio(f.link, p)

			f.c.Pass()

			if len(f.held) != 0 || len(f.single) != 0 || len(f.group) != 0 {
				t.Errorf("signals: held=%+v single=%v group=%v, want none", f.held, f.single, f.group)
			}
		})
	}
}
