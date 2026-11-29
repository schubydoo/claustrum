//go:build linux

package hostsweep

import (
	"syscall"

	"github.com/schubydoo/claustrum/internal/procinfo"
)

// The linux name of internal/procinfo under the name that the code of this package uses.

func procRoot() string { return procinfo.Root() }

func holdByFD(pid int) (send func(syscall.Signal) error, release func(), err error) {
	return procinfo.HoldPIDByFD(pid)
}
