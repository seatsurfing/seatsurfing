package test

import (
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestIndividualSpaceApproversSources(t *testing.T) {
	for _, source := range []string{"none", "group", "individual", "mixed"} {
		t.Run(source, func(t *testing.T) {
			org, booker, location, space := setupServiceTest(t)
			admin := CreateTestUserOrgAdmin(org)
			approver := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionApprovals: PermissionLevelWrite})
			second := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionApprovals: PermissionLevelWrite})
			group := CreateTestGroup(org, approver)
			groups, users := []string{}, []string{}
			if source == "group" || source == "mixed" {
				groups = append(groups, group.ID)
			}
			if source == "individual" || source == "mixed" {
				users = append(users, approver.ID, second.ID, booker.ID)
			}
			CheckTestIsNil(t, GetSpaceService().SetApprovers(admin, org.ID, space.ID, groups, users))
			CheckTestIsNil(t, GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1"))
			required := source != "none"
			CheckTestBool(t, required, GetSpaceService().RequiresApproval(org.ID, space))
			enter, leave := serviceTestSlot(0, 9, 17)
			booking, bErr := GetBookingService().CreateBooking(booker, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave})
			if bErr != nil {
				t.Fatal(bErr)
			}
			CheckTestBool(t, !required, booking.Approved) // Direct assignment never self-approves.
			available, err := GetSpaceService().GetAvailabilityForUser(booker, location, space.ID, enter, leave, nil)
			CheckTestIsNil(t, err)
			CheckTestInt(t, 1, len(available))
			CheckTestBool(t, required, available[0].ApprovalRequired)
			CheckTestBool(t, required, GetBookingService().CanApproveBookingsInSpace(approver, org.ID, space.ID))
			CheckTestBool(t, source == "individual" || source == "mixed", GetBookingService().CanApproveBookingsInSpace(second, org.ID, space.ID))
			CheckTestBool(t, false, GetBookingService().CanApproveBookingsInSpace(booker, org.ID, space.ID))
			CheckTestBool(t, true, GetBookingService().CanApproveBookingsInSpace(admin, org.ID, space.ID))
			list, bErr := GetBookingService().GetPendingApprovals(approver)
			if bErr != nil {
				t.Fatal(bErr)
			}
			count, bErr := GetBookingService().GetPendingApprovalsCount(approver)
			if bErr != nil {
				t.Fatal(bErr)
			}
			expected := 0
			if required {
				expected = 1
			}
			CheckTestInt(t, expected, len(list))
			CheckTestInt(t, expected, count)
			CheckTestIsNil(t, GetUserPreferencesRepository().Set(approver.ID, PreferenceApprovalNotifications.Name, "1"))
			recipients, err := GetSpaceService().GetApprovalNotificationRecipients(org.ID, space.ID)
			CheckTestIsNil(t, err)
			CheckTestInt(t, expected, len(recipients))
			if required {
				CheckTestString(t, approver.ID, recipients[0].ID)
			}
			if source == "individual" || source == "mixed" {
				// An opted-in designated user without approval permission still receives
				// notifications, preserving the independent existing notification policy.
				CheckTestIsNil(t, GetUserPreferencesRepository().Set(booker.ID, PreferenceApprovalNotifications.Name, "1"))
				recipients, err = GetSpaceService().GetApprovalNotificationRecipients(org.ID, space.ID)
				CheckTestIsNil(t, err)
				CheckTestInt(t, 2, len(recipients))
			}
			booking.Approved = true
			CheckTestBool(t, true, GetBookingService().ApprovedAfterUpdate(org.ID, booking, space, enter, leave))
			CheckTestBool(t, !required, GetBookingService().ApprovedAfterUpdate(org.ID, booking, space, enter.Add(time.Hour), leave))
			CheckTestIsNil(t, GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "0"))
			CheckTestBool(t, false, GetSpaceService().RequiresApproval(org.ID, space))
			CheckTestBool(t, required, GetBookingService().CanApproveBookingsInSpace(approver, org.ID, space.ID))
			CheckTestIsNil(t, GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1"))
			CheckTestIsNil(t, GetSpaceService().SetApprovers(admin, org.ID, space.ID, []string{}, []string{}))
			CheckTestBool(t, false, GetSpaceService().RequiresApproval(org.ID, space))
			CheckTestBool(t, false, GetBookingService().CanApproveBookingsInSpace(approver, org.ID, space.ID))
		})
	}
}

func TestIndividualSpaceApproversRejectInvalidAssignments(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	admin := CreateTestUserOrgAdmin(org)
	foreignOrg := CreateTestOrg("foreign.example")
	foreign := CreateTestUserInOrg(foreignOrg)
	group := CreateTestGroup(org, user)
	CheckTestIsNil(t, GetSpaceService().SetApprovers(admin, org.ID, space.ID, []string{group.ID}, []string{user.ID}))
	for _, ids := range [][]string{{foreign.ID}, {user.ID, user.ID}, {"not-a-uuid"}, {"00000000-0000-0000-0000-000000000001"}} {
		CheckTestBool(t, true, GetSpaceService().SetApprovers(admin, org.ID, space.ID, []string{}, ids) == ErrSpaceApproversInvalid)
	}
	CheckTestBool(t, true, GetSpaceService().SetApprovers(user, org.ID, space.ID, []string{}, []string{}) == ErrSpaceApproversForbidden)
	groups, err := GetSpaceRepository().GetApproverGroupIDs(space.ID)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(groups))
	users, err := GetSpaceService().GetUserApproversForSpaces(admin, org.ID, []string{space.ID})
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(users))
	hidden, err := GetSpaceService().GetUserApproversForSpaces(user, org.ID, []string{space.ID})
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, len(hidden))
	CheckTestBool(t, false, GetBookingService().CanApproveBookingsInSpace(foreign, org.ID, space.ID))
}

func TestIndividualSpaceApproversOwnBookingStillNeedsApproval(t *testing.T) {
	org, _, _, space := setupServiceTest(t)
	for i, level := range []PermissionLevel{PermissionLevelRead, PermissionLevelWrite, PermissionLevelAdmin} {
		user := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionApprovals: level})
		CheckTestIsNil(t, GetSpaceRepository().ReplaceApprovers(org.ID, space.ID, nil, []string{user.ID}))
		CheckTestIsNil(t, GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1"))
		enter, leave := serviceTestSlot(i, 9, 17)
		booking, bErr := GetBookingService().CreateBooking(user, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave})
		if bErr != nil {
			t.Fatal(bErr)
		}
		CheckTestBool(t, false, booking.Approved)
		CheckTestBool(t, level >= PermissionLevelWrite, GetBookingService().CanApproveBookingsInSpace(user, org.ID, space.ID))
		_, bErr = GetBookingService().GetPendingApprovals(user)
		CheckTestBool(t, level < PermissionLevelWrite, bErr != nil)
	}
}
