package git

import (
	"path/filepath"

	"github.com/schubydoo/claustrum/internal/logging"
)

// accessDeniedText is the text of ERROR_ACCESS_DENIED as the log line of the row
// quotes it.
const accessDeniedText = "Access is denied."

// deniedTokenRefusal is the refusal of a git.worktree_create baseRepo while the token
// of the daemon holds Administrators for deny only (adminsDenyOnly), or "". It runs
// only with networkLinkChecks. 87375cc7 and 13047a51 refuse a repository so for a
// restricted (LUA) token, a SAFER token and a deny-only token. Their paths are a folder
// of Administrators, one of the account, one below the profile, one below C:\ and one
// on a SUBST drive. No git runs, no worktree folder is made, and the daemon logs one
// network-path line (measured on Windows). An elevated daemon and a standard account
// pass (measured). A real UAC filtered admin token holds Administrators for deny
// only, so claustrum refuses it too (claustrum's own, not measured).
//
// claustrum's own, not measured: the rows do not show which look of the path fails, so
// the test is the group of the token alone. The rows do not record the groups of the
// LUA and SAFER tokens. claustrum refuses them because their Administrators group is
// deny-only (claustrum's own reading). It comes first in the create, for every
// path, also a UNC, missing or relative one. The text names the path cleaned. The
// other four git methods do not run it.
func deniedTokenRefusal(path string) string {
	if !networkLinkChecks || !adminsDenyOnly() {
		return ""
	}
	p := filepath.Clean(path)
	logging.Infof("[GitHandler] network-path check of %q: could not determine where the path's links point: %s", p, accessDeniedText)
	return "Claude couldn't check that `" + p + "` stays on a local drive because Windows didn't let your account open it or a folder above it, so git wasn't run. Give your account on the remote machine access to it and to the folders above it."
}
