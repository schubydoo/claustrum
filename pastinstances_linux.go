//go:build linux

package main

import (
	"errors"
	"io"
	"os"

	"golang.org/x/sys/unix"
)

// The read errors of a retired.json that is not a regular file and of one above
// hostLimitMaxSize.
var (
	errRetiredNotFile  = errors.New("retired.json is not a regular file")
	errRetiredTooLarge = errors.New("retired.json too large")
)

// readRetiredFile gives the bytes of the regular file at path. As 13047a51 does, a stat
// that follows no link comes first, and only a regular file is then opened, with
// O_RDONLY, O_NONBLOCK and O_CLOEXEC. A link of any kind gives no list and is not opened.
// The size is judged after the open, and 65536 bytes pass while 65537 do not. A hard
// link and mode 0400 are read. All of this is measured on Linux (strace).
//
// Claustrum's own, not measured: O_NOFOLLOW on the open, and the kind test on the open
// file, guard against a change of the name between the stat and the open.
func readRetiredFile(path string) ([]byte, error) {
	li, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !li.Mode().IsRegular() {
		return nil, errRetiredNotFile
	}
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, errRetiredNotFile
	}
	b, err := io.ReadAll(io.LimitReader(f, hostLimitMaxSize+1))
	if err != nil {
		return nil, err
	}
	if len(b) > hostLimitMaxSize {
		return nil, errRetiredTooLarge
	}
	return b, nil
}
