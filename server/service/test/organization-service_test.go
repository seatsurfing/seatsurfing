package test

import (
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	"github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestOrgEmailChangeRevokeOrgEmailChangeStates(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	other := CreateTestOrg("other.com")

	state := &AuthState{Expiry: time.Now().Add(time.Hour), AuthStateType: AuthChangeOrgEmail, Payload: "{}", Key: org.ID}
	CheckTestIsNil(t, GetAuthStateRepository().Create(state))
	otherOrgState := &AuthState{Expiry: time.Now().Add(time.Hour), AuthStateType: AuthChangeOrgEmail, Payload: "{}", Key: other.ID}
	CheckTestIsNil(t, GetAuthStateRepository().Create(otherOrgState))
	otherTypeState := &AuthState{Expiry: time.Now().Add(time.Hour), AuthStateType: AuthDeleteOrg, Payload: "{}", Key: org.ID}
	CheckTestIsNil(t, GetAuthStateRepository().Create(otherTypeState))

	CheckTestIsNil(t, service.RevokeOrgEmailChangeStates(org.ID))

	// The organization's confirmations are gone
	_, err := GetAuthStateRepository().GetOne(state.ID)
	CheckTestBool(t, true, err != nil)
	// Other organizations and other state types are untouched
	_, err = GetAuthStateRepository().GetOne(otherOrgState.ID)
	CheckTestIsNil(t, err)
	_, err = GetAuthStateRepository().GetOne(otherTypeState.ID)
	CheckTestIsNil(t, err)
}
