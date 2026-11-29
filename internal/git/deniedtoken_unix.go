//go:build unix

package git

// adminsDenyOnly is false on Linux and macOS, where deniedTokenRefusal refuses nothing
// outside the tests. It is a variable, so that a test can set it.
var adminsDenyOnly = func() bool { return false }
