package test

import (
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	"github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestPasswordResetCreateBindsEmailAndLimitsActiveStates(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	other := CreateTestUserInOrg(org)

	first, err := service.CreatePasswordReset(user)
	CheckTestIsNil(t, err)
	CheckTestString(t, user.ID, first.Payload)
	CheckTestString(t, user.Email, first.Key) // e-mails are stored lowercase

	// States of other users don't count towards the limit
	_, err = service.CreatePasswordReset(other)
	CheckTestIsNil(t, err)

	second, err := service.CreatePasswordReset(user)
	CheckTestIsNil(t, err)
	CheckTestBool(t, true, first.ID != second.ID)

	// Third request exceeds the limit of two outstanding links
	third, err := service.CreatePasswordReset(user)
	CheckTestIsNil(t, err)
	CheckTestIsNil(t, third)

	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(user.ID, AuthResetPasswordRequest)
	CheckTestInt(t, 2, len(states))
}

func TestPasswordResetRevokePasswordResets(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	other := CreateTestUserInOrg(org)
	service.CreatePasswordReset(user)
	otherState, _ := service.CreatePasswordReset(other)

	CheckTestIsNil(t, service.RevokePasswordResets(user.ID))
	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(user.ID, AuthResetPasswordRequest)
	CheckTestInt(t, 0, len(states))
	// resets of other users are untouched
	_, err := GetAuthStateRepository().GetOne(otherState.ID)
	CheckTestIsNil(t, err)
}

func TestPasswordResetIsPasswordResetValidFor(t *testing.T) {
	user := &User{Email: "Alice@Test.com"}
	exp := time.Now().Add(time.Hour)
	CheckTestBool(t, true, service.IsPasswordResetValidFor(&AuthState{Key: "alice@test.com", Expiry: exp}, user))
	CheckTestBool(t, true, service.IsPasswordResetValidFor(&AuthState{Key: "", Expiry: exp}, user))
	CheckTestBool(t, false, service.IsPasswordResetValidFor(&AuthState{Key: "bob@test.com", Expiry: exp}, user))
}
