//go:build linux

package hostsweep

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/schubydoo/claustrum/internal/procinfo"
)

// Helpers shared by the host-cleaner tests.

// hcRetire calls endIdleDaemon for pid on socket, the way the tidy does for a run dir idle
// 40 days, with the peer uid the cleaner itself runs as. It returns only whether the daemon
// was retired.
func hcRetire(c *hostCleaner, pid int, socket string) bool {
	e := staleRunFolder{
		name: filepath.Base(filepath.Dir(socket)), dirPath: filepath.Dir(socket),
		socket: socket, idle: 40 * 24 * time.Hour,
	}
	ok, _ := c.endIdleDaemon(e, pid, uint32(hcGetuid()))
	return ok
}

// hcEntry makes the run dir <runRoot>/<name>, sets its mtime idle before hcClock(), and
// returns the entry listRunFolders would list for it.
func hcEntry(t *testing.T, runRoot string, root *os.Root, name string, idle time.Duration) staleRunFolder {
	t.Helper()
	dir := filepath.Join(runRoot, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	hcBackdate(t, dir, idle)
	return staleRunFolder{root: root, name: name, dirPath: dir, socket: filepath.Join(dir, rpcSockBasename), idle: idle}
}

// hcNewEntry is hcEntry in a run root of its own.
func hcNewEntry(t *testing.T, name string, idle time.Duration) staleRunFolder {
	t.Helper()
	runRoot, root := hcRunRoot(t)
	return hcEntry(t, runRoot, root, name, idle)
}

// hcPipeStdio gives pid pipes on fds 0, 1 and 2, the stdio a daemon gives its child.
func hcPipeStdio(link func(int, string, string), pid int) {
	link(pid, "fd/0", "pipe:[1]")
	link(pid, "fd/1", "pipe:[2]")
	link(pid, "fd/2", "pipe:[3]")
}

// hcBackdate sets path's mtime idle before hcClock().
func hcBackdate(t *testing.T, path string, idle time.Duration) {
	t.Helper()
	at := hcClock().Add(-idle)
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

// ---- Pass fixture ----

// hcPassFix is a cleaner over a real temp root with a live own socket, a fake /proc, a clock
// the sleeps drive, and signals that only record (and make the fake pid exit). dial answers
// every dial except the own-socket one.
type hcPassFix struct {
	c       *hostCleaner
	base    string
	runRoot string
	proot   string
	mk      func(int, string, string)
	link    func(int, string, string)
	uid     int
	dial    func(addr string) (net.Conn, error)
	single  []int // single-pid signals
	group   []int // group signals
	// held has each signal through the pid file descriptor of the stranded step, in order.
	// A pid in keepOnTerm lives on after its SIGTERM.
	held       []hcSent
	keepOnTerm map[int]bool
	keepAlive  map[int]bool // a pid here lives on after any signal of the stranded step
}

// hcSent is one signal through a seam: the pid, the signal and the clock at the send.
type hcSent struct {
	pid int
	sig syscall.Signal
	at  time.Time
}

// hcFixtureOwnDial bounds the dial of the own socket of the fixture. It is a test bound,
// 100 times hcDialTimeout, so a short stall of a loaded runner does not skip the pass.
const hcFixtureOwnDial = 30 * time.Second

func hcNewPassFixture(t *testing.T) *hcPassFix {
	t.Helper()
	f := &hcPassFix{uid: os.Getuid()}
	f.proot, f.mk, f.link = fakeProc(t)
	f.base = t.TempDir()
	f.runRoot = filepath.Join(f.base, "run")
	own := filepath.Join(f.runRoot, "C")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	ownSock := filepath.Join(own, rpcSockBasename)
	ln, err := net.Listen("unix", ownSock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, e := ln.Accept()
			if e != nil {
				return
			}
			conn.Close()
		}
	}()

	oldDial, oldUID, oldClock, oldSleep := hcDial, hcGetuid, hcClock, hcSleep
	oldSig, oldGrp, oldRen, oldRm, oldHeld := hcHoldPid, procinfo.KillGroupForTest(), hcRename, hcRemoveAll, hcHoldStranded
	t.Cleanup(func() {
		hcDial, hcGetuid, hcClock, hcSleep = oldDial, oldUID, oldClock, oldSleep
		procinfo.SetKillGroupForTest(oldGrp)
		hcHoldPid, hcRename, hcRemoveAll, hcHoldStranded = oldSig, oldRen, oldRm, oldHeld
	})
	hcGetuid = func() int { return f.uid }
	now := time.Now()
	hcClock = func() time.Time { return now }
	hcSleep = func(d time.Duration) { now = now.Add(d) }
	die := func(pid int) { _ = os.RemoveAll(filepath.Join(f.proot, strconv.Itoa(pid))) }
	hcHoldPid = holdWith(func(pid int, _ syscall.Signal) error { f.single = append(f.single, pid); die(pid); return nil })
	f.keepOnTerm, f.keepAlive = map[int]bool{}, map[int]bool{}
	hcHoldStranded = holdByFDWith(func(pid int, sig syscall.Signal) error {
		f.held = append(f.held, hcSent{pid: pid, sig: sig, at: now})
		if f.keepAlive[pid] {
			return nil
		}
		if sig == syscall.SIGKILL || !f.keepOnTerm[pid] {
			die(pid)
		}
		return nil
	})
	procinfo.SetKillGroupForTest(func(pid int, sig syscall.Signal) error {
		if sig == 0 {
			if _, err := os.Stat(filepath.Join(f.proot, strconv.Itoa(pid))); err != nil {
				return syscall.ESRCH
			}
			return nil
		}
		f.group = append(f.group, pid)
		die(pid)
		return nil
	})
	f.dial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT} }
	hcDial = func(addr string) (net.Conn, error) {
		if addr == ownSock {
			// The own socket of the fixture always answers. A stall of the runner past
			// hcDialTimeout inside the dial gives an i/o timeout, and the pass then skips.
			return net.DialTimeout("unix", addr, hcFixtureOwnDial)
		}
		return f.dial(addr)
	}
	f.c = &hostCleaner{
		roots:     &hostRoots{roots: []string{f.base}, daemonBin: "server"},
		ownSocket: ownSock, ownRunDir: own, selfPid: os.Getpid(),
	}
	return f
}

// ---- Order: the run dirs are listed before the orphan phase ----

// TestPassListsRunDirsBeforeTheOrphanPhase pins the pass order (issue 429). The run dir N is
// listed right after the snapshot, with its old age. Something then writes its log while the
// pass ends an orphan group. The tidy sees N, re-reads it, and keeps it with the measured
// line, before any dial. Listing the dirs after the orphan phase reads the fresh log instead
// and skips N without a word.
func TestPassListsRunDirsBeforeTheOrphanPhase(t *testing.T) {
	f := hcNewPassFixture(t)
	nDir := filepath.Join(f.runRoot, "N")
	if err := os.MkdirAll(nDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(nDir, hcLogName)
	if err := os.WriteFile(logPath, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	hcBackdate(t, logPath, 454*24*time.Hour)
	hcBackdate(t, nDir, 454*24*time.Hour)
	nSock := filepath.Join(nDir, rpcSockBasename)

	orphan := noSuchPid + 1
	hcFakeDaemonUID(t, f.proot, f.mk, f.link, orphan, filepath.Join(f.base, "ccd-cli", "2.1.0"),
		[]string{"claude", "--output-format=stream-json"}, true, "1", f.uid)
	hcPipeStdio(f.link, orphan)
	record := procinfo.KillGroupForTest()
	procinfo.SetKillGroupForTest(func(pid int, sig syscall.Signal) error {
		if sig == syscall.SIGTERM {
			now := hcClock()
			_ = os.Chtimes(logPath, now, now) // N comes back into use during the orphan phase
		}
		return record(pid, sig)
	})

	dials := 0
	f.dial = func(addr string) (net.Conn, error) {
		if addr == nSock {
			dials++
		}
		return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT}
	}
	buf := captureLogBuf(t)

	f.c.Pass()

	if len(f.group) != 1 || f.group[0] != orphan {
		t.Fatalf("group signals = %v, want the orphan %d: the fixture did not reach the orphan phase", f.group, orphan)
	}
	want := fmt.Sprintf("[hostclean] run dir %q: kept, in use again since this pass listed it", nDir)
	if !strings.Contains(buf.String(), want) {
		t.Errorf("log = %q, want %q", buf.String(), want)
	}
	if dials != 0 {
		t.Errorf("N's socket was dialled %d times, want 0: the re-read keeps it before any probe", dials)
	}
}

// ---- The dir goes in the same pass after a retire, a 0-byte lock included ----

// TestTidyRemovesADirWithAnEmptyLock: after a graceful exit a daemon leaves a 0-byte
// daemon.lock and no socket. The reference removes that dir in the same pass, both right after
// it retires the daemon and when it finds the dir dead (issue 429).
func TestTidyRemovesADirWithAnEmptyLock(t *testing.T) {
	t.Run("right after the retire", func(t *testing.T) {
		proot, mk, link := fakeProc(t)
		c := hcTestCleaner(t, "/opt/claude")
		e := hcNewEntry(t, "N", 454*24*time.Hour)
		if err := os.WriteFile(filepath.Join(e.dirPath, runDirLockName), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		hcBackdate(t, e.dirPath, 454*24*time.Hour)
		hcRetireFixture(t, proot, mk, link, e.socket)

		oldDial := hcDial
		t.Cleanup(func() { hcDial = oldDial })
		dials := 0
		hcDial = func(string) (net.Conn, error) {
			dials++
			if dials == 1 {
				return newFakePeerConn(t), nil // the daemon answers
			}
			return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT} // it unlinked its socket
		}
		buf := captureLogBuf(t)

		var sum hcSummary
		c.sweepRunFolders([]staleRunFolder{e}, &sum)
		if sum.daemonsRetired != 1 || sum.runDirsRemoved != 1 {
			t.Errorf("summary = %+v, want 1 retired and 1 removed in the same pass", sum)
		}
		if _, err := os.Lstat(e.dirPath); !os.IsNotExist(err) {
			t.Errorf("the run dir is still there: %v", err)
		}
		for _, want := range []string{
			fmt.Sprintf("[hostclean] retiring abandoned daemon pid %d: its run dir %q has seen no connection for 454 days: SIGTERM", os.Getpid(), e.dirPath),
			fmt.Sprintf("[hostclean] removed run dir %q: unused for 454 days, nothing answers on its socket, no process holds its lock", e.dirPath),
		} {
			if !strings.Contains(buf.String(), want) {
				t.Errorf("log = %q, want %q", buf.String(), want)
			}
		}
	})

	t.Run("a dead dir", func(t *testing.T) {
		fakeProc(t)
		c := hcTestCleaner(t, "/opt/claude")
		e := hcNewEntry(t, "E0", 454*24*time.Hour)
		if err := os.WriteFile(filepath.Join(e.dirPath, runDirLockName), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		hcBackdate(t, e.dirPath, 454*24*time.Hour)
		oldDial := hcDial
		t.Cleanup(func() { hcDial = oldDial })
		hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT} }
		var sum hcSummary
		c.sweepRunFolders([]staleRunFolder{e}, &sum)
		if sum.runDirsRemoved != 1 {
			t.Errorf("a dead dir with a 0-byte lock was kept (removed %d)", sum.runDirsRemoved)
		}
	})
}

// TestTidyKeepsADirWhoseSocketStaysAfterTheRetire: after a retire, only a MISSING socket lets
// the dir go this pass. A stale socket left behind keeps it, with its own line.
// Not measured: the Linux run did not stage this rule.
func TestTidyKeepsADirWhoseSocketStaysAfterTheRetire(t *testing.T) {
	proot, mk, link := fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	e := hcNewEntry(t, "N", 40*24*time.Hour)
	hcRetireFixture(t, proot, mk, link, e.socket)
	oldDial, oldRm := hcDial, hcRemoveAll
	t.Cleanup(func() { hcDial, hcRemoveAll = oldDial, oldRm })
	dials := 0
	hcDial = func(string) (net.Conn, error) {
		dials++
		if dials == 1 {
			return newFakePeerConn(t), nil
		}
		return nil, &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED} // a stale socket stays
	}
	removes := 0
	hcRemoveAll = func(*os.Root, string) error { removes++; return nil }
	buf := captureLogBuf(t)

	var sum hcSummary
	c.sweepRunFolders([]staleRunFolder{e}, &sum)
	if sum.daemonsRetired != 1 || removes != 0 {
		t.Errorf("retired=%d removes=%d, want 1 retired and the dir kept", sum.daemonsRetired, removes)
	}
	want := fmt.Sprintf("run dir %q kept: its socket is still there after its daemon was retired", e.dirPath)
	if !strings.Contains(buf.String(), want) {
		t.Errorf("log = %q, want %q", buf.String(), want)
	}
}

// TestTidyRetireLogUsesTheFreshAge: the retire line gives the age read just before the probe,
// not the one listed at the start of the pass. Not measured: the Linux run showed the same age
// either way.
func TestTidyRetireLogUsesTheFreshAge(t *testing.T) {
	proot, mk, link := fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	e := hcNewEntry(t, "N", 40*24*time.Hour)
	e.idle = 454 * 24 * time.Hour // what the listing saw
	hcRetireFixture(t, proot, mk, link, e.socket)
	oldDial, oldRm := hcDial, hcRemoveAll
	t.Cleanup(func() { hcDial, hcRemoveAll = oldDial, oldRm })
	dials := 0
	hcDial = func(string) (net.Conn, error) {
		dials++
		if dials == 1 {
			return newFakePeerConn(t), nil
		}
		return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT}
	}
	hcRemoveAll = func(*os.Root, string) error { return nil }
	buf := captureLogBuf(t)
	var sum hcSummary
	c.sweepRunFolders([]staleRunFolder{e}, &sum)
	if want := "has seen no connection for 40 days: SIGTERM"; !strings.Contains(buf.String(), want) {
		t.Errorf("log = %q, want %q", buf.String(), want)
	}
}

// ---- The staging name, and leftovers of both namings ----

func TestRemoveRunDirStagingName(t *testing.T) {
	fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	oldRen, oldRm := hcRename, hcRemoveAll
	t.Cleanup(func() { hcRename, hcRemoveAll = oldRen, oldRm })
	var to string
	hcRename = func(r *os.Root, from, dst string) error { to = dst; return r.Rename(from, dst) }
	e := hcNewEntry(t, "D2", 40*24*time.Hour)
	if !c.removeRunDir(e, false, hcSockMissing) {
		t.Fatal("removeRunDir failed")
	}
	re := regexp.MustCompile(`^D2\.removing-` + strconv.Itoa(c.selfPid) + `-[0-9a-z]+$`)
	if !re.MatchString(to) {
		t.Errorf("staging name = %q, want <name>.removing-<pid>-<base36>", to)
	}
	if _, err := os.Lstat(filepath.Join(filepath.Dir(e.dirPath), to)); !os.IsNotExist(err) {
		t.Errorf("the staged dir was not removed: %v", err)
	}
}

// TestTidyRemovesLeftoversOfBothNamings: a leftover staging dir is recognised by the marker
// anywhere in its name, so both claustrum's old ".removing-<name>-…" and the reference's
// "<name>.removing-<pid>-…" leftovers go, fresh as they are, without a second rename.
func TestTidyRemovesLeftoversOfBothNamings(t *testing.T) {
	fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	oldDial, oldRen := hcDial, hcRename
	t.Cleanup(func() { hcDial, hcRename = oldDial, oldRen })
	hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT} }
	renames := 0
	hcRename = func(*os.Root, string, string) error { renames++; return nil }
	runRoot, root := hcRunRoot(t)
	var entries []staleRunFolder
	for _, n := range []string{".removing-L1-abc123", "L2.removing-999-abc123"} {
		e := hcEntry(t, runRoot, root, n, 0)
		if err := os.WriteFile(filepath.Join(e.dirPath, "f"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		entries = append(entries, e)
	}
	var sum hcSummary
	c.sweepRunFolders(entries, &sum)
	if sum.runDirsRemoved != 2 || renames != 0 {
		t.Errorf("removed=%d renames=%d, want both leftovers removed with no rename", sum.runDirsRemoved, renames)
	}
	for _, e := range entries {
		if _, err := os.Lstat(e.dirPath); !os.IsNotExist(err) {
			t.Errorf("leftover %q is still there: %v", e.name, err)
		}
	}
}

// ---- Rules the Linux run did not stage ----

// TestRemoveRunDirUndoesOnAnUnexaminableLock: after the rename, any lock state other than
// stale undoes the removal, an unexaminable one included.
// Not measured: the Linux run did not stage this rule.
func TestRemoveRunDirUndoesOnAnUnexaminableLock(t *testing.T) {
	fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	oldRen, oldRm := hcRename, hcRemoveAll
	t.Cleanup(func() { hcRename, hcRemoveAll = oldRen, oldRm })
	renames := 0
	hcRename = func(r *os.Root, from, to string) error {
		renames++
		if err := r.Rename(from, to); err != nil {
			return err
		}
		if renames == 1 { // a directory named daemon.lock: the lock cannot be examined
			return os.Mkdir(filepath.Join(r.Name(), to, runDirLockName), 0o755)
		}
		return nil
	}
	removes := 0
	hcRemoveAll = func(*os.Root, string) error { removes++; return nil }
	e := hcNewEntry(t, "x", 40*24*time.Hour)
	if c.removeRunDir(e, false, hcSockMissing) || removes != 0 || renames != 2 {
		t.Errorf("removes=%d renames=%d, want the removal undone", removes, renames)
	}
}

// TestRemoveRunDirActsInsideTheRoot: the rename and the remove go through the run root and
// take bare names inside it, never a path.
// Not measured: the Linux run did not stage this rule.
func TestRemoveRunDirActsInsideTheRoot(t *testing.T) {
	fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	oldRen, oldRm := hcRename, hcRemoveAll
	t.Cleanup(func() { hcRename, hcRemoveAll = oldRen, oldRm })
	var renamedFrom, renamedTo, removed string
	hcRename = func(r *os.Root, from, to string) error {
		renamedFrom, renamedTo = from, to
		return r.Rename(from, to)
	}
	hcRemoveAll = func(r *os.Root, name string) error {
		removed = name
		return r.RemoveAll(name)
	}
	e := hcNewEntry(t, "x", 40*24*time.Hour)
	if !c.removeRunDir(e, false, hcSockMissing) {
		t.Fatal("removeRunDir failed")
	}
	if renamedFrom != "x" || strings.ContainsRune(renamedTo, filepath.Separator) || removed != renamedTo {
		t.Errorf("rename %q -> %q, remove %q: want bare names inside the run root", renamedFrom, renamedTo, removed)
	}
	if _, err := os.Lstat(e.dirPath); !os.IsNotExist(err) {
		t.Errorf("the run dir is still there: %v", err)
	}
}

// TestRetireAbandonedRefusesParentAndForeignUID: the retire refuses this daemon's parent and
// a peer of another uid before anything else, with no reason.
// Not measured: the Linux run did not stage this rule.
func TestRetireAbandonedRefusesParentAndForeignUID(t *testing.T) {
	proot, mk, link := fakeProc(t)
	single, _ := hcSeamSignals(t, proot)
	oldUID, oldPpid := hcGetuid, hcGetppid
	t.Cleanup(func() { hcGetuid, hcGetppid = oldUID, oldPpid })
	hcGetuid = func() int { return 1000 }
	socket := "/opt/claude/run/x/rpc.sock"
	const pid = noSuchPid + 4500
	hcFakeDaemon(t, proot, mk, link, pid, "/opt/claude/srv/a/server",
		[]string{"/opt/claude/srv/a/server", "--serve", "--socket", socket}, true, "1")
	link(pid, "fd/1", "/dev/null")
	c := &hostCleaner{roots: &hostRoots{roots: []string{"/opt/claude"}, daemonBin: "server"}, selfPid: 999999}
	e := staleRunFolder{name: "x", dirPath: "/opt/claude/run/x", socket: socket, idle: 40 * 24 * time.Hour}

	hcGetppid = func() int { return pid }
	if ok, reason := c.endIdleDaemon(e, pid, 1000); ok || reason != "" {
		t.Errorf("parent pid: ok=%v reason=%q, want a silent refusal", ok, reason)
	}
	hcGetppid = func() int { return 1 }
	if ok, reason := c.endIdleDaemon(e, pid, 4242); ok || reason != "" {
		t.Errorf("foreign uid: ok=%v reason=%q, want a silent refusal", ok, reason)
	}
	if len(*single) != 0 {
		t.Errorf("signals = %v, want none", *single)
	}
	// Control: the same daemon with our uid and another parent is retired.
	if ok, reason := c.endIdleDaemon(e, pid, 1000); !ok {
		t.Errorf("control: not retired (%q)", reason)
	}
}

// TestRetireAbandonedReasonForAYoungDaemon: a daemon younger than hcMinAge is not retired, and
// the reason is the line the macOS run captured from the reference.
func TestRetireAbandonedReasonForAYoungDaemon(t *testing.T) {
	proot, mk, link := fakeProc(t)
	single, _ := hcSeamSignals(t, proot)
	oldUID, oldPpid := hcGetuid, hcGetppid
	t.Cleanup(func() { hcGetuid, hcGetppid = oldUID, oldPpid })
	hcGetuid = func() int { return 1000 }
	hcGetppid = func() int { return 1 }
	socket := "/opt/claude/run/y/rpc.sock"
	const pid = noSuchPid + 4501
	hcFakeDaemon(t, proot, mk, link, pid, "/opt/claude/srv/a/server",
		// The fake uptime is 100000 s and a tick is 10 ms, so 9994000 ticks is 60 s old.
		[]string{"/opt/claude/srv/a/server", "--serve", "--socket", socket}, true, "9994000")
	link(pid, "fd/1", "/dev/null")
	c := &hostCleaner{roots: &hostRoots{roots: []string{"/opt/claude"}, daemonBin: "server"}, selfPid: 999999}
	e := staleRunFolder{name: "y", dirPath: "/opt/claude/run/y", socket: socket, idle: 40 * 24 * time.Hour}
	if ok, reason := c.endIdleDaemon(e, pid, 1000); ok || reason != "it is too young to judge" {
		t.Errorf("young daemon: ok=%v reason=%q, want the too-young reason", ok, reason)
	}
	if len(*single) != 0 {
		t.Errorf("signals = %v, want none", *single)
	}
}

// ---- Orphan groups ----

// TestPassEndsOnlyTheMeasuredOrphanGroups drives the four groups of macOS orphan fixture
// (issue 429). Only the ppid-1 group with pipe stdio on the flat ccd-cli/<version> binary
// is ended. A live parent, non-pipe stdio, and the nested layout are all spared.
func TestPassEndsOnlyTheMeasuredOrphanGroups(t *testing.T) {
	f := hcNewPassFixture(t)
	flat := filepath.Join(f.base, "ccd-cli", "2.1.0")
	nested := filepath.Join(f.base, "ccd-cli", "1.0", "claude")
	argv := []string{"claude", "-c", "sleep 100000; :", "stream-json"}
	ended, liveParent, notPipes, nestedPid := noSuchPid+11, noSuchPid+12, noSuchPid+13, noSuchPid+14
	for _, p := range []int{ended, liveParent, notPipes} {
		hcFakeDaemonUID(t, f.proot, f.mk, f.link, p, flat, argv, true, "1", f.uid)
	}
	hcFakeDaemonUID(t, f.proot, f.mk, f.link, nestedPid, nested, argv, true, "1", f.uid)
	hcPipeStdio(f.link, ended)
	hcPipeStdio(f.link, liveParent)
	hcPipeStdio(f.link, nestedPid)
	f.mk(liveParent, "stat", hcRunningStat(liveParent, 4242, liveParent, "1")) // a live python parent
	f.link(notPipes, "fd/0", "pipe:[1]")
	f.link(notPipes, "fd/1", "/dev/null")
	f.link(notPipes, "fd/2", "/dev/null")
	buf := captureLogBuf(t)

	sum := f.c.Pass()
	if len(f.group) != 1 || f.group[0] != ended {
		t.Errorf("group signals = %v, want only [%d]", f.group, ended)
	}
	if sum.undecided != 0 {
		t.Errorf("undecided = %d, want 0: the spared groups are spared silently", sum.undecided)
	}
	want := fmt.Sprintf("[hostclean] ending orphaned Claude Code process group %d (its daemon is gone): SIGTERM", ended)
	if !strings.Contains(buf.String(), want) {
		t.Errorf("log = %q, want %q", buf.String(), want)
	}
}

// ---- Log lines captured on Linux (issue 429) ----

// TestPassOwnSocketLines pins the pass-starting line and the own-socket line for a socket that
// another process answers. The own-socket line was measured. The pass-starting line is
// the text of 87375cc7 and 13047a51 (measured on Linux). The line for a socket that does not lead anywhere is
// claustrum's own (origin/main wording); it is asserted separately below.
func TestPassOwnSocketLines(t *testing.T) {
	c := &hostCleaner{roots: &hostRoots{roots: []string{"/opt/claude"}}, ownSocket: "/opt/claude/run/self/rpc.sock", selfPid: 1}
	oldDial := hcDial
	t.Cleanup(func() { hcDial = oldDial })

	buf := captureLogBuf(t)
	hcDial = func(string) (net.Conn, error) { return newFakePeerConn(t), nil }
	if sum := c.Pass(); sum != (hcSummary{}) {
		t.Errorf("summary = %+v, want zero", sum)
	}
	got := buf.String()
	// The measured line is 99 bytes.
	if len(hcPassStartLine) != 99 {
		t.Errorf("pass line is %d bytes, want 99", len(hcPassStartLine))
	}
	for _, want := range []string{
		"[hostclean] pass starting (it probes its own socket first: a connection that never shows the token)\n",
		fmt.Sprintf(`[hostclean] own socket "/opt/claude/run/self/rpc.sock" is answered by pid %d, not this daemon; skipping this pass`, os.Getpid()),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("log = %q, want %q", got, want)
		}
	}

	// claustrum's own wording, not a captured text: a socket that is missing or cannot be
	// probed also stops the pass.
	buf = captureLogBuf(t)
	hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT} }
	if sum := c.Pass(); sum != (hcSummary{}) {
		t.Errorf("summary = %+v, want zero", sum)
	}
	if want := `own socket "/opt/claude/run/self/rpc.sock" does not lead to this daemon (state 1, pid 0); skipping this pass`; !strings.Contains(buf.String(), want) {
		t.Errorf("log = %q, want %q", buf.String(), want)
	}
}
