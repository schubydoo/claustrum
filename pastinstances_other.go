//go:build !linux

package main

import "errors"

// readRetiredFile reads nothing off Linux. claustrum reads no retired.json on macOS and
// Windows, as it reads no host settings file there. This is claustrum's own, not
// measured: no row seeded a good entry there.
func readRetiredFile(string) ([]byte, error) { return nil, errors.ErrUnsupported }
