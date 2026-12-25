package test

import (
	"log"
	"runtime/debug"
	"testing"
	"time"

	"github.com/google/uuid"
	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestBookingRepositoryPresenceReport(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user1 := CreateTestUserInOrgWithName(org, "u1@test.com", UserRoleUser)
	user2 := CreateTestUserInOrgWithName(org, "u2@test.com", UserRoleUser)
	user3 := CreateTestUserInOrgWithName(org, "u3@test.com", UserRoleUser)

	// Prepare
	l := &Location{
		Name:           "Test",
		OrganizationID: org.ID,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID}
	GetSpaceRepository().Create(s1)

	tomorrow := time.Now().Add(24 * time.Hour)
	tomorrow = time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 8, 0, 0, 0, tomorrow.Location())

	// Create booking
	b1_1 := &Booking{
		UserID:  user1.ID,
		SpaceID: s1.ID,
		Enter:   tomorrow.Add(0 * time.Hour),
		Leave:   tomorrow.Add(8 * time.Hour),
	}
	GetBookingRepository().Create(b1_1)
	b1_2 := &Booking{
		UserID:  user1.ID,
		SpaceID: s1.ID,
		Enter:   tomorrow.Add((24 + 0) * time.Hour),
		Leave:   tomorrow.Add((24 + 8) * time.Hour),
	}
	GetBookingRepository().Create(b1_2)
	b2_1 := &Booking{
		UserID:  user2.ID,
		SpaceID: s1.ID,
		Enter:   tomorrow.Add((24*2 + 0) * time.Hour),
		Leave:   tomorrow.Add((24*2 + 8) * time.Hour),
	}
	GetBookingRepository().Create(b2_1)

	end := tomorrow.Add(24 * 7 * time.Hour)
	res, err := GetBookingRepository().GetPresenceReport(org.ID, nil, tomorrow, end, 99999, 0)

	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 3, len(res))
	const DateFormat string = "2006-01-02"

	CheckTestString(t, user1.Email, res[0].User.Email)
	CheckTestInt(t, 1, res[0].Presence[tomorrow.Add(24*0*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 1, res[0].Presence[tomorrow.Add(24*1*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[0].Presence[tomorrow.Add(24*2*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[0].Presence[tomorrow.Add(24*3*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[0].Presence[tomorrow.Add(24*4*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[0].Presence[tomorrow.Add(24*5*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[0].Presence[tomorrow.Add(24*6*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[0].Presence[tomorrow.Add(24*7*time.Hour).Format(DateFormat)])

	CheckTestString(t, user2.Email, res[1].User.Email)
	CheckTestInt(t, 0, res[1].Presence[tomorrow.Add(24*0*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[1].Presence[tomorrow.Add(24*1*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 1, res[1].Presence[tomorrow.Add(24*2*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[1].Presence[tomorrow.Add(24*3*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[1].Presence[tomorrow.Add(24*4*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[1].Presence[tomorrow.Add(24*5*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[1].Presence[tomorrow.Add(24*6*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[1].Presence[tomorrow.Add(24*7*time.Hour).Format(DateFormat)])

	CheckTestString(t, user3.Email, res[2].User.Email)
	CheckTestInt(t, 0, res[2].Presence[tomorrow.Add(24*0*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[2].Presence[tomorrow.Add(24*1*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[2].Presence[tomorrow.Add(24*2*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[2].Presence[tomorrow.Add(24*3*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[2].Presence[tomorrow.Add(24*4*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[2].Presence[tomorrow.Add(24*5*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[2].Presence[tomorrow.Add(24*6*time.Hour).Format(DateFormat)])
	CheckTestInt(t, 0, res[2].Presence[tomorrow.Add(24*7*time.Hour).Format(DateFormat)])
}

func TestBookingRepositoryPresenceReportFilterByLocation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user1 := CreateTestUserInOrgWithName(org, "u1@test.com", UserRoleUser)
	user2 := CreateTestUserInOrgWithName(org, "u2@test.com", UserRoleUser)

	location1, space1 := CreateTestLocationAndSpace(org)
	_, space2 := CreateTestLocationAndSpace(org)

	yesterday := time.Now().Add(-24 * time.Hour)
	yesterday = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 8, 0, 0, 0, yesterday.Location())

	// user1 was in location1 yesterday
	b1_1 := &Booking{
		UserID:  user1.ID,
		SpaceID: space1.ID,
		Enter:   yesterday.Add(0 * time.Hour),
		Leave:   yesterday.Add(8 * time.Hour),
	}
	GetBookingRepository().Create(b1_1)

	// user2 was in location2 yesterday and in location1 last week
	b2_1 := &Booking{
		UserID:  user2.ID,
		SpaceID: space2.ID,
		Enter:   yesterday.Add(0 * time.Hour),
		Leave:   yesterday.Add(8 * time.Hour),
	}
	GetBookingRepository().Create(b2_1)
	b2_2 := &Booking{
		UserID:  user2.ID,
		SpaceID: space1.ID,
		Enter:   yesterday.Add((-7 * 24) * time.Hour),
		Leave:   yesterday.Add(((-7 * 24) + 8) * time.Hour),
	}
	GetBookingRepository().Create(b2_2)

	// get presence report for location1 for yesterday
	res, err := GetBookingRepository().GetPresenceReport(org.ID, location1, yesterday, yesterday.Add(8*time.Hour), 99999, 0)
	CheckTestBool(t, true, err == nil)

	for _, item := range res {
		log.Printf("User: %s (%s)\n", item.User.Email, item.User.ID)
		for _, count := range item.Presence {
			if item.User.Email == user1.Email {
				CheckTestInt(t, 1, count)
			} else {
				CheckTestInt(t, 0, count)
			}
		}
	}
}

func TestBookingRepositoryGetBookingsRequiringApproval(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	adminUser := CreateTestUserOrgAdmin(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	group := &Group{
		Name:           "Group 1",
		OrganizationID: org.ID,
	}
	GetGroupRepository().Create(group)
	GetGroupRepository().AddMembers(group, []string{adminUser.ID})
	_, space := CreateTestLocationAndSpace(org)
	if err := GetSpaceRepository().AddApprovers(space, []string{group.ID}); err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}

	bookings, err := GetBookingRepository().GetBookingsRequiringApproval(adminUser.ID)
	if err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	CheckTestInt(t, 0, len(bookings))
	count, err := GetBookingRepository().GetBookingsCountRequiringApproval(adminUser.ID)
	if err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	CheckTestInt(t, 0, count)

	booking := CreateTestBooking9To5(user, space, 1)

	bookings, err = GetBookingRepository().GetBookingsRequiringApproval(adminUser.ID)
	if err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	CheckTestInt(t, 1, len(bookings))
	CheckTestString(t, booking.ID, bookings[0].ID)
	count, err = GetBookingRepository().GetBookingsCountRequiringApproval(adminUser.ID)
	if err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	CheckTestInt(t, 1, count)

	booking.Approved = true
	GetBookingRepository().Update(booking)

	bookings, err = GetBookingRepository().GetBookingsRequiringApproval(adminUser.ID)
	if err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	CheckTestInt(t, 0, len(bookings))
	count, err = GetBookingRepository().GetBookingsCountRequiringApproval(adminUser.ID)
	if err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	CheckTestInt(t, 0, count)

	CreateTestBooking9To5(user, space, -2)

	bookings, err = GetBookingRepository().GetBookingsRequiringApproval(adminUser.ID)
	if err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	CheckTestInt(t, 0, len(bookings))
	count, err = GetBookingRepository().GetBookingsCountRequiringApproval(adminUser.ID)
	if err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	CheckTestInt(t, 0, count)

}

func TestBookingRepositoryRecurringUUID(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	location := &Location{
		Name:           "Test",
		OrganizationID: org.ID,
	}
	GetLocationRepository().Create(location)
	space := &Space{
		Name:       "Test 1",
		LocationID: location.ID,
	}
	GetSpaceRepository().Create(space)

	recurringID := uuid.New()
	log.Println("Recurring ID 1:", recurringID.String())
	booking := &Booking{
		UserID:      user.ID,
		SpaceID:     space.ID,
		Enter:       time.Now().Add(1 * time.Hour),
		Leave:       time.Now().Add(2 * time.Hour),
		RecurringID: NullUUID(recurringID.String()),
	}
	log.Println("Recurring ID 2:", string(booking.RecurringID))
	err := GetBookingRepository().Create(booking)
	CheckTestBool(t, true, err == nil)

	bookingFromDB, err := GetBookingRepository().GetOne(booking.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, bookingFromDB != nil)
	CheckTestString(t, recurringID.String(), string(bookingFromDB.RecurringID))
}

func TestBookingRepositoryRecurringUUIDNull(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	location := &Location{
		Name:           "Test",
		OrganizationID: org.ID,
	}
	GetLocationRepository().Create(location)
	space := &Space{
		Name:       "Test 1",
		LocationID: location.ID,
	}
	GetSpaceRepository().Create(space)

	booking := &Booking{
		UserID:      user.ID,
		SpaceID:     space.ID,
		Enter:       time.Now().Add(1 * time.Hour),
		Leave:       time.Now().Add(2 * time.Hour),
		RecurringID: NullUUID(""),
	}
	err := GetBookingRepository().Create(booking)
	CheckTestBool(t, true, err == nil)

	bookingFromDB, err := GetBookingRepository().GetOne(booking.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, bookingFromDB != nil)
	CheckTestString(t, "", string(bookingFromDB.RecurringID))
}

func TestBookingRepositoryGetAllByOrgDateFiltering(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	location := &Location{
		Name:           "Test",
		OrganizationID: org.ID,
	}
	GetLocationRepository().Create(location)
	space := &Space{
		Name:       "Test 1",
		LocationID: location.ID,
	}
	GetSpaceRepository().Create(space)

	time7 := time.Date(2025, 1, 1, 7, 0, 0, 0, time.Local)
	time8 := time.Date(2025, 1, 1, 8, 0, 0, 0, time.Local)
	time9 := time.Date(2025, 1, 1, 9, 0, 0, 0, time.Local)
	time10 := time.Date(2025, 1, 1, 10, 0, 0, 0, time.Local)
	time11 := time.Date(2025, 1, 1, 11, 0, 0, 0, time.Local)
	time12 := time.Date(2025, 1, 1, 12, 0, 0, 0, time.Local)

	// create booking from 09:00 to 10:00
	booking := &Booking{
		UserID:      user.ID,
		SpaceID:     space.ID,
		Enter:       time9,
		Leave:       time10,
		RecurringID: NullUUID(""),
	}
	GetBookingRepository().Create(booking)

	bookings_7_8, _ := GetBookingRepository().GetAllByOrg(org.ID, time7, time8, nil, "", "")
	CheckTestInt(t, 0, len(bookings_7_8))

	bookings_11_12, _ := GetBookingRepository().GetAllByOrg(org.ID, time11, time12, nil, "", "")
	CheckTestInt(t, 0, len(bookings_11_12))

	bookings_9_10, _ := GetBookingRepository().GetAllByOrg(org.ID, time9, time10, []string{user.Email}, location.ID, "")
	CheckTestInt(t, 1, len(bookings_9_10))

	bookings_7_12, _ := GetBookingRepository().GetAllByOrg(org.ID, time7, time12, nil, "", "")
	CheckTestInt(t, 1, len(bookings_7_12))
}

func TestBookingRepositoryGetAllByOrgSubjectFiltering(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	b1 := CreateTestBooking9To5(user, space, 1)
	b1.Subject = "Team Meeting"
	GetBookingRepository().Update(b1)
	b2 := CreateTestBooking9To5(user, space, 2)
	b2.Subject = "100% focus"
	GetBookingRepository().Update(b2)
	CreateTestBooking9To5(user, space, 3)

	start := time.Now()
	end := start.Add(7 * 24 * time.Hour)
	list, err := GetBookingRepository().GetAllByOrg(org.ID, start, end, nil, "", "")
	CheckTestIsNil(t, err)
	CheckTestInt(t, 3, len(list))

	list, err = GetBookingRepository().GetAllByOrg(org.ID, start, end, nil, "", "MEETING")
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(list))
	CheckTestString(t, b1.ID, list[0].ID)

	// LIKE wildcards are matched literally
	list, err = GetBookingRepository().GetAllByOrg(org.ID, start, end, nil, "", "%")
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(list))
	CheckTestString(t, b2.ID, list[0].ID)

	list, err = GetBookingRepository().GetAllByOrg(org.ID, start, end, nil, "", "unknown")
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, len(list))
}

func TestBookingRepositoryGetAllByOrgOverlapping(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)

	time8 := time.Date(2025, 1, 1, 8, 0, 0, 0, time.Local)
	time9 := time.Date(2025, 1, 1, 9, 0, 0, 0, time.Local)
	time10 := time.Date(2025, 1, 1, 10, 0, 0, 0, time.Local)
	time11 := time.Date(2025, 1, 1, 11, 0, 0, 0, time.Local)
	time12 := time.Date(2025, 1, 1, 12, 0, 0, 0, time.Local)
	time13 := time.Date(2025, 1, 1, 13, 0, 0, 0, time.Local)

	create := func(enter, leave time.Time) *Booking {
		b := &Booking{
			UserID:      user.ID,
			SpaceID:     space.ID,
			Enter:       enter,
			Leave:       leave,
			RecurringID: NullUUID(""),
		}
		if err := GetBookingRepository().Create(b); err != nil {
			t.Fatal(err)
		}
		return b
	}
	startsBefore := create(time8, time10)
	inside := create(time10, time11)
	endsAfter := create(time11, time13)
	spansAll := create(time8, time13)
	create(time8, time9)
	create(time12, time13)

	list, err := GetBookingRepository().GetAllByOrg(org.ID, time9, time12, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 4, len(list))
	ids := map[string]bool{}
	for _, b := range list {
		ids[b.ID] = true
	}
	CheckTestBool(t, true, ids[startsBefore.ID])
	CheckTestBool(t, true, ids[inside.ID])
	CheckTestBool(t, true, ids[endsAfter.ID])
	CheckTestBool(t, true, ids[spansAll.ID])

	otherOrg := CreateTestOrg("other.com")
	list, err = GetBookingRepository().GetAllByOrg(otherOrg.ID, time9, time12, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, len(list))
}

func TestBookingRepositoryGetConflictsHalfOpen(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)

	at := func(h, m int) time.Time {
		return time.Date(2030, 9, 1, h, m, 0, 0, time.Local)
	}
	existing := &Booking{
		UserID:      user.ID,
		SpaceID:     space.ID,
		Enter:       at(10, 0),
		Leave:       at(11, 0),
		RecurringID: NullUUID(""),
	}
	if err := GetBookingRepository().Create(existing); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		enter    time.Time
		leave    time.Time
		expected int
	}{
		{"ends when existing starts", at(9, 0), at(10, 0), 0},
		{"starts when existing ends", at(11, 0), at(12, 0), 0},
		{"before", at(8, 0), at(9, 0), 0},
		{"after", at(12, 0), at(13, 0), 0},
		{"overlaps start", at(9, 0), at(10, 1), 1},
		{"overlaps end", at(10, 59), at(12, 0), 1},
		{"identical", at(10, 0), at(11, 0), 1},
		{"within", at(10, 15), at(10, 45), 1},
		{"surrounds", at(9, 0), at(12, 0), 1},
	}
	for _, c := range cases {
		conflicts, err := GetBookingRepository().GetConflicts(space.ID, c.enter, c.leave, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(conflicts) != c.expected {
			t.Fatalf("%s: expected %d conflicts, got %d", c.name, c.expected, len(conflicts))
		}
	}

	// Excluding the existing booking itself yields no conflict
	conflicts, err := GetBookingRepository().GetConflicts(space.ID, at(10, 0), at(11, 0), existing.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, len(conflicts))
}

func TestBookingRepositoryGetTimeRangeByUserHalfOpen(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	otherUser := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)

	at := func(h, m int) time.Time {
		return time.Date(2030, 9, 1, h, m, 0, 0, time.Local)
	}
	existing := &Booking{
		UserID:      user.ID,
		SpaceID:     space.ID,
		Enter:       at(10, 0),
		Leave:       at(11, 0),
		RecurringID: NullUUID(""),
	}
	if err := GetBookingRepository().Create(existing); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		enter    time.Time
		leave    time.Time
		expected int
	}{
		{"ends when existing starts", at(9, 0), at(10, 0), 0},
		{"starts when existing ends", at(11, 0), at(12, 0), 0},
		{"overlaps start", at(9, 0), at(10, 1), 1},
		{"overlaps end", at(10, 59), at(12, 0), 1},
		{"identical", at(10, 0), at(11, 0), 1},
		{"within", at(10, 15), at(10, 45), 1},
		{"surrounds", at(9, 0), at(12, 0), 1},
	}
	for _, c := range cases {
		list, err := GetBookingRepository().GetTimeRangeByUser(user.ID, c.enter, c.leave, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != c.expected {
			t.Fatalf("%s: expected %d bookings, got %d", c.name, c.expected, len(list))
		}
	}

	// Bookings of other users are not returned
	list, err := GetBookingRepository().GetTimeRangeByUser(otherUser.ID, at(10, 0), at(11, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, len(list))
}

func TestBookingRepositoryGetConcurrentHalfOpen(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	location, space := CreateTestLocationAndSpace(org)
	location.Timezone = "UTC"
	if err := GetLocationRepository().Update(location); err != nil {
		t.Fatal(err)
	}

	at := func(h, m int) time.Time {
		return time.Date(2030, 9, 1, h, m, 0, 0, time.UTC)
	}
	existing := &Booking{
		UserID:      user.ID,
		SpaceID:     space.ID,
		Enter:       at(10, 0),
		Leave:       at(11, 0),
		RecurringID: NullUUID(""),
	}
	if err := GetBookingRepository().Create(existing); err != nil {
		t.Fatal(err)
	}

	num, err := GetBookingRepository().GetConcurrent(location, at(11, 0), at(12, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, num)

	num, err = GetBookingRepository().GetConcurrent(location, at(9, 0), at(10, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, num)

	num, err = GetBookingRepository().GetConcurrent(location, at(10, 30), at(12, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, num)
}

func TestBookingRepositoryGetConcurrentShortOverlap(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	location, space := CreateTestLocationAndSpace(org)
	space2 := &Space{LocationID: location.ID, Name: "Test 2"}
	if err := GetSpaceRepository().Create(space2); err != nil {
		t.Fatal(err)
	}
	location.Timezone = "UTC"
	if err := GetLocationRepository().Update(location); err != nil {
		t.Fatal(err)
	}

	at := func(h, m, s int) time.Time {
		return time.Date(2030, 9, 1, h, m, s, 0, time.UTC)
	}
	create := func(spaceID string, enter, leave time.Time) {
		b := &Booking{UserID: user.ID, SpaceID: spaceID, Enter: enter, Leave: leave, RecurringID: NullUUID("")}
		if err := GetBookingRepository().Create(b); err != nil {
			t.Fatal(err)
		}
	}

	// A one-minute booking starting exactly at the query start is counted
	create(space.ID, at(9, 0, 0), at(9, 1, 0))
	num, err := GetBookingRepository().GetConcurrent(location, at(9, 0, 0), at(10, 0, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, num)

	// A sub-minute booking between two sampling points is counted
	create(space.ID, at(9, 30, 10), at(9, 30, 40))
	num, err = GetBookingRepository().GetConcurrent(location, at(9, 15, 0), at(9, 45, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, num)

	// Back-to-back bookings on different spaces don't overlap
	create(space2.ID, at(9, 1, 0), at(9, 2, 0))
	num, err = GetBookingRepository().GetConcurrent(location, at(9, 0, 0), at(10, 0, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, num)

	// Short overlapping bookings on different spaces are counted as concurrent
	create(space2.ID, at(9, 30, 20), at(9, 30, 30))
	num, err = GetBookingRepository().GetConcurrent(location, at(9, 0, 0), at(10, 0, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 2, num)

	// Nothing is counted after the last booking ended
	num, err = GetBookingRepository().GetConcurrent(location, at(9, 31, 0), at(10, 0, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, num)
}

func TestBookingRepositoryGetConcurrentFractionalSeconds(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	location, space := CreateTestLocationAndSpace(org)
	location.Timezone = "UTC"
	if err := GetLocationRepository().Update(location); err != nil {
		t.Fatal(err)
	}

	at := func(h, m, s, ms int) time.Time {
		return time.Date(2030, 9, 1, h, m, s, ms*int(time.Millisecond), time.UTC)
	}
	existing := &Booking{
		UserID:      user.ID,
		SpaceID:     space.ID,
		Enter:       at(9, 0, 0, 0),
		Leave:       at(10, 0, 0, 900),
		RecurringID: NullUUID(""),
	}
	if err := GetBookingRepository().Create(existing); err != nil {
		t.Fatal(err)
	}

	// The booking still overlaps a query starting 400ms before it ends
	num, err := GetBookingRepository().GetConcurrent(location, at(10, 0, 0, 500), at(11, 0, 0, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, num)

	// A query starting exactly when the booking ends doesn't overlap
	num, err = GetBookingRepository().GetConcurrent(location, at(10, 0, 0, 900), at(11, 0, 0, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, num)
}

func TestBookingRepositoryGetAllCurrentByOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	GetSettingsRepository().Set(org.ID, SettingDefaultTimezone.Name, "Europe/Berlin")
	_, space := CreateTestLocationAndSpace(org)

	loc, err := time.LoadLocation("Europe/Berlin")
	CheckTestBool(t, true, err == nil)
	now := time.Now().In(loc)
	twoHoursAgo := now.Add(-2 * time.Hour)
	twoHoursLater := now.Add(2 * time.Hour)

	// create current booking
	booking := &Booking{
		UserID:      user.ID,
		SpaceID:     space.ID,
		Enter:       twoHoursAgo,
		Leave:       twoHoursLater,
		RecurringID: NullUUID(""),
	}
	GetBookingRepository().Create(booking)

	booking.Subject = "Workshop"
	GetBookingRepository().Update(booking)

	currentBookings, _ := GetBookingRepository().GetAllCurrentByOrg(org.ID, nil, "", "")
	CheckTestInt(t, 1, len(currentBookings))

	currentBookings, _ = GetBookingRepository().GetAllCurrentByOrg(org.ID, nil, "", "shop")
	CheckTestInt(t, 1, len(currentBookings))

	currentBookings, _ = GetBookingRepository().GetAllCurrentByOrg(org.ID, nil, "", "meeting")
	CheckTestInt(t, 0, len(currentBookings))
}

func TestPurgeOldBookings(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)

	// test without any bookings
	numDeletedOldBookings, err := GetBookingRepository().PurgeOldBookings(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, numDeletedOldBookings)

	// create past and future bookings
	CreateTestBooking9To5(user, space, -60)
	CreateTestBooking9To5(user, space, -61)
	CreateTestBooking9To5(user, space, -10)
	CreateTestBooking9To5(user, space, 1)
	CreateTestBooking9To5(user, space, 2)

	// test no bookings are purged
	numDeletedOldBookings, err = GetBookingRepository().PurgeOldBookings(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, numDeletedOldBookings)

	// enable retention for bookings older than 100 days
	GetSettingsRepository().Set(org.ID, SettingBookingRetentionDays.Name, "100")
	GetSettingsRepository().Set(org.ID, SettingBookingRetentionEnabled.Name, "1")

	// test no bookings are purged
	numDeletedOldBookings, err = GetBookingRepository().PurgeOldBookings(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, numDeletedOldBookings)

	// disable retention for bookings (and set threshold to 30 days)
	GetSettingsRepository().Set(org.ID, SettingBookingRetentionEnabled.Name, "0")
	GetSettingsRepository().Set(org.ID, SettingBookingRetentionDays.Name, "30")

	// test no bookings are purged
	numDeletedOldBookings, err = GetBookingRepository().PurgeOldBookings(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, numDeletedOldBookings)

	// (finally) enable retention for bookings
	GetSettingsRepository().Set(org.ID, SettingBookingRetentionEnabled.Name, "1")

	// test bookings are purged (one after another as batchSize is set to 1)
	numDeletedOldBookings, err = GetBookingRepository().PurgeOldBookings(1)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, numDeletedOldBookings)
	numDeletedOldBookings, err = GetBookingRepository().PurgeOldBookings(1)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, numDeletedOldBookings)
	numDeletedOldBookings, err = GetBookingRepository().PurgeOldBookings(1)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, numDeletedOldBookings)

	// check 3 bookings remain
	now := time.Now()
	bookings, err := GetBookingRepository().GetAllByOrg(org.ID, now.Add(time.Duration(-90)*24*time.Hour), now.Add(time.Duration(90)*24*time.Hour), nil, "", "")
	CheckTestIsNil(t, err)
	CheckTestInt(t, 3, len(bookings))

	// test bookings *not* older than 30 days are *never* deleted (even is retention setting is set to 1 day)
	GetSettingsRepository().Set(org.ID, SettingBookingRetentionDays.Name, "1")
	numDeletedOldBookings, err = GetBookingRepository().PurgeOldBookings(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, numDeletedOldBookings)

	// test multiple old bookings are purged and orphaned recurring bookings are also deleted
	rb := &RecurringBooking{
		UserID:  user.ID,
		SpaceID: space.ID,
		Enter:   time.Date(2023, 10, 1, 9, 0, 0, 0, time.UTC),
		Leave:   time.Date(2023, 10, 1, 17, 0, 0, 0, time.UTC),
		Subject: "Test Daily Booking",
		Cadence: CadenceDaily,
		Details: &CadenceDailyDetails{
			Cycle: 1,
		},
		End: time.Date(2023, 10, 3, 0, 0, 0, 0, time.UTC),
	}
	err = GetRecurringBookingRepository().Create(rb)
	CheckTestIsNil(t, err)
	CreateTestBooking9To5(user, space, -90)
	CreateTestBooking9To5(user, space, -91)
	CreateTestBooking9To5(user, space, -92)
	numDeletedOldBookings, err = GetBookingRepository().PurgeOldBookings(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 3, numDeletedOldBookings)
	recurringBooking, _ := GetRecurringBookingRepository().GetOne(rb.ID)
	CheckTestIsNil(t, recurringBooking)

	// test should not delete old bookings of other orgs
	org2 := CreateTestOrg("test2.com")
	user2 := CreateTestUserInOrg(org2)
	_, space2 := CreateTestLocationAndSpace(org2)
	booking2 := CreateTestBooking9To5(user2, space2, -60)
	numDeletedOldBookings, err = GetBookingRepository().PurgeOldBookings(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, numDeletedOldBookings)
	booking2FromDb, err := GetBookingRepository().GetOne(booking2.ID)
	CheckTestIsNil(t, err)
	CheckTestBool(t, true, booking2.ID == booking2FromDb.ID)
}

func TestBookingRepositoryGetAllByRecurringID(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)

	rb := &RecurringBooking{
		UserID:  user.ID,
		SpaceID: space.ID,
		Enter:   time.Now(),
		Leave:   time.Now().Add(8 * time.Hour),
		Subject: "Test Recurring Booking",
		Cadence: CadenceDaily,
		Details: &CadenceDailyDetails{Cycle: 1},
		End:     time.Now().Add(7 * 24 * time.Hour),
	}
	err := GetRecurringBookingRepository().Create(rb)
	CheckTestIsNil(t, err)

	booking1 := &Booking{
		UserID:      user.ID,
		SpaceID:     space.ID,
		Enter:       time.Now(),
		Leave:       time.Now().Add(8 * time.Hour),
		RecurringID: NullUUID(rb.ID),
	}
	err = GetBookingRepository().Create(booking1)
	CheckTestIsNil(t, err)

	booking2 := &Booking{
		UserID:      user.ID,
		SpaceID:     space.ID,
		Enter:       time.Now().Add(24 * time.Hour),
		Leave:       time.Now().Add(32 * time.Hour),
		RecurringID: NullUUID(rb.ID),
	}
	err = GetBookingRepository().Create(booking2)
	CheckTestIsNil(t, err)

	booking3 := &Booking{
		UserID:  user.ID,
		SpaceID: space.ID,
		Enter:   time.Now().Add(48 * time.Hour),
		Leave:   time.Now().Add(56 * time.Hour),
	}
	err = GetBookingRepository().Create(booking3)
	CheckTestIsNil(t, err)

	bookings, err := GetBookingRepository().GetAllByRecurringID(rb.ID)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 2, len(bookings))
	var found1, found2 bool
	for _, b := range bookings {
		if b.ID == booking1.ID {
			found1 = true
		}
		if b.ID == booking2.ID {
			found2 = true
		}
	}
	CheckTestBool(t, true, found1)
	CheckTestBool(t, true, found2)
}

func TestLoadShouldBe0IfNoSpacesExist(t *testing.T) {

	ClearTestDB()
	org := CreateTestOrg("test.com")

	enter := time.Date(2023, 10, 1, 9, 0, 0, 0, time.UTC)
	leave := time.Date(2023, 10, 2, 9, 0, 0, 0, time.UTC)
	loads, _ := GetBookingRepository().GetLoadMulti(org.ID, []DateRange{{Enter: enter, Leave: leave}}, nil)

	CheckTestInt(t, 1, len(loads))
	CheckTestInt(t, 0, loads[0])
}

// Tests that a booking starting in the past in the location's local timezone
// (but appearing to be in the future in UTC) is correctly identified as current.
// This verifies the timezone-aware NOW() AT TIME ZONE fix using the location's tz column.
func TestBookingRepositoryCurrentWithLocationTimezone(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	location := &Location{
		OrganizationID: org.ID,
		Timezone:       "Europe/Berlin",
		Enabled:        true,
	}
	GetLocationRepository().Create(location)
	space := &Space{LocationID: location.ID, Enabled: true}
	GetSpaceRepository().Create(space)

	// enter_time is UTC+30min stored as wall clock: past in Berlin (UTC+1/+2), future in UTC.
	// leave_time is UTC+4h: safely in the future for both UTC and Berlin.
	enter := time.Now().UTC().Add(30 * time.Minute)
	leave := time.Now().UTC().Add(4 * time.Hour)

	currentBooking := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: enter, Leave: leave}
	GetBookingRepository().Create(currentBooking)

	// Past booking: ended long before now in every timezone.
	pastBooking := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: time.Now().UTC().Add(-5 * time.Hour), Leave: time.Now().UTC().Add(-3 * time.Hour)}
	GetBookingRepository().Create(pastBooking)

	// Future booking: not yet started in any timezone.
	futureBooking := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: time.Now().UTC().Add(5 * time.Hour), Leave: time.Now().UTC().Add(7 * time.Hour)}
	GetBookingRepository().Create(futureBooking)

	currentBookings, err := GetBookingRepository().GetAllCurrentByOrg(org.ID, nil, "", "")
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(currentBookings))
	CheckTestString(t, currentBooking.ID, currentBookings[0].ID)

	now := DateRange{Enter: time.Now().UTC(), Leave: time.Now().UTC()}
	counts, err := GetBookingRepository().GetCountsSummary(org.ID, now, now, now)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, counts.Current)
}

func TestGetBookingsDueForReminderIncludesEligibleBooking(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceMailReminder.Name, "1"))
	_, space := CreateTestLocationAndSpace(org)

	enter := time.Now().UTC().Add(22 * time.Hour)
	b := &Booking{
		UserID:   user.ID,
		SpaceID:  space.ID,
		Enter:    enter,
		Leave:    enter.Add(8 * time.Hour),
		Approved: true,
	}
	GetBookingRepository().Create(b)

	results, err := GetBookingRepository().GetBookingsDueForReminder(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(results))
	CheckTestString(t, b.ID, results[0].ID)
	CheckTestString(t, user.Email, results[0].UserEmail)
}

func TestGetBookingsDueForReminderExcludesNotApproved(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceMailReminder.Name, "1"))
	_, space := CreateTestLocationAndSpace(org)

	enter := time.Now().UTC().Add(22 * time.Hour)
	b := &Booking{
		UserID:   user.ID,
		SpaceID:  space.ID,
		Enter:    enter,
		Leave:    enter.Add(8 * time.Hour),
		Approved: false,
	}
	GetBookingRepository().Create(b)

	results, err := GetBookingRepository().GetBookingsDueForReminder(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, len(results))
}

func TestGetBookingsDueForReminderExcludesAlreadySent(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceMailReminder.Name, "1"))
	_, space := CreateTestLocationAndSpace(org)

	enter := time.Now().UTC().Add(22 * time.Hour)
	b := &Booking{
		UserID:   user.ID,
		SpaceID:  space.ID,
		Enter:    enter,
		Leave:    enter.Add(8 * time.Hour),
		Approved: true,
	}
	GetBookingRepository().Create(b)
	sentAt := time.Now().UTC()
	GetBookingRepository().SetReminderSent(b.ID, &sentAt)

	results, err := GetBookingRepository().GetBookingsDueForReminder(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, len(results))
}

func TestGetBookingsDueForReminderExcludesTooSoon(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceMailReminder.Name, "1"))
	_, space := CreateTestLocationAndSpace(org)

	enter := time.Now().UTC().Add(18 * time.Hour)
	b := &Booking{
		UserID:   user.ID,
		SpaceID:  space.ID,
		Enter:    enter,
		Leave:    enter.Add(8 * time.Hour),
		Approved: true,
	}
	GetBookingRepository().Create(b)

	results, err := GetBookingRepository().GetBookingsDueForReminder(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, len(results))
}

func TestGetBookingsDueForReminderExcludesTooFarInFuture(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceMailReminder.Name, "1"))
	_, space := CreateTestLocationAndSpace(org)

	enter := time.Now().UTC().Add(27 * time.Hour)
	b := &Booking{
		UserID:   user.ID,
		SpaceID:  space.ID,
		Enter:    enter,
		Leave:    enter.Add(8 * time.Hour),
		Approved: true,
	}
	GetBookingRepository().Create(b)

	results, err := GetBookingRepository().GetBookingsDueForReminder(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, len(results))
}

func TestGetBookingsDueForReminderExcludesRecentInfoMail(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceMailReminder.Name, "1"))
	_, space := CreateTestLocationAndSpace(org)

	enter := time.Now().UTC().Add(22 * time.Hour)
	b := &Booking{
		UserID:   user.ID,
		SpaceID:  space.ID,
		Enter:    enter,
		Leave:    enter.Add(8 * time.Hour),
		Approved: true,
	}
	GetBookingRepository().Create(b)
	recentMail := time.Now().UTC().Add(-12 * time.Hour)
	GetBookingRepository().UpdateLastInfoMailSentAt(b.ID, &recentMail)

	results, err := GetBookingRepository().GetBookingsDueForReminder(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, len(results))
}

func TestGetBookingsDueForReminderIncludesOldInfoMail(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceMailReminder.Name, "1"))
	_, space := CreateTestLocationAndSpace(org)

	enter := time.Now().UTC().Add(22 * time.Hour)
	b := &Booking{
		UserID:   user.ID,
		SpaceID:  space.ID,
		Enter:    enter,
		Leave:    enter.Add(8 * time.Hour),
		Approved: true,
	}
	GetBookingRepository().Create(b)
	oldMail := time.Now().UTC().Add(-25 * time.Hour)
	GetBookingRepository().UpdateLastInfoMailSentAt(b.ID, &oldMail)

	results, err := GetBookingRepository().GetBookingsDueForReminder(100)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(results))
	CheckTestString(t, b.ID, results[0].ID)
}

func TestGetBookingsDueForReminderRespectsBatchSize(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceMailReminder.Name, "1"))
	_, space := CreateTestLocationAndSpace(org)

	enter := time.Now().UTC().Add(22 * time.Hour)
	for i := 0; i < 5; i++ {
		b := &Booking{
			UserID:   user.ID,
			SpaceID:  space.ID,
			Enter:    enter,
			Leave:    enter.Add(8 * time.Hour),
			Approved: true,
		}
		GetBookingRepository().Create(b)
	}

	results, err := GetBookingRepository().GetBookingsDueForReminder(3)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 3, len(results))
}

func TestGetBookingsDueForReminderRespectsPreferences(t *testing.T) {
	ClearTestDB()
	for _, tc := range []struct {
		name       string
		preference string
		set        bool
		want       int
	}{
		{name: "unset"},
		{name: "disabled", preference: "0", set: true},
		{name: "empty", preference: "", set: true},
		{name: "noncanonical true", preference: "true", set: true},
		{name: "enabled", preference: "1", set: true, want: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ClearTestDB()
			org := CreateTestOrg("test.com")
			user := CreateTestUserInOrg(org)
			_, space := CreateTestLocationAndSpace(org)
			// New users default to opted in; also cover users without a saved preference.
			CheckTestIsNil(t, GetUserPreferencesRepository().DeleteAll(user.ID))
			CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceMailNotifications.Name, "1"))
			if tc.set {
				CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceMailReminder.Name, tc.preference))
			}

			enter := time.Now().UTC().Add(22 * time.Hour)
			b := &Booking{
				UserID:   user.ID,
				SpaceID:  space.ID,
				Enter:    enter,
				Leave:    enter.Add(time.Hour),
				Approved: true,
			}
			CheckTestIsNil(t, GetBookingRepository().Create(b))

			for i := 0; i < 2; i++ {
				results, err := GetBookingRepository().GetBookingsDueForReminder(25)
				CheckTestIsNil(t, err)
				CheckTestInt(t, tc.want, len(results))
				if tc.want > 0 {
					CheckTestString(t, b.ID, results[0].ID)
				}
			}
		})
	}
}

func TestGetBookingsDueForReminderFiltersPreferencesBeforeLimit(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	disabled := CreateTestUserInOrg(org)
	unset := CreateTestUserInOrg(org)
	enabled := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(disabled.ID, PreferenceMailReminder.Name, "0"))
	CheckTestIsNil(t, GetUserPreferencesRepository().DeleteAll(unset.ID))
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(enabled.ID, PreferenceMailReminder.Name, "1"))
	CheckTestIsNil(t, GetUserPreferencesRepository().Set(enabled.ID, PreferenceMailNotifications.Name, "0"))

	enter := time.Now().UTC().Add(22 * time.Hour)
	for i := 0; i < 25; i++ {
		user := disabled
		if i%2 == 1 {
			user = unset
		}
		b := &Booking{
			UserID:   user.ID,
			SpaceID:  space.ID,
			Enter:    enter,
			Leave:    enter.Add(time.Hour),
			Approved: true,
		}
		CheckTestIsNil(t, GetBookingRepository().Create(b))
	}
	b := &Booking{
		UserID:   enabled.ID,
		SpaceID:  space.ID,
		Enter:    enter.Add(time.Hour),
		Leave:    enter.Add(2 * time.Hour),
		Approved: true,
	}
	CheckTestIsNil(t, GetBookingRepository().Create(b))

	results, err := GetBookingRepository().GetBookingsDueForReminder(25)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(results))
	CheckTestString(t, b.ID, results[0].ID)
}

// Same scenario as TestBookingRepositoryCurrentWithLocationTimezone but the
// location has no tz set, so the org's default_timezone from settings is used.
func TestBookingRepositoryCurrentWithDefaultTimezone(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	GetSettingsRepository().Set(org.ID, SettingDefaultTimezone.Name, "Europe/Berlin")
	_, space := CreateTestLocationAndSpace(org)

	enter := time.Now().UTC().Add(30 * time.Minute)
	leave := time.Now().UTC().Add(4 * time.Hour)

	currentBooking := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: enter, Leave: leave}
	GetBookingRepository().Create(currentBooking)

	pastBooking := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: time.Now().UTC().Add(-5 * time.Hour), Leave: time.Now().UTC().Add(-3 * time.Hour)}
	GetBookingRepository().Create(pastBooking)

	currentBookings, err := GetBookingRepository().GetAllCurrentByOrg(org.ID, nil, "", "")
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(currentBookings))
	CheckTestString(t, currentBooking.ID, currentBookings[0].ID)

	now := DateRange{Enter: time.Now().UTC(), Leave: time.Now().UTC()}
	counts, err := GetBookingRepository().GetCountsSummary(org.ID, now, now, now)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, counts.Current)
}

// Verifies the combined counts query returns the same numbers the stats summary
// previously obtained from five separate queries (total / current / today /
// yesterday / this week), including the inclusive overlap semantics of the
// date-range filters.
func TestBookingRepositoryGetCountsSummary(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	location := &Location{OrganizationID: org.ID, Timezone: "UTC", Enabled: true}
	GetLocationRepository().Create(location)
	space := &Space{LocationID: location.ID, Enabled: true}
	GetSpaceRepository().Create(space)

	day := func(y int, m time.Month, d, h int) time.Time {
		return time.Date(y, m, d, h, 0, 0, 0, time.UTC)
	}
	book := func(enter, leave time.Time) *Booking {
		b := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: enter, Leave: leave}
		CheckTestIsNil(t, GetBookingRepository().Create(b))
		return b
	}

	today := DateRange{Enter: day(2030, 9, 1, 0), Leave: day(2030, 9, 1, 23)}
	yesterday := DateRange{Enter: day(2030, 8, 31, 0), Leave: day(2030, 8, 31, 23)}
	thisWeek := DateRange{Enter: day(2030, 8, 26, 0), Leave: day(2030, 9, 1, 23)}

	book(day(2030, 9, 1, 9), day(2030, 9, 1, 17))   // today + this week
	book(day(2030, 8, 31, 9), day(2030, 8, 31, 17)) // yesterday + this week
	book(day(2030, 8, 28, 9), day(2030, 8, 28, 17)) // this week only
	book(day(2030, 7, 1, 9), day(2030, 7, 1, 17))   // outside every window
	// Spans midnight into "today": must be counted by the inclusive overlap.
	book(day(2030, 8, 31, 22), day(2030, 9, 1, 2))
	// Currently running right now.
	book(time.Now().UTC().Add(-1*time.Hour), time.Now().UTC().Add(1*time.Hour))

	counts, err := GetBookingRepository().GetCountsSummary(org.ID, today, yesterday, thisWeek)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 6, counts.Total)
	CheckTestInt(t, 2, counts.Today)     // 09-01 booking + the one spanning midnight
	CheckTestInt(t, 2, counts.Yesterday) // 08-31 booking + the one spanning midnight
	CheckTestInt(t, 4, counts.ThisWeek)  // 09-01, 08-31, 08-28, midnight-spanning
	CheckTestInt(t, 1, counts.Current)
}

// Counts must be scoped to the requesting organization only.
func TestBookingRepositoryGetCountsSummaryOrgIsolation(t *testing.T) {
	ClearTestDB()
	orgA := CreateTestOrg("a.com")
	orgB := CreateTestOrg("b.com")
	userA := CreateTestUserInOrg(orgA)
	userB := CreateTestUserInOrg(orgB)
	_, spaceA := CreateTestLocationAndSpace(orgA)
	_, spaceB := CreateTestLocationAndSpace(orgB)

	enter := time.Date(2030, 9, 1, 9, 0, 0, 0, time.UTC)
	leave := time.Date(2030, 9, 1, 17, 0, 0, 0, time.UTC)
	GetBookingRepository().Create(&Booking{UserID: userA.ID, SpaceID: spaceA.ID, Enter: enter, Leave: leave})
	GetBookingRepository().Create(&Booking{UserID: userB.ID, SpaceID: spaceB.ID, Enter: enter, Leave: leave})
	GetBookingRepository().Create(&Booking{UserID: userB.ID, SpaceID: spaceB.ID, Enter: enter, Leave: leave})

	today := DateRange{Enter: time.Date(2030, 9, 1, 0, 0, 0, 0, time.UTC), Leave: time.Date(2030, 9, 1, 23, 0, 0, 0, time.UTC)}
	counts, err := GetBookingRepository().GetCountsSummary(orgA.ID, today, today, today)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, counts.Total)
	CheckTestInt(t, 1, counts.Today)
}

// Verifies the multi-window load query returns, for each window, exactly what a
// single-window computation returns — the space count is now fetched once and
// shared across all windows, so a mix-up between windows would show up here.
func TestBookingRepositoryGetLoadMulti(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	// Use the raw window duration as the utilization baseline so the expected
	// percentages do not depend on the default target-utilization setting.
	GetSettingsRepository().Set(org.ID, SettingTargetUtilizationHoursPerWeek.Name, "0")
	user := CreateTestUserInOrg(org)

	location := &Location{OrganizationID: org.ID, Timezone: "UTC", Enabled: true}
	GetLocationRepository().Create(location)
	space1 := &Space{LocationID: location.ID, Enabled: true}
	GetSpaceRepository().Create(space1)
	space2 := &Space{LocationID: location.ID, Enabled: true}
	GetSpaceRepository().Create(space2)

	// Window A: one full day, 2 spaces => 2 * 1440 = 2880 available minutes.
	// A single 12h booking uses 720 minutes => 25%.
	winA := DateRange{
		Enter: time.Date(2030, 9, 2, 0, 0, 0, 0, time.UTC),
		Leave: time.Date(2030, 9, 3, 0, 0, 0, 0, time.UTC),
	}
	GetBookingRepository().Create(&Booking{UserID: user.ID, SpaceID: space1.ID,
		Enter: time.Date(2030, 9, 2, 6, 0, 0, 0, time.UTC),
		Leave: time.Date(2030, 9, 2, 18, 0, 0, 0, time.UTC)})

	// Window B: a different day with no bookings at all => 0%.
	winB := DateRange{
		Enter: time.Date(2030, 9, 10, 0, 0, 0, 0, time.UTC),
		Leave: time.Date(2030, 9, 11, 0, 0, 0, 0, time.UTC),
	}

	// Window C: one day, both spaces booked for the full day => 100%.
	winC := DateRange{
		Enter: time.Date(2030, 9, 20, 0, 0, 0, 0, time.UTC),
		Leave: time.Date(2030, 9, 21, 0, 0, 0, 0, time.UTC),
	}
	for _, s := range []*Space{space1, space2} {
		GetBookingRepository().Create(&Booking{UserID: user.ID, SpaceID: s.ID,
			Enter: time.Date(2030, 9, 20, 0, 0, 0, 0, time.UTC),
			Leave: time.Date(2030, 9, 21, 0, 0, 0, 0, time.UTC)})
	}

	ranges := []DateRange{winA, winB, winC}
	loads, err := GetBookingRepository().GetLoadMulti(org.ID, ranges, nil)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 3, len(loads))
	CheckTestInt(t, 25, loads[0])
	CheckTestInt(t, 0, loads[1])
	CheckTestInt(t, 100, loads[2])
}

// Bookings are clamped to the requested window, so a booking reaching beyond the
// window only contributes the overlapping minutes.
func TestBookingRepositoryGetLoadMultiClampsToWindow(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	// Use the raw window duration as the utilization baseline so the expected
	// percentages do not depend on the default target-utilization setting.
	GetSettingsRepository().Set(org.ID, SettingTargetUtilizationHoursPerWeek.Name, "0")
	user := CreateTestUserInOrg(org)

	location := &Location{OrganizationID: org.ID, Timezone: "UTC", Enabled: true}
	GetLocationRepository().Create(location)
	space := &Space{LocationID: location.ID, Enabled: true}
	GetSpaceRepository().Create(space)

	// Booking covers two full days, the window only the second one.
	GetBookingRepository().Create(&Booking{UserID: user.ID, SpaceID: space.ID,
		Enter: time.Date(2030, 9, 1, 0, 0, 0, 0, time.UTC),
		Leave: time.Date(2030, 9, 3, 0, 0, 0, 0, time.UTC)})

	win := DateRange{
		Enter: time.Date(2030, 9, 2, 0, 0, 0, 0, time.UTC),
		Leave: time.Date(2030, 9, 3, 0, 0, 0, 0, time.UTC),
	}
	loads, err := GetBookingRepository().GetLoadMulti(org.ID, []DateRange{win}, nil)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 100, loads[0])
}

// A location filter must restrict both the booked minutes and the space count.
func TestBookingRepositoryGetLoadMultiByLocation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	// Use the raw window duration as the utilization baseline so the expected
	// percentages do not depend on the default target-utilization setting.
	GetSettingsRepository().Set(org.ID, SettingTargetUtilizationHoursPerWeek.Name, "0")
	user := CreateTestUserInOrg(org)

	locA := &Location{OrganizationID: org.ID, Timezone: "UTC", Enabled: true}
	GetLocationRepository().Create(locA)
	spaceA := &Space{LocationID: locA.ID, Enabled: true}
	GetSpaceRepository().Create(spaceA)

	locB := &Location{OrganizationID: org.ID, Timezone: "UTC", Enabled: true}
	GetLocationRepository().Create(locB)
	spaceB := &Space{LocationID: locB.ID, Enabled: true}
	GetSpaceRepository().Create(spaceB)

	// Only location A is booked, for the full window.
	GetBookingRepository().Create(&Booking{UserID: user.ID, SpaceID: spaceA.ID,
		Enter: time.Date(2030, 9, 2, 0, 0, 0, 0, time.UTC),
		Leave: time.Date(2030, 9, 3, 0, 0, 0, 0, time.UTC)})

	win := DateRange{
		Enter: time.Date(2030, 9, 2, 0, 0, 0, 0, time.UTC),
		Leave: time.Date(2030, 9, 3, 0, 0, 0, 0, time.UTC),
	}

	loadsA, err := GetBookingRepository().GetLoadMulti(org.ID, []DateRange{win}, locA)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 100, loadsA[0])

	loadsB, err := GetBookingRepository().GetLoadMulti(org.ID, []DateRange{win}, locB)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, loadsB[0])

	// Org-wide: 1440 booked of 2 spaces * 1440 => 50%.
	loadsAll, err := GetBookingRepository().GetLoadMulti(org.ID, []DateRange{win}, nil)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 50, loadsAll[0])
}

// When a target utilization is configured, the baseline is that target rather
// than the raw window duration. This pins the arithmetic that was extracted
// into the shared calcLoad helper.
func TestBookingRepositoryGetLoadMultiWithTargetUtilization(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	// 35h/week over a 1-day window with 1 space => floor(1 * 35/7 * 1) * 60 = 300 minutes.
	GetSettingsRepository().Set(org.ID, SettingTargetUtilizationHoursPerWeek.Name, "35")

	location := &Location{OrganizationID: org.ID, Timezone: "UTC", Enabled: true}
	GetLocationRepository().Create(location)
	space := &Space{LocationID: location.ID, Enabled: true}
	GetSpaceRepository().Create(space)

	// A 150 minute booking of the 300 minute baseline => 50%.
	GetBookingRepository().Create(&Booking{UserID: user.ID, SpaceID: space.ID,
		Enter: time.Date(2030, 9, 2, 9, 0, 0, 0, time.UTC),
		Leave: time.Date(2030, 9, 2, 11, 30, 0, 0, time.UTC)})

	win := DateRange{
		Enter: time.Date(2030, 9, 2, 0, 0, 0, 0, time.UTC),
		Leave: time.Date(2030, 9, 3, 0, 0, 0, 0, time.UTC),
	}
	loads, err := GetBookingRepository().GetLoadMulti(org.ID, []DateRange{win}, nil)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 50, loads[0])
}

func TestBookingRepositoryUpdateRefreshesLocation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space1 := CreateTestLocationAndSpace(org)
	location2, space2 := CreateTestLocationAndSpace(org)
	booking := CreateTestBooking9To5(user, space1, 1)

	booking.SpaceID = space2.ID
	if err := GetBookingRepository().Update(booking); err != nil {
		t.Fatal(err)
	}
	var locationID, organizationID string
	if err := GetDatabase().DB().QueryRow("SELECT location_id, organization_id FROM bookings WHERE id = $1", booking.ID).Scan(&locationID, &organizationID); err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, location2.ID, locationID)
	CheckTestString(t, org.ID, organizationID)
}

func TestBookingRepositoryGetBookingsRequiringApprovalInOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space1 := CreateTestLocationAndSpace(org)
	_, space2 := CreateTestLocationAndSpace(org)
	booking1 := CreateTestBooking9To5(user, space1, 1)
	CreateTestBooking9To5(user, space2, 2)
	approved := CreateTestBooking9To5(user, space1, 3)
	approved.Approved = true
	GetBookingRepository().Update(approved)
	CreateTestBooking9To5(user, space1, -2)

	otherOrg := CreateTestOrg("other.com")
	_, otherSpace := CreateTestLocationAndSpace(otherOrg)
	CreateTestBooking9To5(CreateTestUserInOrg(otherOrg), otherSpace, 1)

	bookings, err := GetBookingRepository().GetBookingsRequiringApprovalInOrg(org.ID)
	if err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	CheckTestInt(t, 2, len(bookings))
	CheckTestString(t, booking1.ID, bookings[0].ID)
	count, err := GetBookingRepository().GetBookingsCountRequiringApprovalInOrg(org.ID)
	if err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	CheckTestInt(t, 2, count)
}

func TestBookingRepositoryUpdateCalDavID(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	b := CreateTestBooking9To5(user, space, 1)

	// Persist a later change, then write the CalDAV ID from a stale snapshot
	stale := *b
	b.Approved = false
	b.Subject = "Changed"
	GetBookingRepository().Update(b)
	CheckTestIsNil(t, GetBookingRepository().UpdateCalDavID(stale.ID, "caldav-1"))

	res, err := GetBookingRepository().GetOne(b.ID)
	CheckTestIsNil(t, err)
	CheckTestString(t, "caldav-1", res.CalDavID)
	CheckTestString(t, "Changed", res.Subject)
	CheckTestBool(t, false, res.Approved)
}

func TestBookingRepositoryUpdateKeepsCalDavID(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	b := CreateTestBooking9To5(user, space, 1)

	// Take a snapshot, then let a side effect save the CalDAV ID afterwards
	stale, err := GetBookingRepository().GetOne(b.ID)
	CheckTestIsNil(t, err)
	CheckTestIsNil(t, GetBookingRepository().UpdateCalDavID(b.ID, "caldav-1"))

	// An ordinary update from the stale snapshot must not erase the ID
	stale.Subject = "Changed"
	CheckTestIsNil(t, GetBookingRepository().Update(&stale.Booking))

	res, err := GetBookingRepository().GetOne(b.ID)
	CheckTestIsNil(t, err)
	CheckTestString(t, "caldav-1", res.CalDavID)
	CheckTestString(t, "Changed", res.Subject)
}

func TestBookingRepositoryUpdateCalDavIDDeletedBooking(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	b := CreateTestBooking9To5(user, space, 1)
	details, _ := GetBookingRepository().GetOne(b.ID)
	GetBookingRepository().Delete(details)

	CheckTestIsNil(t, GetBookingRepository().UpdateCalDavID(b.ID, "caldav-1"))
	_, err := GetBookingRepository().GetOne(b.ID)
	CheckTestBool(t, true, err != nil)
}

// TestBookingRepositoryVisibleToUserFilter verifies that the SQL location
// visibility filter (locationVisibleToUserSQL) excludes bookings in
// locations hidden from the viewing user by the hide_disallowed_locations
// setting, mirroring LocationService.IsLocationVisibleForUser in booking
// context.
func TestBookingRepositoryVisibleToUserFilter(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	viewer := CreateTestUserInOrg(org)
	booker := CreateTestUserInOrg(org)
	member := CreateTestUserInOrg(org)
	group := CreateTestGroup(org, member)

	// A location restricted to a group the viewer is not a member of.
	hiddenLocation := &Location{OrganizationID: org.ID, Name: "Hidden", Enabled: true}
	if err := GetLocationRepository().Create(hiddenLocation); err != nil {
		t.Fatal(err)
	}
	hiddenSpace := &Space{LocationID: hiddenLocation.ID, Enabled: true}
	if err := GetSpaceRepository().Create(hiddenSpace); err != nil {
		t.Fatal(err)
	}
	if err := GetLocationRepository().ReplaceAllowedBookers(hiddenLocation, []string{group.ID}); err != nil {
		t.Fatal(err)
	}
	// An unrestricted location.
	openLocation, openSpace := CreateTestLocationAndSpace(org)

	hiddenBooking := CreateTestApprovedBooking9To5(booker, hiddenSpace, 1)
	openBooking := CreateTestApprovedBooking9To5(booker, openSpace, 2)
	// A booker with only a booking in the hidden location.
	hiddenOnlyBooker := CreateTestUserInOrg(org)
	CreateTestApprovedBooking9To5(hiddenOnlyBooker, hiddenSpace, 1)

	// Setting missing (defaults to off): everything is visible.
	list, err := GetBookingRepository().GetAllByUserVisibleTo(viewer.ID, booker.ID, time.Now())
	CheckTestIsNil(t, err)
	CheckTestInt(t, 2, len(list))

	// Setting on: the restricted location is hidden from the viewer...
	GetSettingsRepository().Set(org.ID, SettingHideDisallowedLocations.Name, "1")
	list, err = GetBookingRepository().GetAllByUserVisibleTo(viewer.ID, booker.ID, time.Now())
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(list))
	CheckTestString(t, openBooking.ID, list[0].ID)

	// ...but visible to a member of the allowed booker group.
	list, err = GetBookingRepository().GetAllByUserVisibleTo(member.ID, booker.ID, time.Now())
	CheckTestIsNil(t, err)
	CheckTestInt(t, 2, len(list))

	// The first upcoming booking skips the earlier hidden one.
	first, err := GetBookingRepository().GetFirstUpcomingOrCurrentBookingByUserID(booker.ID, viewer.ID)
	CheckTestIsNil(t, err)
	if first == nil {
		t.Fatalf("expected the first visible booking")
	}
	CheckTestString(t, openBooking.ID, first.ID)
	CheckTestString(t, openLocation.ID, first.Space.LocationID)

	// A booker with only a hidden booking yields nil.
	first, err = GetBookingRepository().GetFirstUpcomingOrCurrentBookingByUserID(hiddenOnlyBooker.ID, viewer.ID)
	CheckTestIsNil(t, err)
	CheckTestIsNil(t, first)

	// Setting off again: the hidden booking is the first one again.
	GetSettingsRepository().Set(org.ID, SettingHideDisallowedLocations.Name, "0")
	first, err = GetBookingRepository().GetFirstUpcomingOrCurrentBookingByUserID(booker.ID, viewer.ID)
	CheckTestIsNil(t, err)
	if first == nil {
		t.Fatalf("expected a first booking with the setting off")
	}
	CheckTestString(t, hiddenBooking.ID, first.ID)
}

// TestBookingRepositoryVisibleToUserApprovedOnly verifies that bookings
// pending approval are not returned for other users.
func TestBookingRepositoryVisibleToUserApprovedOnly(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	viewer := CreateTestUserInOrg(org)
	booker := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	CreateTestBooking9To5(booker, space, 1)

	list, err := GetBookingRepository().GetAllByUserVisibleTo(viewer.ID, booker.ID, time.Now())
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, len(list))
	first, err := GetBookingRepository().GetFirstUpcomingOrCurrentBookingByUserID(booker.ID, viewer.ID)
	CheckTestIsNil(t, err)
	CheckTestIsNil(t, first)

	approved := CreateTestApprovedBooking9To5(booker, space, 2)
	list, err = GetBookingRepository().GetAllByUserVisibleTo(viewer.ID, booker.ID, time.Now())
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(list))
	CheckTestString(t, approved.ID, list[0].ID)
	first, err = GetBookingRepository().GetFirstUpcomingOrCurrentBookingByUserID(booker.ID, viewer.ID)
	CheckTestIsNil(t, err)
	if first == nil {
		t.Fatalf("expected the approved booking")
	}
	CheckTestString(t, approved.ID, first.ID)
}
