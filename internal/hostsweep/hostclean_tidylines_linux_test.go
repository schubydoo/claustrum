//go:build linux

package hostsweep

import (
	"fmt"
	"net"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Two lines of the tidy, as 87375cc7 and 13047a51 print them (measured on Linux).

// TestTidyLineOfASocketThatCannotBeProbed (13047a51, measured on Linux): the socket of an idle run dir
// belongs to another account, so its dial fails with a permission error. The dir stays,
// with the line of the row.
func TestTidyLineOfASocketThatCannotBeProbed(t *testing.T) {
	fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	oldDial := hcDial
	t.Cleanup(func() { hcDial = oldDial })
	hcDial = func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.EACCES} }
	e := hcNewEntry(t, "r1", 40*24*time.Hour)
	buf := captureLogBuf(t)

	var sum hcSummary
	c.sweepRunFolders([]staleRunFolder{e}, &sum)

	want := fmt.Sprintf("[hostclean] run dir %q unused for 40 days: kept, its socket could not be probed conclusively\n", e.dirPath)
	if got := buf.String(); !strings.HasSuffix(got, want) || strings.Count(got, "\n") != 1 {
		t.Errorf("log = %q, want the one line %q", got, want)
	}
	if sum.runDirsRemoved != 0 {
		t.Errorf("the dir was removed: %+v", sum)
	}
}

// TestTidyLineOfADaemonThatOutlivesSIGTERM (13047a51, measured on Linux): an idle daemon ignores its SIGTERM.
// It gets no SIGKILL, and the run dir gets the line of the row.
func TestTidyLineOfADaemonThatOutlivesSIGTERM(t *testing.T) {
	proot, mk, link := fakeProc(t)
	c := hcTestCleaner(t, "/opt/claude")
	e := hcNewEntry(t, "r2", 40*24*time.Hour)
	self := hcRetireFixture(t, proot, mk, link, e.socket)
	var sent []syscall.Signal
	hcHoldPid = holdWith(func(_ int, sig syscall.Signal) error { sent = append(sent, sig); return nil })
	now := hcClock()
	hcClock = func() time.Time { return now }
	hcSleep = func(d time.Duration) { now = now.Add(d) }
	oldDial := hcDial
	t.Cleanup(func() { hcDial = oldDial })
	hcDial = func(string) (net.Conn, error) { return newFakePeerConn(t), nil }
	buf := captureLogBuf(t)

	var sum hcSummary
	c.sweepRunFolders([]staleRunFolder{e}, &sum)

	if len(sent) != 1 || sent[0] != syscall.SIGTERM {
		t.Errorf("signals = %v, want one SIGTERM", sent)
	}
	want := fmt.Sprintf("[hostclean] run dir %q unused for 40 days: its daemon (pid %d) was not retired: it did not exit within 3s of SIGTERM; left running\n", e.dirPath, self)
	if got := buf.String(); !strings.Contains(got, want) {
		t.Errorf("log = %q, want %q", got, want)
	}
}
