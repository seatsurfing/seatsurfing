package test

import (
	"errors"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestGroupServiceValidateGroupsInOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	foreignOrg := CreateTestOrg("foreign.com")
	ownGroup1 := CreateTestGroup(org, nil)
	ownGroup2 := CreateTestGroup(org, nil)
	foreignGroup := CreateTestGroup(foreignOrg, nil)
	s := GetGroupService()

	check := func(expected bool, groupIDs []string) {
		t.Helper()
		ok, err := s.ValidateGroupsInOrg(org.ID, groupIDs)
		if err != nil {
			t.Fatal(err)
		}
		CheckTestBool(t, expected, ok)
	}

	// Positive: empty list, own groups
	check(true, nil)
	check(true, []string{ownGroup1.ID, ownGroup2.ID})

	// Negative: duplicates, foreign group, mixed list, unknown group
	check(false, []string{ownGroup1.ID, ownGroup1.ID})
	check(false, []string{foreignGroup.ID})
	check(false, []string{ownGroup1.ID, foreignGroup.ID})
	check(false, []string{"00000000-0000-4000-8000-000000000000"})
}

func TestGroupServiceDeleteLastPublicBookingApprover(t *testing.T) {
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

	err := GetGroupService().Delete(group)
	CheckTestBool(t, true, errors.Is(err, ErrGroupLastApproverPublicBooking))
	_, err = GetGroupRepository().GetOne(group.ID)
	CheckTestBool(t, true, err == nil)
	approvers, err := GetSpaceRepository().GetApproverGroupIDs(space.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(approvers))
	CheckTestString(t, group.ID, approvers[0])
}

func TestGroupServiceDeleteAllowsRemainingApprover(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	_, space := CreateTestLocationAndSpace(org)
	space.PublicBookingEnabled = true
	if err := GetSpaceRepository().Update(space); err != nil {
		t.Fatal(err)
	}
	first := CreateTestGroup(org, nil)
	second := CreateTestGroup(org, nil)
	if err := GetSpaceRepository().AddApprovers(space, []string{first.ID, second.ID}); err != nil {
		t.Fatal(err)
	}

	err := GetGroupService().Delete(first)
	CheckTestBool(t, true, err == nil)
	approvers, err := GetSpaceRepository().GetApproverGroupIDs(space.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(approvers))
	CheckTestString(t, second.ID, approvers[0])

	space.PublicBookingEnabled = false
	if err := GetSpaceRepository().Update(space); err != nil {
		t.Fatal(err)
	}
	err = GetGroupService().Delete(second)
	CheckTestBool(t, true, err == nil)
}
