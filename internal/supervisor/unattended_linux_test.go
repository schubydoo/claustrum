package supervisor

import (
	"os/exec"
	"path/filepath"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// TestUnheldStayOfAClaudeCodeKillsItsGroupTwice: a Claude Code child that stays at the
// SIGTERM gets the group SIGKILL of the end. The end of its group then sends one more,
// while the zombie leader is not reaped (13047a51, measured on Linux). The wait is
// shrunk here, and the member is the test's own.
func TestUnheldStayOfAClaudeCodeKillsItsGroupTwice(t *testing.T) {
	old := unheldEndGrace
	unheldEndGrace = 200 * time.Millisecond
	t.Cleanup(func() { unheldEndGrace = old })
	f := fakeUnheldTicker(t)
	sent := recordSignalsByProc(t)
	seen := recordLeftGroupSignals(t)
	m := newTestProcManager(t)
	pidFile := filepath.Join(t.TempDir(), "member")
	p := spawnUnheldNamed(t, m, "cc-stay", "ccd-cli", "group-leader", "cli", pidFile, "closed", "ignore", "ignore")
	member := drainMemberPid(t, pidFile)
	<-f.steps
	endUnheldNow(t, f, p)
	awaitDrainMemberGone(t, member)
	if got := sent(p.cmd.Process); !slices.Equal(got, []string{"TERM", "KILL"}) {
		t.Errorf("signals of the end = %q, want TERM, then the group KILL", got)
	}
	got := seen()
	if !slices.Equal(sigsOf(got), []syscall.Signal{syscall.SIGKILL}) {
		t.Fatalf("signals of the group end = %v, want one SIGKILL", got)
	}
	if got[0].leader != "Z" {
		t.Errorf("leader state at the second SIGKILL = %q, want the zombie Z", got[0].leader)
	}
}

// TestKillAfterStayKillSkips: the second group SIGKILL goes only to a Claude Code
// group of its own whose SIGKILL of the end landed. A shutdown, -keep-children, a
// temp-root kill and a claim of another path stop it (claustrum's own, not measured). Each case takes the claim. The kill call is a fake.
func TestKillAfterStayKillSkips(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*Proc)
		want []syscall.Signal
	}{
		{"claude code", func(*Proc) {}, []syscall.Signal{syscall.SIGKILL}},
		{"launcher", func(p *Proc) { p.cliGroupEnd = false }, nil},
		{"refused kill of the end", func(p *Proc) { p.unheldKillFailed = true }, nil},
		{"shutdown began", func(p *Proc) { p.stopsBegan.Store(true) }, nil},
		{"keep children", func(p *Proc) { p.keepsGroup = true }, nil},
		{"temp root killed", func(p *Proc) { p.tempRootKilled.Store(true) }, nil},
		{"claim of another path", func(p *Proc) { p.groupKillClaimed.Store(true) }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sent := fakeLeftGroup(t, nil)
			p := startExitedLeader(t, "lgstay")
			p.cliGroupEnd = true
			p.unheldKilled.Store(true)
			tc.set(p)
			p.settleLeftGroupHeld(make(chan struct{}))
			_ = p.cmd.Wait()
			if got := sent(); !slices.Equal(got, tc.want) {
				t.Errorf("signals = %v, want %v", got, tc.want)
			}
			if !p.groupKillClaimed.Load() {
				t.Error("the claim is free after the unattended end killed the group")
			}
		})
	}
	t.Run("no own group", func(t *testing.T) {
		sent := fakeLeftGroup(t, nil)
		exe, env := helperCommand(t, "group-leader")
		cmd := exec.Command(exe, "cli", "unused", "none", "exit", "go")
		cmd.Env = BuildEnv(env)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		p := &Proc{id: "lgstayng", cmd: cmd, running: true, endsGroup: true, cliGroupEnd: true, stopsBegan: &atomic.Bool{}}
		p.unheldKilled.Store(true)
		p.settleLeftGroupHeld(make(chan struct{}))
		_ = cmd.Wait()
		if got := sent(); len(got) != 0 {
			t.Errorf("signals = %v, want none", got)
		}
	})
}
