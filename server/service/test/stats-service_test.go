package test

import (
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func createStatsTestBookings(t *testing.T, user *User, space *Space, start time.Time, num int) {
	for i := 0; i < num; i++ {
		enter := start.AddDate(0, 0, i).Add(9 * time.Hour)
		b := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: enter, Leave: enter.Add(8 * time.Hour)}
		if err := GetBookingRepository().Create(b); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStatsServiceBookingsPerWeekDistribution(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	_, space := CreateTestLocationAndSpace(org)
	start := time.Date(2030, 1, 7, 0, 0, 0, 0, time.UTC)

	createStatsTestBookings(t, CreateTestUserInOrg(org), space, start, 1)  // 0.5 per week
	createStatsTestBookings(t, CreateTestUserInOrg(org), space, start, 2)  // 1.0 per week
	createStatsTestBookings(t, CreateTestUserInOrg(org), space, start, 3)  // 1.5 per week
	createStatsTestBookings(t, CreateTestUserInOrg(org), space, start, 12) // 6.0 per week
	CreateTestUserInOrg(org)                                               // no bookings
	// Outside of the window, must be ignored
	createStatsTestBookings(t, CreateTestUserInOrg(org), space, start.AddDate(0, 1, 0), 5)

	enter := start
	leave := time.Date(2030, 1, 20, 23, 59, 59, 0, time.UTC)
	res, err := GetStatsService().GetBookingsPerWeekDistribution(admin, org.ID, nil, &enter, &leave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 6, len(res))
	expected := []int{1, 2, 0, 0, 0, 1}
	for i, users := range expected {
		CheckTestInt(t, users, res[i].Users)
	}
	CheckTestInt(t, 0, res[0].Min)
	CheckTestInt(t, 1, *res[0].Max)
	CheckTestInt(t, 5, res[5].Min)
	CheckTestBool(t, true, res[5].Max == nil)
}

func TestStatsServiceBookingsPerWeekDistributionAllTime(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	_, space := CreateTestLocationAndSpace(org)
	start := time.Date(2030, 1, 7, 0, 0, 0, 0, time.UTC)

	// Spans 4 weeks (28 days) in total
	createStatsTestBookings(t, CreateTestUserInOrg(org), space, start, 28) // 7 per week
	createStatsTestBookings(t, CreateTestUserInOrg(org), space, start, 8)  // 2 per week

	res, err := GetStatsService().GetBookingsPerWeekDistribution(admin, org.ID, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	expected := []int{0, 0, 1, 0, 0, 1}
	for i, users := range expected {
		CheckTestInt(t, users, res[i].Users)
	}
}

func TestStatsServiceBookingsPerWeekDistributionLocationFilter(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	location1, space1 := CreateTestLocationAndSpace(org)
	_, space2 := CreateTestLocationAndSpace(org)
	start := time.Date(2030, 1, 7, 0, 0, 0, 0, time.UTC)
	createStatsTestBookings(t, CreateTestUserInOrg(org), space1, start, 1)
	createStatsTestBookings(t, CreateTestUserInOrg(org), space2, start, 1)

	res, err := GetStatsService().GetBookingsPerWeekDistribution(admin, org.ID, location1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	// One booking within one week = 1.0 per week
	CheckTestInt(t, 0, res[0].Users)
	CheckTestInt(t, 1, res[1].Users)
	CheckTestInt(t, 0, res[2].Users)
}

func TestStatsServiceBookingsPerWeekDistributionIgnoresPublicBookings(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	_, space := CreateTestLocationAndSpace(org)
	start := time.Date(2030, 1, 7, 0, 0, 0, 0, time.UTC)
	createStatsTestBookings(t, CreateTestUserInOrg(org), space, start, 2) // 1.0 per week

	// Public bookings have no user_id and must not be counted as a user
	publicBooking := &PublicBooking{Name: "Jane Doe", Email: "jane.doe@test.com", Language: "en"}
	if err := GetPublicBookingRepository().Create(publicBooking); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		enter := start.AddDate(0, 0, i).Add(9 * time.Hour)
		b := &Booking{SpaceID: space.ID, Enter: enter, Leave: enter.Add(8 * time.Hour), Approved: true, PublicID: NullUUID(publicBooking.ID)}
		if err := GetBookingRepository().Create(b); err != nil {
			t.Fatal(err)
		}
	}

	enter := start
	leave := time.Date(2030, 1, 20, 23, 59, 59, 0, time.UTC)
	res, err := GetStatsService().GetBookingsPerWeekDistribution(admin, org.ID, nil, &enter, &leave)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, bucket := range res {
		total += bucket.Users
	}
	CheckTestInt(t, 1, total)
	CheckTestInt(t, 1, res[1].Users)
}

func TestStatsServiceBookingsPerWeekDistributionForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	org2 := CreateTestOrg("test2.com")
	user := CreateTestUserInOrg(org)
	admin2 := CreateTestUserOrgAdmin(org2)
	location, _ := CreateTestLocationAndSpace(org)

	_, err := GetStatsService().GetBookingsPerWeekDistribution(user, org.ID, nil, nil, nil)
	CheckTestBool(t, true, err == ErrStatsForbidden)
	_, err = GetStatsService().GetBookingsPerWeekDistribution(admin2, org.ID, nil, nil, nil)
	CheckTestBool(t, true, err == ErrStatsForbidden)
	_, err = GetStatsService().GetBookingsPerWeekDistribution(admin2, org2.ID, location, nil, nil)
	CheckTestBool(t, true, err == ErrStatsForbidden)
}

func TestStatsServiceBookingsPerWeekBucketIndex(t *testing.T) {
	CheckTestInt(t, 0, BookingsPerWeekBucketIndex(0.5))
	CheckTestInt(t, 0, BookingsPerWeekBucketIndex(0.99))
	CheckTestInt(t, 1, BookingsPerWeekBucketIndex(1))
	CheckTestInt(t, 1, BookingsPerWeekBucketIndex(1.99))
	CheckTestInt(t, 2, BookingsPerWeekBucketIndex(2))
	CheckTestInt(t, 2, BookingsPerWeekBucketIndex(14.0/7.0))
	CheckTestInt(t, 2, BookingsPerWeekBucketIndex(0.1*3*10/1.5)) // float artefact for 2
	CheckTestInt(t, 4, BookingsPerWeekBucketIndex(4.99))
	CheckTestInt(t, 5, BookingsPerWeekBucketIndex(5))
	CheckTestInt(t, 5, BookingsPerWeekBucketIndex(7))
}

func createStatsTestBookingWithDuration(t *testing.T, user *User, space *Space, enter time.Time, duration time.Duration) {
	b := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: enter, Leave: enter.Add(duration)}
	if err := GetBookingRepository().Create(b); err != nil {
		t.Fatal(err)
	}
}

func TestStatsServiceBookingDurationDistribution(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)
	location1, space1 := CreateTestLocationAndSpace(org)
	_, space2 := CreateTestLocationAndSpace(org)
	start := time.Date(2030, 1, 7, 9, 0, 0, 0, time.UTC)

	durations := []time.Duration{
		2 * time.Hour,              // < 4
		4 * time.Hour,              // 4 to < 8
		8*time.Hour - time.Minute,  // 4 to < 8
		8 * time.Hour,              // 8 to < 12
		12 * time.Hour,             // 12 to < 24
		24*time.Hour - time.Second, // 12 to < 24
		24 * time.Hour,             // >= 24
		72 * time.Hour,             // >= 24
	}
	for i, d := range durations {
		createStatsTestBookingWithDuration(t, user, space1, start.AddDate(0, 0, i), d)
	}
	// Other location
	createStatsTestBookingWithDuration(t, user, space2, start, 2*time.Hour)
	// Outside of the window
	createStatsTestBookingWithDuration(t, user, space1, start.AddDate(0, 2, 0), 2*time.Hour)
	// Other organization
	org2 := CreateTestOrg("test2.com")
	_, space3 := CreateTestLocationAndSpace(org2)
	createStatsTestBookingWithDuration(t, CreateTestUserInOrg(org2), space3, start, 2*time.Hour)

	enter := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	leave := time.Date(2030, 1, 31, 23, 59, 59, 0, time.UTC)
	res, err := GetStatsService().GetBookingDurationDistribution(admin, org.ID, location1, &enter, &leave)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 5, len(res))
	expected := []int{1, 2, 1, 2, 2}
	for i, bookings := range expected {
		CheckTestInt(t, bookings, res[i].Bookings)
	}
	CheckTestInt(t, 0, res[0].Min)
	CheckTestInt(t, 4, *res[0].Max)
	CheckTestInt(t, 12, res[3].Min)
	CheckTestInt(t, 24, *res[3].Max)
	CheckTestInt(t, 24, res[4].Min)
	CheckTestBool(t, true, res[4].Max == nil)

	// Without filters: all bookings of the organization
	res, err = GetStatsService().GetBookingDurationDistribution(admin, org.ID, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	expected = []int{3, 2, 1, 2, 2}
	for i, bookings := range expected {
		CheckTestInt(t, bookings, res[i].Bookings)
	}
}

func TestStatsServiceBookingDurationDistributionForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	org2 := CreateTestOrg("test2.com")
	user := CreateTestUserInOrg(org)
	admin2 := CreateTestUserOrgAdmin(org2)
	location, _ := CreateTestLocationAndSpace(org)

	_, err := GetStatsService().GetBookingDurationDistribution(user, org.ID, nil, nil, nil)
	CheckTestBool(t, true, err == ErrStatsForbidden)
	_, err = GetStatsService().GetBookingDurationDistribution(admin2, org.ID, nil, nil, nil)
	CheckTestBool(t, true, err == ErrStatsForbidden)
	_, err = GetStatsService().GetBookingDurationDistribution(admin2, org2.ID, location, nil, nil)
	CheckTestBool(t, true, err == ErrStatsForbidden)
}
