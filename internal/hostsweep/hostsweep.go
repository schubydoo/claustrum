// Package hostsweep holds the host cleaner of -serve. It ends orphaned process
// groups, retires abandoned daemons and tidies their stale run dirs. Windows
// links no cleaner.
package hostsweep

// Start starts the host cleaner for the daemon at socket. place is the CLAUDE_SSH_RUN_FROM
// path that the place check accepted, or "" (see startHostCleaner).
func Start(socket, place string) { startHostCleaner(socket, place) }
