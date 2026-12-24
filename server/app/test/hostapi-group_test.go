package test

import (
	"errors"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/app"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	"github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestHostAPIGroupDeletePreservesLastPublicBookingApprover(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	_, space := CreateTestLocationAndSpace(org)
	space.PublicBookingEnabled = true
	if err := GetSpaceRepository().Update(space); err != nil {
		t.Fatal(err)
	}
	group := CreateTestGroup(org, nil)
	if err := GetSpaceRepository().AddApprovers(space, []string{group.ID}); err != nil {
		t.Fatal(err)
	}

	group.OrganizationID = ""
	err := NewHostAPI().GetGroupRepository().Delete(group)
	CheckTestBool(t, true, errors.Is(err, service.ErrGroupLastApproverPublicBooking))
	_, err = GetGroupRepository().GetOne(group.ID)
	CheckTestBool(t, true, err == nil)
	approvers, err := GetSpaceRepository().GetApproverGroupIDs(space.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(approvers))
	CheckTestString(t, group.ID, approvers[0])
}
