package test

import (
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestSpaceApproversOverlappingGroupsDeduplicatePendingBookings(t *testing.T) {
	org, booker, _, space := setupServiceTest(t)
	approver := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelWrite,
	})
	first := CreateTestGroup(org, approver)
	second := CreateTestGroup(org, approver)
	CheckTestIsNil(t, GetSpaceRepository().AddApprovers(space, []string{first.ID, second.ID}))
	booking := CreateTestBooking9To5(booker, space, 1)

	// Multiple matching groups designate the same booking only once.
	list, bErr := GetBookingService().GetPendingApprovals(approver)
	if bErr != nil {
		t.Fatalf("pending approvals: %v", bErr)
	}
	CheckTestInt(t, 1, len(list))
	CheckTestString(t, booking.ID, list[0].ID)
	count, bErr := GetBookingService().GetPendingApprovalsCount(approver)
	if bErr != nil {
		t.Fatalf("pending approvals count: %v", bErr)
	}
	CheckTestInt(t, 1, count)

	// An approved booking must disappear from both views.
	booking.Approved = true
	CheckTestIsNil(t, GetBookingRepository().Update(booking))
	list, bErr = GetBookingService().GetPendingApprovals(approver)
	if bErr != nil {
		t.Fatalf("pending approvals after approval: %v", bErr)
	}
	CheckTestInt(t, 0, len(list))
	count, bErr = GetBookingService().GetPendingApprovalsCount(approver)
	if bErr != nil {
		t.Fatalf("pending approvals count after approval: %v", bErr)
	}
	CheckTestInt(t, 0, count)
}

func TestSpaceApproversEmptyGroupRequiresApprovalWithoutDesignatingUsers(t *testing.T) {
	org, _, _, space := setupServiceTest(t)
	CheckTestIsNil(t, GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1"))
	approver := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelWrite,
	})
	admin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelAdmin,
	})
	group := &Group{Name: "Empty approver group", OrganizationID: org.ID}
	CheckTestIsNil(t, GetGroupRepository().Create(group))
	CheckTestIsNil(t, GetSpaceRepository().AddApprovers(space, []string{group.ID}))

	CheckTestBool(t, true, GetSpaceService().RequiresApproval(org.ID, space))
	CheckTestBool(t, false, GetBookingService().CanApproveBookingsInSpace(approver, org.ID, space.ID))
	CheckTestBool(t, true, GetBookingService().CanApproveBookingsInSpace(admin, org.ID, space.ID))

	CheckTestIsNil(t, GetSpaceRepository().RemoveApprovers(space, []string{group.ID}))
	CheckTestBool(t, false, GetSpaceService().RequiresApproval(org.ID, space))
	CheckTestBool(t, false, GetBookingService().CanApproveBookingsInSpace(approver, org.ID, space.ID))
	CheckTestBool(t, true, GetBookingService().CanApproveBookingsInSpace(admin, org.ID, space.ID))
}

func TestSpaceApproversPendingAuthoritySurvivesDisabledGroupsFeature(t *testing.T) {
	org, booker, _, space := setupServiceTest(t)
	approver := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelWrite,
	})
	readOnly := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelRead,
	})
	admin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelAdmin,
	})
	group := CreateTestGroup(org, approver)
	CheckTestIsNil(t, GetGroupRepository().AddMembers(group, []string{booker.ID, readOnly.ID}))
	CheckTestIsNil(t, GetSpaceRepository().AddApprovers(space, []string{group.ID}))
	CheckTestIsNil(t, GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1"))
	booking := CreateTestBooking9To5(booker, space, 1)
	CheckTestIsNil(t, GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "0"))

	// Disabling groups changes new booking requirements, not authority over
	// bookings that are already waiting for approval.
	CheckTestBool(t, false, GetSpaceService().RequiresApproval(org.ID, space))
	for _, user := range []*User{approver, admin} {
		CheckTestBool(t, true, GetBookingService().CanApproveBookingsInSpace(user, org.ID, space.ID))
		list, bErr := GetBookingService().GetPendingApprovals(user)
		if bErr != nil {
			t.Fatalf("pending approvals: %v", bErr)
		}
		CheckTestInt(t, 1, len(list))
		CheckTestString(t, booking.ID, list[0].ID)
		count, bErr := GetBookingService().GetPendingApprovalsCount(user)
		if bErr != nil {
			t.Fatalf("pending approvals count: %v", bErr)
		}
		CheckTestInt(t, 1, count)
	}
	for _, user := range []*User{booker, readOnly} {
		CheckTestBool(t, false, GetBookingService().CanApproveBookingsInSpace(user, org.ID, space.ID))
		_, bErr := GetBookingService().GetPendingApprovals(user)
		CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorForbidden)
		_, bErr = GetBookingService().GetPendingApprovalsCount(user)
		CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorForbidden)
	}
}
