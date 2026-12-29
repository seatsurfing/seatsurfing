package test

import (
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestSpaceApprovalNotificationRecipients(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	// Notification preference is independent of approval authority and feature settings.
	first := CreateTestGroup(org, user)
	second := CreateTestGroup(org, user)
	CheckTestIsNil(t, GetSpaceRepository().AddApprovers(space, []string{first.ID, second.ID}))
	admin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionApprovals: PermissionLevelAdmin})
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(admin.ID, PreferenceApprovalNotifications.Name, "1"))
	for _, value := range []string{"", "0", "true", "1"} {
		CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceApprovalNotifications.Name, value))
		recipients, err := GetSpaceService().GetApprovalNotificationRecipients(org.ID, space.ID)
		CheckTestIsNil(t, err)
		expected := 0
		if value == "1" {
			expected = 1
		}
		CheckTestInt(t, expected, len(recipients))
		if expected == 1 {
			CheckTestString(t, user.ID, recipients[0].ID)
		}
	}
	CheckTestBool(t, false, GetBookingService().CanApproveBookingsInSpace(user, org.ID, space.ID))
	otherOrg := CreateTestOrg("other.example")
	recipients, err := GetSpaceService().GetApprovalNotificationRecipients(otherOrg.ID, space.ID)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, len(recipients))
}
