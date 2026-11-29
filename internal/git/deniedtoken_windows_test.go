//go:build windows

package git

import (
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// procCreateRestrictedToken makes a deny-only token: the token of the process with
// BUILTIN\Administrators for deny only. x/sys/windows has no wrapper for it.
var procCreateRestrictedToken = windows.NewLazySystemDLL("advapi32.dll").NewProc("CreateRestrictedToken")

// ownTokenHoldsAdmins reports whether the token of the test process lists
// BUILTIN\Administrators in its groups, in any state.
func ownTokenHoldsAdmins(t *testing.T) bool {
	t.Helper()
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		t.Fatal(err)
	}
	groups, err := windows.GetCurrentProcessToken().GetTokenGroups()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range groups.AllGroups() {
		if windows.EqualSid(g.Sid, admins) {
			return true
		}
	}
	return false
}

// deniedAdminsToken returns a copy of the token of the process with
// BUILTIN\Administrators for deny only. The test closes it at its end.
func deniedAdminsToken(t *testing.T) windows.Token {
	t.Helper()
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		t.Fatal(err)
	}
	var own windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_DUPLICATE|windows.TOKEN_QUERY, &own); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = own.Close() }()
	deny := windows.SIDAndAttributes{Sid: admins}
	var restricted windows.Token
	if r, _, err := procCreateRestrictedToken.Call(uintptr(own), 0, 1, uintptr(unsafe.Pointer(&deny)), 0, 0, 0, 0,
		uintptr(unsafe.Pointer(&restricted))); r == 0 {
		t.Fatalf("CreateRestrictedToken: %v", err)
	}
	t.Cleanup(func() { _ = restricted.Close() })
	return restricted
}

// A token with BUILTIN\Administrators for deny only is refused, as the deny-only token
// of the rows (87375cc7 and 13047a51, measured on Windows). It skips on a test host whose
// token holds no Administrators group. Mutation: answer false in
// denyOnlyAdmins.
func TestAdminsDenyOnlyRestrictedToken(t *testing.T) {
	if !ownTokenHoldsAdmins(t) {
		t.Skip("the token of this test holds no Administrators group")
	}
	if !adminsDenyOnlyIn(deniedAdminsToken(t)) {
		t.Error("a token with Administrators for deny only passes")
	}
}

// An elevated token holds the group enabled and passes, as the elevated tokens of the
// rows (measured on Windows). Mutation: drop the SE_GROUP_ENABLED test of denyOnlyAdmins
// and test only for the group.
func TestAdminsDenyOnlyElevated(t *testing.T) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("this token is not elevated")
	}
	if adminsDenyOnly() {
		t.Error("an elevated token counts as one with Administrators for deny only")
	}
}

// The groups of the three measured shapes: a standard account with no Administrators
// group passes, an elevated one with the group enabled passes, and one with the group
// for deny only is refused (87375cc7 and 13047a51, measured on Windows). Windows makes
// no standard token from an admin one, so the lists stand for the tokens. The last row
// is claustrum's own, not measured. Mutations: answer true when the group is absent, or
// drop the SE_GROUP_USE_FOR_DENY_ONLY test.
func TestDenyOnlyAdminsGroups(t *testing.T) {
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		t.Fatal(err)
	}
	users, err := windows.CreateWellKnownSid(windows.WinBuiltinUsersSid)
	if err != nil {
		t.Fatal(err)
	}
	user := windows.SIDAndAttributes{Sid: users, Attributes: windows.SE_GROUP_ENABLED | windows.SE_GROUP_MANDATORY}
	for _, row := range []struct {
		name   string
		groups []windows.SIDAndAttributes
		want   bool
	}{
		{"standard", []windows.SIDAndAttributes{user}, false},
		{"elevated", []windows.SIDAndAttributes{user, {Sid: admins, Attributes: windows.SE_GROUP_ENABLED | windows.SE_GROUP_OWNER}}, false},
		{"deny only", []windows.SIDAndAttributes{user, {Sid: admins, Attributes: windows.SE_GROUP_USE_FOR_DENY_ONLY}}, true},
		{"present, neither", []windows.SIDAndAttributes{user, {Sid: admins}}, false},
	} {
		if got := denyOnlyAdmins(row.groups); got != row.want {
			t.Errorf("%s: denyOnlyAdmins = %v, want %v", row.name, got, row.want)
		}
	}
}
