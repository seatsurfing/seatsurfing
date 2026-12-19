package test

import (
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestUserCanChangeAccountTypeWithinKind(t *testing.T) {
	ClearTestDB()
	CheckTestBool(t, true, CanChangeAccountType(AccountTypePerson, AccountTypePerson))
	CheckTestBool(t, true, CanChangeAccountType(AccountTypeServiceAccountRO, AccountTypeServiceAccountRW))
	CheckTestBool(t, true, CanChangeAccountType(AccountTypeServiceAccountRW, AccountTypeServiceAccountRO))
}

func TestUserCanChangeAccountTypeAcrossKind(t *testing.T) {
	ClearTestDB()
	CheckTestBool(t, false, CanChangeAccountType(AccountTypePerson, AccountTypeServiceAccountRO))
	CheckTestBool(t, false, CanChangeAccountType(AccountTypePerson, AccountTypeServiceAccountRW))
	CheckTestBool(t, false, CanChangeAccountType(AccountTypeServiceAccountRO, AccountTypePerson))
	CheckTestBool(t, false, CanChangeAccountType(AccountTypeServiceAccountRW, AccountTypePerson))
}

func TestUserCanUsePasskeys(t *testing.T) {
	ClearTestDB()
	CheckTestBool(t, true, CanUsePasskeys(&User{HashedPassword: "hash"}))
	CheckTestBool(t, false, CanUsePasskeys(&User{}))
	CheckTestBool(t, false, CanUsePasskeys(&User{HashedPassword: "hash", AuthProviderID: "9f1c0f0e-0000-4000-8000-000000000000"}))
	CheckTestBool(t, false, CanUsePasskeys(&User{AuthProviderID: "9f1c0f0e-0000-4000-8000-000000000000"}))
}

func TestUserCanSetPassword(t *testing.T) {
	ClearTestDB()
	idp := &User{AuthProviderID: "9f1c0f0e-0000-4000-8000-000000000000"}
	pending := &User{PasswordPending: true}
	local := &User{HashedPassword: "hash"}
	svc := &User{AccountType: AccountTypeServiceAccountRW}

	CheckTestBool(t, true, CanSetPassword(local, true, false))
	CheckTestBool(t, false, CanSetPassword(idp, true, false))
	CheckTestBool(t, false, CanSetPassword(pending, true, false))
	// Administrators may switch another account to password authentication.
	CheckTestBool(t, true, CanSetPassword(idp, false, false))
	CheckTestBool(t, true, CanSetPassword(pending, false, false))
	// DISABLE_PASSWORD_LOGIN blocks persons, not service accounts.
	CheckTestBool(t, false, CanSetPassword(local, true, true))
	CheckTestBool(t, false, CanSetPassword(local, false, true))
	CheckTestBool(t, true, CanSetPassword(svc, false, true))
}
