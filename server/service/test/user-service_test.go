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
