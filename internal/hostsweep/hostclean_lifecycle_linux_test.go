//go:build linux

package hostsweep

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/schubydoo/claustrum/internal/procinfo"
)

// The host cleaner's construction and its two background loops. Everything below drives the
// real newHostCleaner / startHostCleaner rather than a hostCleaner literal, which is what the
// other tests in this package build.

// hcFakeSelf points /proc/self/exe at exe and gives this process a stat line with startTicks,
// so newHostCleaner can derive its roots and its own identity from the fake tree.
func hcFakeSelf(t *testing.T, root, exe, startTicks string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "self"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(exe, filepath.Join(root, "self", "exe")); err != nil {
		t.Fatal(err)
	}
	self := os.Getpid()
	if err := os.MkdirAll(filepath.Join(root, strconv.Itoa(self)), 0o755); err != nil {
		t.Fatal(err)
	}
	stat := strconv.Itoa(self) + " (server) R 1 " + strconv.Itoa(self) + " " +
		strings.Repeat("0 ", 16) + startTicks + " x"
	if err := os.WriteFile(filepath.Join(root, strconv.Itoa(self), "stat"), []byte(stat), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestNewHostCleaner(t *testing.T) {
	root, _, _ := fakeProc(t)
	hcFakeSelf(t, root, "/opt/claude/srv/abc123/server", "4242")

	c, err := newHostCleaner("/opt/claude/run/c1/rpc.sock", "")
	if err != nil {
		t.Fatalf("newHostCleaner: %v", err)
	}
	if c.ownSocket != "/opt/claude/run/c1/rpc.sock" {
		t.Errorf("ownSocket = %q", c.ownSocket)
	}
	if c.ownRunDir != "/opt/claude/run/c1" {
		t.Errorf("ownRunDir = %q, want the socket's directory", c.ownRunDir)
	}
	if c.selfPid != os.Getpid() {
		t.Errorf("selfPid = %d, want %d", c.selfPid, os.Getpid())
	}
	// selfStart is the pid-reuse-proof half of "never act on ourselves". A mutant that
	// skipped the hcReadIdent read leaves it empty and the cleaner can no longer tell its
	// own pid from a reused one.
	if c.selfStart != "4242" {
		t.Errorf("selfStart = %q, want the start-ticks from our own stat", c.selfStart)
	}
	if c.roots.daemonBin != "server" || len(c.roots.roots) != 1 || c.roots.roots[0] != "/opt/claude" {
		t.Errorf("roots = %+v, want one root /opt/claude with daemonBin server", c.roots)
	}

	// A socket that is not run-dir shaped, and an executable that is not a deployed daemon,
	// are both refusals rather than cleaners with no containment.
	if _, err := newHostCleaner("/tmp/loose/rpc.sock", ""); err == nil {
		t.Error("a socket outside a run dir produced a cleaner")
	}
}

// TestStartHostCleaner drives the real entry point: the empty-socket no-op, the refusal when
// the roots cannot be derived, and one full turn of each background loop. hcSleep parks both
// goroutines at their first interval sleep, so exactly one keepalive and one sweep run.
func TestStartHostCleaner(t *testing.T) {
	root, _, _ := fakeProc(t)
	hcFakeSelf(t, root, "/opt/claude/srv/abc123/server", "4242")

	oldSleep, oldChtimes, oldDial := hcSleep, hcChtimes, hcDial
	t.Cleanup(func() { hcSleep, hcChtimes, hcDial = oldSleep, oldChtimes, oldDial })

	var chtimes, dials atomic.Int32
	hcChtimes = func(string, time.Time, time.Time) error { chtimes.Add(1); return nil }
	// The sweep's first act is the own-socket probe; answering ENOENT makes Pass bail at
	// once, so the loop body runs without the cleaner touching anything.
	hcDial = func(string) (net.Conn, error) {
		dials.Add(1)
		return nil, &net.OpError{Op: "dial", Err: syscall.ENOENT}
	}
	// Start's two loops have no cancellation path — they are fire-and-forget in production —
	// so the stub has to end them itself. Parking them in a bare select{} would leak two
	// goroutines per run of this test, which at -count=N accumulates. Instead each parks on
	// stop, and runtime.Goexit ends the goroutine from inside the loop when the test closes
	// it. Measured: goroutines no longer grow across repeated runs.
	parked := make(chan struct{}, 4)
	stopped := make(chan struct{}, 4)
	stop := make(chan struct{})
	t.Cleanup(func() {
		close(stop)
		for i := 0; i < 2; i++ {
			select {
			case <-stopped:
			case <-time.After(5 * time.Second):
				t.Errorf("only %d of the 2 cleaner goroutines exited after the stop signal", i)
				return
			}
		}
	})
	hcSleep = func(d time.Duration) {
		if d == hcPassDelay {
			return // the sweep loop's one-off delay before its first pass
		}
		parked <- struct{}{} // both loops reach their interval sleep exactly once
		<-stop
		stopped <- struct{}{}
		runtime.Goexit()
	}

	// An empty socket starts nothing. This arm is a redundant fast path rather than a
	// behaviour: deriveRoots cleans "" to ".", whose basename is never rpc.sock, so removing
	// the guard still refuses — just one hcSelfExe read later. The assertion is the contract,
	// not a mutant oracle.
	startHostCleaner("", "")
	if chtimes.Load() != 0 || dials.Load() != 0 {
		t.Errorf("an empty socket started the loops (chtimes=%d dials=%d)", chtimes.Load(), dials.Load())
	}
	startHostCleaner("/tmp/loose/rpc.sock", "")
	if chtimes.Load() != 0 || dials.Load() != 0 {
		t.Errorf("a socket outside a run dir started the loops (chtimes=%d dials=%d)", chtimes.Load(), dials.Load())
	}

	startHostCleaner("/opt/claude/run/c1/rpc.sock", "")
	for i := 0; i < 2; i++ {
		select {
		case <-parked:
		case <-time.After(5 * time.Second):
			t.Fatalf("only %d of the 2 loops reached its interval sleep", i)
		}
	}
	// Receiving from parked orders both goroutines' last read of these seams before the
	// cleanup restores them.
	if chtimes.Load() == 0 {
		t.Error("the keepalive loop never touched the run dir")
	}
	if dials.Load() == 0 {
		t.Error("the sweep loop never ran a pass")
	}
}

// TestKeepaliveLogsAChtimesFailure covers the error arm of the keepalive. Its only observable
// is the log line, so the log is what the test asserts: the run dir whose mtime could not be
// bumped must be named, because that dir is the one a later tidy pass could then retire.
func TestKeepaliveLogsAChtimesFailure(t *testing.T) {
	oldChtimes, oldClock := hcChtimes, hcClock
	t.Cleanup(func() { hcChtimes, hcClock = oldChtimes, oldClock })
	hcClock = time.Now
	hcChtimes = func(string, time.Time, time.Time) error { return syscall.EIO }

	buf := captureLogBuf(t)

	c := &hostCleaner{ownRunDir: "/opt/claude/run/self"}
	c.Keepalive()

	got := buf.String()
	if !strings.Contains(got, "/opt/claude/run/self") || !strings.Contains(got, "input/output error") {
		t.Errorf("keepalive log = %q, want the run dir and the underlying error", got)
	}
}

// TestHcSignalPidRealBody exercises the seam's own implementation (hcHoldDaemon, through
// the test helper hcSignalDaemon), which every other test replaces. Signal 0 delivers nothing and only reports whether the pid can be signalled, so
// the assertions are safe: this process is signallable, a reaped child's pid is not. Without
// the ESRCH half a stub body of `return nil` would satisfy the test.
func TestHcSignalPidRealBody(t *testing.T) {
	if err := hcSignalDaemon(os.Getpid(), 0); err != nil {
		t.Errorf("hcSignalDaemon(self, 0) = %v, want nil", err)
	}

	// A pid above pid_max can never exist, so this arm is race-free: it is the one that has
	// to hold for the test to be an oracle at all.
	if err := hcSignalDaemon(1<<30, 0); !errors.Is(err, syscall.ESRCH) {
		t.Errorf("hcSignalDaemon(impossible pid, 0) = %v, want ESRCH", err)
	}

	// The same answer for a pid that existed and was reaped, which is the shape the cleaner
	// actually meets. This one IS racy — the kernel could hand that number to a new process
	// between the reap and the call — so a non-ESRCH answer skips rather than fails. The
	// arm above is what keeps the test honest if that ever happens.
	exe, env := helperCommand(t, "exit:0")
	cmd := exec.Command(exe)
	cmd.Env = buildEnv(env)
	if err := cmd.Run(); err != nil {
		t.Fatalf("helper: %v", err)
	}
	dead := cmd.Process.Pid
	if _, err := os.Stat("/proc/" + strconv.Itoa(dead)); err == nil {
		t.Skipf("pid %d was reused before the assertion", dead)
	}
	if err := hcSignalDaemon(dead, 0); !errors.Is(err, syscall.ESRCH) {
		t.Skipf("hcSignalDaemon(reaped pid %d, 0) = %v, not ESRCH: the pid was reused mid-test", dead, err)
	}
}

// TestEndGroupsTwoPhaseSignalArms covers the two arms that decide NOT to escalate.
func TestEndGroupsTwoPhaseSignalArms(t *testing.T) {
	t.Run("a group that is already gone is not counted as signalled", func(t *testing.T) {
		root, mk, _ := fakeProc(t)
		oldGrp, oldSig, oldClock, oldSleep := procinfo.KillGroupForTest(), hcHoldPid, hcClock, hcSleep
		t.Cleanup(func() { procinfo.SetKillGroupForTest(oldGrp); hcHoldPid, hcClock, hcSleep = oldSig, oldClock, oldSleep })
		now := time.Unix(2_000_000, 0)
		hcClock = func() time.Time { return now }
		hcSleep = func(d time.Duration) { now = now.Add(d) }
		// The process is still in the fake tree (so the pre-signal identity check passes),
		// but the kernel says it is gone by the time the signal lands.
		mk(noSuchPid+7001, "stat", hcRunningStat(noSuchPid+7001, 1, noSuchPid+7001, "1"))
		procinfo.SetKillGroupForTest(func(int, syscall.Signal) error { return syscall.ESRCH })
		hcHoldPid = holdWith(func(int, syscall.Signal) error { return syscall.ESRCH })

		signalled, survived := endGroupsTwoPhase([]hcGroup{{tracked: tracked{pid: noSuchPid + 7001, pgid: noSuchPid + 7001, startTicks: "1"}}}, "orphaned process group")
		if signalled != 0 || survived != 0 {
			t.Errorf("signalled=%d survived=%d, want 0 and 0 for an already-gone group", signalled, survived)
		}
		_ = root
	})

	t.Run("a pid reused during the grace is never SIGKILLed", func(t *testing.T) {
		root, mk, _ := fakeProc(t)
		oldGrp, oldSig, oldClock, oldSleep := procinfo.KillGroupForTest(), hcHoldPid, hcClock, hcSleep
		t.Cleanup(func() { procinfo.SetKillGroupForTest(oldGrp); hcHoldPid, hcClock, hcSleep = oldSig, oldClock, oldSleep })

		const pid = noSuchPid + 7002
		mk(pid, "stat", hcRunningStat(pid, 1, pid, "1"))

		var sent []syscall.Signal
		procinfo.SetKillGroupForTest(func(_ int, sig syscall.Signal) error {
			if sig == 0 { // the hcGroupExists probe
				return nil
			}
			sent = append(sent, sig)
			return nil // SIGTERM lands but the process does not exit
		})
		hcHoldPid = holdWith(func(_ int, sig syscall.Signal) error { sent = append(sent, sig); return nil })

		// The wait reads the clock once for the deadline, then once per poll before the
		// liveness checks. One sleep jumps the whole grace, so the third read starts the
		// last poll. The stat rewritten there makes that poll read the pid as reused, so
		// the wait drops it and no SIGKILL lands.
		now := time.Unix(2_000_000, 0)
		hcSleep = func(time.Duration) { now = now.Add(hcTermGrace) }
		clocks, reused := 0, false
		hcClock = func() time.Time {
			clocks++
			if clocks == 3 { // 1: the grace deadline. 2: poll one. 3: the check that returns.
				reused = true
				mk(pid, "stat", hcRunningStat(pid, 1, pid, "9999")) // a different process now
			}
			return now
		}

		signalled, survived := endGroupsTwoPhase([]hcGroup{{tracked: tracked{pid: pid, pgid: pid, startTicks: "1"}}}, "orphaned process group")
		if !reused {
			t.Fatal("the fixture never reused the pid; endGroupsTwoPhase's clock reads no longer line up")
		}
		if signalled != 1 {
			t.Errorf("signalled = %d, want 1 (the SIGTERM did land)", signalled)
		}
		if survived != 0 {
			t.Errorf("survived = %d, want 0: a reused pid is dropped, not counted", survived)
		}
		for _, sig := range sent {
			if sig == syscall.SIGKILL {
				t.Errorf("SIGKILL was sent to a reused pid (signals: %v)", sent)
			}
		}
		_ = root
	})

	t.Run("a pid reused after the last poll is never SIGKILLed", func(t *testing.T) {
		root, mk, _ := fakeProc(t)
		oldGrp, oldClock, oldSleep := procinfo.KillGroupForTest(), hcClock, hcSleep
		t.Cleanup(func() { procinfo.SetKillGroupForTest(oldGrp); hcClock, hcSleep = oldClock, oldSleep })
		now := time.Unix(2_000_000, 0)
		hcClock = func() time.Time { return now }
		hcSleep = func(d time.Duration) { now = now.Add(d) }

		// alive ignores SIGTERM. gone exits on SIGTERM, and a member of its group stays.
		// The last poll reads alive as itself, then sends gone's group its SIGKILL. That
		// SIGKILL rewrites the stat of alive: its pid is reused after the last poll, right
		// before the identity test of endGroupsTwoPhase.
		const alive, gone = noSuchPid + 7003, noSuchPid + 7004
		mk(alive, "stat", hcRunningStat(alive, 1, alive, "1"))
		mk(gone, "stat", hcRunningStat(gone, 1, gone, "1"))
		var kills []int
		procinfo.SetKillGroupForTest(func(pid int, sig syscall.Signal) error {
			switch sig {
			case syscall.SIGTERM:
				if pid == gone {
					_ = os.RemoveAll(filepath.Join(root, strconv.Itoa(pid)))
				}
			case syscall.SIGKILL:
				kills = append(kills, pid)
				if pid == gone {
					mk(alive, "stat", hcRunningStat(alive, 1, alive, "9999")) // a different process now
				}
			}
			return nil // the group of gone still answers
		})

		signalled, survived := endGroupsTwoPhase([]hcGroup{
			{tracked: tracked{pid: alive, pgid: alive, startTicks: "1"}},
			{tracked: tracked{pid: gone, pgid: gone, startTicks: "1"}},
		}, "orphaned process group")
		if signalled != 2 || survived != 0 {
			t.Errorf("signalled=%d survived=%d, want 2 and 0", signalled, survived)
		}
		if !slices.Equal(kills, []int{gone}) {
			t.Errorf("SIGKILL = %v, want only [%d]: the reused pid %d got one", kills, gone, alive)
		}
	})
}
