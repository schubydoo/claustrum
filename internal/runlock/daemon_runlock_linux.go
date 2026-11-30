//go:build linux

package runlock

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Linux machine identity and holder verification for the run-dir lock, read from /proc.
// Matches the reference's Linux build: the node is the boot id joined to the pid
// namespace inode (nodeID, internal/procinfo), the holder's command line comes
// from /proc/<pid>/cmdline, and the pid-namespace guard compares /proc/<pid>/ns/pid
// to our own.

// pidNamespaceRefusal returns a reason to refuse when pid is not verifiably in our own
// pid namespace. A missing /proc/<pid> (ENOENT) means the holder already exited, which
// is safe to "signal" (the kill returns ESRCH and the caller treats it as gone).
func pidNamespaceRefusal(pid int) string {
	self, err := osReadlink("/proc/self/ns/pid")
	if err != nil {
		return "this process's pid namespace is unreadable"
	}
	other, err := osReadlink("/proc/" + strconv.Itoa(pid) + "/ns/pid")
	if err != nil {
		if os.IsNotExist(err) {
			return "" // holder already gone; the signal will ESRCH harmlessly
		}
		return "holder cannot be inspected"
	}
	if other != self {
		return "holder runs in another pid namespace"
	}
	return ""
}

// realIsServeCmdline reads /proc/<pid>/cmdline and requires our own executable basename
// as argv0, a -serve/--serve flag, and a -socket/--socket naming this socket (matched by
// cleaned path, see matchesServeArgv).
func realIsServeCmdline(pid int, socket string) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
	if err != nil {
		return false
	}
	argv := strings.Split(strings.TrimRight(string(b), "\x00"), "\x00")
	return matchesServeArgv(argv, socket, ownExeName())
}

// RunsServeFor reports whether the /proc/<pid>/cmdline of pid holds a -serve flag and
// a -socket that names socket, under any program name. The listener check of the
// bridge uses it. The eviction keeps isServeCmdline. A -socket value passes when its
// cleaned text equals that of socket, as in matchesServeArgv. It passes too when it
// names the same file as socket (os.SameFile). A relative value is then read from the
// working folder of pid, through /proc/<pid>/cwd. The program name and the file
// compare are claustrum's own, not measured.
func RunsServeFor(pid int, socket string) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
	if err != nil {
		return false
	}
	return argvServesFor(pid, strings.Split(strings.TrimRight(string(b), "\x00"), "\x00"), socket)
}

// argvServesFor is the test of RunsServeFor on the argv of pid.
func argvServesFor(pid int, argv []string, socket string) bool {
	serve, named := serveSocketArgs(argv[1:])
	if !serve {
		return false
	}
	for _, v := range named {
		if peerSocketMatches(pid, v, socket) {
			return true
		}
	}
	return false
}

// serveSocketArgs reads args in the flag forms of matchesServeArgv. It reports whether
// they hold -serve or --serve, and gives each value of -socket, --socket, -socket= and
// --socket=.
func serveSocketArgs(args []string) (serve bool, named []string) {
	for i, a := range args {
		switch {
		case a == "-serve" || a == "--serve":
			serve = true
		case strings.HasPrefix(a, "-socket="):
			named = append(named, strings.TrimPrefix(a, "-socket="))
		case strings.HasPrefix(a, "--socket="):
			named = append(named, strings.TrimPrefix(a, "--socket="))
		case (a == "-socket" || a == "--socket") && i+1 < len(args):
			named = append(named, args[i+1])
		}
	}
	return serve, named
}

// peerSocketMatches reports whether value, a -socket value of pid, names socket: by
// cleaned text, or by the identity of the file.
func peerSocketMatches(pid int, value, socket string) bool {
	if filepath.Clean(value) == filepath.Clean(socket) {
		return true
	}
	path := value
	if !filepath.IsAbs(path) {
		path = filepath.Join("/proc", strconv.Itoa(pid), "cwd", path)
	}
	theirs, err := os.Stat(path)
	if err != nil {
		return false
	}
	ours, err := os.Stat(socket)
	return err == nil && os.SameFile(theirs, ours)
}
