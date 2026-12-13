package test

import (
	"encoding/json"
	"net/http"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestStatsGet(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	req := NewHTTPRequest("GET", "/stats/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetStatsResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if resBody == nil {
		t.Fatal("Expected stats response body")
	}
	// All counts should be >= 0
	if resBody.NumUsers < 0 {
		t.Fatal("Expected numUsers >= 0")
	}
	if resBody.NumBookings < 0 {
		t.Fatal("Expected numBookings >= 0")
	}
	if resBody.NumLocations < 0 {
		t.Fatal("Expected numLocations >= 0")
	}
	if resBody.NumSpaces < 0 {
		t.Fatal("Expected numSpaces >= 0")
	}
}

func TestStatsForbiddenForUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	req := NewHTTPRequest("GET", "/stats/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestWeekdayStatsInvalidLocationID(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	req := NewHTTPRequest("GET", "/stats/weekday?location=not-a-uuid", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestLoadStatsInvalidLocationID(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	req := NewHTTPRequest("GET", "/stats/load?location=not-a-uuid", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestStatsWithData(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test Location",
		MaxConcurrentBookings: 10,
		OrganizationID:        org.ID,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Space 1", LocationID: l.ID}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Space 2", LocationID: l.ID}
	GetSpaceRepository().Create(s2)

	// Create bookings for users
	CreateTestBooking9To5(user1, s1, 5)
	CreateTestBooking9To5(user2, s2, 5)

	loginResponse := LoginTestUser(admin.ID)
	req := NewHTTPRequest("GET", "/stats/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetStatsResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if resBody == nil {
		t.Fatal("Expected stats response body")
	}
	// Should have 2 locations
	if resBody.NumLocations < 1 {
		t.Fatalf("Expected at least 1 location, got %d", resBody.NumLocations)
	}
	// Should have 2 spaces
	if resBody.NumSpaces < 2 {
		t.Fatalf("Expected at least 2 spaces, got %d", resBody.NumSpaces)
	}
}

func TestBookingsPerWeekStats(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user1 := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	CreateTestBooking9To5(user1, space, 1)

	loginResponse := LoginTestUser(admin.ID)
	req := NewHTTPRequest("GET", "/stats/bookings-per-week?period=lastWeek", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetBookingsPerWeekResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if resBody == nil {
		t.Fatal("Expected response body")
	}
	CheckTestInt(t, 6, len(resBody.Buckets))
	total := 0
	for _, b := range resBody.Buckets {
		total += b.Users
	}
	CheckTestInt(t, 0, total) // booking is tomorrow, so not in last week

	req = NewHTTPRequest("GET", "/stats/bookings-per-week", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	json.Unmarshal(res.Body.Bytes(), &resBody)
	// One booking within one week = 1.0 per week, so the "1 to < 2" bucket
	CheckTestInt(t, 0, resBody.Buckets[0].Users)
	CheckTestInt(t, 1, resBody.Buckets[1].Users)
	CheckTestInt(t, 1, *resBody.Buckets[0].Max)
	CheckTestBool(t, true, resBody.Buckets[5].Max == nil)
}

func TestBookingsPerWeekStatsInvalidParams(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	req := NewHTTPRequest("GET", "/stats/bookings-per-week?location=not-a-uuid", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	req = NewHTTPRequest("GET", "/stats/bookings-per-week?period=foo", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsPerWeekStatsForeignOrgLocation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	org2 := CreateTestOrg("test2.com")
	admin := CreateTestUserOrgAdmin(org)
	location2, _ := CreateTestLocationAndSpace(org2)
	loginResponse := LoginTestUser(admin.ID)

	req := NewHTTPRequest("GET", "/stats/bookings-per-week?location="+location2.ID, loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsPerWeekStatsForbiddenForUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	req := NewHTTPRequest("GET", "/stats/bookings-per-week", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingDurationStats(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user1 := CreateTestUserInOrg(org)
	location, space := CreateTestLocationAndSpace(org)
	CreateTestBooking9To5(user1, space, 1)

	loginResponse := LoginTestUser(admin.ID)
	req := NewHTTPRequest("GET", "/stats/booking-duration?location="+location.ID, loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetBookingDurationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if resBody == nil {
		t.Fatal("Expected response body")
	}
	CheckTestInt(t, 5, len(resBody.Buckets))
	// 9 to 5 = 8 hours, so the "8 to < 12" bucket
	CheckTestInt(t, 1, resBody.Buckets[2].Bookings)
	CheckTestInt(t, 8, resBody.Buckets[2].Min)
	CheckTestInt(t, 12, *resBody.Buckets[2].Max)
	CheckTestBool(t, true, resBody.Buckets[4].Max == nil)

	// Booking is tomorrow, so not in last week
	req = NewHTTPRequest("GET", "/stats/booking-duration?period=lastWeek", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 0, resBody.Buckets[2].Bookings)
}

func TestBookingDurationStatsInvalidParams(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	org2 := CreateTestOrg("test2.com")
	admin := CreateTestUserOrgAdmin(org)
	location2, _ := CreateTestLocationAndSpace(org2)
	loginResponse := LoginTestUser(admin.ID)

	for _, query := range []string{"location=not-a-uuid", "period=foo", "location=" + location2.ID} {
		req := NewHTTPRequest("GET", "/stats/booking-duration?"+query, loginResponse.UserID, nil)
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}
}

func TestBookingDurationStatsForbiddenForUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	req := NewHTTPRequest("GET", "/stats/booking-duration", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}
