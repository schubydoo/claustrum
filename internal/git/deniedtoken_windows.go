//go:build windows

package git

import "golang.org/x/sys/windows"

// adminsDenyOnly reports whether the token of the daemon holds BUILTIN\Administrators
// for deny only (adminsDenyOnlyIn). A failed query passes (claustrum's own, not
// measured). It is a variable, so that a test can stand for either token.
var adminsDenyOnly = func() bool {
	return adminsDenyOnlyIn(windows.GetCurrentProcessToken())
}

// adminsDenyOnlyIn reports whether the groups of tok list BUILTIN\Administrators with
// SE_GROUP_USE_FOR_DENY_ONLY and without SE_GROUP_ENABLED. 87375cc7 and 13047a51 refuse
// a restricted (LUA) token, a SAFER token and a deny-only token. A standard account and
// an elevated one pass (all measured on Windows). That the LUA and SAFER tokens hold the
// group for deny only is claustrum's own reading, as the rows do not record their
// groups. A real UAC filtered admin token holds Administrators for deny only, so it
// is refused too (claustrum's own, not measured).
func adminsDenyOnlyIn(tok windows.Token) bool {
	groups, err := tok.GetTokenGroups()
	if err != nil {
		return false
	}
	return denyOnlyAdmins(groups.AllGroups())
}

// denyOnlyAdmins is the test of adminsDenyOnlyIn on a list of groups.
func denyOnlyAdmins(groups []windows.SIDAndAttributes) bool {
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return false
	}
	for _, g := range groups {
		if g.Sid != nil && g.Sid.Equals(admins) {
			return g.Attributes&windows.SE_GROUP_USE_FOR_DENY_ONLY != 0 && g.Attributes&windows.SE_GROUP_ENABLED == 0
		}
	}
	return false
}
