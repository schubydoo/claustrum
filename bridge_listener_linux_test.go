//go:build linux

package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// dialOwnListener dials a listener of this process and returns the connection.
func dialOwnListener(t *testing.T) net.Conn {
	t.Helper()
	sock := adoptSocketDir(t, "")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	nc, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nc.Close() })
	return nc
}

// fakeNamespaces makes the reads of the check give the links of a peer with user
// and netns, against the own links user:[4026531837] and net:[4026531840].
func fakeNamespaces(t *testing.T, user, netns string) {
	t.Helper()
	old := listenerReadlink
	t.Cleanup(func() { listenerReadlink = old })
	listenerReadlink = func(path string) (string, error) {
		own := strings.HasPrefix(path, "/proc/self/")
		switch {
		case strings.HasSuffix(path, "/ns/user") && own:
			return "user:[4026531837]", nil
		case strings.HasSuffix(path, "/ns/user"):
			return user, nil
		case own:
			return "net:[4026531840]", nil
		}
		return netns, nil
	}
}

// TestListenerAnswerOwnNamespaces: a daemon in the own namespaces answers on
// (13047a51, measured on Linux). The stub makes the listener of this process a
// daemon for the socket.
func TestListenerAnswerOwnNamespaces(t *testing.T) {
	skipWithoutNamespaceLinks(t)
	stubServes(t, true)
	answer, refusal := listenerAnswer(dialOwnListener(t), "")
	if refusal != nil || answer != listenerAnswerOn {
		t.Errorf("listenerAnswer = %q, %v, want on", answer, refusal)
	}
}

// TestListenerAnswerOtherNetNamespace: a listener in another net namespace is
// refused with other_namespace, in the text of 13047a51 (measured on Linux).
func TestListenerAnswerOtherNetNamespace(t *testing.T) {
	fakeNamespaces(t, "user:[4026531837]", "net:[4026532301]")
	_, refusal := listenerAnswer(dialOwnListener(t), "")
	want := fmt.Sprintf("refusing the listener (other_namespace): process %d listens in user:[4026531837] net:[4026532301], not user:[4026531837] net:[4026531840]; nothing was sent to it", os.Getpid())
	if refusal == nil || refusal.Error() != want {
		t.Errorf("listenerAnswer refusal = %v, want %q", refusal, want)
	}
}

// TestListenerAnswerOtherUserNamespace: another user namespace with the same net
// namespace is refused too (13047a51, measured on Linux).
func TestListenerAnswerOtherUserNamespace(t *testing.T) {
	fakeNamespaces(t, "user:[4026532400]", "net:[4026531840]")
	_, refusal := listenerAnswer(dialOwnListener(t), "")
	want := fmt.Sprintf("refusing the listener (other_namespace): process %d listens in user:[4026532400] net:[4026531840], not user:[4026531837] net:[4026531840]; nothing was sent to it", os.Getpid())
	if refusal == nil || refusal.Error() != want {
		t.Errorf("listenerAnswer refusal = %v, want %q", refusal, want)
	}
}

// TestBridgeValueOneRefusesOtherNetNamespace: value 1 refuses a daemon in another
// net namespace, and main exits 79 (13047a51, measured on Linux). The listener
// gets nothing (claustrum's own on Linux).
func TestBridgeValueOneRefusesOtherNetNamespace(t *testing.T) {
	fakeNamespaces(t, "user:[4026531837]", "net:[4026532301]")
	t.Setenv(bridgeListenerEnv, "1")
	sock, got := fakeListener(t, "")
	if code, exited := runMain(t, "-bridge", "-socket", sock); !exited || code != 79 {
		t.Errorf("main -bridge with value 1 and another net namespace: exit %d (exited %v), want 79", code, exited)
	}
	if b := <-got; len(b) != 0 {
		t.Errorf("the listener got %q, want nothing", b)
	}
}

// fakePeer makes the check read the peer pid and uid from cred.
func fakePeer(t *testing.T, cred unix.Ucred) {
	t.Helper()
	old := listenerPeerCred
	t.Cleanup(func() { listenerPeerCred = old })
	listenerPeerCred = func(net.Conn) (*unix.Ucred, error) { return &cred, nil }
}

// TestListenerAnswerOtherUser: a listener of another uid is refused with
// other_user, value 1 included, and main exits 79 (13047a51, measured on Linux
// with a daemon of uid 1). The listener gets nothing (claustrum's own on Linux).
func TestListenerAnswerOtherUser(t *testing.T) {
	other := uint32(os.Geteuid()) + 1
	fakePeer(t, unix.Ucred{Pid: int32(os.Getpid()), Uid: other})
	var stderr bytes.Buffer
	err := judgeSocketOwner(dialOwnListener(t), "", "1", true, &stderr)
	want := fmt.Sprintf("refusing the listener (other_user): user %d listens; nothing was sent to it", other)
	if err == nil || err.Error() != want {
		t.Errorf("value 1 with another uid: %v, want %q", err, want)
	}
	if stderr.Len() != 0 {
		t.Errorf("value 1 with another uid: stderr %q, want none", stderr.String())
	}
	t.Setenv(bridgeListenerEnv, "1")
	sock, got := fakeListener(t, "")
	if code, exited := runMain(t, "-bridge", "-socket", sock); !exited || code != 79 {
		t.Errorf("main -bridge with value 1 and another uid: exit %d (exited %v), want 79", code, exited)
	}
	if b := <-got; len(b) != 0 {
		t.Errorf("the listener got %q, want nothing", b)
	}
}

// TestFailedReadsAnswerUnavailable: a failed read of the peer or of the own
// namespaces answers unavailable. Value 1 then passes, and strict refuses with
// too_weak (claustrum's own, not measured). A client in another pid namespace
// gets unavailable on 13047a51 (measured on Linux).
func TestFailedReadsAnswerUnavailable(t *testing.T) {
	oldCred, oldLink := listenerPeerCred, listenerReadlink
	t.Cleanup(func() { listenerPeerCred, listenerReadlink = oldCred, oldLink })
	for _, tc := range []struct {
		name string
		set  func()
	}{
		{"peer", func() {
			listenerPeerCred = func(net.Conn) (*unix.Ucred, error) { return nil, errors.New("seam: no peer") }
			listenerReadlink = oldLink
		}},
		{"peer pid 0", func() {
			listenerPeerCred = func(net.Conn) (*unix.Ucred, error) {
				return &unix.Ucred{Pid: 0, Uid: uint32(os.Geteuid())}, nil
			}
			listenerReadlink = oldLink
		}},
		{"own namespaces", func() {
			listenerPeerCred = oldCred
			listenerReadlink = func(path string) (string, error) {
				if strings.HasPrefix(path, "/proc/self/") {
					return "", errors.New("seam: no link")
				}
				return oldLink(path)
			}
		}},
	} {
		tc.set()
		nc := dialOwnListener(t)
		var stderr bytes.Buffer
		if err := judgeSocketOwner(nc, "", "1", true, &stderr); err != nil {
			t.Errorf("%s read fails, value 1: %v, want a pass", tc.name, err)
		}
		if got, want := stderr.String(), "claustrum: listener check (unavailable)\n"; got != want {
			t.Errorf("%s read fails, value 1: stderr %q, want %q", tc.name, got, want)
		}
		err := judgeSocketOwner(nc, "", "strict", true, &stderr)
		var refused *ownerRejection
		if !errors.As(err, &refused) || refused.kind != "too_weak" {
			t.Errorf("%s read fails, strict: %v, want the too_weak refusal", tc.name, err)
		}
	}
}

// TestListenerAnswerUnreadable: a failed read of the namespaces of the listener
// refuses with unreadable and the error of the read, value 1 included, and main
// exits 79 (13047a51, measured on Linux with a client in another user namespace).
// The listener gets nothing (claustrum's own on Linux).
func TestListenerAnswerUnreadable(t *testing.T) {
	old := listenerReadlink
	t.Cleanup(func() { listenerReadlink = old })
	listenerReadlink = func(path string) (string, error) {
		if !strings.HasPrefix(path, "/proc/self/") {
			return "", &os.PathError{Op: "readlink", Path: path, Err: unix.EACCES}
		}
		return "user:[4026531837]", nil
	}
	var stderr bytes.Buffer
	err := judgeSocketOwner(dialOwnListener(t), "", "1", true, &stderr)
	want := fmt.Sprintf("refusing the listener (unreadable): readlink /proc/%d/ns/user: permission denied; nothing was sent to it", os.Getpid())
	if err == nil || err.Error() != want {
		t.Errorf("value 1 with an unreadable listener: %v, want %q", err, want)
	}
	if stderr.Len() != 0 {
		t.Errorf("value 1 with an unreadable listener: stderr %q, want none", stderr.String())
	}
	t.Setenv(bridgeListenerEnv, "1")
	sock, got := fakeListener(t, "")
	if code, exited := runMain(t, "-bridge", "-socket", sock); !exited || code != 79 {
		t.Errorf("main -bridge with value 1 and an unreadable listener: exit %d (exited %v), want 79", code, exited)
	}
	if b := <-got; len(b) != 0 {
		t.Errorf("the listener got %q, want nothing", b)
	}
}

// TestListenerAnswerOtherUserBeforeReads: a listener of another uid whose links
// cannot be read gets other_user, not unreadable. With a peer pid of 0 it gets
// other_user too. A daemon of another uid gets other_user and not unreadable on
// 13047a51 (measured on Linux with a daemon of uid 1). The order of the tests in
// claustrum's code is claustrum's own, not measured.
func TestListenerAnswerOtherUserBeforeReads(t *testing.T) {
	old := listenerReadlink
	t.Cleanup(func() { listenerReadlink = old })
	listenerReadlink = func(path string) (string, error) {
		if !strings.HasPrefix(path, "/proc/self/") {
			return "", &os.PathError{Op: "readlink", Path: path, Err: unix.EACCES}
		}
		return "user:[4026531837]", nil
	}
	other := uint32(os.Geteuid()) + 1
	want := fmt.Sprintf("refusing the listener (other_user): user %d listens; nothing was sent to it", other)
	for _, pid := range []int32{int32(os.Getpid()), 0} {
		fakePeer(t, unix.Ucred{Pid: pid, Uid: other})
		var stderr bytes.Buffer
		err := judgeSocketOwner(dialOwnListener(t), "", "1", true, &stderr)
		if err == nil || err.Error() != want {
			t.Errorf("peer pid %d of another uid, unreadable links: %v, want %q", pid, err, want)
		}
	}
}

// skipWithoutNamespaceLinks skips a test where the own namespace links cannot be read.
func skipWithoutNamespaceLinks(t *testing.T) {
	t.Helper()
	for _, link := range []string{"/proc/self/ns/user", "/proc/self/ns/net"} {
		if _, err := os.Readlink(link); err != nil {
			t.Skipf("no namespace link here: %v", err)
		}
	}
}

// stubServes makes the daemon test of the check answer serves, and records the pid
// and socket that it got.
func stubServes(t *testing.T, serves bool) (gotPid *int, gotSocket *string) {
	t.Helper()
	old := listenerServes
	t.Cleanup(func() { listenerServes = old })
	gotPid, gotSocket = new(int), new(string)
	listenerServes = func(pid int, socket string) bool {
		*gotPid, *gotSocket = pid, socket
		return serves
	}
	return gotPid, gotSocket
}

// TestBridgeRefusesOtherProcess: a listener of the own uid in the own namespaces
// whose process is no daemon for the socket is refused with other_process. main
// exits 79 and the listener gets nothing (13047a51, measured on Linux with a fake
// listener). The listener runs in this test process, which is no
// -serve daemon. Stdin holds a server.ping frame, so a bridge that passed the check
// sends it.
func TestBridgeRefusesOtherProcess(t *testing.T) {
	skipWithoutNamespaceLinks(t)
	ping := filepath.Join(t.TempDir(), "ping")
	if err := os.WriteFile(ping, []byte(`{"jsonrpc":"2.0","id":1,"method":"server.ping"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(ping)
	if err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = in
	t.Cleanup(func() { os.Stdin = oldStdin; _ = in.Close() })
	for _, value := range []string{"1", "strict"} {
		if _, err := in.Seek(0, 0); err != nil {
			t.Fatal(err)
		}
		t.Setenv(bridgeListenerEnv, value)
		sock, got := fakeListener(t, "")
		code, exited, _, stderr := runMainOut(t, "-bridge", "-socket", sock)
		if !exited || code != 79 {
			t.Errorf("value %q: main -bridge exit %d (exited %v), want 79", value, code, exited)
		}
		want := fmt.Sprintf("claustrum: refusing the listener (other_process): pid %d, the pid on record, is no daemon for this socket; nothing was sent to it\n", os.Getpid())
		if stderr != want {
			t.Errorf("value %q: stderr %q, want %q", value, stderr, want)
		}
		if b := <-got; len(b) != 0 {
			t.Errorf("value %q: the listener got %q, want nothing", value, b)
		}
	}
}

// TestListenerAnswerServingPeer: a peer that is a -serve daemon for the socket
// answers on, and the daemon test gets the peer pid and the socket of the bridge.
func TestListenerAnswerServingPeer(t *testing.T) {
	skipWithoutNamespaceLinks(t)
	gotPid, gotSocket := stubServes(t, true)
	sock := adoptSocketDir(t, "")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	nc, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nc.Close() })
	if answer, refusal := listenerAnswer(nc, sock); refusal != nil || answer != listenerAnswerOn {
		t.Errorf("listenerAnswer = %q, %v, want on", answer, refusal)
	}
	if *gotPid != os.Getpid() || *gotSocket != sock {
		t.Errorf("the daemon test got pid %d and socket %q, want %d and %q", *gotPid, *gotSocket, os.Getpid(), sock)
	}
}

// TestBridgePassesDaemonOfAnotherName: a child of the test binary under another file
// name, with the argv "<other name> -serve -socket <sock>", is a daemon for the
// socket. The check answers on and the frame of the bridge reaches it. So does a
// child whose -socket is relative to its own working folder, while the bridge names
// the socket by its absolute path. Any program name and the file compare pass
// (claustrum's own, not measured).
func TestBridgePassesDaemonOfAnotherName(t *testing.T) {
	skipWithoutNamespaceLinks(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "other-daemon")
	if err := os.Symlink(exe, link); err != nil {
		t.Fatal(err)
	}
	for _, relative := range []bool{false, true} {
		t.Run(fmt.Sprintf("relative=%v", relative), func(t *testing.T) {
			sock := adoptSocketDir(t, "")
			child := exec.Command(link, "-serve", "-socket", sock)
			if relative {
				child = exec.Command(link, "-serve", "-socket", filepath.Base(sock))
				child.Dir = filepath.Dir(sock)
			}
			passesDaemonChild(t, child, sock)
		})
	}
}

// passesDaemonChild starts child in the serve-listener mode and runs main -bridge with
// strict on sock and a server.ping frame on stdin. It wants a pass and the frame at
// the child.
func passesDaemonChild(t *testing.T, child *exec.Cmd, sock string) {
	t.Helper()
	child.Env = append(os.Environ(), "CLAUSTRUM_TEST_HELPER=serve-listener")
	out, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = child.Process.Kill(); _ = child.Wait() })
	r := bufio.NewReader(out)
	if line, err := r.ReadString('\n'); err != nil || line != "ready\n" {
		t.Fatalf("the child said %q, %v, want ready", line, err)
	}
	const frame = `{"jsonrpc":"2.0","id":1,"method":"server.ping"}` + "\n"
	ping := filepath.Join(t.TempDir(), "ping")
	if err := os.WriteFile(ping, []byte(frame), 0o600); err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(ping)
	if err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = in
	t.Cleanup(func() { os.Stdin = oldStdin; _ = in.Close() })
	t.Setenv(bridgeListenerEnv, "strict")
	code, exited, _, stderr := runMainOut(t, "-bridge", "-socket", sock)
	if exited || code != 0 {
		t.Errorf("main -bridge exit %d (exited %v), want a pass", code, exited)
	}
	if want := "claustrum: listener check (on)\n"; stderr != want {
		t.Errorf("stderr %q, want %q", stderr, want)
	}
	if got, _ := io.ReadAll(r); string(got) != "got:"+frame {
		t.Errorf("the child read %q, want the frame %q", got, frame)
	}
}
