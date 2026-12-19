package test

import (
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	"github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestUserInvitationCreateInvitationRevokesPrevious(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	other := CreateTestUserInOrg(org)

	first, err := service.CreateUserInvitation(user)
	CheckTestIsNil(t, err)
	otherState, err := service.CreateUserInvitation(other)
	CheckTestIsNil(t, err)
	second, err := service.CreateUserInvitation(user)
	CheckTestIsNil(t, err)

	CheckTestBool(t, true, first.ID != second.ID)
	CheckTestString(t, user.Email, first.Key) // emails are stored lowercase
	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(user.ID, AuthInviteUser)
	CheckTestInt(t, 1, len(states))
	CheckTestString(t, second.ID, states[0].ID)
	// invitations of other users are untouched
	_, err = GetAuthStateRepository().GetOne(otherState.ID)
	CheckTestIsNil(t, err)
}

func TestUserInvitationRevokeInvitations(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	service.CreateUserInvitation(user)
	CheckTestIsNil(t, service.RevokeUserInvitations(user.ID))
	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(user.ID, AuthInviteUser)
	CheckTestInt(t, 0, len(states))
}

func TestUserInvitationIsInvitationValidFor(t *testing.T) {
	user := &User{Email: "Alice@Test.com"}
	exp := time.Now().Add(time.Hour)
	CheckTestBool(t, true, service.IsUserInvitationValidFor(&AuthState{Key: "alice@test.com", Expiry: exp}, user))
	CheckTestBool(t, true, service.IsUserInvitationValidFor(&AuthState{Key: "", Expiry: exp}, user))
	CheckTestBool(t, false, service.IsUserInvitationValidFor(&AuthState{Key: "bob@test.com", Expiry: exp}, user))
}
