//go:build linux

package hostsweep

import (
	"path/filepath"
	"strings"
	"syscall"

	"github.com/schubydoo/claustrum/internal/logging"
)

// The stranded daemons of a pass on Linux. A stranded daemon is a daemon of ours whose
// socket path no longer leads to it. 87375cc7 and 13047a51 end it with one SIGKILL
// through a pid file descriptor. A process left in its group then gets SIGTERM through a
// pid file descriptor, and SIGKILL through the same descriptor 3 s later if it still runs
// (measured on Linux). The row had a daemon whose socket folder was gone and that held no
// daemon.lock descriptor, and a member of its group that ignored SIGTERM. Both builds end
// such a daemon from an age of 5 minutes: 300 s ended, 270 s spared (measured on Linux, not
// finer than 30 s). Both builds spare a real daemon that still holds daemon.lock, with its
// run folder or only rpc.sock gone (measured on Linux). Every other gate below is
// claustrum's own, not measured.
// macOS has no such step (hostclean_darwin.go).

// hcHoldStranded is holdByFD behind a seam, so a test never signals a real process. Each
// signal of this file goes through it: the pid file descriptor hold with no kill fallback.
var hcHoldStranded = holdByFD

// The lines of the step, copied from the 87375cc7 and 13047a51 rows on Linux.
const (
	hcStrandedLog   = "[hostclean] ending stranded daemon pid %d: it was started for %q, which no longer leads to it, and it holds no run-dir lock: SIGKILL"
	hcLeftBehindLog = "[hostclean] ending process %d left behind by stranded daemon %d: SIGTERM"
	hcLeftKillLog   = "[hostclean] process %d outlived SIGTERM for %s: SIGKILL"
)

// strandedDaemon is one daemon that findStranded marked, with the other processes of its
// group as the snapshot showed them.
type strandedDaemon struct {
	tracked
	socket  string
	members []tracked
}

// hcHoldsRunDirLock reports whether the process holds a file named daemon.lock open. The
// second result is false when its descriptors cannot be read.
func hcHoldsRunDirLock(pid int) (holds, canRead bool) {
	m, ok := hcFdTargets(pid)
	if !ok {
		return false, false
	}
	for _, t := range m {
		if filepath.Base(strings.TrimSuffix(t, " (deleted)")) == runDirLockName {
			return true, true
		}
	}
	return false, true
}

// findStranded lists the stranded daemons of the snapshot. A daemon counts only when it is
// this user's own, in this namespace, not stopped and past the age of 5 minutes. It runs the
// daemon binary under the socket root, serves a run-dir socket there and carries the
// daemon-child marker. Its descriptors read, it holds no daemon.lock and has no client. Its
// socket path then does not exist. Any other state of the socket spares it. A real daemon of
// both builds still held daemon.lock after its rpc.sock or its run folder was deleted, and
// both builds spared it (measured on Linux). The end of a daemon with no lock and only
// rpc.sock gone, and the other gates, are claustrum's own, not measured.
func (c *hostCleaner) findStranded(procs []hcTracked) []strandedDaemon {
	var out []strandedDaemon
	for _, t := range procs {
		if t.pid < 2 || t.pid == c.selfPid || t.pid == hcGetppid() || !t.sameUID || !t.sameNS || t.stopped {
			continue
		}
		if !t.haveAge || hcClock().Sub(t.startWall) < hcMinAge {
			continue
		}
		if t.exe == "" || !c.roots.isDaemonBinary(t.exe) {
			continue
		}
		socket := serveSocketOfArgv(t.argv, c.roots.daemonBin)
		if socket == "" || filepath.Base(socket) != rpcSockBasename || !c.roots.under(socket, runComponent, 2) {
			continue
		}
		if !hcHasEnv(t.env, hcDaemonChildMarker) {
			continue
		}
		// The lock test comes before the dial, because a dial writes a line to the log of
		// the daemon (claustrum's own order).
		if holds, ok := hcHoldsRunDirLock(t.pid); !ok || holds {
			continue
		}
		if busy, ok := hcBusyCheck(t.pid); !ok || busy {
			continue
		}
		if state, _, _ := classifySocket(socket); state != hcSockMissing {
			continue
		}
		d := strandedDaemon{tracked: t.asTracked(), socket: socket}
		// Only a daemon that leads its own group has members.
		if t.pgid == t.pid {
			for _, p := range procs {
				if p.pgid == t.pid && p.pid != t.pid && p.pid > 1 && p.pid != c.selfPid && p.pid != hcGetppid() && p.sameUID && p.sameNS {
					d.members = append(d.members, p.asTracked())
				}
			}
		}
		out = append(out, d)
	}
	return out
}

// endStranded runs the stranded step of a pass. Each daemon gets SIGKILL after its identity
// test. The step then waits up to 1 s for them to exit (claustrum's own). The members of
// each daemon that exited get SIGTERM, and SIGKILL after 3 s if they still run. With more
// than 4096 processes the step does not run (claustrum's own, not measured).
func (c *hostCleaner) endStranded(procs []hcTracked, tooMany bool, sum *hcSummary) {
	if tooMany {
		return
	}
	var killed []waitEntry
	var sent []strandedDaemon
	for _, d := range c.findStranded(procs) {
		if !sendHeld(d.tracked, syscall.SIGKILL, func() { logging.Infof(hcStrandedLog, d.pid, d.socket) }) {
			continue
		}
		sum.strandedSignalled++
		killed = append(killed, waitEntry{tracked: d.tracked})
		sent = append(sent, d)
	}
	if len(killed) == 0 {
		return
	}
	survivors := awaitLeaderExit(killed, hcClock().Add(hcKillSettle))
	sum.strandedSurvived = len(survivors)
	sum.strandedEnded = len(killed) - len(survivors)
	alive := make(map[int]bool, len(survivors))
	for _, s := range survivors {
		alive[s.pid] = true
	}
	var held []heldMember
	defer func() {
		for _, h := range held {
			h.release()
		}
	}()
	for _, d := range sent {
		if alive[d.pid] {
			continue // a daemon that outlived SIGKILL keeps its group (claustrum's own)
		}
		for _, m := range d.members {
			h, ok := holdMember(m, func() { logging.Infof(hcLeftBehindLog, m.pid, d.pid) })
			if !ok {
				continue
			}
			sum.strandedLeftover++
			held = append(held, h)
		}
	}
	deadline := hcClock().Add(hcTermGrace)
	for {
		live := false
		for _, h := range held {
			if h.same() {
				live = true
				break
			}
		}
		if !live || !hcClock().Before(deadline) {
			break
		}
		hcSleep(hcWaitPoll)
	}
	for _, h := range held {
		if h.same() {
			logging.Infof(hcLeftKillLog, h.pid, hcTermGrace)
			_ = h.send(syscall.SIGKILL)
		}
	}
}

// sendHeld takes the pid file descriptor of t, tests its identity, calls before and sends
// sig through the descriptor. It reports whether the signal went out.
func sendHeld(t tracked, sig syscall.Signal, before func()) bool {
	send, release, err := hcHoldStranded(t.pid)
	if err != nil {
		return false
	}
	defer release()
	if !t.same() {
		return false
	}
	before()
	return send(sig) == nil
}

// heldMember is a member of a stranded group with the open pid file descriptor that its
// SIGTERM went through. Its SIGKILL goes through the same descriptor.
type heldMember struct {
	tracked
	send    func(syscall.Signal) error
	release func()
}

// holdMember takes the pid file descriptor of m, tests its identity, calls before and
// sends SIGTERM. It keeps the descriptor open when the signal went out.
func holdMember(m tracked, before func()) (heldMember, bool) {
	send, release, err := hcHoldStranded(m.pid)
	if err != nil {
		return heldMember{}, false
	}
	if !m.same() {
		release()
		return heldMember{}, false
	}
	before()
	if send(syscall.SIGTERM) != nil {
		release()
		return heldMember{}, false
	}
	return heldMember{tracked: m, send: send, release: release}, true
}
