package test

import (
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func makeTestBuddy(owner, buddy *User) *Buddy {
	e := &Buddy{OwnerID: owner.ID, BuddyID: buddy.ID}
	if err := GetBuddyRepository().Create(e); err != nil {
		panic(err)
	}
	return e
}

func createTestSpaceAt(location *Location, x, y uint) *Space {
	space := &Space{LocationID: location.ID, Enabled: true, X: x, Y: y}
	if err := GetSpaceRepository().Create(space); err != nil {
		panic(err)
	}
	return space
}

func TestBuddyServiceIsEnabled(t *testing.T) {
	org, _, _, _ := setupServiceTest(t)
	CheckTestBool(t, false, GetBuddyService().IsEnabled(org.ID))
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")
	CheckTestBool(t, true, GetBuddyService().IsEnabled(org.ID))
	GetSettingsRepository().Set(org.ID, SettingDisableBuddies.Name, "1")
	CheckTestBool(t, false, GetBuddyService().IsEnabled(org.ID))
}

func TestBuddyServiceGetScheduleDisabled(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	buddyUser := CreateTestUserInOrg(org)
	makeTestBuddy(user, buddyUser)
	enter, leave := serviceTestSlot(0, 8, 17)
	if _, bErr := GetBookingService().CreateBooking(buddyUser, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave}); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	// SettingShowNames is off by default, so the feature is disabled.
	list, err := GetBuddyService().GetSchedule(user, nil, enter, leave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, len(list))
}

func TestBuddyServiceGetSchedule(t *testing.T) {
	org, user, location, space := setupServiceTest(t)
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")
	buddyUser := CreateTestUserInOrg(org)
	notABuddy := CreateTestUserInOrg(org)
	buddy := makeTestBuddy(user, buddyUser)
	otherSpace := createTestSpaceAt(location, 20, 0)

	enter, leave := serviceTestSlot(0, 8, 17)
	if _, bErr := GetBookingService().CreateBooking(buddyUser, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave}); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	// A booking outside the requested slot must not show up.
	otherEnter, otherLeave := serviceTestSlot(5, 8, 17)
	if _, bErr := GetBookingService().CreateBooking(buddyUser, &BookingInput{SpaceID: space.ID, Enter: otherEnter, Leave: otherLeave}); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	// A non-buddy's booking must never show up, even if requested explicitly.
	if _, bErr := GetBookingService().CreateBooking(notABuddy, &BookingInput{SpaceID: otherSpace.ID, Enter: enter, Leave: leave}); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}

	list, err := GetBuddyService().GetSchedule(user, []string{buddy.ID, notABuddy.ID}, enter, leave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, len(list))
	CheckTestString(t, buddyUser.ID, list[0].Buddy.BuddyID)
	CheckTestString(t, space.ID, list[0].SpaceID)

	// Requesting all buddies (empty buddyIDs) returns the same result.
	list, err = GetBuddyService().GetSchedule(user, nil, enter, leave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, len(list))
}

func TestBuddyServiceFindNearBuddiesNoneOnSite(t *testing.T) {
	org, user, _, _ := setupServiceTest(t)
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")
	buddyUser := CreateTestUserInOrg(org)
	makeTestBuddy(user, buddyUser)
	enter, leave := serviceTestSlot(0, 8, 17)

	spaces, locationID, _, found, err := GetBuddyService().FindNearBuddies(user, nil, enter, leave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, len(spaces))
	CheckTestString(t, "", locationID)
	CheckTestInt(t, 0, len(found))
}

func TestBuddyServiceFindNearBuddiesSingleLocation(t *testing.T) {
	org, user, location, buddySpace := setupServiceTest(t)
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")
	buddyUser := CreateTestUserInOrg(org)
	buddy := makeTestBuddy(user, buddyUser)

	// buddySpace (from setupServiceTest) is at (0, 0); place the buddy there
	// and two more candidate spaces at increasing distance.
	near := createTestSpaceAt(location, 10, 0)
	far := createTestSpaceAt(location, 100, 0)

	enter, leave := serviceTestSlot(0, 8, 17)
	if _, bErr := GetBookingService().CreateBooking(buddyUser, &BookingInput{SpaceID: buddySpace.ID, Enter: enter, Leave: leave}); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}

	spaces, locationID, locationName, found, err := GetBuddyService().FindNearBuddies(user, []string{buddy.ID}, enter, leave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, location.ID, locationID)
	CheckTestString(t, location.Name, locationName)
	CheckTestInt(t, 1, len(found))
	CheckTestString(t, buddy.ID, found[0])
	// The buddy's own occupied space must not be offered back.
	CheckTestInt(t, 2, len(spaces))
	CheckTestString(t, near.ID, spaces[0].Space.ID)
	CheckTestString(t, far.ID, spaces[1].Space.ID)
	if spaces[0].Distance >= spaces[1].Distance {
		t.Fatalf("expected %s to be closer than %s, got distances %v and %v", near.ID, far.ID, spaces[0].Distance, spaces[1].Distance)
	}
}

func TestBuddyServiceFindNearBuddiesMultipleLocations(t *testing.T) {
	org, user, location1, space1 := setupServiceTest(t)
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")
	location2, space2 := CreateTestLocationAndSpace(org)

	buddyA := CreateTestUserInOrg(org)
	buddyB := CreateTestUserInOrg(org)
	buddyC := CreateTestUserInOrg(org)
	bA := makeTestBuddy(user, buddyA)
	bB := makeTestBuddy(user, buddyB)
	bC := makeTestBuddy(user, buddyC)

	enter, leave := serviceTestSlot(0, 8, 17)
	// location1 holds two of the requested buddies, location2 only one.
	if _, bErr := GetBookingService().CreateBooking(buddyA, &BookingInput{SpaceID: space1.ID, Enter: enter, Leave: leave}); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	space1b := createTestSpaceAt(location1, 50, 0)
	if _, bErr := GetBookingService().CreateBooking(buddyB, &BookingInput{SpaceID: space1b.ID, Enter: enter, Leave: leave}); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	if _, bErr := GetBookingService().CreateBooking(buddyC, &BookingInput{SpaceID: space2.ID, Enter: enter, Leave: leave}); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}

	_, locationID, _, found, err := GetBuddyService().FindNearBuddies(user, []string{bA.ID, bB.ID, bC.ID}, enter, leave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, location1.ID, locationID)
	CheckTestInt(t, 2, len(found))
	if location2.ID == locationID {
		t.Fatalf("expected the majority location %s, got %s", location1.ID, locationID)
	}
}

// TestBuddyServiceHiddenLocation verifies that bookings in locations hidden
// from the requesting user by the hide_disallowed_locations setting are
// never disclosed through the buddy feature: not in the schedule, not as
// nearby spaces, and not as a buddy's first upcoming booking.
func TestBuddyServiceHiddenLocation(t *testing.T) {
	org, user, location, space := setupServiceTest(t)
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingHideDisallowedLocations.Name, "1")

	// A location restricted to a group the requesting user is not a member
	// of; the buddy is a member and books there.
	buddyUser := CreateTestUserInOrg(org)
	makeTestBuddy(user, buddyUser)
	execGroup := CreateTestGroup(org, buddyUser)
	hiddenLocation := &Location{OrganizationID: org.ID, Name: "Executive Floor", Enabled: true}
	if err := GetLocationRepository().Create(hiddenLocation); err != nil {
		t.Fatal(err)
	}
	hiddenSpace := &Space{LocationID: hiddenLocation.ID, Name: "Exec Desk 1", Enabled: true, X: 5, Y: 5}
	if err := GetSpaceRepository().Create(hiddenSpace); err != nil {
		t.Fatal(err)
	}
	if err := GetLocationRepository().ReplaceAllowedBookers(hiddenLocation, []string{execGroup.ID}); err != nil {
		t.Fatal(err)
	}

	// The buddy's earlier booking is in the hidden location, the later one
	// in the visible location.
	hiddenEnter, hiddenLeave := serviceTestSlot(0, 8, 12)
	if _, bErr := GetBookingService().CreateBooking(buddyUser, &BookingInput{SpaceID: hiddenSpace.ID, Enter: hiddenEnter, Leave: hiddenLeave}); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	visibleEnter, visibleLeave := serviceTestSlot(0, 13, 17)
	if _, bErr := GetBookingService().CreateBooking(buddyUser, &BookingInput{SpaceID: space.ID, Enter: visibleEnter, Leave: visibleLeave}); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}

	// The schedule over the whole day must only contain the visible booking.
	dayEnter, dayLeave := serviceTestSlot(0, 8, 17)
	list, err := GetBuddyService().GetSchedule(user, nil, dayEnter, dayLeave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, len(list))
	CheckTestString(t, space.ID, list[0].SpaceID)
	CheckTestString(t, location.ID, list[0].LocationID)

	// FindNearBuddies on the slot holding only the hidden booking must
	// return nothing at all.
	spaces, locationID, _, found, err := GetBuddyService().FindNearBuddies(user, nil, hiddenEnter, hiddenLeave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, len(spaces))
	CheckTestString(t, "", locationID)
	CheckTestInt(t, 0, len(found))

	// FindNearBuddies on the visible slot keeps working.
	spaces, locationID, _, found, err = GetBuddyService().FindNearBuddies(user, nil, visibleEnter, visibleLeave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, location.ID, locationID)
	CheckTestInt(t, 1, len(found))
	CheckTestInt(t, 0, len(spaces))

	// The first upcoming booking skips the earlier hidden one.
	first, err := GetBuddyService().GetFirstVisibleUpcomingBooking(user, buddyUser.ID)
	if err != nil {
		t.Fatal(err)
	}
	if first == nil {
		t.Fatalf("expected the next visible booking")
	}
	CheckTestString(t, space.ID, first.SpaceID)

	// Control: with the setting off, the restricted location is disclosed
	// again, i.e. the filter above is caused by the setting.
	GetSettingsRepository().Set(org.ID, SettingHideDisallowedLocations.Name, "0")
	list, err = GetBuddyService().GetSchedule(user, nil, dayEnter, dayLeave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 2, len(list))
	first, err = GetBuddyService().GetFirstVisibleUpcomingBooking(user, buddyUser.ID)
	if err != nil {
		t.Fatal(err)
	}
	if first == nil {
		t.Fatalf("expected a first booking with hide_disallowed_locations off")
	}
	CheckTestString(t, hiddenSpace.ID, first.SpaceID)
}

// TestBuddyServicePendingApproval verifies that a buddy's booking is only
// disclosed through the buddy feature once it has been approved.
func TestBuddyServicePendingApproval(t *testing.T) {
	org, user, location, space := setupServiceTest(t)
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")
	buddyUser := CreateTestUserInOrg(org)
	makeTestBuddy(user, buddyUser)
	enter, leave := serviceTestSlot(0, 8, 17)
	booking := &Booking{UserID: buddyUser.ID, SpaceID: space.ID, Enter: enter, Leave: leave, Approved: false}
	if err := GetBookingRepository().Create(booking); err != nil {
		t.Fatal(err)
	}

	check := func(expected int) {
		t.Helper()
		list, err := GetBuddyService().GetSchedule(user, nil, enter, leave)
		if err != nil {
			t.Fatal(err)
		}
		CheckTestInt(t, expected, len(list))
		_, _, _, found, err := GetBuddyService().FindNearBuddies(user, nil, enter, leave)
		if err != nil {
			t.Fatal(err)
		}
		CheckTestInt(t, expected, len(found))
		first, err := GetBuddyService().GetFirstVisibleUpcomingBooking(user, buddyUser.ID)
		if err != nil {
			t.Fatal(err)
		}
		CheckTestBool(t, expected == 1, first != nil)
		// Source of the buddyOnSite search attribute.
		onSite, err := GetSpaceRepository().GetBookingUserIDMap(org.ID, enter, leave, false)
		if err != nil {
			t.Fatal(err)
		}
		CheckTestInt(t, expected, len(onSite[location.ID]))
	}

	check(0)
	booking.Approved = true
	if err := GetBookingRepository().Update(booking); err != nil {
		t.Fatal(err)
	}
	check(1)
}
