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

func TestUserCredentialChangeRevokesPasskeys(t *testing.T) {
	ClearTestDB()
	tests := []struct {
		name   string
		change UserCredentialChange
		want   bool
	}{
		{name: "unchanged account", change: UserCredentialChange{ActorID: "admin", TargetID: "user"}, want: false},
		{name: "administrative email change", change: UserCredentialChange{ActorID: "admin", TargetID: "user", EmailChanged: true}, want: true},
		{name: "administrative password change", change: UserCredentialChange{ActorID: "admin", TargetID: "user", PasswordChanged: true}, want: true},
		{name: "own email change", change: UserCredentialChange{ActorID: "user", TargetID: "user", EmailChanged: true}, want: false},
		{name: "own password change", change: UserCredentialChange{ActorID: "user", TargetID: "user", PasswordChanged: true}, want: false},
		{name: "invitation", change: UserCredentialChange{ActorID: "admin", TargetID: "user", SendInvitation: true}, want: true},
		{name: "identity provider", change: UserCredentialChange{ActorID: "admin", TargetID: "user", AuthProviderID: "provider"}, want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			CheckTestBool(t, test.want, test.change.RevokesPasskeys())
		})
	}
}

func TestUserCanChangeOwnPassword(t *testing.T) {
	ClearTestDB()
	CheckTestBool(t, true, CanChangeOwnPassword(&User{HashedPassword: "hash"}))
	CheckTestBool(t, false, CanChangeOwnPassword(&User{AuthProviderID: "9f1c0f0e-0000-4000-8000-000000000000"}))
	CheckTestBool(t, false, CanChangeOwnPassword(&User{PasswordPending: true}))
	CheckTestBool(t, false, CanChangeOwnPassword(&User{AccountType: AccountTypeServiceAccountRO}))
	CheckTestBool(t, false, CanChangeOwnPassword(&User{AccountType: AccountTypeServiceAccountRW}))
}
