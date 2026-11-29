//go:build !linux

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestPastInstancesNoReadOffLinux shows that macOS and Windows read no retired.json, also
// with a good one beside the socket (claustrum's own, not measured).
func TestPastInstancesNoReadOffLinux(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, retiredName), pastFile(t, goodPast(1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := readPastInstancesAtStart(filepath.Join(dir, "rpc.sock")); got != nil {
		t.Errorf("got %+v, want no list off Linux", got)
	}
}
