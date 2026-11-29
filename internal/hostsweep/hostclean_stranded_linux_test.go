//go:build linux

package hostsweep

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/schubydoo/claustrum/internal/procinfo"
)

// The stranded step of a pass on Linux. 87375cc7 and 13047a51 measured on Linux: a daemon
// whose socket folder is gone and that holds no daemon.lock gets one SIGKILL through a pid
// file descriptor. A member of its group gets SIGTERM, then SIGKILL through the same
// descriptor 3 s later. Every signal here goes through the seams of hcNewPassFixture, which
// reach fake pids only.

// hcPlantStranded makes a daemon of the fixture at <base>/srv/<ver>/server that serves the
// socket <base>/run/<gone>/rpc.sock, whose folder does not exist. It is old, marked and has
// three pipes for stdio.
func hcPlantStranded(t *testing.T, f *hcPassFix, pid int, ver, gone string) string {
	t.Helper()
	exe := filepath.Join(f.base, "srv", ver, "server")
	socket := filepath.Join(f.runRoot, gone, rpcSockBasename)
	hcFakeDaemonUID(t, f.proot, f.mk, f.link, pid, exe, []string{exe, "-serve", "-socket", socket}, true, "1", f.uid)
	hcPipeStdio(f.link, pid)
	return socket
}

// hcPlantMember makes a member of the group of the daemon lead: same program, the daemon as
// its parent and its group.
func hcPlantMember(t *testing.T, f *hcPassFix, pid, lead int, ver string) {
	t.Helper()
	exe := filepath.Join(f.base, "srv", ver, "server")
	hcFakeDaemonUID(t, f.proot, f.mk, f.link, pid, exe, []string{exe, "--member", "--output-format", "stream-json"}, true, "1", f.uid)
	f.mk(pid, "stat", hcRunningStat(pid, lead, lead, "1"))
	hcPipeStdio(f.link, pid)
}

// TestPassEndsStrandedDaemonsAndTheirMember is the row on Linux: d1 is a stranded daemon, d2
// is one with a member that ignores SIGTERM, and o1 is an orphaned Claude Code group. Both
// daemons get SIGKILL, the member gets SIGTERM and SIGKILL 3 s later, all through the pid
// file descriptor hold. The orphan group gets its SIGTERM after that. The lines and the
// summary are those of the row.
func TestPassEndsStrandedDaemonsAndTheirMember(t *testing.T) {
	f := hcNewPassFixture(t)
	const d1, d2, member, o1 = noSuchPid + 11, noSuchPid + 12, noSuchPid + 13, noSuchPid + 14
	s1 := hcPlantStranded(t, f, d1, "v2", "gone-d1")
	s2 := hcPlantStranded(t, f, d2, "v3", "gone-d2")
	hcPlantMember(t, f, member, d2, "v3")
	f.keepOnTerm[member] = true
	hcFakeDaemonUID(t, f.proot, f.mk, f.link, o1, filepath.Join(f.base, "ccd-cli", "2.0.1"),
		[]string{"claude", "--output-format", "stream-json", "--verbose"}, true, "1", f.uid)
	hcPipeStdio(f.link, o1)
	buf := captureLogBuf(t)

	sum := f.c.Pass()

	var got []string
	for _, h := range f.held {
		got = append(got, fmt.Sprintf("%d %v", h.pid, h.sig))
	}
	want := []string{
		fmt.Sprintf("%d %v", d1, syscall.SIGKILL),
		fmt.Sprintf("%d %v", d2, syscall.SIGKILL),
		fmt.Sprintf("%d %v", member, syscall.SIGTERM),
		fmt.Sprintf("%d %v", member, syscall.SIGKILL),
	}
	if strings.Join(got, ", ") != strings.Join(want, ", ") {
		t.Fatalf("signals through the pid descriptor = %v, want %v", got, want)
	}
	if gap := f.held[3].at.Sub(f.held[2].at); gap != hcTermGrace {
		t.Errorf("the SIGKILL of the member came %s after its SIGTERM, want %s", gap, hcTermGrace)
	}
	if len(f.single) != 0 || len(f.group) != 1 || f.group[0] != o1 {
		t.Errorf("other signals: single=%v group=%v, want none and the orphan group %d", f.single, f.group, o1)
	}
	log := buf.String()
	lines := []string{
		fmt.Sprintf("[hostclean] ending stranded daemon pid %d: it was started for %q, which no longer leads to it, and it holds no run-dir lock: SIGKILL\n", d1, s1),
		fmt.Sprintf("[hostclean] ending stranded daemon pid %d: it was started for %q, which no longer leads to it, and it holds no run-dir lock: SIGKILL\n", d2, s2),
		fmt.Sprintf("[hostclean] ending process %d left behind by stranded daemon %d: SIGTERM\n", member, d2),
		fmt.Sprintf("[hostclean] process %d outlived SIGTERM for 3s: SIGKILL\n", member),
		fmt.Sprintf("[hostclean] ending orphaned Claude Code process group %d (its daemon is gone): SIGTERM\n", o1),
	}
	at := 0
	for _, l := range lines {
		i := strings.Index(log[at:], l)
		if i < 0 {
			t.Fatalf("log lacks %q after offset %d, in this order\nlog: %s", l, at, log)
		}
		at += i + len(l)
	}
	const summary = "stranded daemons signalled 2 (ended 2, survived 0) plus 1 process(es)/group(s) they left behind; orphaned Claude Code groups signalled 1 (survived 0); abandoned daemons retired 0; dead run dirs removed 0; candidates left undecided 0"
	if sum.String() != summary {
		t.Errorf("summary = %q, want %q", sum.String(), summary)
	}
}

// TestPassSendsNoSIGKILLToAMemberThatEnds: a member that ends on its SIGTERM gets no
// SIGKILL and no line, and the step waits no grace for it.
func TestPassSendsNoSIGKILLToAMemberThatEnds(t *testing.T) {
	f := hcNewPassFixture(t)
	const d, member = noSuchPid + 21, noSuchPid + 22
	hcPlantStranded(t, f, d, "v3", "gone")
	hcPlantMember(t, f, member, d, "v3")
	buf := captureLogBuf(t)

	sum := f.c.Pass()

	if len(f.held) != 2 || f.held[1].pid != member || f.held[1].sig != syscall.SIGTERM {
		t.Fatalf("signals = %+v, want the SIGKILL of the daemon and the SIGTERM of the member", f.held)
	}
	if strings.Contains(buf.String(), "outlived SIGTERM") {
		t.Errorf("log names a SIGKILL of the member: %s", buf.String())
	}
	if sum.strandedLeftover != 1 {
		t.Errorf("left behind = %d, want 1", sum.strandedLeftover)
	}
}

// TestPassSparesTheseDaemons: each shape here gets no signal and no stranded line. The
// spare of a real daemon that holds daemon.lock and of a young one is measured (see findStranded
// and TestStrandedAndOrphanAgeIsFiveMinutes). The other gates are claustrum's own, not measured.
func TestPassSparesTheseDaemons(t *testing.T) {
	const d = noSuchPid + 31
	cases := []struct {
		name  string
		stage func(t *testing.T, f *hcPassFix)
	}{
		{"it holds a daemon.lock open", func(t *testing.T, f *hcPassFix) {
			f.link(d, "fd/7", filepath.Join(f.runRoot, "moved", runDirLockName))
		}},
		{"its run folder is gone and it still holds daemon.lock", func(t *testing.T, f *hcPassFix) {
			f.link(d, "fd/7", filepath.Join(f.runRoot, "gone", runDirLockName)+" (deleted)")
		}},
		{"its descriptors cannot be read", func(t *testing.T, f *hcPassFix) {
			if err := os.RemoveAll(filepath.Join(f.proot, fmt.Sprint(d), "fd")); err != nil {
				t.Fatal(err)
			}
		}},
		{"it has a client", func(t *testing.T, f *hcPassFix) {
			f.link(d, "fd/5", "socket:[777]")
			f.mk(d, "net/unix", "Num RefCount Protocol Flags Type St Inode Path\n0: 00000002 00000000 00000000 0001 03 777\n")
		}},
		{"its socket path exists and refuses", func(t *testing.T, f *hcPassFix) {
			f.dial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED} }
		}},
		{"its socket cannot be probed", func(t *testing.T, f *hcPassFix) {
			f.dial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.EACCES} }
		}},
		{"it lacks the daemon-child marker", func(t *testing.T, f *hcPassFix) {
			f.mk(d, "environ", "PATH=/bin\x00")
		}},
		{"it is young", func(t *testing.T, f *hcPassFix) {
			f.mk(d, "stat", hcRunningStat(d, 1, d, "9999990")) // 100 ms before the uptime of the fixture
		}},
		{"it is stopped", func(t *testing.T, f *hcPassFix) {
			f.mk(d, "stat", fmt.Sprintf("%d (server) T 1 %d %s1 x", d, d, strings.Repeat("0 ", 16)))
		}},
		{"it belongs to another user", func(t *testing.T, f *hcPassFix) {
			f.mk(d, "status", fmt.Sprintf("Uid:\t%d\t%d\t%d\t%d\n", f.uid+1, f.uid+1, f.uid+1, f.uid+1))
		}},
		{"its socket is no run-dir socket", func(t *testing.T, f *hcPassFix) {
			exe := filepath.Join(f.base, "srv", "v2", "server")
			f.mk(d, "cmdline", strings.Join([]string{exe, "-serve", "-socket", filepath.Join(f.base, "gone", rpcSockBasename)}, "\x00")+"\x00")
		}},
		{"it runs another program", func(t *testing.T, f *hcPassFix) {
			if err := os.Remove(filepath.Join(f.proot, fmt.Sprint(d), "exe")); err != nil {
				t.Fatal(err)
			}
			f.link(d, "exe", filepath.Join(f.base, "srv", "v2", "other"))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := hcNewPassFixture(t)
			hcPlantStranded(t, f, d, "v2", "gone")
			tc.stage(t, f)
			buf := captureLogBuf(t)

			sum := f.c.Pass()

			if len(f.held) != 0 || len(f.single) != 0 || len(f.group) != 0 {
				t.Errorf("signals: held=%+v single=%v group=%v, want none", f.held, f.single, f.group)
			}
			if strings.Contains(buf.String(), "stranded") || sum.strandedSignalled != 0 {
				t.Errorf("the pass ended a stranded daemon: %s", buf.String())
			}
		})
	}
}

// TestStrandedStepTestsTheIdentityAfterTheOpen: the step opens the pid file descriptor,
// then tests the identity, then sends through that descriptor, with no kill fallback. Here
// the pid of the daemon, or of the member, changes hands right after the open. That pid then
// gets no signal. The control has no change of hands.
func TestStrandedStepTestsTheIdentityAfterTheOpen(t *testing.T) {
	const d, member = noSuchPid + 41, noSuchPid + 42
	for _, tc := range []struct {
		name   string
		reuse  int
		wanted []string
	}{
		{"control", 0, []string{"41 killed", "42 terminated"}},
		{"the daemon changes hands", d, nil},
		{"the member changes hands", member, []string{"41 killed"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := hcNewPassFixture(t)
			hcPlantStranded(t, f, d, "v3", "gone")
			hcPlantMember(t, f, member, d, "v3")
			hcHoldStranded = holdByFD // the real hold over the fake pidfd calls below
			oldOpen, oldSend, oldKill := procinfo.PidfdOpenForTest(), procinfo.PidfdSendForTest(), procinfo.KillPidForTest()
			t.Cleanup(func() {
				procinfo.SetPidfdOpenForTest(oldOpen)
				procinfo.SetPidfdSendForTest(oldSend)
				procinfo.SetKillPidForTest(oldKill)
			})
			fds := map[int]int{}
			procinfo.SetPidfdOpenForTest(func(p int) (int, error) {
				fd, err := syscall.Open(os.DevNull, syscall.O_RDONLY, 0)
				fds[fd] = p
				if p == tc.reuse {
					f.mk(p, "stat", hcRunningStat(p, 1, p, "424242")) // the same number, another start
				}
				return fd, err
			})
			var sent []string
			procinfo.SetPidfdSendForTest(func(fd int, sig syscall.Signal) error {
				p := fds[fd]
				sent = append(sent, fmt.Sprintf("%d %v", p-noSuchPid, sig))
				_ = os.RemoveAll(filepath.Join(f.proot, fmt.Sprint(p))) // each signal ends the fake pid
				return nil
			})
			kills := 0
			procinfo.SetKillPidForTest(func(int, syscall.Signal) error { kills++; return nil })

			f.c.Pass()

			if strings.Join(sent, ", ") != strings.Join(tc.wanted, ", ") {
				t.Errorf("signals through the descriptor = %v, want %v", sent, tc.wanted)
			}
			if kills != 0 {
				t.Errorf("kill was called %d times, want 0", kills)
			}
		})
	}
}

// TestStrandedStepSignalsOnlyThroughTheHold: the production file of the step names no
// signal call but its hold seam, and the seam is procinfo.HoldPIDByFD.
func TestStrandedStepSignalsOnlyThroughTheHold(t *testing.T) {
	forbidden := map[string]bool{
		"Kill": true, "KillGroup": true, "killGroup": true, "HoldPID": true,
		"hcHoldPid": true, "hcHoldDaemon": true, "Syscall": true, "RawSyscall": true,
	}
	src, err := os.ReadFile("hostclean_stranded_linux.go")
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "hostclean_stranded_linux.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	holds := 0
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if forbidden[x.Sel.Name] {
				t.Errorf("selector %s is a signal call outside the hold", x.Sel.Name)
			}
		case *ast.Ident:
			if forbidden[x.Name] {
				t.Errorf("name %s is a signal call outside the hold", x.Name)
			}
			if x.Name == "hcHoldStranded" {
				holds++
			}
		}
		return true
	})
	if holds < 2 {
		t.Errorf("hcHoldStranded appears %d times, want its declaration and its uses", holds)
	}
	if !strings.Contains(string(mustRead(t, "names_linux.go")), "return procinfo.HoldPIDByFD(pid)") {
		t.Error("holdByFD does not return procinfo.HoldPIDByFD")
	}
}

func mustRead(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestStrandedHoldEndsARealChild: the real hold of the step ends a helper of this test
// with SIGKILL through its pid file descriptor.
func TestStrandedHoldEndsARealChild(t *testing.T) {
	cmd := hcStartSleeper(t)
	send, release, err := holdByFD(cmd.Process.Pid)
	if errors.Is(err, syscall.ENOSYS) || errors.Is(err, syscall.EPERM) {
		t.Skipf("no pid file descriptor here: %v", err)
	}
	if err != nil {
		t.Fatalf("hold: %v", err)
	}
	defer release()
	if err := send(syscall.SIGKILL); err != nil {
		t.Fatalf("send: %v", err)
	}
	if sig := hcWaitSignal(t, cmd); sig != syscall.SIGKILL {
		t.Errorf("the helper ended on %v, want SIGKILL", sig)
	}
}

// hcHeldText renders the signals of the stranded step as "<pid - noSuchPid> <signal>".
func hcHeldText(f *hcPassFix) string {
	var out []string
	for _, h := range f.held {
		out = append(out, fmt.Sprintf("%d %v", h.pid-noSuchPid, h.sig))
	}
	return strings.Join(out, ", ")
}

// hcOtherNS gives pid a mount namespace that is not the one of the cleaner.
func hcOtherNS(t *testing.T, f *hcPassFix, pid int) {
	t.Helper()
	p := filepath.Join(f.proot, fmt.Sprint(pid), "ns", "mnt")
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	f.link(pid, "ns/mnt", "mnt:[4026539999]")
}

// TestPassSparesTheseDaemonsToo: more gates of the daemon, each claustrum's own, not
// measured. Each shape gets no signal.
func TestPassSparesTheseDaemonsToo(t *testing.T) {
	const d = noSuchPid + 61
	for _, tc := range []struct {
		name  string
		stage func(t *testing.T, f *hcPassFix)
	}{
		{"it runs in another namespace", func(t *testing.T, f *hcPassFix) { hcOtherNS(t, f, d) }},
		{"it is the parent of the cleaner", func(t *testing.T, f *hcPassFix) {
			old := hcGetppid
			t.Cleanup(func() { hcGetppid = old })
			hcGetppid = func() int { return d }
		}},
		{"its connections cannot be read", func(t *testing.T, f *hcPassFix) {
			f.link(d, "fd/5", "socket:[777]") // a socket, and no net/unix to read
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := hcNewPassFixture(t)
			hcPlantStranded(t, f, d, "v2", "gone")
			tc.stage(t, f)

			f.c.Pass()

			if len(f.held) != 0 || len(f.single) != 0 || len(f.group) != 0 {
				t.Errorf("signals: held=%s single=%v group=%v, want none", hcHeldText(f), f.single, f.group)
			}
		})
	}
}

// TestPassSparesTheCleanerItself: a stranded daemon with the pid of the cleaner gets no
// signal (claustrum's own, not measured). The control, a second stranded daemon in the
// same pass, gets its SIGKILL.
func TestPassSparesTheCleanerItself(t *testing.T) {
	const d = noSuchPid + 65
	f := hcNewPassFixture(t)
	hcPlantStranded(t, f, f.c.selfPid, "v2", "gone-self")
	hcPlantStranded(t, f, d, "v2", "gone-d")

	f.c.Pass()

	if len(f.held) != 1 || f.held[0].pid != d || f.held[0].sig != syscall.SIGKILL {
		t.Errorf("signals: held=%s, want the SIGKILL of the control only", hcHeldText(f))
	}
}

// TestPassSparesTheseMembers: the daemon gets its SIGKILL, and each process here gets no
// signal. The gates are claustrum's own, not measured.
func TestPassSparesTheseMembers(t *testing.T) {
	const d, m = noSuchPid + 71, noSuchPid + 72
	for _, tc := range []struct {
		name  string
		stage func(t *testing.T, f *hcPassFix)
	}{
		{"the daemon leads no group", func(t *testing.T, f *hcPassFix) {
			const g = noSuchPid + 79
			f.mk(d, "stat", hcRunningStat(d, 1, g, "1"))
			f.mk(m, "stat", hcRunningStat(m, d, g, "1"))
		}},
		{"it belongs to another user", func(t *testing.T, f *hcPassFix) {
			f.mk(m, "status", fmt.Sprintf("Uid:\t%d\t%d\t%d\t%d\n", f.uid+1, f.uid+1, f.uid+1, f.uid+1))
		}},
		{"it runs in another namespace", func(t *testing.T, f *hcPassFix) { hcOtherNS(t, f, m) }},
		{"it is the cleaner", func(t *testing.T, f *hcPassFix) {
			if err := os.RemoveAll(filepath.Join(f.proot, fmt.Sprint(m))); err != nil {
				t.Fatal(err)
			}
			hcPlantMember(t, f, f.c.selfPid, d, "v3") // the cleaner sits in the group
		}},
		{"it is the parent of the cleaner", func(t *testing.T, f *hcPassFix) {
			old := hcGetppid
			t.Cleanup(func() { hcGetppid = old })
			hcGetppid = func() int { return m }
		}},
		{"its daemon outlives the SIGKILL", func(t *testing.T, f *hcPassFix) { f.keepAlive[d] = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := hcNewPassFixture(t)
			hcPlantStranded(t, f, d, "v3", "gone")
			hcPlantMember(t, f, m, d, "v3")
			tc.stage(t, f)

			f.c.Pass()

			if got := hcHeldText(f); got != "71 killed" {
				t.Errorf("signals through the descriptor = %q, want only the SIGKILL of the daemon", got)
			}
		})
	}
}

// TestStrandedStepDoesNotRunPastTheProcessLimit: with more than 4096 processes the step
// sends nothing (claustrum's own, not measured). The control sends the SIGKILL.
func TestStrandedStepDoesNotRunPastTheProcessLimit(t *testing.T) {
	for _, tooMany := range []bool{false, true} {
		f := hcNewPassFixture(t)
		const d = noSuchPid + 81
		hcPlantStranded(t, f, d, "v2", "gone")
		p, res := inspect(d, true)
		if res != hcInspectOK {
			t.Fatalf("inspect: %v", res)
		}
		var sum hcSummary
		f.c.endStranded([]hcTracked{p}, tooMany, &sum)
		if want := map[bool]string{false: "81 killed", true: ""}[tooMany]; hcHeldText(f) != want {
			t.Errorf("tooMany=%v: signals = %q, want %q", tooMany, hcHeldText(f), want)
		}
	}
}

// TestStrandedAndOrphanAgeIsFiveMinutes: 87375cc7 and 13047a51 end a stranded daemon and an
// orphaned group in a flat ccd-cli from an age of 5 minutes. They ended both at 300 s and
// spared both at 270 s (measured on Linux, not finer than 30 s). The fixture's uptime is
// 100000 s at 100 ticks a second.
func TestStrandedAndOrphanAgeIsFiveMinutes(t *testing.T) {
	ticksAt := func(age int) string { return fmt.Sprint((100000 - age) * 100) }
	for _, tc := range []struct {
		age   int
		ended bool
	}{{270, false}, {300, true}} {
		t.Run(fmt.Sprintf("%ds", tc.age), func(t *testing.T) {
			f := hcNewPassFixture(t)
			const d, o = noSuchPid + 91, noSuchPid + 92
			hcPlantStranded(t, f, d, "v2", "gone")
			f.mk(d, "stat", hcRunningStat(d, 1, d, ticksAt(tc.age)))
			hcFakeDaemonUID(t, f.proot, f.mk, f.link, o, filepath.Join(f.base, "ccd-cli", "2.0.1"),
				[]string{"claude", "--output-format", "stream-json", "--verbose"}, true, ticksAt(tc.age), f.uid)
			hcPipeStdio(f.link, o)

			f.c.Pass()

			daemonEnded := len(f.held) == 1 && f.held[0].pid == d && f.held[0].sig == syscall.SIGKILL
			orphanEnded := len(f.group) == 1 && f.group[0] == o
			if tc.ended && (!daemonEnded || !orphanEnded) {
				t.Errorf("at %d s: held=%+v group=%v, want the daemon SIGKILL and the orphan group", tc.age, f.held, f.group)
			}
			if !tc.ended && (len(f.held) != 0 || len(f.group) != 0) {
				t.Errorf("at %d s: held=%+v group=%v, want no signal", tc.age, f.held, f.group)
			}
		})
	}
}
