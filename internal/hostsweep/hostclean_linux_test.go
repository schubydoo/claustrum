//go:build linux

package hostsweep

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/schubydoo/claustrum/internal/procinfo"
)

// fakeProc points procRoot at a temp tree and returns a helper to populate a pid's files.
// The tree has an empty locks file: a lock table that can be read and names no holder.
func fakeProc(t *testing.T) (root string, mk func(pid int, name, content string), link func(pid int, name, target string)) {
	t.Helper()
	root = t.TempDir()
	old := procRoot()
	t.Cleanup(func() { procinfo.SetRootForTest(old) })
	procinfo.SetRootForTest(root)
	if err := os.WriteFile(filepath.Join(root, "locks"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	mk = func(pid int, name, content string) {
		d := filepath.Join(root, strconv.Itoa(pid))
		if err := os.MkdirAll(filepath.Dir(filepath.Join(d, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link = func(pid int, name, target string) {
		p := filepath.Join(root, strconv.Itoa(pid), name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, p); err != nil {
			t.Fatal(err)
		}
	}
	return root, mk, link
}

func TestHcReadStat(t *testing.T) {
	_, mk, _ := fakeProc(t)
	// A running process: state R, ppid 1, pgid 42, starttime 9000 (field 22).
	mk(42, "stat", "42 (server) R 1 42 "+strings.Repeat("0 ", 16)+"9000 x")
	s := hcReadStat(42)
	if !s.ok || s.ppid != 1 || s.pgid != 42 || s.startTicks != "9000" || s.stopped {
		t.Errorf("running stat parsed wrong: %+v", s)
	}
	// A zombie is gone.
	mk(43, "stat", "43 (server) Z 1 43 "+strings.Repeat("0 ", 16)+"9000 x")
	if hcReadStat(43).ok {
		t.Error("zombie reported ok")
	}
	// A stopped process.
	mk(44, "stat", "44 (server) T 1 44 "+strings.Repeat("0 ", 16)+"9000 x")
	if s := hcReadStat(44); !s.ok || !s.stopped {
		t.Errorf("stopped process not flagged: %+v", s)
	}
	// Missing pid reads not-ok.
	if hcReadStat(999999).ok {
		t.Error("missing pid reported ok")
	}
}

func TestHcReadExeAndUptime(t *testing.T) {
	_, mk, link := fakeProc(t)
	link(42, "exe", "/opt/claude/srv/a/server (deleted)")
	if got := hcReadExe(42); got != "/opt/claude/srv/a/server" {
		t.Errorf("readExe = %q, want the path without the deleted suffix", got)
	}
	mk(0, "uptime", "12345.67 9999.00\n")
	// /proc/uptime lives at procRoot/uptime, not under a pid; write it directly.
	if err := os.WriteFile(filepath.Join(procRoot(), "uptime"), []byte("100.5 50.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	up, ok := hcUptime()
	if !ok || up != time.Duration(100.5*float64(time.Second)) {
		t.Errorf("uptime = %v ok=%v, want 100.5s", up, ok)
	}
}

func TestHcFdPredicates(t *testing.T) {
	_, _, link := fakeProc(t)
	link(42, "fd/0", "pipe:[111]")
	link(42, "fd/1", "pipe:[112]")
	link(42, "fd/2", "pipe:[113]")
	link(42, "fd/3", "/opt/claude/run/x/rpc.sock")
	link(42, "fd/4", "socket:[555]")
	if pipes, canRead, _ := hcStdioArePipes(42); !pipes || !canRead {
		t.Errorf("stdio pipes: pipes=%v canRead=%v, want true true", pipes, canRead)
	}
	if !hcHasFileOpen(42, "/opt/claude/run/x/rpc.sock") {
		t.Error("open file not detected")
	}
	if hcHasFileOpen(42, "/nope") {
		t.Error("false positive open file")
	}
	// A process whose stdout is not a pipe.
	link(43, "fd/0", "pipe:[1]")
	link(43, "fd/1", "/dev/null")
	if pipes, canRead, _ := hcStdioArePipes(43); pipes || !canRead {
		t.Errorf("non-pipe stdout: pipes=%v canRead=%v, want false true", pipes, canRead)
	}
}

func TestHcBusy(t *testing.T) {
	_, mk, link := fakeProc(t)
	link(42, "fd/4", "socket:[555]")
	// net/unix header + a connected (St 03) row for inode 555.
	mk(42, "net/unix", "Num RefCount Protocol Flags Type St Inode Path\n0000: 00000002 00000000 00000000 0001 03 555 /opt/claude/run/x/rpc.sock\n")
	if !hcBusy(42) {
		t.Error("connected client not detected as busy")
	}
	// A listening-only socket (St 01) is not busy.
	mk(43, "net/unix", "Num RefCount Protocol Flags Type St Inode Path\n0000: 00000002 00000000 00010000 0001 01 556 /x\n")
	link(43, "fd/4", "socket:[556]")
	if hcBusy(43) {
		t.Error("listen-only socket reported busy")
	}
}

func TestInspect(t *testing.T) {
	root, mk, link := fakeProc(t)
	// A fully inspectable, same-uid, same-namespace process.
	mk(42, "stat", "42 (server) R 1 42 "+strings.Repeat("0 ", 16)+"9000 x")
	mk(42, "status", "Name:\tserver\nUid:\t1000\t1000\t1000\t1000\n")
	mk(42, "cmdline", "/opt/claude/srv/a/server\x00--serve\x00")
	link(42, "exe", "/opt/claude/srv/a/server")
	link(42, "ns/pid", "pid:[4026531836]")
	link(42, "ns/mnt", "mnt:[4026531840]")
	if err := os.MkdirAll(filepath.Join(root, "self", "ns"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("pid:[4026531836]", filepath.Join(root, "self", "ns", "pid")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("mnt:[4026531840]", filepath.Join(root, "self", "ns", "mnt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "uptime"), []byte("100.0 50.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldUID := hcGetuid
	t.Cleanup(func() { hcGetuid = oldUID })
	hcGetuid = func() int { return 1000 }

	tr, res := inspect(42, false)
	if res != hcInspectOK {
		t.Fatalf("inspect result = %v, want OK", res)
	}
	if !tr.sameUID || !tr.sameNS {
		t.Errorf("sameUID=%v sameNS=%v, want both true", tr.sameUID, tr.sameNS)
	}
	if tr.exe != "/opt/claude/srv/a/server" || len(tr.argv) != 2 || tr.argv[1] != "--serve" {
		t.Errorf("exe/argv wrong: exe=%q argv=%v", tr.exe, tr.argv)
	}
	if tr.pgid != 42 || tr.startTicks != "9000" || !tr.haveAge {
		t.Errorf("pgid/startTicks/haveAge = %d/%q/%v, want 42/9000/true", tr.pgid, tr.startTicks, tr.haveAge)
	}

	// A different uid -> sameUID false.
	hcGetuid = func() int { return 4242 }
	if tr, _ := inspect(42, false); tr.sameUID {
		t.Error("sameUID true for a foreign uid")
	}
	// A gone process.
	if _, res := inspect(999999, false); res != hcInspectGone {
		t.Errorf("inspect(missing) = %v, want Gone", res)
	}
}

func TestHcDirIdle(t *testing.T) {
	runRoot, root := hcRunRoot(t)
	dir := filepath.Join(runRoot, "d")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	base := time.Now()
	if err := os.Chtimes(dir, base.Add(-time.Hour), base.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	idle, ok := hcDirIdle(root, "d", base)
	if !ok || idle < 55*time.Minute || idle > 65*time.Minute {
		t.Fatalf("idle=%v ok=%v, want ~1h", idle, ok)
	}
	// A recently-modified log file makes the dir active (small idle age).
	logf := filepath.Join(dir, hcLogName)
	if err := os.WriteFile(logf, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(logf, base.Add(-5*time.Minute), base.Add(-5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(dir, base.Add(-time.Hour), base.Add(-time.Hour)); err != nil {
		t.Fatal(err) // WriteFile bumped the dir mtime; reset it
	}
	if idle, _ := hcDirIdle(root, "d", base); idle < time.Minute || idle > 10*time.Minute {
		t.Errorf("idle=%v, want ~5min after a recent log write", idle)
	}
	if _, ok := hcDirIdle(root, "nope", base); ok {
		t.Error("missing dir reported readable")
	}
}

// hcFakeDaemon populates the fake procfs for a fully-inspectable daemon-like process: stat,
// status (uid 1000), cmdline, exe, matching pid+mnt namespaces, and (when marked) the
// daemon-child env marker. base is used to place the process's start in the past.
func hcFakeDaemon(t *testing.T, root string, mk func(int, string, string), link func(int, string, string), pid int, exe string, argv []string, marked bool, startTicks string) {
	hcFakeDaemonUID(t, root, mk, link, pid, exe, argv, marked, startTicks, 1000)
}

func hcFakeDaemonUID(t *testing.T, root string, mk func(int, string, string), link func(int, string, string), pid int, exe string, argv []string, marked bool, startTicks string, uid int) {
	t.Helper()
	mk(pid, "stat", strconv.Itoa(pid)+" (server) R 1 "+strconv.Itoa(pid)+" "+strings.Repeat("0 ", 16)+startTicks+" x")
	mk(pid, "status", fmt.Sprintf("Uid:\t%d\t%d\t%d\t%d\n", uid, uid, uid, uid))
	mk(pid, "cmdline", strings.Join(argv, "\x00")+"\x00")
	link(pid, "exe", exe)
	link(pid, "ns/pid", "pid:[4026531836]")
	link(pid, "ns/mnt", "mnt:[4026531840]")
	env := "PATH=/bin\x00"
	if marked {
		env += "CLAUDE_SSH_DAEMON_CHILD=1\x00"
	}
	mk(pid, "environ", env)
	// self namespaces (once).
	_ = os.MkdirAll(filepath.Join(root, "self", "ns"), 0o755)
	_ = os.Symlink("pid:[4026531836]", filepath.Join(root, "self", "ns", "pid"))
	_ = os.Symlink("mnt:[4026531840]", filepath.Join(root, "self", "ns", "mnt"))
	if _, err := os.Stat(filepath.Join(root, "uptime")); err != nil {
		_ = os.WriteFile(filepath.Join(root, "uptime"), []byte("100000.0 0.0\n"), 0o644)
	}
}

// hcTestCleaner builds a cleaner over one root and seams the clock, sleep and uid.
//
// The sleep ADVANCES the clock rather than doing nothing. Several of the cleaner's paths end
// in awaitLeaderExit, whose poll loop only terminates when the clock passes its deadline: with a
// frozen clock and a no-op sleep, a regression that lets control reach one of them makes the
// test HANG to the go test timeout instead of failing on its assertions (measured: a awaitLeaderExit
// over one live entry returns immediately with the advancing clock and panics at the 30s
// timeout with the frozen one). Advancing costs a passing test nothing, because a passing
// test reaches few sleeps or none.
func hcTestCleaner(t *testing.T, root string) *hostCleaner {
	t.Helper()
	oldClock, oldSleep, oldUID := hcClock, hcSleep, hcGetuid
	t.Cleanup(func() { hcClock, hcSleep, hcGetuid = oldClock, oldSleep, oldUID })
	// "now". Fake process starts are placed relative to it. It is a recent instant so a run
	// dir a test backdates against it keeps a positive mtime.
	now := time.Unix(1_700_000_000, 0)
	hcClock = func() time.Time { return now }
	hcSleep = func(d time.Duration) { now = now.Add(d) }
	hcGetuid = func() int { return 1000 }
	return &hostCleaner{
		roots:     &hostRoots{roots: []string{root}, daemonBin: "server"},
		ownSocket: "/opt/claude/run/self/rpc.sock",
		ownRunDir: "/opt/claude/run/self",
		selfPid:   999999,
	}
}

func TestVerifyListener(t *testing.T) {
	proot, mk, link := fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	_ = proot
	socket := "/opt/claude/run/x/rpc.sock"
	hcFakeDaemon(t, proot, mk, link, 42, "/opt/claude/srv/a/server", []string{"/opt/claude/srv/a/server", "--serve", "--socket", socket}, true, "9000")
	if reason := c.listenerRefusal(42, socket); reason != "" {
		t.Errorf("verified daemon rejected: %q", reason)
	}
	// Not our binary.
	hcFakeDaemon(t, proot, mk, link, 43, "/usr/bin/evil", []string{"/usr/bin/evil", "--serve", "--socket", socket}, true, "9000")
	if c.listenerRefusal(43, socket) == "" {
		t.Error("non-daemon binary accepted")
	}
	// Missing marker.
	hcFakeDaemon(t, proot, mk, link, 44, "/opt/claude/srv/a/server", []string{"/opt/claude/srv/a/server", "--serve", "--socket", socket}, false, "9000")
	if c.listenerRefusal(44, socket) == "" {
		t.Error("unmarked listener accepted")
	}
}

func mustInspect(t *testing.T, pid int) hcTracked {
	t.Helper()
	tr, res := inspect(pid, true)
	if res != hcInspectOK {
		t.Fatalf("inspect(%d) = %v", pid, res)
	}
	return tr
}

func TestJudgeOrphan(t *testing.T) {
	proot, mk, link := fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	_ = proot
	// An old, marked stream-json process with readable descriptors -> reap.
	hcFakeDaemon(t, proot, mk, link, 60, "/opt/claude/ccd-cli/2.1.0", []string{"claude", "--output-format=stream-json"}, true, "100")
	hcPipeStdio(link, 60)
	tr, _ := inspect(60, true)
	if reap, _ := c.decideReap(tr); !reap {
		t.Error("old marked stream-json orphan not reaped")
	}
	// No stream-json -> silent skip.
	hcFakeDaemon(t, proot, mk, link, 61, "/opt/claude/ccd-cli/2.1.0", []string{"claude", "--interactive"}, true, "100")
	tr, _ = inspect(61, true)
	if reap, reason := c.decideReap(tr); reap || reason != "" {
		t.Errorf("non-stream process judged orphan: reap=%v reason=%q", reap, reason)
	}
	// Missing marker -> silent skip.
	hcFakeDaemon(t, proot, mk, link, 62, "/opt/claude/ccd-cli/2.1.0", []string{"claude", "--output-format=stream-json"}, false, "100")
	tr, _ = inspect(62, true)
	if reap, _ := c.decideReap(tr); reap {
		t.Error("unmarked stream process judged orphan")
	}
	// A young stream-json orphan (start-ticks near the fake uptime, so age ~100s) is left alone.
	hcFakeDaemon(t, proot, mk, link, 63, "/opt/claude/ccd-cli/2.1.0", []string{"claude", "--output-format=stream-json"}, true, "9990000")
	hcPipeStdio(link, 63)
	tr, _ = inspect(63, true)
	if reap, _ := c.decideReap(tr); reap {
		t.Error("young orphan reaped; the age gate must spare it")
	}
	// A stream-json process running a binary that is not one of our deployed CLI binaries is
	// skipped even with the marker and the right argv (an unrelated same-user process that
	// merely inherited the marker must not be ended).
	hcFakeDaemon(t, proot, mk, link, 64, "/usr/bin/claude", []string{"claude", "--output-format=stream-json"}, true, "100")
	hcPipeStdio(link, 64)
	if reap, _ := c.decideReap(mustInspect(t, 64)); reap {
		t.Error("a non-deployed-binary stream process was judged an orphan")
	}
	// A stream-json process in another namespace is skipped.
	hcFakeDaemon(t, proot, mk, link, 65, "/opt/claude/ccd-cli/2.1.0", []string{"claude", "--output-format=stream-json"}, true, "100")
	hcPipeStdio(link, 65)
	_ = os.Remove(filepath.Join(proot, "65", "ns", "pid"))
	if err := os.Symlink("pid:[9999999]", filepath.Join(proot, "65", "ns", "pid")); err != nil {
		t.Fatal(err)
	}
	if reap, _ := c.decideReap(mustInspect(t, 65)); reap {
		t.Error("a foreign-namespace stream process was judged an orphan")
	}
	// A stream-json process owned by another user is skipped.
	hcFakeDaemonUID(t, proot, mk, link, 66, "/opt/claude/ccd-cli/2.1.0", []string{"claude", "--output-format=stream-json"}, true, "100", 4242)
	hcPipeStdio(link, 66)
	if reap, _ := c.decideReap(mustInspect(t, 66)); reap {
		t.Error("a foreign-uid stream process was judged an orphan")
	}
}

func TestVerifyListenerGates(t *testing.T) {
	proot, mk, link := fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude") // hcGetuid = 1000
	socket := "/opt/claude/run/x/rpc.sock"
	argv := []string{"/opt/claude/srv/a/server", "--serve", "--socket", socket}

	// A listener owned by another user is rejected.
	hcFakeDaemonUID(t, proot, mk, link, 90, "/opt/claude/srv/a/server", argv, true, "1", 4242)
	if c.listenerRefusal(90, socket) == "" {
		t.Error("a foreign-uid listener was verified")
	}
	// A listener in another namespace is rejected.
	hcFakeDaemonUID(t, proot, mk, link, 91, "/opt/claude/srv/a/server", argv, true, "1", 1000)
	_ = os.Remove(filepath.Join(proot, "91", "ns", "pid"))
	if err := os.Symlink("pid:[9999999]", filepath.Join(proot, "91", "ns", "pid")); err != nil {
		t.Fatal(err)
	}
	if c.listenerRefusal(91, socket) == "" {
		t.Error("a foreign-namespace listener was verified")
	}
	// A listener whose argv0 basename is "server" but whose exe is not a deployed daemon (not
	// under <root>/srv) is rejected by the binary gate, not merely by the argv gate.
	hcFakeDaemonUID(t, proot, mk, link, 92, "/tmp/server", argv, true, "1", 1000)
	if c.listenerRefusal(92, socket) == "" {
		t.Error("a non-deployed-binary listener was verified")
	}
}

func TestEndGroupsTwoPhase(t *testing.T) {
	root, mk, _ := fakeProc(t)
	oldKill, oldClock, oldSleep := procinfo.KillGroupForTest(), hcClock, hcSleep
	t.Cleanup(func() { procinfo.SetKillGroupForTest(oldKill); hcClock, hcSleep = oldClock, oldSleep })
	now := time.Unix(0, 0)
	hcClock = func() time.Time { return now }
	hcSleep = func(d time.Duration) { now = now.Add(d) }
	var terms, kills []int
	procinfo.SetKillGroupForTest(func(pid int, sig syscall.Signal) error {
		switch sig {
		case syscall.SIGTERM:
			terms = append(terms, pid)
			if pid == noSuchPid+2001 {
				_ = os.RemoveAll(filepath.Join(root, "1073743825")) // g1 exits during the grace
			}
		case syscall.SIGKILL:
			kills = append(kills, pid)
		case 0: // hcGroupExists probe: the group exists iff its leader pid is still present
			if _, err := os.Stat(filepath.Join(root, strconv.Itoa(pid))); err != nil {
				return syscall.ESRCH
			}
		}
		return nil
	})
	// Both are live at SIGTERM time (present in procfs, matching pgid+start-ticks). g1 exits
	// during the grace; g2 stays alive and survives SIGKILL.
	mk(noSuchPid+2001, "stat", "1073743825 (x) R 1 1073743825 "+strings.Repeat("0 ", 16)+"5 x")
	mk(noSuchPid+2002, "stat", "1073743826 (x) R 1 1073743826 "+strings.Repeat("0 ", 16)+"5 x")
	groups := []hcGroup{
		{tracked: tracked{pid: noSuchPid + 2001, pgid: noSuchPid + 2001, startTicks: "5"}}, // exits during the grace
		{tracked: tracked{pid: noSuchPid + 2002, pgid: noSuchPid + 2002, startTicks: "5"}}, // alive throughout
	}
	sig, surv := endGroupsTwoPhase(groups, "orphan")
	if sig != 2 {
		t.Errorf("signalled=%d, want 2", sig)
	}
	if len(kills) != 1 || kills[0] != noSuchPid+2002 {
		t.Errorf("SIGKILL = %v, want [1073743826] (1073743825 exited in the grace)", kills)
	}
	if surv != 1 {
		t.Errorf("survived=%d, want 1", surv)
	}
}

func TestTidyRunDirsRemoveAndUndo(t *testing.T) {
	proot, _, _ := fakeProc(t)
	_ = proot
	c := hcTestCleaner(t, "/opt/claude")
	oldDial, oldRen, oldRm := hcDial, hcRename, hcRemoveAll
	t.Cleanup(func() { hcDial, hcRename, hcRemoveAll = oldDial, oldRen, oldRm })

	// Socket does not answer, no lock -> the dir is removed (rename then RemoveAll).
	hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT} }
	var renamed, removed []string
	hcRename = func(_ *os.Root, from, to string) error { renamed = append(renamed, from+"=>"+to); return nil }
	hcRemoveAll = func(_ *os.Root, p string) error { removed = append(removed, p); return nil }
	var sum hcSummary
	runRoot, root := hcRunRoot(t)
	e := hcEntry(t, runRoot, root, "stale", 40*24*time.Hour)
	c.sweepRunFolders([]staleRunFolder{e}, &sum)
	if sum.runDirsRemoved != 1 || len(removed) != 1 {
		t.Errorf("stale dir not removed: removed=%v sum=%d", removed, sum.runDirsRemoved)
	}
	// A fresh dir (idle below the threshold) is left alone, with no line about it.
	sum = hcSummary{}
	removed = nil
	buf := captureLogBuf(t)
	c.sweepRunFolders([]staleRunFolder{hcEntry(t, runRoot, root, "fresh", time.Hour)}, &sum)
	if sum.runDirsRemoved != 0 || len(removed) != 0 {
		t.Errorf("fresh dir was removed: removed=%v", removed)
	}
	if got := buf.String(); strings.Contains(got, "[hostclean]") {
		t.Errorf("log for a fresh dir = %q, want no cleaner line", got)
	}
}

// TestTidyIdleAgeIsThirtyDays: one tidy call with a folder that is 29 days idle and one
// that is 31 days idle. The first stays and the second goes.
func TestTidyIdleAgeIsThirtyDays(t *testing.T) {
	fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	oldDial, oldRen, oldRm := hcDial, hcRename, hcRemoveAll
	t.Cleanup(func() { hcDial, hcRename, hcRemoveAll = oldDial, oldRen, oldRm })
	hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT} }
	hcRename = func(*os.Root, string, string) error { return nil }
	var removed []string
	hcRemoveAll = func(_ *os.Root, p string) error { removed = append(removed, p); return nil }
	runRoot, root := hcRunRoot(t)
	entries := []staleRunFolder{
		hcEntry(t, runRoot, root, "d29", 29*24*time.Hour),
		hcEntry(t, runRoot, root, "d31", 31*24*time.Hour),
	}
	var sum hcSummary
	c.sweepRunFolders(entries, &sum)
	if sum.runDirsRemoved != 1 || len(removed) != 1 || !strings.HasPrefix(removed[0], "d31"+hcStagingMarker) {
		t.Errorf("removed = %v (summary %d), want only the 31-day folder", removed, sum.runDirsRemoved)
	}
}

// TestTidyKeepsADirThatCameBackAfterTheProbes: a 40-day folder passes the first two age
// reads. Its log file then gets a write while the tidy probes the socket. The last age
// read sees that, and the folder stays, with the "in use again" line.
func TestTidyKeepsADirThatCameBackAfterTheProbes(t *testing.T) {
	fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	oldDial, oldRen, oldRm := hcDial, hcRename, hcRemoveAll
	t.Cleanup(func() { hcDial, hcRename, hcRemoveAll = oldDial, oldRen, oldRm })
	runRoot, root := hcRunRoot(t)
	e := hcEntry(t, runRoot, root, "back", 40*24*time.Hour)
	hcDial = func(string) (net.Conn, error) {
		// The folder comes back into use during the socket probe.
		logFile := filepath.Join(e.dirPath, hcLogName)
		if err := os.WriteFile(logFile, []byte("x\n"), 0o600); err != nil {
			t.Error(err)
		}
		hcBackdate(t, logFile, 0)
		return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT}
	}
	var renamed, removed []string
	hcRename = func(_ *os.Root, from, to string) error { renamed = append(renamed, from+"=>"+to); return nil }
	hcRemoveAll = func(_ *os.Root, p string) error { removed = append(removed, p); return nil }
	buf := captureLogBuf(t)
	var sum hcSummary
	c.sweepRunFolders([]staleRunFolder{e}, &sum)
	if sum.runDirsRemoved != 0 || len(renamed) != 0 || len(removed) != 0 {
		t.Errorf("renamed %v, removed %v (summary %d), want the folder untouched", renamed, removed, sum.runDirsRemoved)
	}
	if want := fmt.Sprintf("[hostclean] run dir %q: kept, in use again since this pass listed it\n", e.dirPath); !strings.Contains(buf.String(), want) {
		t.Errorf("log = %q, want the line %q", buf.String(), want)
	}
}

// hcSeamSignals records single-pid and group signals and removes a pid's fake-procfs entry
// on any signal, so awaitLeaderExit sees the process exit. It also seams the clock/sleep.
func hcSeamSignals(t *testing.T, root string) (single, group *[]int) {
	t.Helper()
	var s, g []int
	oldSig, oldGrp, oldClock, oldSleep, oldHeld := hcHoldPid, procinfo.KillGroupForTest(), hcClock, hcSleep, hcHoldStranded
	t.Cleanup(func() {
		procinfo.SetKillGroupForTest(oldGrp)
		hcHoldPid, hcClock, hcSleep, hcHoldStranded = oldSig, oldClock, oldSleep, oldHeld
	})
	now := time.Unix(2_000_000, 0)
	hcClock = func() time.Time { return now }
	hcSleep = func(d time.Duration) { now = now.Add(d) }
	die := func(pid int) { _ = os.RemoveAll(filepath.Join(root, strconv.Itoa(pid))) }
	hcHoldPid = holdWith(func(pid int, sig syscall.Signal) error { s = append(s, pid); die(pid); return nil })
	hcHoldStranded = holdByFDWith(func(pid int, sig syscall.Signal) error { s = append(s, pid); die(pid); return nil })
	procinfo.SetKillGroupForTest(func(pid int, sig syscall.Signal) error {
		if sig == 0 { // hcGroupExists probe: the group exists iff its leader pid is still present
			if _, err := os.Stat(filepath.Join(root, strconv.Itoa(pid))); err != nil {
				return syscall.ESRCH
			}
			return nil
		}
		g = append(g, pid)
		die(pid)
		return nil
	})
	return &s, &g
}

func TestSummaryString(t *testing.T) {
	if (hcSummary{}).String() != "nothing to do" {
		t.Errorf("empty summary = %q, want %q", hcSummary{}.String(), "nothing to do")
	}
	// The counts of the stranded step, as in the 87375cc7 and 13047a51 rows on Linux.
	s := hcSummary{strandedSignalled: 3, strandedEnded: 2, strandedSurvived: 1, strandedLeftover: 4, orphanSignalled: 2, runDirsRemoved: 1}
	want := "stranded daemons signalled 3 (ended 2, survived 1) plus 4 process(es)/group(s) they left behind; orphaned Claude Code groups signalled 2 (survived 0); abandoned daemons retired 0; dead run dirs removed 1; candidates left undecided 0"
	if s.String() != want {
		t.Errorf("summary = %q, want %q", s.String(), want)
	}
}

func TestRetireAbandoned(t *testing.T) {
	proot, mk, link := fakeProc(t)
	single, _ := hcSeamSignals(t, proot) // seams clock+sleep+signals
	oldUID := hcGetuid
	t.Cleanup(func() { hcGetuid = oldUID })
	hcGetuid = func() int { return 1000 }
	c := &hostCleaner{roots: &hostRoots{roots: []string{"/opt/claude"}, daemonBin: "server"}, selfPid: 999999}
	socket := "/opt/claude/run/x/rpc.sock"
	// A verifiable, old, marked daemon that exits on SIGTERM -> retired.
	hcFakeDaemon(t, proot, mk, link, noSuchPid+4000, "/opt/claude/srv/a/server", []string{"/opt/claude/srv/a/server", "--serve", "--socket", socket}, true, "1")
	link(noSuchPid+4000, "fd/1", "/dev/null") // readable connections, none a client
	if !hcRetire(c, noSuchPid+4000, socket) {
		t.Error("verifiable daemon not retired")
	}
	if len(*single) != 1 || (*single)[0] != noSuchPid+4000 {
		t.Errorf("SIGTERM = %v, want [1073745824]", *single)
	}
	// An unverifiable (unmarked) daemon is left running.
	hcFakeDaemon(t, proot, mk, link, 4001, "/opt/claude/srv/a/server", []string{"/opt/claude/srv/a/server", "--serve", "--socket", socket}, false, "1")
	if hcRetire(c, 4001, socket) {
		t.Error("unverifiable daemon retired")
	}
}

func TestRunDirsAndUndoRename(t *testing.T) {
	// listRunFolders enumerates real dirs under a temp root.
	base := t.TempDir()
	runRoot := filepath.Join(base, "run")
	for _, name := range []string{"a", "b"} {
		if err := os.MkdirAll(filepath.Join(runRoot, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	oldClock := hcClock
	t.Cleanup(func() { hcClock = oldClock })
	hcClock = time.Now
	c := &hostCleaner{roots: &hostRoots{roots: []string{base}}}
	dirs, done := c.listRunFolders()
	defer done()
	if len(dirs) != 2 {
		t.Errorf("listRunFolders = %d entries, want 2", len(dirs))
	}

	// restoreRunFolder renames the staging dir back, inside the run root.
	oldRen := hcRename
	t.Cleanup(func() { hcRename = oldRen })
	var renamed string
	hcRename = func(_ *os.Root, from, to string) error { renamed = from + "=>" + to; return nil }
	c.restoreRunFolder(staleRunFolder{name: "x", dirPath: "/opt/claude/run/x"}, "x.removing-1-1", "a socket appeared in it during removal")
	if renamed != "x.removing-1-1=>x" {
		t.Errorf("restoreRunFolder = %q", renamed)
	}
}

func TestKeepalive(t *testing.T) {
	oldCh, oldClock := hcChtimes, hcClock
	t.Cleanup(func() { hcChtimes, hcClock = oldCh, oldClock })
	hcClock = func() time.Time { return time.Unix(5, 0) }
	var touched string
	hcChtimes = func(p string, _, _ time.Time) error { touched = p; return nil }
	c := &hostCleaner{ownRunDir: "/opt/claude/run/self"}
	c.Keepalive()
	if touched != "/opt/claude/run/self" {
		t.Errorf("Keepalive touched %q, want the own run dir", touched)
	}
}

func TestPassSelfProbeBail(t *testing.T) {
	oldDial := hcDial
	t.Cleanup(func() { hcDial = oldDial })
	hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT} }
	c := &hostCleaner{roots: &hostRoots{roots: []string{"/opt/claude"}}, ownSocket: "/opt/claude/run/self/rpc.sock", selfPid: 1}
	if sum := c.Pass(); sum != (hcSummary{}) {
		t.Errorf("Pass should bail (empty summary) when its own socket does not answer; got %+v", sum)
	}
}

func TestEndGroupsWrapper(t *testing.T) {
	root, mk, _ := fakeProc(t)
	_, group := hcSeamSignals(t, root)
	c := &hostCleaner{}
	var sum hcSummary
	mk(noSuchPid+6001, "stat", "1073747825 (x) R 1 1073747825 "+strings.Repeat("0 ", 16)+"1 x") // live at signal time; dies on SIGTERM
	c.endGroups([]hcGroup{{tracked: tracked{pid: noSuchPid + 6001, pgid: noSuchPid + 6001, startTicks: "1"}}}, &sum)
	if sum.orphanSignalled != 1 {
		t.Errorf("orphanSignalled=%d, want 1", sum.orphanSignalled)
	}
	if len(*group) == 0 || (*group)[0] != noSuchPid+6001 {
		t.Errorf("group not signaled: %v", *group)
	}
}

// TestEndGroupsTwoPhaseForeignOwner covers the EPERM ("belongs to another owner") arm.
func TestEndGroupsTwoPhaseForeignOwner(t *testing.T) {
	_, mk, _ := fakeProc(t)
	oldGrp, oldClock, oldSleep := procinfo.KillGroupForTest(), hcClock, hcSleep
	t.Cleanup(func() { procinfo.SetKillGroupForTest(oldGrp); hcClock, hcSleep = oldClock, oldSleep })
	now := time.Unix(9_100_000, 0)
	hcClock = func() time.Time { return now }
	hcSleep = func(d time.Duration) { now = now.Add(d) }
	procinfo.SetKillGroupForTest(func(_ int, sig syscall.Signal) error {
		if sig == 0 {
			return nil
		}
		return syscall.EPERM
	})
	mk(noSuchPid+8100, "stat", "1073749924 (x) R 1 1073749924 "+strings.Repeat("0 ", 16)+"1 x")
	sig, _ := endGroupsTwoPhase([]hcGroup{{tracked: tracked{pid: noSuchPid + 8100, pgid: noSuchPid + 8100, startTicks: "1"}}}, "orphan")
	if sig != 0 {
		t.Errorf("signalled=%d, want 0 (EPERM: not ours)", sig)
	}
}

// TestTidyRunDirsKeepBranches covers the socket-inconclusive and lock-indeterminate keeps.
func TestTidyRunDirsKeepBranches(t *testing.T) {
	proot, _, _ := fakeProc(t)
	_ = proot
	c := hcTestCleaner(t, "/opt/claude")
	oldDial, oldRm := hcDial, hcRemoveAll
	t.Cleanup(func() { hcDial, hcRemoveAll = oldDial, oldRm })
	removed := 0
	hcRemoveAll = func(*os.Root, string) error { removed++; return nil }

	// Socket probe inconclusive (a dial error that is not missing/refused/wrong-type) -> keep.
	hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.EIO} }
	var sum hcSummary
	c.sweepRunFolders([]staleRunFolder{hcNewEntry(t, "u", 40*24*time.Hour)}, &sum)
	if removed != 0 {
		t.Errorf("dir kept-on-inconclusive-socket was removed (removed=%d)", removed)
	}
	// Socket dead but the lock state is indeterminate (a directory in place of daemon.lock) -> keep.
	hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT} }
	ev := hcNewEntry(t, "v", 40*24*time.Hour)
	if err := os.Mkdir(filepath.Join(ev.dirPath, runDirLockName), 0o755); err != nil {
		t.Fatal(err)
	}
	hcBackdate(t, ev.dirPath, 40*24*time.Hour)
	sum = hcSummary{}
	c.sweepRunFolders([]staleRunFolder{ev}, &sum)
	if removed != 0 || sum.runDirsRemoved != 0 {
		t.Errorf("dir kept-on-indeterminate-lock was removed (removed=%d)", removed)
	}
}

// TestRemoveRunDirErrors covers the rename-failed and remove-failed arms (the dir is kept).
func TestRemoveRunDirErrors(t *testing.T) {
	proot, _, _ := fakeProc(t)
	_ = proot
	c := hcTestCleaner(t, "/opt/claude")
	oldDial, oldRen, oldRm := hcDial, hcRename, hcRemoveAll
	t.Cleanup(func() { hcDial, hcRename, hcRemoveAll = oldDial, oldRen, oldRm })
	hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT} }

	// Rename for staging fails -> the dir is kept, RemoveAll is never called.
	hcRename = func(*os.Root, string, string) error { return syscall.EACCES }
	removed := 0
	hcRemoveAll = func(*os.Root, string) error { removed++; return nil }
	var sum hcSummary
	c.sweepRunFolders([]staleRunFolder{hcNewEntry(t, "r", 40*24*time.Hour)}, &sum)
	if removed != 0 || sum.runDirsRemoved != 0 {
		t.Errorf("rename-failed dir was still removed (removed=%d)", removed)
	}
	// Rename succeeds but RemoveAll fails -> not counted as removed.
	hcRename = func(*os.Root, string, string) error { return nil }
	hcRemoveAll = func(*os.Root, string) error { return syscall.EIO }
	sum = hcSummary{}
	c.sweepRunFolders([]staleRunFolder{hcNewEntry(t, "s", 40*24*time.Hour)}, &sum)
	if sum.runDirsRemoved != 0 {
		t.Errorf("remove-failed dir counted as removed: %d", sum.runDirsRemoved)
	}
}

// TestHcReadersMalformed covers the error arms of the small /proc readers.
func TestHcReadersMalformed(t *testing.T) {
	root, mk, link := fakeProc(t)
	// hcUptime: missing and malformed both report not-ok.
	if _, ok := hcUptime(); ok {
		t.Error("hcUptime with no /proc/uptime reported ok")
	}
	if err := os.WriteFile(filepath.Join(root, "uptime"), []byte("garbage\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := hcUptime(); ok {
		t.Error("hcUptime on garbage reported ok")
	}
	// hcReadExe: a missing exe link reads empty.
	if got := hcReadExe(4242); got != "" {
		t.Errorf("hcReadExe(missing) = %q, want empty", got)
	}
	// hcReadUID: a status file with no Uid line yields not-ok.
	mk(50, "status", "Name:\tx\n")
	if _, ok := hcReadUID(50); ok {
		t.Error("hcReadUID with no Uid line reported ok")
	}
	// hcReadStat on a truncated (<20 field) line is not ok.
	mk(51, "stat", "51 (x) R 1 51 too short")
	if hcReadStat(51).ok {
		t.Error("hcReadStat on a short line reported ok")
	}
	// splitNul: an all-NUL (or empty) buffer yields nil; a delimited one splits.
	if got := splitNul("\x00\x00"); got != nil {
		t.Errorf("splitNul(all-nul) = %v, want nil", got)
	}
	if got := splitNul("a\x00b\x00"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("splitNul = %v, want [a b]", got)
	}
	_ = link
}

func TestTidyRunDirsKeepOnLock(t *testing.T) {
	proot, _, _ := fakeProc(t)
	_ = proot
	c := hcTestCleaner(t, "/opt/claude")
	oldDial := hcDial
	t.Cleanup(func() { hcDial = oldDial })
	hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT} }
	// A stale dir whose daemon.lock is held by a live process -> kept.
	ex := hcNewEntry(t, "x", 40*24*time.Hour)
	dir := ex.dirPath
	lockPath := filepath.Join(dir, runDirLockName)
	if err := os.WriteFile(lockPath, []byte(`{"pid":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	fi, _ := os.Stat(lockPath)
	st := fi.Sys().(*syscall.Stat_t)
	major, minor := hcDevMajorMinor(st.Dev)
	locks := "1: POSIX ADVISORY WRITE 1 " + fmt.Sprintf("%02x:%02x:%d", major, minor, st.Ino) + " 0 EOF\n"
	if err := os.WriteFile(filepath.Join(proot, "locks"), []byte(locks), 0o644); err != nil {
		t.Fatal(err)
	}
	var sum hcSummary
	oldRm := hcRemoveAll
	t.Cleanup(func() { hcRemoveAll = oldRm })
	removed := 0
	hcRemoveAll = func(*os.Root, string) error { removed++; return nil }
	hcBackdate(t, dir, 40*24*time.Hour)
	c.sweepRunFolders([]staleRunFolder{ex}, &sum)
	if removed != 0 || sum.runDirsRemoved != 0 {
		t.Errorf("dir with a held lock was removed (removed=%d)", removed)
	}
}

// newFakePeerConn returns a real connected *net.UnixConn to a throwaway listener. Its
// SO_PEERCRED peer is this test process, which judgeDaemon then fails to verify against the
// fake /proc (that pid is not in the fake tree), exercising the socket-answered-by-an-
// unverifiable-peer spare branch. SO_PEERCRED cannot be forged, so the peer pid/uid are real.
func newFakePeerConn(t *testing.T) net.Conn {
	t.Helper()
	dir := t.TempDir()
	addr := filepath.Join(dir, "s.sock")
	ln, err := net.Listen("unix", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		c, e := ln.Accept()
		if e == nil {
			c.Close()
		}
	}()
	conn, err := net.Dial("unix", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func TestStart(t *testing.T) {
	oldCh, oldClock, oldSleep := hcChtimes, hcClock, hcSleep
	t.Cleanup(func() { hcChtimes, hcClock, hcSleep = oldCh, oldClock, oldSleep })
	hcClock = time.Now
	var chtimes int32
	hcChtimes = func(string, time.Time, time.Time) error { atomic.AddInt32(&chtimes, 1); return nil }
	// Start's two loops have no cancellation path — they are fire-and-forget in production —
	// so the stub has to end them itself. Parking them in a bare select{} leaked two
	// goroutines per run of this test, which at -count=N accumulates. Each now parks on
	// stop, and runtime.Goexit ends the goroutine from inside the loop once the test closes
	// it.
	reached := make(chan struct{}, 4)
	stop := make(chan struct{})
	hcSleep = func(time.Duration) {
		reached <- struct{}{} // signal, then wait for the test to release us
		<-stop
		runtime.Goexit()
	}
	c := &hostCleaner{roots: &hostRoots{roots: []string{"/x"}}, ownSocket: "/x/run/self/rpc.sock", ownRunDir: "/x/run/self", selfPid: 1}
	c.Start()
	timeout := time.After(3 * time.Second)
	for i := 0; i < 2; i++ { // both goroutines reach their first sleep
		select {
		case <-reached:
		case <-timeout:
			t.Fatal("Start goroutines did not reach their first sleep")
		}
	}

	// Both loops are parked, so this count includes them. The teardown waits for it to drop
	// by two, which is the only thing that actually shows the goroutines ENDED: a signal
	// sent from inside the stub would arrive before runtime.Goexit runs, so a change that
	// dropped the Goexit would still deliver it while the loops spun on. Nothing else in
	// this package runs in parallel, so the count is stable apart from these two.
	parked := runtime.NumGoroutine()
	t.Cleanup(func() {
		close(stop)
		deadline := time.Now().Add(5 * time.Second)
		for runtime.NumGoroutine() > parked-2 {
			if time.Now().After(deadline) {
				t.Errorf("the 2 cleaner goroutines did not exit after the stop signal: %d goroutines, want %d",
					runtime.NumGoroutine(), parked-2)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	})

	if atomic.LoadInt32(&chtimes) == 0 {
		t.Error("Start did not run Keepalive")
	}
}

func TestJudgeOrphanBranches(t *testing.T) {
	proot, mk, link := fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	// Stopped process -> reason.
	hcFakeDaemon(t, proot, mk, link, 80, "/opt/claude/ccd-cli/2.1.0", []string{"claude", "--output-format=stream-json"}, true, "1")
	mk(80, "stat", "80 (claude) T 1 80 "+strings.Repeat("0 ", 16)+"1 x") // T = stopped
	tr, _ := inspect(80, true)
	if reap, reason := c.decideReap(tr); reap || reason == "" {
		t.Errorf("stopped orphan: reap=%v reason=%q, want a spare reason", reap, reason)
	}
	// Unreadable command line -> reason. Build a tracked that passes the identity gates (our uid,
	// our namespace, a deployed CLI binary) but has no argv, old, marked env.
	old := hcTracked{pid: 81, sameUID: true, sameNS: true, exe: "/opt/claude/ccd-cli/2.1.0", haveAge: true, startWall: hcClock().Add(-time.Hour), env: []string{hcDaemonChildMarker}}
	if reap, reason := c.decideReap(old); reap || reason == "" {
		t.Errorf("nil-argv orphan: reap=%v reason=%q, want a spare reason", reap, reason)
	}
}

func TestRemoveRunDirUndoOnReappear(t *testing.T) {
	proot, _, _ := fakeProc(t)
	_ = proot
	c := hcTestCleaner(t, "/opt/claude")
	oldDial, oldRen, oldRm := hcDial, hcRename, hcRemoveAll
	t.Cleanup(func() { hcDial, hcRename, hcRemoveAll = oldDial, oldRen, oldRm })
	var renames []string
	removed := 0
	hcRename = func(r *os.Root, from, to string) error {
		renames = append(renames, from+"=>"+to)
		if err := r.Rename(from, to); err != nil {
			return err
		}
		if len(renames) == 1 { // a socket appears in the staged dir inside the rename window
			return os.WriteFile(filepath.Join(r.Name(), to, rpcSockBasename), nil, 0o600)
		}
		return nil
	}
	hcRemoveAll = func(*os.Root, string) error { removed++; return nil }
	// The tidy saw no socket (missing), and one appeared after the rename: undo.
	e := hcNewEntry(t, "x", 40*24*time.Hour)
	buf := captureLogBuf(t)
	if c.removeRunDir(e, false, hcSockMissing) {
		t.Error("removeRunDir returned true despite a socket appearing")
	}
	// The line captured on Linux (issue 429).
	if want := fmt.Sprintf("[hostclean] run dir %q: kept, a socket appeared in it during removal\n", e.dirPath); !strings.Contains(buf.String(), want) {
		t.Errorf("log = %q, want %q", buf.String(), want)
	}
	if removed != 0 {
		t.Error("RemoveAll ran despite the undo")
	}
	if len(renames) != 2 { // rename aside, then rename back
		t.Errorf("expected a rename and an undo rename, got %v", renames)
	}
	if _, err := os.Stat(e.dirPath); err != nil {
		t.Errorf("the run dir is not back under its name: %v", err)
	}
}

func TestRetireAbandonedLeftRunning(t *testing.T) {
	proot, mk, link := fakeProc(t)
	// Signals recorded but the process does NOT die (no die-on-signal), so it survives the grace.
	oldSig, oldClock, oldSleep, oldUID := hcHoldPid, hcClock, hcSleep, hcGetuid
	t.Cleanup(func() { hcHoldPid, hcClock, hcSleep, hcGetuid = oldSig, oldClock, oldSleep, oldUID })
	now := time.Unix(3_000_000, 0)
	hcClock = func() time.Time { return now }
	hcSleep = func(d time.Duration) { now = now.Add(d) }
	hcGetuid = func() int { return 1000 }
	var sent []syscall.Signal
	hcHoldPid = holdWith(func(_ int, sig syscall.Signal) error { sent = append(sent, sig); return nil }) // no death
	socket := "/opt/claude/run/x/rpc.sock"
	hcFakeDaemon(t, proot, mk, link, noSuchPid+4100, "/opt/claude/srv/a/server", []string{"/opt/claude/srv/a/server", "--serve", "--socket", socket}, true, "1")
	link(noSuchPid+4100, "fd/1", "/dev/null") // readable connections, none a client
	c := &hostCleaner{roots: &hostRoots{roots: []string{"/opt/claude"}, daemonBin: "server"}, selfPid: 999999}
	if hcRetire(c, noSuchPid+4100, socket) {
		t.Error("daemon that outlived SIGTERM was reported retired")
	}
	// The retire sends one SIGTERM and nothing more. It does not escalate.
	if len(sent) != 1 || sent[0] != syscall.SIGTERM {
		t.Errorf("signals to the daemon = %v, want exactly one SIGTERM", sent)
	}
}

func TestTrackedFate(t *testing.T) {
	_, mk, _ := fakeProc(t)
	mk(42, "stat", "42 (server) R 1 42 "+strings.Repeat("0 ", 16)+"9000 x")
	tr := tracked{pid: 42, pgid: 42, startTicks: "9000"}
	if tr.fate() != hcFateAlive || !tr.same() {
		t.Error("matching process not alive")
	}
	// pid reused: start-ticks changed.
	mk(42, "stat", "42 (server) R 1 42 "+strings.Repeat("0 ", 16)+"7777 x")
	if tr.fate() != hcFateReused {
		t.Error("changed start-ticks not detected as reuse")
	}
	// gone.
	if (tracked{pid: 999999}).fate() != hcFateGone {
		t.Error("missing pid not gone")
	}
}

func TestGroupExistsAndNoSuchProcess(t *testing.T) {
	old := procinfo.KillGroupForTest()
	t.Cleanup(func() { procinfo.SetKillGroupForTest(old) })
	procinfo.SetKillGroupForTest(func(int, syscall.Signal) error { return nil })
	if !hcGroupExists(noSuchPid + 500) {
		t.Error("group with nil kill error not existing")
	}
	procinfo.SetKillGroupForTest(func(int, syscall.Signal) error { return syscall.EPERM })
	if !hcGroupExists(noSuchPid + 500) {
		t.Error("EPERM should still mean the group exists")
	}
	procinfo.SetKillGroupForTest(func(int, syscall.Signal) error { return syscall.ESRCH })
	if hcGroupExists(noSuchPid + 500) {
		t.Error("ESRCH should mean no group")
	}
	if hcGroupExists(1) {
		t.Error("pgid 1 rejected out of range")
	}
	if !hcIsNoSuchProcess(syscall.ESRCH) || !hcIsNoSuchProcess(os.ErrProcessDone) || hcIsNoSuchProcess(syscall.EPERM) {
		t.Error("isNoSuchProcess classification wrong")
	}
}

func TestProbeSocket(t *testing.T) {
	// Live listener: a real unix socket in a temp dir; the peer is this test process.
	dir := t.TempDir()
	addr := filepath.Join(dir, "rpc.sock")
	ln, err := net.Listen("unix", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	if state, pid, _ := classifySocket(addr); state != hcSockLive || pid != os.Getpid() {
		t.Errorf("live socket: state=%d pid=%d, want %d and %d", state, pid, hcSockLive, os.Getpid())
	}

	// Error states via the hcDial seam.
	oldDial := hcDial
	t.Cleanup(func() { hcDial = oldDial })
	cases := []struct {
		err  error
		want int
	}{
		{syscall.ENOENT, hcSockMissing},
		{syscall.ENOTDIR, hcSockMissing},
		{syscall.ECONNREFUSED, hcSockStale},
		{syscall.ENOTSOCK, hcSockNotSock},
		{syscall.EACCES, hcSockUnknown},
	}
	for _, c := range cases {
		hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: c.err} }
		if state, _, _ := classifySocket("/x"); state != c.want {
			t.Errorf("dial err %v: state=%d, want %d", c.err, state, c.want)
		}
	}
}

func TestLockFileHeldAndProbe(t *testing.T) {
	_, _, _ = fakeProc(t) // points procRoot at a temp tree; we add /proc/locks below
	dir := t.TempDir()
	lockPath := filepath.Join(dir, runDirLockName)
	rec := lockOwner{Pid: 4321, Role: "serve", Node: "n"}
	data, _ := json.Marshal(rec)
	if err := os.WriteFile(lockPath, append(data, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	st := fi.Sys().(*syscall.Stat_t)
	major, minor := hcDevMajorMinor(st.Dev)
	// A /proc/locks line that matches the file's dev:inode.
	locks := "1: POSIX ADVISORY WRITE 4321 " + fmt.Sprintf("%02x:%02x:%d", major, minor, st.Ino) + " 0 EOF\n"
	if err := os.WriteFile(filepath.Join(procRoot(), "locks"), []byte(locks), 0o644); err != nil {
		t.Fatal(err)
	}
	if held, read := heldInProcLocks(fi); !held || !read {
		t.Error("held lock not detected against /proc/locks")
	}
	if state, got, present := classifyLock(dir); state != hcLockHeld || got == nil || got.Pid != 4321 || !present {
		t.Errorf("classifyLock held: state=%d rec=%v present=%v", state, got, present)
	}
	// No matching lock line -> stale.
	if err := os.WriteFile(filepath.Join(procRoot(), "locks"), []byte("1: POSIX ADVISORY WRITE 1 fd:00:1 0 EOF\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if state, _, present := classifyLock(dir); state != hcLockStale || !present {
		t.Errorf("classifyLock stale: state=%d present=%v", state, present)
	}
	// Absent lock file -> stale, not present.
	if state, _, present := classifyLock(t.TempDir()); state != hcLockStale || present {
		t.Errorf("classifyLock absent: state=%d present=%v", state, present)
	}
	// Unparseable content -> unknown.
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, runDirLockName), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if state, _, _ := classifyLock(bad); state != hcLockUnknown {
		t.Errorf("classifyLock bad json: state=%d, want unknown", state)
	}
}

func TestWaitGone(t *testing.T) {
	_, mk, _ := fakeProc(t)
	oldKill, oldClock, oldSleep := procinfo.KillGroupForTest(), hcClock, hcSleep
	t.Cleanup(func() { procinfo.SetKillGroupForTest(oldKill); hcClock, hcSleep = oldClock, oldSleep })
	now := time.Unix(0, 0)
	hcClock = func() time.Time { return now }
	hcSleep = func(d time.Duration) { now = now.Add(d) }
	var killed []int
	procinfo.SetKillGroupForTest(func(pid int, sig syscall.Signal) error {
		if sig == syscall.SIGKILL {
			killed = append(killed, pid)
		}
		return nil
	})
	// Entry noSuchPid+700: gone, kill enabled, group still exists -> SIGKILL the group.
	// Entry noSuchPid+701: alive throughout -> survivor.
	mk(noSuchPid+701, "stat", "1073742525 (server) R 1 1073742525 "+strings.Repeat("0 ", 16)+"5 x")
	// noSuchPid+700 is absent (gone). groupExists(noSuchPid+700): our killGroup returns nil -> exists.
	entries := []waitEntry{
		{tracked: tracked{pid: noSuchPid + 700, pgid: noSuchPid + 700, startTicks: "1"}, kill: true},
		{tracked: tracked{pid: noSuchPid + 701, pgid: noSuchPid + 701, startTicks: "5"}, kill: true},
	}
	surv := awaitLeaderExit(entries, now.Add(noSuchPid+500*time.Millisecond))
	if len(killed) != 1 || killed[0] != noSuchPid+700 {
		t.Errorf("killed = %v, want a group SIGKILL to 1073742524", killed)
	}
	if len(surv) != 1 || surv[0].pid != noSuchPid+701 {
		t.Errorf("survivors = %v, want [1073742525]", surv)
	}
}

func TestHcSnapshot(t *testing.T) {
	root, mk, _ := fakeProc(t)
	for _, pid := range []int{10, 11, 12} {
		mk(pid, "stat", strconv.Itoa(pid)+" (server) R 1 "+strconv.Itoa(pid)+" x")
	}
	// A non-numeric entry is ignored.
	if err := os.MkdirAll(filepath.Join(root, "self"), 0o755); err != nil {
		t.Fatal(err)
	}
	oldUID := hcGetuid
	t.Cleanup(func() { hcGetuid = oldUID })
	// Our uid matches the temp dirs (created by this process), so all are included.
	hcGetuid = os.Getuid
	pids, overflow, ok := hcSnapshot()
	if !ok || overflow || len(pids) != 3 {
		t.Errorf("snapshot = %v overflow=%v ok=%v, want 3 pids, no overflow", pids, overflow, ok)
	}
	// A foreign uid excludes them all.
	hcGetuid = func() int { return os.Getuid() + 99999 }
	if pids, overflow, _ := hcSnapshot(); len(pids) != 0 || overflow {
		t.Errorf("snapshot with foreign uid = %v overflow=%v, want none", pids, overflow)
	}
}

// TestHcSnapshotOverflow proves the overflow flag, not the slice length, signals "too many
// processes". The slice is capped at hcMaxSnapshot; one process past the cap sets overflow.
func TestHcSnapshotOverflow(t *testing.T) {
	root, _, _ := fakeProc(t)
	oldUID := hcGetuid
	t.Cleanup(func() { hcGetuid = oldUID })
	hcGetuid = os.Getuid
	for i := 1; i <= hcMaxSnapshot+1; i++ {
		if err := os.Mkdir(filepath.Join(root, strconv.Itoa(i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	pids, overflow, ok := hcSnapshot()
	if !ok || !overflow {
		t.Fatalf("overflow=%v ok=%v, want overflow with ok", overflow, ok)
	}
	if len(pids) != hcMaxSnapshot {
		t.Errorf("len(pids)=%d, want the cap %d", len(pids), hcMaxSnapshot)
	}
}

// TestEndGroupsTwoPhaseSkipsReusedPid proves the ender re-validates identity before signalling:
// a tracked child whose pid is now held by a different process (a different start-ticks) is not
// signalled, so a pid reused during the wait cannot get an unrelated process killed.
func TestEndGroupsTwoPhaseSkipsReusedPid(t *testing.T) {
	root, mk, _ := fakeProc(t)
	single, group := hcSeamSignals(t, root)
	// The tracked child recorded start-ticks "1"; the live pid now shows "999" (a reused pid).
	mk(noSuchPid+5000, "stat", "1073746824 (x) R 1 1073746824 "+strings.Repeat("0 ", 16)+"999 x")
	sig, _ := endGroupsTwoPhase([]hcGroup{{tracked: tracked{pid: noSuchPid + 5000, pgid: noSuchPid + 5000, startTicks: "1"}}}, "leftover")
	if sig != 0 {
		t.Errorf("signalled=%d, want 0 (the pid was reused)", sig)
	}
	if len(*single) != 0 || len(*group) != 0 {
		t.Errorf("a reused pid was signalled: single=%v group=%v", *single, *group)
	}
}

// TestEndGroupsTwoPhaseReapsDyingLeaderGroup proves the kill-enabled wait: a group leader that
// exits during the grace has its lingering process group SIGKILLed, even though the leader pid
// is now gone. Without the kill-enable, the group would leak.
func TestEndGroupsTwoPhaseReapsDyingLeaderGroup(t *testing.T) {
	root, mk, _ := fakeProc(t)
	oldGrp, oldClock, oldSleep := procinfo.KillGroupForTest(), hcClock, hcSleep
	t.Cleanup(func() { procinfo.SetKillGroupForTest(oldGrp); hcClock, hcSleep = oldClock, oldSleep })
	now := time.Unix(3_000_000, 0)
	hcClock = func() time.Time { return now }
	hcSleep = func(d time.Duration) { now = now.Add(d) }
	var terms, kills []int
	procinfo.SetKillGroupForTest(func(pid int, sig syscall.Signal) error {
		switch sig {
		case syscall.SIGTERM:
			terms = append(terms, pid)
			_ = os.RemoveAll(filepath.Join(root, strconv.Itoa(pid))) // leader exits during the grace
		case syscall.SIGKILL:
			kills = append(kills, pid)
		case 0:
			return nil // the leader pid is gone but its group still has a member
		}
		return nil
	})
	mk(noSuchPid+7001, "stat", "1073748825 (x) R 1 1073748825 "+strings.Repeat("0 ", 16)+"1 x")
	sig, _ := endGroupsTwoPhase([]hcGroup{{tracked: tracked{pid: noSuchPid + 7001, pgid: noSuchPid + 7001, startTicks: "1"}}}, "leftover")
	if sig != 1 {
		t.Errorf("signalled=%d, want 1", sig)
	}
	if len(kills) != 1 || kills[0] != noSuchPid+7001 {
		t.Errorf("group SIGKILL = %v, want [1073748825] (leader died in the grace, group lingered)", kills)
	}
}

// TestDeriveRoots covers the containment derivation: a valid run-dir socket yields the root
// and run dir; a bad basename or a non-"run" grandparent is rejected; with an executable the
// deployed-daemon check runs and a differing exe root is added.
func TestDeriveRoots(t *testing.T) {
	// Socket only.
	r, err := deriveRoots("/opt/claude/run/c0ffee01/rpc.sock", "", false, "")
	if err != nil {
		t.Fatalf("valid socket: %v", err)
	}
	if len(r.roots) != 1 || r.roots[0] != "/opt/claude" {
		t.Errorf("roots = %v, want [/opt/claude]", r.roots)
	}
	if r.runDir != "/opt/claude/run/c0ffee01" {
		t.Errorf("runDir = %q", r.runDir)
	}

	// Bad basename.
	if _, err := deriveRoots("/opt/claude/run/c0ffee01/other.sock", "", false, ""); err == nil {
		t.Error("bad socket basename accepted")
	}
	// Grandparent is not "run".
	if _, err := deriveRoots("/opt/claude/xrun/c0ffee01/rpc.sock", "", false, ""); err == nil {
		t.Error("non-run grandparent accepted")
	}

	// With a deployed daemon exe under the SAME root.
	r, err = deriveRoots("/opt/claude/run/c0ffee01/rpc.sock", "/opt/claude/srv/abc123/server", true, "")
	if err != nil {
		t.Fatalf("valid exe: %v", err)
	}
	if r.daemonBin != "server" {
		t.Errorf("daemonBin = %q, want server", r.daemonBin)
	}
	if len(r.roots) != 1 {
		t.Errorf("roots = %v, want a single root (exe root == socket root)", r.roots)
	}

	// Exe under the srv of ANOTHER root -> refused. Its root is never added.
	if r, err := deriveRoots("/opt/claude/run/c0ffee01/rpc.sock", "/home/u/.claude/srv/abc123/server", true, ""); err == nil {
		t.Errorf("an executable under another root was accepted, roots = %v", r.roots)
	}

	// Exe that is not a deployed daemon (not under srv) -> error.
	if _, err := deriveRoots("/opt/claude/run/c0ffee01/rpc.sock", "/usr/bin/evil", true, ""); err == nil {
		t.Error("non-deployed executable accepted")
	}
}

func TestRootsMembership(t *testing.T) {
	r := &hostRoots{roots: []string{"/opt/claude"}, daemonBin: "server"}

	// isDaemonBinary
	if !r.isDaemonBinary("/opt/claude/srv/abc/server") {
		t.Error("deployed daemon not recognized")
	}
	if r.isDaemonBinary("/opt/claude/srv/abc/other") {
		t.Error("wrong basename accepted as daemon")
	}
	if r.isDaemonBinary("/opt/claude/srv/server") {
		t.Error("wrong depth accepted as daemon (needs srv/<id>/server)")
	}
	if r.isDaemonBinary("/other/srv/abc/server") {
		t.Error("out-of-root daemon accepted")
	}

	// isVersionedCLIPath: only the flat <root>/ccd-cli/<version> layout. The reference kept groups
	// running a nested ccd-cli/<dir>/<bin> when measured (issue 429).
	if r.isVersionedCLIPath("/opt/claude/ccd-cli/2.1.0/claude") {
		t.Error("nested CLI layout recognized; the measured reference spares it")
	}
	if !r.isVersionedCLIPath("/opt/claude/ccd-cli/2.1.0") {
		t.Error("flat CLI not recognized")
	}
	if r.isVersionedCLIPath("/opt/claude/srv/abc/server") {
		t.Error("a daemon was accepted as a CLI binary")
	}

	// runFolders
	rr := r.runFolders()
	if len(rr) != 1 || rr[0] != "/opt/claude/run" {
		t.Errorf("runFolders = %v, want [/opt/claude/run]", rr)
	}
}

func TestUnderDepth(t *testing.T) {
	r := &hostRoots{roots: []string{"/root"}}
	cases := []struct {
		path  string
		sub   string
		depth int
		want  bool
	}{
		{"/root/srv/id/server", "srv", 2, true},
		{"/root/srv/server", "srv", 2, false},        // too shallow
		{"/root/srv/id/sub/server", "srv", 2, false}, // too deep
		{"/root/run/id/rpc.sock", "run", 2, true},
		{"relative/srv/id/server", "srv", 2, false}, // not absolute
		{"/other/srv/id/server", "srv", 2, false},   // wrong root
	}
	for _, c := range cases {
		if got := r.under(c.path, c.sub, c.depth); got != c.want {
			t.Errorf("under(%q,%q,%d) = %v, want %v", c.path, c.sub, c.depth, got, c.want)
		}
	}
}

func TestSameSocketPath(t *testing.T) {
	r := &hostRoots{roots: []string{"/opt/claude", "/home/u/.claude"}}
	if !r.socketPathsEqual("/opt/claude/run/x/rpc.sock", "/opt/claude/run/x/rpc.sock") {
		t.Error("identical paths not equal")
	}
	// Same socket relative to two different roots.
	if !r.socketPathsEqual("/opt/claude/run/x/rpc.sock", "/home/u/.claude/run/x/rpc.sock") {
		t.Error("same socket under different roots not equal")
	}
	if r.socketPathsEqual("/opt/claude/run/x/rpc.sock", "/opt/claude/run/y/rpc.sock") {
		t.Error("different sockets reported equal")
	}
}

func TestServeArgv(t *testing.T) {
	cases := []struct {
		name string
		argv []string
		bin  string
		want string
	}{
		{"serve with socket flag", []string{"/opt/claude/srv/a/server", "--serve", "--socket", "/opt/claude/run/x/rpc.sock"}, "server", "/opt/claude/run/x/rpc.sock"},
		{"serve with socket=", []string{"/opt/claude/srv/a/server", "-serve", "-socket=/opt/claude/run/x/rpc.sock"}, "server", "/opt/claude/run/x/rpc.sock"},
		{"wrong binary name", []string{"/opt/claude/srv/a/other", "--serve", "--socket", "/x/rpc.sock"}, "server", ""},
		{"no serve flag", []string{"/opt/claude/srv/a/server", "--socket", "/x/rpc.sock"}, "server", ""},
		{"bridge invocation", []string{"/opt/claude/srv/a/server", "--bridge", "--socket", "/x/rpc.sock"}, "server", ""},
		{"stop invocation", []string{"/opt/claude/srv/a/server", "-serve", "-socket", "/x/rpc.sock", "-stop"}, "server", ""},
		{"relative socket rejected", []string{"/opt/claude/srv/a/server", "--serve", "--socket", "rel/rpc.sock"}, "server", ""},
	}
	for _, c := range cases {
		if got := serveSocketOfArgv(c.argv, c.bin); got != c.want {
			t.Errorf("%s: serveSocketOfArgv = %q, want %q", c.name, got, c.want)
		}
	}
}
