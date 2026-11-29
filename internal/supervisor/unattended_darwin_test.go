package supervisor

import (
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// TestUnheldStayOfAClaudeCodeProbesItsGroup: a Claude Code child that stays at the
// SIGTERM gets the group SIGKILL of the end. The end of its group then sends the probe
// kill(-pgid, 0) and no SIGKILL (13047a51, measured on macOS); that it comes right
// after the reap is claustrum's own. The
// wait is shrunk here, and the member is the test's own.
func TestUnheldStayOfAClaudeCodeProbesItsGroup(t *testing.T) {
	old := unheldEndGrace
	unheldEndGrace = 200 * time.Millisecond
	t.Cleanup(func() { unheldEndGrace = old })
	f := fakeUnheldTicker(t)
	sent := recordSignalsByProc(t)
	var mu sync.Mutex
	var group []syscall.Signal
	var reapedAtProbe []bool
	var held atomic.Pointer[Proc]
	real := signalLeftGroup
	signalLeftGroup = func(pgid int, sig syscall.Signal) error {
		mu.Lock()
		group = append(group, sig)
		q := held.Load()
		reapedAtProbe = append(reapedAtProbe, q != nil && q.leaderReapSeen.Load())
		mu.Unlock()
		return real(pgid, sig)
	}
	t.Cleanup(func() { signalLeftGroup = real })
	m := newTestProcManager(t)
	pidFile := filepath.Join(t.TempDir(), "member")
	p := spawnUnheldNamed(t, m, "cc-stay", "ccd-cli", "group-leader", "cli", pidFile, "closed", "ignore", "ignore")
	held.Store(p)
	member := drainMemberPid(t, pidFile)
	<-f.steps
	endUnheldNow(t, f, p)
	awaitDrainMemberGone(t, member)
	if got := sent(p.cmd.Process); !slices.Equal(got, []string{"TERM", "KILL"}) {
		t.Errorf("signals of the end = %q, want TERM, then the group KILL", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(group, []syscall.Signal{0}) {
		t.Fatalf("signals of the group end = %v, want the probe alone", group)
	}
	if !reapedAtProbe[0] {
		t.Error("the probe came before the reap")
	}
}
