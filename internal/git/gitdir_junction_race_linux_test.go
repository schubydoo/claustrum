//go:build linux

package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// openBelow lists the open file descriptors of the test process whose path is dir or
// lies below it.
func openBelow(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	var open []string
	for _, e := range entries {
		p, err := os.Readlink(filepath.Join("/proc/self/fd", e.Name()))
		if err == nil && (p == dir || strings.HasPrefix(p, dir+string(filepath.Separator))) {
			open = append(open, p)
		}
	}
	return open
}

// A gone leaf whose folder .claude is gone too, as in the rows. At the branch step the
// remove holds no handle in the first repository. On Windows such a handle blocked a
// move of a folder above baseRepo (claustrum's Windows test, measured). On 13047a51 and
// 87375cc7 that move lands during the request in the runs where the ref goes or the
// reply is an error (measured on Windows). The move is seen, and the second repository stays whole.
// Mutation: in removeGoneWorktree, drop the
// closeRemoveHold call before the branch step.
func TestRemoveOfAGoneLeafHoldsNoHandleAtTheBranchStep(t *testing.T) {
	f := newMovedJunction(t)
	addW1(t, f.A, f.B)
	if err := os.RemoveAll(filepath.Join(f.A, ".claude")); err != nil {
		t.Fatal(err)
	}
	resetUserExcludesCache(t)
	clearDaemonConfigEnv(t)
	atStep(t, "remove branch step", func() {
		if open := openBelow(t, f.A); len(open) != 0 {
			t.Errorf("open in the first repository at the branch step: %v", open)
		}
		if err := os.Rename(f.P, f.P+"old"); err != nil {
			t.Error(err)
		}
		if err := os.Symlink(filepath.Dir(f.B), f.P); err != nil {
			t.Error(err)
		}
	})
	if got, want := f.removeW1(t), `{"jsonrpc":"2.0","id":1,"result":{"success":true,"branchKept":true}}`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	f.wantSecondWhole(t)
}
