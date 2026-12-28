package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	"github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

func TestBookingsEmptyResult(t *testing.T) {
	ClearTestDB()
	loginResponse := CreateLoginTestUser()

	req := NewHTTPRequest("GET", "/booking/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []string
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 0 {
		t.Fatalf("Expected empty array")
	}
}

func TestBookingsCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	adminUser := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(adminUser.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// 1. Create
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"subject\": \"Test Event\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// 2. Read
	req = NewHTTPRequest("GET", "/booking/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "2030-09-01T08:30:00+02:00", resBody.Enter.Format(JsDateTimeFormatWithTimezone))
	CheckTestString(t, "2030-09-01T17:00:00+02:00", resBody.Leave.Format(JsDateTimeFormatWithTimezone))
	CheckTestString(t, spaceID, resBody.Space.ID)
	CheckTestString(t, "H234", resBody.Space.Name)
	CheckTestString(t, locationID, resBody.Space.Location.ID)
	CheckTestString(t, "Location 1", resBody.Space.Location.Name)
	CheckTestString(t, "Test Event", resBody.Subject)

	// 3. Update by admin
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:45:00Z\", \"leave\": \"2030-09-01T18:15:00Z\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, adminUser.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/booking/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "2030-09-01T08:45:00+02:00", resBody2.Enter.Format(JsDateTimeFormatWithTimezone))
	CheckTestString(t, "2030-09-01T18:15:00+02:00", resBody2.Leave.Format(JsDateTimeFormatWithTimezone))
	CheckTestString(t, spaceID, resBody2.Space.ID)
	CheckTestString(t, "H234", resBody2.Space.Name)
	CheckTestString(t, locationID, resBody2.Space.Location.ID)
	CheckTestString(t, "Location 1", resBody2.Space.Location.Name)

	// 3. Update by Non-admin
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T09:00:00Z\", \"leave\": \"2030-09-01T18:15:00Z\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, user.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// 4. Delete
	req = NewHTTPRequest("DELETE", "/booking/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/booking/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestCannotCreateBookingInDisabledLocation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)
	location, space := CreateTestLocationAndSpace(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// disable location
	location.Enabled = false
	GetLocationRepository().Update(location)

	// try to create booking in disabled location
	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"subject\": \"Test Event\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestCannotCreateBookingInDisabledSpace(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)
	_, space := CreateTestLocationAndSpace(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// disable space
	space.Enabled = false
	GetSpaceRepository().Update(space)

	// try to create booking in disabled location
	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"subject\": \"Test Event\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsBookableDaysRestriction(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)
	location, space := CreateTestLocationAndSpace(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// restrict to Monday - Friday
	location.BookableDays = "1,2,3,4,5"
	GetLocationRepository().Update(location)

	// 2030-09-01 is a Sunday -> not bookable
	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"subject\": \"Test Event\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingInvalidWeekday), res.Header().Get("X-Error-Code"))

	// 2030-09-02 is a Monday -> bookable
	payload = "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-02T08:30:00Z\", \"leave\": \"2030-09-02T17:00:00Z\", \"subject\": \"Test Event\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingsBookableDaysRestrictionMultiDay(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)
	location, space := CreateTestLocationAndSpace(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "48")

	// restrict to Monday only
	location.BookableDays = "1"
	GetLocationRepository().Update(location)

	// 2030-09-02 (Monday) 16:00 -> 2030-09-03 (Tuesday) 10:00
	// spans two calendar days, and Tuesday is not bookable -> must be rejected
	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-02T16:00:00Z\", \"leave\": \"2030-09-03T10:00:00Z\", \"subject\": \"Test Event\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingInvalidWeekday), res.Header().Get("X-Error-Code"))
}

func TestBookingsBookableDaysRestrictionLeaveAtMidnight(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)
	location, space := CreateTestLocationAndSpace(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "24")

	// restrict to Monday only
	location.BookableDays = "1"
	GetLocationRepository().Update(location)

	// 2030-09-02 (Monday) 00:00 -> 2030-09-03 (Tuesday) 00:00
	// leave is exclusive midnight, so the booking spans only Monday and must be accepted
	// even though Tuesday itself is not bookable
	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-02T00:00:00Z\", \"leave\": \"2030-09-03T00:00:00Z\", \"subject\": \"Test Event\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingsLocationBlocked(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)
	location, space := CreateTestLocationAndSpace(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	blockedFrom := time.Date(2030, 9, 2, 0, 0, 0, 0, time.UTC)
	location.BlockedFrom = &blockedFrom
	GetLocationRepository().Update(location)

	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-03T08:30:00Z\", \"leave\": \"2030-09-03T17:00:00Z\", \"subject\": \"Test Event\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingLocationBlocked), res.Header().Get("X-Error-Code"))

	payload = "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"subject\": \"Test Event\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingsSpaceBlocked(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)
	location, space := CreateTestLocationAndSpace(org)
	space2 := &Space{LocationID: location.ID, Name: "Space 2", Enabled: true}
	GetSpaceRepository().Create(space2)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	blockedFrom := time.Date(2030, 9, 2, 0, 0, 0, 0, time.UTC)
	blockedUntil := time.Date(2030, 9, 4, 0, 0, 0, 0, time.UTC)
	space.BlockedFrom = &blockedFrom
	space.BlockedUntil = &blockedUntil
	GetSpaceRepository().Update(space)

	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-03T08:30:00Z\", \"leave\": \"2030-09-03T17:00:00Z\", \"subject\": \"Test Event\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingSpaceBlocked), res.Header().Get("X-Error-Code"))

	// Other spaces in the same location are not affected
	payload = "{\"spaceId\": \"" + space2.ID + "\", \"enter\": \"2030-09-03T08:30:00Z\", \"leave\": \"2030-09-03T17:00:00Z\", \"subject\": \"Test Event\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	bookingID := res.Header().Get("X-Object-Id")

	payload = "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-05T08:30:00Z\", \"leave\": \"2030-09-05T17:00:00Z\", \"subject\": \"Test Event\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Moving an existing booking onto the blocked space is rejected
	payload = "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-03T08:30:00Z\", \"leave\": \"2030-09-03T17:00:00Z\", \"subject\": \"Test Event\"}"
	req = NewHTTPRequest("PUT", "/booking/"+bookingID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingSpaceBlocked), res.Header().Get("X-Error-Code"))
}

func TestBookingsSubjectRequired(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	adminUser := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(adminUser.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")

	location := &Location{
		Name:           "Location 1",
		OrganizationID: org.ID,
		Enabled:        true,
	}
	if err := GetLocationRepository().Create(location); err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	space := &Space{
		Name:           "H234",
		X:              50,
		Y:              100,
		Width:          200,
		Height:         300,
		Rotation:       90,
		LocationID:     location.ID,
		RequireSubject: true,
		Enabled:        true,
	}
	if err := GetSpaceRepository().Create(space); err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}

	// 1. Create without subject - should fail
	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingSubjectRequired), res.Header().Get("X-Error-Code"))

	// 2. Create with subject - should succeed
	payload = "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"subject\": \"Test Event\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// 3. Read
	req = NewHTTPRequest("GET", "/booking/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "Test Event", resBody.Subject)
}

func TestBookingsApproval(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	adminUser := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(adminUser.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")

	group := &Group{
		Name:           "Group 1",
		OrganizationID: org.ID,
	}
	GetGroupRepository().Create(group)
	location := &Location{
		Name:           "Location 1",
		OrganizationID: org.ID,
		Enabled:        true,
	}
	GetGroupRepository().AddMembers(group, []string{adminUser.ID})
	if err := GetLocationRepository().Create(location); err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	space := &Space{
		Name:       "H234",
		X:          50,
		Y:          100,
		Width:      200,
		Height:     300,
		Rotation:   90,
		LocationID: location.ID,
		Enabled:    true,
	}
	if err := GetSpaceRepository().Create(space); err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	if err := GetSpaceRepository().AddApprovers(space, []string{group.ID}); err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}

	// 1. Create
	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// 2. Read
	req = NewHTTPRequest("GET", "/booking/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, false, resBody.Approved)

	// 3. Approve
	payload = `{"approved": true}`
	req = NewHTTPRequest("POST", "/booking/"+id+"/approve", adminUser.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// 4. Read
	req = NewHTTPRequest("GET", "/booking/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestBool(t, true, resBody2.Approved)
}

func TestBookingsAllowedUsersRestricted(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	adminUser := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(adminUser.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	group := &Group{
		Name:           "Group 1",
		OrganizationID: org.ID,
	}
	GetGroupRepository().Create(group)
	location := &Location{
		Name:           "Location 1",
		OrganizationID: org.ID,
		Enabled:        true,
	}
	if err := GetLocationRepository().Create(location); err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	space := &Space{
		Name:       "H234",
		X:          50,
		Y:          100,
		Width:      200,
		Height:     300,
		Rotation:   90,
		LocationID: location.ID,
		Enabled:    true,
	}
	if err := GetSpaceRepository().Create(space); err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}
	if err := GetSpaceRepository().AddAllowedBookers(space, []string{group.ID}); err != nil {
		t.Fatalf("Expected nil error, but got %s\n%s", err, debug.Stack())
	}

	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingNotAllowedBooker), res.Header().Get("X-Error-Code"))
}

func TestBookingsCreateNonExistingUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingAllowBookingsNonExistingUsers.Name, "1")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"userEmail\": \"new-user@test.com\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Check user
	newUser, _ := GetUserRepository().GetByEmail(org.ID, "new-user@test.com")
	CheckTestBool(t, true, newUser != nil)

	// Check booking
	booking, _ := GetBookingRepository().GetOne(id)
	CheckTestBool(t, true, booking != nil)
}

func TestBookingsCreateNonExistingUserNoAdmin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingAllowBookingsNonExistingUsers.Name, "1")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// Create
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"userEmail\": \"new-user@test.com\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsCreateNonExistingUserNotEnabled(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"userEmail\": \"new-user@test.com\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsCreateNonExistingUserForeignDomain(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingAllowBookingsNonExistingUsers.Name, "1")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"userEmail\": \"new-user@test2.com\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsCreateNonExistingUserInvalidEmail(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingAllowBookingsNonExistingUsers.Name, "1")
	_, space := CreateTestLocationAndSpace(org)

	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"userEmail\": \"ä@test.com\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsList(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// Create #1
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create #2
	enter, _ := ParseJSDate("2019-09-01T08:30:00+02:00")
	leave, _ := ParseJSDate("2019-09-01T07:00:00+02:00")
	b2 := &Booking{
		SpaceID: spaceID,
		UserID:  loginResponse.UserID,
		Enter:   enter,
		Leave:   leave,
	}
	GetBookingRepository().Create(b2)

	// Create #3
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-06-01T08:30:00Z\", \"leave\": \"2030-06-01T17:00:00Z\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	req = NewHTTPRequest("GET", "/booking/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 2 {
		t.Fatalf("Expected array with 2 elements")
	}
	CheckTestString(t, "2030-06-01T08:30:00+02:00", resBody[0].Enter.Format(JsDateTimeFormatWithTimezone))
	CheckTestString(t, "2030-09-01T08:30:00+02:00", resBody[1].Enter.Format(JsDateTimeFormatWithTimezone))
}

func TestBookingsGetForeign(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// 1. Create
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Switch to non-admin user 2
	user3 := CreateTestUserInOrg(org)
	loginResponse3 := LoginTestUser(user3.ID)

	// 2. Read
	req, _ = http.NewRequest("GET", "/booking/"+id, nil)
	req.Header.Set("Authorization", "Bearer "+GetTestJWT(loginResponse3.UserID))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsUpdateForeign(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	adminUser := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(adminUser.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// Create booking
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Update foreign booking as admin
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:30:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, adminUser.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Create location #2
	payload = `{"name": "Location 2", "enabled": true}`
	req = NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID2 := res.Header().Get("X-Object-Id")

	// Create space #2
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID2+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID2 := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user3 := CreateTestUserInOrg(org)
	loginResponse3 := LoginTestUser(user3.ID)

	// Update
	payload = "{\"spaceId\": \"" + spaceID2 + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req, _ = http.NewRequest("PUT", "/booking/"+id, bytes.NewBufferString(payload))
	req.Header.Set("Authorization", "Bearer "+GetTestJWT(loginResponse3.UserID))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsCreateForeign(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test2.com")
	user2 := CreateTestUserOrgAdminDomain(org, "test2.com")
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch user
	loginResponse3 := CreateLoginTestUserParams()

	// Create booking
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse3.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsUpdateForeignOrgSpace(t *testing.T) {
	ClearTestDB()

	// Org A: the caller's own organization
	orgA := CreateTestOrg("test.com")
	userA := CreateTestUserInOrg(orgA)
	loginA := LoginTestUser(userA.ID)
	GetSettingsRepository().Set(orgA.ID, SettingMaxDaysInAdvance.Name, "5000")
	_, spaceA := CreateTestLocationAndSpace(orgA)

	// Org B: a different tenant
	orgB := CreateTestOrg("test2.com")
	GetSettingsRepository().Set(orgB.ID, SettingMaxDaysInAdvance.Name, "5000")
	_, spaceB := CreateTestLocationAndSpace(orgB)

	// The caller books a space in their own organization.
	payload := "{\"spaceId\": \"" + spaceA.ID + "\", \"enter\": \"2030-09-02T08:30:00Z\", \"leave\": \"2030-09-02T17:00:00Z\", \"subject\": \"Test\"}"
	req := NewHTTPRequest("POST", "/booking/", loginA.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	bookingID := res.Header().Get("X-Object-Id")

	// Moving that booking onto a space owned by another organization must be refused.
	payload = "{\"spaceId\": \"" + spaceB.ID + "\", \"enter\": \"2030-09-02T08:30:00Z\", \"leave\": \"2030-09-02T17:00:00Z\", \"subject\": \"Test\"}"
	req = NewHTTPRequest("PUT", "/booking/"+bookingID, loginA.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// The booking must still point at the original space.
	booking, err := GetBookingRepository().GetOne(bookingID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, spaceA.ID, booking.SpaceID)

	// Reverse direction: a booking that lives in org B, owned by an org-B user.
	userB := CreateTestUserInOrgDomain(orgB, "test2.com")
	orgBBooking := &Booking{
		UserID:  userB.ID,
		SpaceID: spaceB.ID,
		Enter:   time.Date(2030, 9, 3, 8, 30, 0, 0, time.UTC),
		Leave:   time.Date(2030, 9, 3, 17, 0, 0, 0, time.UTC),
	}
	if err := GetBookingRepository().Create(orgBBooking); err != nil {
		t.Fatal(err)
	}

	// An org-A admin (bookings:admin) must not be able to load that foreign
	// booking by id and re-home it onto one of their own spaces.
	adminA := CreateTestUserOrgAdmin(orgA)
	loginAdminA := LoginTestUser(adminA.ID)
	payload = "{\"spaceId\": \"" + spaceA.ID + "\", \"enter\": \"2030-09-03T08:30:00Z\", \"leave\": \"2030-09-03T17:00:00Z\", \"subject\": \"Test\"}"
	req = NewHTTPRequest("PUT", "/booking/"+orgBBooking.ID, loginAdminA.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	afterForeign, err := GetBookingRepository().GetOne(orgBBooking.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, spaceB.ID, afterForeign.SpaceID)
}

func TestBookingsConflictDeleteTooClose(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	// Turning on the check
	GetSettingsRepository().Set(org.ID, SettingEnableMaxHourBeforeDelete.Name, "1")
	// A booking can be deleted only before 24 hours
	GetSettingsRepository().Set(org.ID, SettingMaxHoursBeforeDelete.Name, "24")

	// Create location
	payload := `{"name": "Location 1", "timezone": "UTC", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// Create booking for tomorrow
	tomorrow_enter := time.Now().UTC().Add(24 * time.Hour).Format("2006-01-02T15:04:05-07:00")
	tomorrow_exit := time.Now().UTC().Add((24 * time.Hour)).Format("2006-01-02T15:04:05-07:00")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\":" + "\"" + tomorrow_enter + "\"" + ", \"leave\":" + "\"" + tomorrow_exit + "\"" + "}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Create another booking booking for the day after tomorrow
	day_after_tomorrow_enter := time.Now().UTC().Add(24 * 2 * time.Hour).Format("2006-01-02T15:04:05-07:00")
	day_after_tomorrow_exit := time.Now().UTC().Add(time.Minute*5 + (24 * 2 * time.Hour)).Format("2006-01-02T15:04:05-07:00")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\":" + "\"" + day_after_tomorrow_enter + "\"" + ", \"leave\":" + "\"" + day_after_tomorrow_exit + "\"" + "}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id2 := res.Header().Get("X-Object-Id")

	// Delete with Error for tomorrow booking
	req = NewHTTPRequest("DELETE", "/booking/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// Delete without Error for next week booking
	req = NewHTTPRequest("DELETE", "/booking/"+id2, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Change the Hours limit, add the possibility to delete a Booking at any moment.
	GetSettingsRepository().Set(org.ID, SettingMaxHoursBeforeDelete.Name, "0")
	// Create booking for now
	now_en := time.Now().UTC().Format("2006-01-02T15:04:05-07:00")
	now_ex := time.Now().UTC().Format("2006-01-02T15:04:05-07:00")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\":" + "\"" + now_en + "\"" + ", \"leave\":" + "\"" + now_ex + "\"" + "}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id3 := res.Header().Get("X-Object-Id")

	// The Booking done for tomorrow SHOULD BE deleted
	req = NewHTTPRequest("DELETE", "/booking/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// The Booking for now SHOULD BE deleted
	req = NewHTTPRequest("DELETE", "/booking/"+id3, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Change the Hours limit, the delete can be done before one hour from the beginning of the booking.
	GetSettingsRepository().Set(org.ID, SettingMaxHoursBeforeDelete.Name, "1")

	// Create booking for today plus 1 hour, this SHOULD NOT BE deleted
	today_en := time.Now().UTC().Add((1 * time.Hour)).Format("2006-01-02T15:04:05-07:00")
	today_ex := time.Now().UTC().Add((1 * time.Hour)).Format("2006-01-02T15:04:05-07:00")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\":" + "\"" + today_en + "\"" + ", \"leave\":" + "\"" + today_ex + "\"" + "}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id4 := res.Header().Get("X-Object-Id")

	// Create booking for today plus 2 hours, this SHOULD BE deleted
	today_next_en := time.Now().UTC().Add(2 * time.Hour).Format("2006-01-02T15:04:05-07:00")
	today_next_ex := time.Now().UTC().Add(2 * time.Hour).Format("2006-01-02T15:04:05-07:00")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\":" + "\"" + today_next_en + "\"" + ", \"leave\":" + "\"" + today_next_ex + "\"" + "}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id5 := res.Header().Get("X-Object-Id")

	// Create the request to delete the booking that
	req = NewHTTPRequest("DELETE", "/booking/"+id4, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// Create the request to delete the booking that, for today + 1 hour
	req = NewHTTPRequest("DELETE", "/booking/"+id5, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Turning the check off but the max hours before delete still remain at 24 hours.
	GetSettingsRepository().Set(org.ID, SettingEnableMaxHourBeforeDelete.Name, "0")

	// Create booking for tomorrow
	tomorrow_enter = time.Now().UTC().Add(24 * time.Hour).Format("2006-01-02T15:04:05-07:00")
	tomorrow_exit = time.Now().UTC().Add((24 * time.Hour)).Format("2006-01-02T15:04:05-07:00")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\":" + "\"" + tomorrow_enter + "\"" + ", \"leave\":" + "\"" + tomorrow_exit + "\"" + "}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id = res.Header().Get("X-Object-Id")
	// Delete with Error for tomorrow booking
	req = NewHTTPRequest("DELETE", "/booking/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestBookingsMaxHoursRespectsLocationTimezone(t *testing.T) {

	ClearTestDB()
	timezone := "Europe/Berlin"
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)

	// Turning on the check and set bookings can only be deleted more than 2 before enter time
	GetSettingsRepository().Set(org.ID, SettingEnableMaxHourBeforeDelete.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxHoursBeforeDelete.Name, "2")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "0")

	// Prepare location in timezone "Europe/Berlin"
	location := &Location{
		Name:           "Test",
		OrganizationID: org.ID,
		Timezone:       timezone,
		Enabled:        true,
	}
	GetLocationRepository().Create(location)
	space := &Space{Name: "Test 1", LocationID: location.ID, Enabled: true}
	GetSpaceRepository().Create(space)

	now, _ := GetUTCNowInTimezone(timezone) // create now as UTC time (without timezone information)
	router := service.GetBookingService()

	// test booking one hour in future can not be deleted
	bookingOneHourInFuture := &BookingDetails{
		Space: SpaceDetails{
			Space: Space{
				ID: space.ID,
			},
		},
		UserEmail: user.Email,
		Booking: Booking{
			Enter: now.Add(1 * time.Hour),
			Leave: now.Add(2 * time.Hour),
		},
	}
	CheckTestBool(t, false, router.IsValidBookingHoursBeforeDelete(bookingOneHourInFuture, user, org.ID))

	// test booking two hours in future can be deleted
	bookingTwoHourInFuture := &BookingDetails{
		Space: SpaceDetails{
			Space: Space{
				ID: space.ID,
			},
			Location: Location{
				ID: location.ID,
			},
		},
		UserEmail: user.Email,
		Booking: Booking{
			Enter: now.Add(2 * time.Hour).Add(5 * time.Minute),
			Leave: now.Add(3 * time.Hour).Add(5 * time.Minute),
		},
	}
	CheckTestBool(t, true, router.IsValidBookingHoursBeforeDelete(bookingTwoHourInFuture, user, org.ID))

}

func TestBookingsInPastAreNotDeletable(t *testing.T) {

	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create booking in past
	yesterday := time.Now().Add(-72 * time.Hour)
	booking := &Booking{
		UserID:  user.ID,
		SpaceID: spaceID,
		Enter:   yesterday.Add(0 * time.Hour),
		Leave:   yesterday.Add(8 * time.Hour),
	}
	GetBookingRepository().Create(booking)

	// try to delete booking in past
	req = NewHTTPRequest("DELETE", "/booking/"+booking.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsCannotMovePastBookingToFuture(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location and space as admin
	admin := CreateTestUserOrgAdmin(org)
	adminLogin := LoginTestUser(admin.ID)
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", adminLogin.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", adminLogin.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create a booking in the past directly in the repository
	yesterday := time.Now().Add(-72 * time.Hour)
	booking := &Booking{
		UserID:  user.ID,
		SpaceID: spaceID,
		Enter:   yesterday,
		Leave:   yesterday.Add(8 * time.Hour),
	}
	GetBookingRepository().Create(booking)

	// Try to move the past booking to the future via PUT — must be refused
	futureEnter := time.Now().UTC().Add(48 * time.Hour).Format("2006-01-02T15:04:05Z")
	futureLeave := time.Now().UTC().Add(56 * time.Hour).Format("2006-01-02T15:04:05Z")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"" + futureEnter + "\", \"leave\": \"" + futureLeave + "\"}"
	req = NewHTTPRequest("PUT", "/booking/"+booking.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// The booking must be unchanged (still in the past, not moved)
	unchanged, err := GetBookingRepository().GetOne(booking.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, unchanged.Enter.Before(time.Now()))

	// Even a bookings admin cannot move a past booking — past bookings are
	// immutable records, same as DeleteBooking treats them.
	req = NewHTTPRequest("PUT", "/booking/"+booking.ID, adminLogin.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsCannotBypassMaxHoursBeforeDeleteViaUpdate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingEnableMaxHourBeforeDelete.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxHoursBeforeDelete.Name, "24")

	admin := CreateTestUserOrgAdmin(org)
	adminLogin := LoginTestUser(admin.ID)

	// Create location and space
	payload := `{"name": "Location 1", "timezone": "UTC", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", adminLogin.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", adminLogin.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Regular user creates a booking starting in 2 hours (inside the
	// 24-hour cancellation window)
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)
	soonEnter := time.Now().UTC().Add(2 * time.Hour).Format("2006-01-02T15:04:05Z")
	soonLeave := time.Now().UTC().Add(3 * time.Hour).Format("2006-01-02T15:04:05Z")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"" + soonEnter + "\", \"leave\": \"" + soonLeave + "\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	bookingID := res.Header().Get("X-Object-Id")

	// Direct DELETE is refused (inside cancellation window)
	req = NewHTTPRequest("DELETE", "/booking/"+bookingID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// Moving the booking to next week via PUT must also be refused —
	// otherwise the user could move-then-delete to bypass the deadline.
	futureEnter := time.Now().UTC().Add(7 * 24 * time.Hour).Format("2006-01-02T15:04:05Z")
	futureLeave := time.Now().UTC().Add(7*24*time.Hour + time.Hour).Format("2006-01-02T15:04:05Z")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"" + futureEnter + "\", \"leave\": \"" + futureLeave + "\"}"
	req = NewHTTPRequest("PUT", "/booking/"+bookingID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// With "no admin restrictions" enabled, a bookings admin may still
	// move the booking — same bypass as DeleteBooking grants.
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	req = NewHTTPRequest("PUT", "/booking/"+bookingID, adminLogin.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestBookingsDeleteToCloseBeingAdmin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	// Turning on the check and set a booking can be deleted only before 24 hours
	GetSettingsRepository().Set(org.ID, SettingEnableMaxHourBeforeDelete.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxHoursBeforeDelete.Name, "48")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "0")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create booking for tomorrow
	tomorrow_enter := time.Now().UTC().Add(24 * time.Hour).Format("2006-01-02T15:04:05-07:00")
	tomorrow_exit := time.Now().UTC().Add((24 * time.Hour)).Format("2006-01-02T15:04:05-07:00")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\":" + "\"" + tomorrow_enter + "\"" + ", \"leave\":" + "\"" + tomorrow_exit + "\"" + "}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Create another booking booking for the day after tomorrow
	day_after_tomorrow_enter := time.Now().UTC().Add(24 * 2 * time.Hour).Format("2006-01-02T15:04:05-07:00")
	day_after_tomorrow_exit := time.Now().UTC().Add(time.Minute*5 + (24 * 2 * time.Hour)).Format("2006-01-02T15:04:05-07:00")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\":" + "\"" + day_after_tomorrow_enter + "\"" + ", \"leave\":" + "\"" + day_after_tomorrow_exit + "\"" + "}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id2 := res.Header().Get("X-Object-Id")

	// Delete Error for tomorrow booking
	req = NewHTTPRequest("DELETE", "/booking/"+id, loginResponse2.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	// Delete without Error for tomorrow booking
	req = NewHTTPRequest("DELETE", "/booking/"+id, loginResponse2.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Delete without Error for next week booking
	req = NewHTTPRequest("DELETE", "/booking/"+id2, loginResponse2.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestBookingConflictDurationTooShort(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingMinBookingDurationHours.Name, "2")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// Booking with duration >= 2 hours, this SHOULD BE accepted
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Booking with duration == 1 hour, this SHOULD NOT BE accepted
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-02T08:30:00+02:00\", \"leave\": \"2030-09-02T09:30:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Set Min duration equals to 0
	GetSettingsRepository().Set(org.ID, SettingMinBookingDurationHours.Name, "0")
	// Booking with duration == 1 hour, this SHOULD BE accepted
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-03T08:30:00+02:00\", \"leave\": \"2030-09-03T08:30:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Set min hours duration to 10 and set No Admin Restrictions to True
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMinBookingDurationHours.Name, "10")
	loginResponse2 = LoginTestUser(user2.ID)
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-02T08:30:00+02:00\", \"leave\": \"2030-09-02T09:30:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingUpdateConflictDurationTooShort(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// this SHOULD BE accepted
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T09:30:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	id := res.Header().Get("X-Object-Id")
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Booking with duration == 1 hour, this SHOULD NOT BE accepted
	GetSettingsRepository().Set(org.ID, SettingMinBookingDurationHours.Name, "1")
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T09:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Set Min duration equals to 0
	GetSettingsRepository().Set(org.ID, SettingMinBookingDurationHours.Name, "0")
	// Booking with duration == 1 hour, this SHOULD BE accepted
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-03T08:30:00+02:00\", \"leave\": \"2030-09-03T08:30:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingsDeleteForeign(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// Create booking
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user3 := CreateTestUserInOrg(org)
	loginResponse3 := LoginTestUser(user3.ID)

	// Delete
	req = NewHTTPRequest("DELETE", "/booking/"+id, loginResponse3.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsDeleteSpaceAdmin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// Create booking
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Switch to space admin user
	user3 := CreateTestUserInOrgWithName(org, uuid.New().String()+"@test.com", UserRoleSpaceAdmin)
	loginResponse3 := LoginTestUser(user3.ID)

	// Delete
	req = NewHTTPRequest("DELETE", "/booking/"+id, loginResponse3.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestBookingsConflictEnd(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create #1
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create #2
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T15:00:00+02:00\", \"leave\": \"2030-09-01T19:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
}

func TestBookingsConflictStart(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create #1
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create #2
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T07:00:00+02:00\", \"leave\": \"2030-09-01T09:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
}

func TestBookingsConflictInner(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create #1
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create #2
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T09:00:00+02:00\", \"leave\": \"2030-09-01T16:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
}

func TestBookingsConflictOuter(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create #1
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create #2
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T07:00:00+02:00\", \"leave\": \"2030-09-01T19:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
}

func TestBookingsConflictUpdateSelf(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Update
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T07:00:00+02:00\", \"leave\": \"2030-09-01T09:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestBookingsConflictUpdateOther(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// Create location
	payload := `{"name": "Location 1", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Create #1
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create #2
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T17:30:00+02:00\", \"leave\": \"2030-09-01T22:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Update #2
	payload = "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T07:00:00+02:00\", \"leave\": \"2030-09-01T09:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
}

func TestBookingsNegativeBookingDuration(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	m := &BookingRequest{
		Enter: time.Now().Add(time.Hour * 1).UTC(),
		Leave: time.Now().Add(time.Hour * -2).UTC(),
	}

	router := service.GetBookingService()
	res := router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, false, res)
}

func TestBookingsValidBookingDuration(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	m := &BookingRequest{
		Enter: time.Now().Add(time.Hour * 1).UTC(),
		Leave: time.Now().Add(time.Hour * 8).UTC(),
	}

	router := service.GetBookingService()
	res := router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, true, res)
}

func TestBookingsInvalidBookingDuration(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "12")
	user := CreateTestUserInOrg(org)
	adminUser := CreateTestUserOrgAdmin(org)

	m := &BookingRequest{
		Enter: time.Now().Add(time.Hour * 1).UTC(),
		Leave: time.Now().Add(time.Hour * 14).UTC(),
	}

	router := service.GetBookingService()
	res := router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, false, res)

	res = router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, adminUser)
	CheckTestBool(t, true, res)

	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "0")
	res = router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, adminUser)
	CheckTestBool(t, false, res)

}

func TestBookingsDailyBasisBookingValid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "24")
	GetSettingsRepository().Set(org.ID, SettingDailyBasisBooking.Name, "1")
	user := CreateTestUserInOrg(org)
	tm := time.Now().Add(time.Hour * 24).UTC()

	m := &BookingRequest{
		Enter: time.Date(tm.Year(), tm.Month(), tm.Day(), 0, 0, 0, 0, tm.Location()),
		Leave: time.Date(tm.Year(), tm.Month(), tm.Day(), 23, 59, 59, 0, tm.Location()),
	}

	router := service.GetBookingService()
	res := router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, true, res)
}

func TestBookingsDailyBasisBookingSameDayValid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "24")
	GetSettingsRepository().Set(org.ID, SettingDailyBasisBooking.Name, "1")
	user := CreateTestUserInOrg(org)
	tm := time.Now().UTC()

	m := &BookingRequest{
		Enter: time.Date(tm.Year(), tm.Month(), tm.Day(), 0, 0, 0, 0, tm.Location()),
		Leave: time.Date(tm.Year(), tm.Month(), tm.Day(), 23, 59, 59, 0, tm.Location()),
	}

	router := service.GetBookingService()
	res, _ := router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, true, res)
}

func TestBookingsDailyBasisBookingInvalidEnter(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "24")
	GetSettingsRepository().Set(org.ID, SettingDailyBasisBooking.Name, "1")
	user := CreateTestUserInOrg(org)
	tm := time.Now().Add(time.Hour * 24).UTC()

	m := &BookingRequest{
		Enter: time.Date(tm.Year(), tm.Month(), tm.Day(), 0, 1, 0, 0, tm.Location()),
		Leave: time.Date(tm.Year(), tm.Month(), tm.Day(), 23, 59, 59, 0, tm.Location()),
	}

	router := service.GetBookingService()
	res := router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, false, res)
}

func TestBookingsDailyBasisBookingInvalidLeave(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "24")
	GetSettingsRepository().Set(org.ID, SettingDailyBasisBooking.Name, "1")
	user := CreateTestUserInOrg(org)
	tm := time.Now().Add(time.Hour * 24).UTC()

	m := &BookingRequest{
		Enter: time.Date(tm.Year(), tm.Month(), tm.Day(), 0, 0, 0, 0, tm.Location()),
		Leave: time.Date(tm.Year(), tm.Month(), tm.Day(), 23, 50, 59, 0, tm.Location()),
	}

	router := service.GetBookingService()
	res := router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, false, res)
}

func TestBookingsDailyBasisBookingRoundBookingDurationUp(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "12")
	GetSettingsRepository().Set(org.ID, SettingDailyBasisBooking.Name, "1")
	user := CreateTestUserInOrg(org)
	tm := time.Now().Add(time.Hour * 24).UTC()

	m := &BookingRequest{
		Enter: time.Date(tm.Year(), tm.Month(), tm.Day(), 0, 0, 0, 0, tm.Location()),
		Leave: time.Date(tm.Year(), tm.Month(), tm.Day(), 23, 59, 59, 0, tm.Location()),
	}

	router := service.GetBookingService()
	res := router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, true, res)
}

func TestBookingsDailyBasisBookingLongPeriod(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "24")
	GetSettingsRepository().Set(org.ID, SettingDailyBasisBooking.Name, "1")
	user := CreateTestUserInOrg(org)
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}

	m := &BookingRequest{
		Enter: time.Date(2026, 1, 1, 0, 0, 0, 0, loc),
		Leave: time.Date(9999, 12, 31, 23, 59, 59, 0, loc),
	}

	router := service.GetBookingService()
	start := time.Now()
	res := router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	elapsed := time.Since(start)
	CheckTestBool(t, false, res)
	if elapsed > time.Second {
		t.Errorf("duration check for a long period took %v", elapsed)
	}
}

func TestBookingsDailyBasisBookingSpansSkippedDate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "24")
	GetSettingsRepository().Set(org.ID, SettingDailyBasisBooking.Name, "1")
	user := CreateTestUserInOrg(org)
	loc, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}

	// 2011-12-30 does not exist in Pacific/Apia
	router := service.GetBookingService()

	// 48 hours absolute time, exceeds the 24 hour limit
	m := &BookingRequest{
		Enter: time.Date(2011, 12, 29, 0, 30, 0, 0, loc),
		Leave: time.Date(2012, 1, 1, 0, 30, 0, 0, loc),
	}
	start := time.Now()
	res := router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	elapsed := time.Since(start)
	CheckTestBool(t, false, res)
	if elapsed > time.Second {
		t.Errorf("duration check across a skipped date took %v", elapsed)
	}

	// 24 hours absolute time, within the limit
	m = &BookingRequest{
		Enter: time.Date(2011, 12, 29, 0, 30, 0, 0, loc),
		Leave: time.Date(2011, 12, 31, 0, 30, 0, 0, loc),
	}
	start = time.Now()
	res = router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	elapsed = time.Since(start)
	CheckTestBool(t, true, res)
	if elapsed > time.Second {
		t.Errorf("duration check across a skipped date took %v", elapsed)
	}
}

func TestBookingsValidBorderBookingDuration(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "3")
	user := CreateTestUserInOrg(org)

	m := &BookingRequest{
		Enter: time.Now().Add(time.Hour * 1).UTC(),
		Leave: time.Now().Add(time.Hour * 4).UTC(),
	}

	router := service.GetBookingService()
	res := router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, true, res)
}

func TestBookingsInvalidBorderBookingDuration(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "3")
	user := CreateTestUserInOrg(org)
	adminUser := CreateTestUserOrgAdmin(org)

	m := &BookingRequest{
		Enter: time.Now().Add(time.Hour * 1).UTC(),
		Leave: time.Now().Add(time.Hour * 4).Add(time.Minute * 1).UTC(),
	}

	router := service.GetBookingService()
	res := router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, false, res)

	res = router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, adminUser)
	CheckTestBool(t, true, res)

	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "0")
	res = router.IsValidBookingDuration(m.Enter, m.Leave, org.ID, adminUser)
	CheckTestBool(t, false, res)
}

func TestBookingsPastEnterDate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5")
	user := CreateTestUserInOrg(org)
	adminUser := CreateTestUserOrgAdmin(org)

	m := &BookingRequest{
		Enter: time.Now().Add(time.Hour * -25).UTC(),
		Leave: time.Now().Add(time.Hour * 1).UTC(),
	}

	router := service.GetBookingService()
	res, errorCode := router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, false, res)
	CheckTestInt(t, ResponseCodeBookingInPast, errorCode)

	// also admins cannot book in past
	res, errorCode = router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, adminUser)
	CheckTestBool(t, false, res)
	CheckTestInt(t, ResponseCodeBookingInPast, errorCode)
}

func TestBookingsOngoingTodayEnterDate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5")
	user := CreateTestUserInOrg(org)

	m := &BookingRequest{
		Enter: time.Now().Add(time.Hour * -2).UTC(),
		Leave: time.Now().Add(time.Hour * 1).UTC(),
	}

	router := service.GetBookingService()
	res, errorCode := router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, true, res)
	CheckTestInt(t, 0, errorCode)
}

func TestBookingsEarlyMorningEnterDate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5")
	user := CreateTestUserInOrg(org)

	now := time.Now().UTC()
	m := &BookingRequest{
		Enter: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()),
		Leave: time.Date(now.Year(), now.Month(), now.Day(), 23, 0, 0, 0, now.Location()),
	}

	router := service.GetBookingService()
	res, _ := router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, true, res)
}

func TestBookingsValidFutureAdvanceDate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5")
	user := CreateTestUserInOrg(org)

	m := &BookingRequest{
		Enter: time.Now().Add(time.Hour * 2 * 24).UTC(),
		Leave: time.Now().Add(time.Hour * 2 * 24).Add(time.Hour * 5).UTC(),
	}

	router := service.GetBookingService()
	res, _ := router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, true, res)
}

func TestBookingsValidBorderAdvanceDate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5")
	user := CreateTestUserInOrg(org)

	m := &BookingRequest{
		Enter: time.Now().Add(time.Hour * 5 * 24).Add(time.Hour * 1).UTC(),
		Leave: time.Now().Add(time.Hour * 5 * 24).Add(time.Hour * 5).UTC(),
	}

	router := service.GetBookingService()
	res, code := router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, user)
	CheckTestInt(t, 0, code)
	CheckTestBool(t, true, res)
}

func TestBookingsInvalidBorderAdvanceDate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5")
	user := CreateTestUserInOrg(org)
	adminUser := CreateTestUserOrgAdmin(org)

	m := &BookingRequest{
		Enter: time.Now().Add(time.Hour * 6 * 24).Add(time.Hour * 1).UTC(),
		Leave: time.Now().Add(time.Hour * 6 * 24).Add(time.Hour * 5).UTC(),
	}

	router := service.GetBookingService()
	res, errorCode := router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, false, res)
	CheckTestInt(t, ResponseCodeBookingTooManyDaysInAdvance, errorCode)

	res, _ = router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, adminUser)
	CheckTestBool(t, true, res)

	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "0")
	res, errorCode = router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, adminUser)
	CheckTestBool(t, false, res)
	CheckTestInt(t, ResponseCodeBookingTooManyDaysInAdvance, errorCode)
}

func TestBookingsInvalidFutureAdvanceDate(t *testing.T) {
	ClearTestDB()
	// TBD
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5")
	user := CreateTestUserInOrg(org)
	adminUser := CreateTestUserOrgAdmin(org)

	m := &BookingRequest{
		Enter: time.Now().Add(time.Hour * 7 * 24).UTC(),
		Leave: time.Now().Add(time.Hour * 7 * 24).Add(time.Hour * 5).UTC(),
	}

	router := service.GetBookingService()
	res, _ := router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, user)
	CheckTestBool(t, false, res)

	res, _ = router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, adminUser)
	CheckTestBool(t, true, res)

	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "0")
	res, _ = router.IsValidBookingAdvance(m.Enter, m.Leave, org.ID, adminUser)
	CheckTestBool(t, false, res)
}

func TestBookingsValidMaxUpcomingBookings(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1")
	user := CreateTestUserInOrg(org)

	router := service.GetBookingService()
	res := router.IsValidMaxUpcomingBookings(org.ID, user, 0)
	CheckTestBool(t, true, res)
}

func TestBookingsInvalidMaxUpcomingBookings(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1")
	user := CreateTestUserInOrg(org)

	l := &Location{
		Name:           "Test",
		OrganizationID: org.ID,
		Enabled:        true,
	}
	GetLocationRepository().Create(l)
	s := &Space{
		Name:       "Test",
		LocationID: l.ID,
		Enabled:    true,
	}
	GetSpaceRepository().Create(s)
	b := &Booking{
		Enter:   time.Now().Add(time.Hour * 6 * 24).UTC(),
		Leave:   time.Now().Add(time.Hour * 6 * 24).Add(time.Hour * 5).UTC(),
		SpaceID: s.ID,
		UserID:  user.ID,
	}
	GetBookingRepository().Create(b)

	router := service.GetBookingService()
	res := router.IsValidMaxUpcomingBookings(org.ID, user, 0)
	CheckTestBool(t, false, res)
}

func TestBookingsMaxConcurrentOK(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)
	user3 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)
	s3 := &Space{Name: "Test 3", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s3)

	// Create booking 1
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 2
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 3
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T13:00:00+02:00\", \"leave\": \"2030-09-01T18:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user3.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingsSwitchToWinterTime(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingDailyBasisBooking.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "24")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "1000")
	user1 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	now := time.Now().UTC()
	enter := time.Date(2025, 10, 26, 0, 0, 0, 0, now.Location())
	leave := time.Date(2025, 10, 26, 23, 59, 59, 0, now.Location())
	if now.Compare(enter) > 0 {
		// Skip test
		t.Log("Skipping test TestBookingsSwitchToWinterTime")
		return
	}

	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"" + enter.Format(JsDateTimeFormatWithTimezone) + "\", \"leave\": \"" + leave.Format(JsDateTimeFormatWithTimezone) + "\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingsSwitchToSummerTime(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingDailyBasisBooking.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "24")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "1000")
	user1 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	now := time.Now().UTC()
	enter := time.Date(2026, 3, 29, 0, 0, 0, 0, now.Location())
	leave := time.Date(2026, 3, 29, 23, 59, 59, 0, now.Location())
	if now.Compare(enter) > 0 {
		// Skip test
		t.Log("Skipping test TestBookingsSwitchToSummerTime")
		return
	}

	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"" + enter.Format(JsDateTimeFormatWithTimezone) + "\", \"leave\": \"" + leave.Format(JsDateTimeFormatWithTimezone) + "\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingsSameDay(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingDailyBasisBooking.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "24")
	user1 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	now := time.Now().UTC()
	enter := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	leave := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())

	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"" + enter.Format(JsDateTimeFormatWithTimezone) + "\", \"leave\": \"" + leave.Format(JsDateTimeFormatWithTimezone) + "\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingsMaxConcurrentLimitExceeded(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)
	user3 := CreateTestUserInOrg(org)
	adminUser := CreateTestUserOrgAdmin(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)
	s3 := &Space{Name: "Test 3", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s3)

	// Create booking 1
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 2
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 3
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T11:00:00+02:00\", \"leave\": \"2030-09-01T15:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user3.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingLocationMaxConcurrent), res.Header().Get("X-Error-Code"))

	// Create booking 3 as admin -> should also NOT possible
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T11:00:00+02:00\", \"leave\": \"2030-09-01T15:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", adminUser.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingLocationMaxConcurrent), res.Header().Get("X-Error-Code"))
}

func TestBookingsMaxConcurrentLimitOKOnUpdate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)

	// Create booking 1
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 2
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Modify booking 2
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T10:00:00+02:00\", \"leave\": \"2030-09-01T15:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestBookingsMaxConcurrentLimitExceededOnUpdate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)
	user3 := CreateTestUserInOrg(org)
	adminUser := CreateTestUserOrgAdmin(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)
	s3 := &Space{Name: "Test 3", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s3)

	// Create booking 1
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 2
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 3
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T13:00:00+02:00\", \"leave\": \"2030-09-01T15:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user3.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Modify booking 3
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T11:00:00+02:00\", \"leave\": \"2030-09-01T13:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, user3.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingLocationMaxConcurrent), res.Header().Get("X-Error-Code"))

	// Modify booking 3 as admin (cannot override concurrency)
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T11:00:00+02:00\", \"leave\": \"2030-09-01T13:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, adminUser.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingLocationMaxConcurrent), res.Header().Get("X-Error-Code"))
}

func TestBookingsMaxConcurrentLimitExceededHeadRequest(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)
	user3 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)

	//	 |------------------------| #1 - OK
	//	|------------|              #2 - OK
	//	         |-----------|      #3 - NOK

	// Create booking 1
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 2
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 3
	payload = "{\"locationId\": \"" + l.ID + "\", \"enter\": \"2030-09-01T11:00:00+02:00\", \"leave\": \"2030-09-01T15:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/precheck/", user3.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingLocationMaxConcurrent), res.Header().Get("X-Error-Code"))
}

func TestBookingsMaxConcurrentLimitComplex(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)
	user3 := CreateTestUserInOrg(org)
	user4 := CreateTestUserInOrg(org)
	user5 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)
	s3 := &Space{Name: "Test 3", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s3)
	s4 := &Space{Name: "Test 4", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s4)
	s5 := &Space{Name: "Test 5", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s5)

	//	|------------|                   #1 - OK  (07:30 - 12:00)
	//	                      |-----|    #2 - OK  (16:00 - 19:00)
	//	 |------------------------|      #3 - OK  (08:30 - 17:00)
	//	              |------|           #4 - OK  (12:30 - 15:30)
	//	                   |-----|       #5 - NOK (15:00 - 16:45)

	// Create booking 1
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 2
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T16:00:00+02:00\", \"leave\": \"2030-09-01T19:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 3
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user3.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 4
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T12:30:00+02:00\", \"leave\": \"2030-09-01T15:30:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user4.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 5
	payload = "{\"spaceId\": \"" + s5.ID + "\", \"enter\": \"2030-09-01T15:00:00+02:00\", \"leave\": \"2030-09-01T16:45:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user5.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsMaxConcurrentLimitOKComplex(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)
	user3 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 1,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)
	s3 := &Space{Name: "Test 3", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s3)

	//	|------------|                   #1 - OK  (07:30 - 12:00)
	//	                      |-----|    #2 - OK  (16:00 - 19:00)
	//	             |--------|          #3 - OK  (08:30 - 17:00)

	// Create booking 1
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 2
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T16:00:00+02:00\", \"leave\": \"2030-09-01T19:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 3
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T12:00:00+02:00\", \"leave\": \"2030-09-01T16:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user3.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingsConvertTimestampDefaultSetting(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingDefaultTimezone.Name, "US/Central")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	user1 := CreateTestUserInOrg(org)

	l := &Location{
		Name:           "Test",
		OrganizationID: org.ID,
		Enabled:        true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	// Create booking
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T09:30:00Z\", \"leave\": \"2030-09-01T12:00:00Z\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Read booking
	req = NewHTTPRequest("GET", "/booking/"+id, user1.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "2030-09-01T09:30:00-05:00", resBody.Enter.Format(JsDateTimeFormatWithTimezone))
	CheckTestString(t, "2030-09-01T12:00:00-05:00", resBody.Leave.Format(JsDateTimeFormatWithTimezone))
}

func TestBookingsConvertTimestamp(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	user1 := CreateTestUserInOrg(org)

	l := &Location{
		Name:           "Test",
		OrganizationID: org.ID,
		Timezone:       "US/Central",
		Enabled:        true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	// Create booking
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T09:30:00Z\", \"leave\": \"2030-09-01T12:00:00Z\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Read booking
	req = NewHTTPRequest("GET", "/booking/"+id, user1.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "2030-09-01T09:30:00-05:00", resBody.Enter.Format(JsDateTimeFormatWithTimezone))
	CheckTestString(t, "2030-09-01T12:00:00-05:00", resBody.Leave.Format(JsDateTimeFormatWithTimezone))

	// Update Booking
	payload = "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:45:00Z\", \"leave\": \"2030-09-01T15:15:00Z\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read booking
	req = NewHTTPRequest("GET", "/booking/"+id, user1.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "2030-09-01T08:45:00-05:00", resBody2.Enter.Format(JsDateTimeFormatWithTimezone))
	CheckTestString(t, "2030-09-01T15:15:00-05:00", resBody2.Leave.Format(JsDateTimeFormatWithTimezone))
}

func TestBookingsPresenceReport(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user1 := CreateTestUserInOrgWithName(org, "u1@test.com", UserRoleUser)
	user2 := CreateTestUserInOrgWithName(org, "u2@test.com", UserRoleUser)
	user3 := CreateTestUserInOrgWithName(org, "u3@test.com", UserRoleSpaceAdmin)

	// Prepare
	l := &Location{
		Name:           "Test",
		OrganizationID: org.ID,
		Enabled:        true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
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
	b2_2 := &Booking{
		UserID:  user2.ID,
		SpaceID: s1.ID,
		Enter:   tomorrow.Add((24 * 4) * time.Hour),
		Leave:   tomorrow.Add((24 * 5) * time.Hour),
	}
	GetBookingRepository().Create(b2_2)

	end := tomorrow.Add(24 * 7 * time.Hour)
	end = time.Date(end.Year(), end.Month(), end.Day(), 8, 0, 0, 0, end.Location())
	req := NewHTTPRequest("GET", "/booking/report/presence/?start="+url.QueryEscape(tomorrow.Format(JsDateTimeFormatWithTimezone))+"&end="+url.QueryEscape(end.Format(JsDateTimeFormatWithTimezone)), user3.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetPresenceReportResult
	json.Unmarshal(res.Body.Bytes(), &resBody)

	CheckTestInt(t, 3, len(resBody.Users))
	CheckTestInt(t, 8, len(resBody.Dates))

	CheckTestString(t, user1.ID, resBody.Users[0].UserID)
	CheckTestString(t, user1.Email, resBody.Users[0].Email)
	CheckTestString(t, user2.ID, resBody.Users[1].UserID)
	CheckTestString(t, user2.Email, resBody.Users[1].Email)
	CheckTestString(t, user3.ID, resBody.Users[2].UserID)
	CheckTestString(t, user3.Email, resBody.Users[2].Email)

	const DateFormat string = "2006-01-02"
	CheckTestString(t, tomorrow.Add(24*0*time.Hour).Format(DateFormat), resBody.Dates[0])
	CheckTestString(t, tomorrow.Add(24*1*time.Hour).Format(DateFormat), resBody.Dates[1])
	CheckTestString(t, tomorrow.Add(24*2*time.Hour).Format(DateFormat), resBody.Dates[2])
	CheckTestString(t, tomorrow.Add(24*3*time.Hour).Format(DateFormat), resBody.Dates[3])
	CheckTestString(t, tomorrow.Add(24*4*time.Hour).Format(DateFormat), resBody.Dates[4])
	CheckTestString(t, tomorrow.Add(24*5*time.Hour).Format(DateFormat), resBody.Dates[5])
	CheckTestString(t, tomorrow.Add(24*6*time.Hour).Format(DateFormat), resBody.Dates[6])
	CheckTestString(t, tomorrow.Add(24*7*time.Hour).Format(DateFormat), resBody.Dates[7])

	CheckTestInt(t, 1, resBody.Presences[0][0])
	CheckTestInt(t, 1, resBody.Presences[0][1])
	CheckTestInt(t, 0, resBody.Presences[0][2])
	CheckTestInt(t, 0, resBody.Presences[0][3])
	CheckTestInt(t, 0, resBody.Presences[0][4])
	CheckTestInt(t, 0, resBody.Presences[0][5])
	CheckTestInt(t, 0, resBody.Presences[0][6])
	CheckTestInt(t, 0, resBody.Presences[0][7])

	CheckTestInt(t, 0, resBody.Presences[1][0])
	CheckTestInt(t, 0, resBody.Presences[1][1])
	CheckTestInt(t, 1, resBody.Presences[1][2])
	CheckTestInt(t, 0, resBody.Presences[1][3])
	CheckTestInt(t, 1, resBody.Presences[1][4])
	CheckTestInt(t, 1, resBody.Presences[1][5])
	CheckTestInt(t, 0, resBody.Presences[1][6])
	CheckTestInt(t, 0, resBody.Presences[1][7])

	CheckTestInt(t, 0, resBody.Presences[2][0])
	CheckTestInt(t, 0, resBody.Presences[2][1])
	CheckTestInt(t, 0, resBody.Presences[2][2])
	CheckTestInt(t, 0, resBody.Presences[2][3])
	CheckTestInt(t, 0, resBody.Presences[2][4])
	CheckTestInt(t, 0, resBody.Presences[2][5])
	CheckTestInt(t, 0, resBody.Presences[2][6])
	CheckTestInt(t, 0, resBody.Presences[2][7])
}

func TestBookingsUserConcurrentOk(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "50")
	GetSettingsRepository().Set(org.ID, SettingMaxConcurrentBookingsPerUser.Name, "1")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 10,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)
	s3 := &Space{Name: "Test 3", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s3)
	s4 := &Space{Name: "Test 4", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s4)
	s5 := &Space{Name: "Test 5", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s5)

	// all with overlap

	// user one books
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user two books
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T16:00:00+02:00\", \"leave\": \"2030-09-01T19:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user one books another away from first
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T20:00:00+02:00\", \"leave\": \"2030-09-01T20:25:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user one books another with start as another ends, this should be ok
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T12:00:00+02:00\", \"leave\": \"2030-09-01T15:25:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user one books another bordering with start time, this should be ok
	payload = "{\"spaceId\": \"" + s5.ID + "\", \"enter\": \"2030-09-01T05:00:00+02:00\", \"leave\": \"2030-09-01T07:30:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingsUserConcurrentExceedLimit(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "50")
	GetSettingsRepository().Set(org.ID, SettingMaxConcurrentBookingsPerUser.Name, "2")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 10,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)
	s3 := &Space{Name: "Test 3", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s3)
	s4 := &Space{Name: "Test 4", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s4)
	s5 := &Space{Name: "Test 5", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s5)

	// all with overlap

	// user one books
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user two books
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T16:00:00+02:00\", \"leave\": \"2030-09-01T19:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user one books another with overlap
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T11:30:00+02:00\", \"leave\": \"2030-09-01T15:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// border start
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T06:00:00+02:00\", \"leave\": \"2030-09-01T11:40:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// border end
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T11:50:00+02:00\", \"leave\": \"2030-09-01T14:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// surround
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T06:00:00+02:00\", \"leave\": \"2030-09-01T13:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// within
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T09:00:00+02:00\", \"leave\": \"2030-09-01T11:31:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsUserConcurrentNoLimit(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "50")
	GetSettingsRepository().Set(org.ID, SettingMaxConcurrentBookingsPerUser.Name, "0")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 10,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)
	s3 := &Space{Name: "Test 3", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s3)
	s4 := &Space{Name: "Test 4", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s4)
	s5 := &Space{Name: "Test 5", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s5)

	// all with overlap

	// user one books
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user two books
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T16:00:00+02:00\", \"leave\": \"2030-09-01T19:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user one books some more, plenty more, no errors
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	payload = "{\"spaceId\": \"" + s5.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestBookingsUserConcurrentLimitOkOnUpdate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "50")
	GetSettingsRepository().Set(org.ID, SettingMaxConcurrentBookingsPerUser.Name, "2")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 10,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)
	s3 := &Space{Name: "Test 3", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s3)
	s4 := &Space{Name: "Test 4", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s4)
	s5 := &Space{Name: "Test 5", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s5)

	// all with overlap

	// user one books
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user two books
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T16:00:00+02:00\", \"leave\": \"2030-09-01T19:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user one books another with overlap
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T11:30:00+02:00\", \"leave\": \"2030-09-01T15:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user one books another with different overlap
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T08:00:00+02:00\", \"leave\": \"2030-09-01T11:25:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// user moves last booking, still within the concurrency rules
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T07:00:00+02:00\", \"leave\": \"2030-09-01T11:15:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestBookingsUserConcurrentLimitExceededOnUpdate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "50")
	GetSettingsRepository().Set(org.ID, SettingMaxConcurrentBookingsPerUser.Name, "2")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)
	adminUser := CreateTestUserOrgAdmin(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 10,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	s2 := &Space{Name: "Test 2", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s2)
	s3 := &Space{Name: "Test 3", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s3)
	s4 := &Space{Name: "Test 4", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s4)
	s5 := &Space{Name: "Test 5", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s5)

	// all with overlap

	// user one books
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user two books
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-01T16:00:00+02:00\", \"leave\": \"2030-09-01T19:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user one books another with overlap
	payload = "{\"spaceId\": \"" + s3.ID + "\", \"enter\": \"2030-09-01T11:30:00+02:00\", \"leave\": \"2030-09-01T15:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// user one books another with different overlap
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T08:00:00+02:00\", \"leave\": \"2030-09-01T11:25:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// user moves last booking, now overlaps with 2 previous
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T11:00:00+02:00\", \"leave\": \"2030-09-01T13:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingMaxConcurrentForUser), res.Header().Get("X-Error-Code"))

	// admin move last booking, now overlaps with 2 previous, but should be ok
	payload = "{\"spaceId\": \"" + s4.ID + "\", \"enter\": \"2030-09-01T11:00:00+02:00\", \"leave\": \"2030-09-01T13:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, adminUser.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestBookingsNonExistingUsers(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingAllowBookingsNonExistingUsers.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	user := CreateTestUserInOrg(org)
	adminUser := CreateTestUserOrgAdmin(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 10,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	// admin books
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"userEmail\": \"noobie@test.com\", \"enter\": \"2030-09-01T07:30:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", adminUser.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	bookingID := res.Header().Get("X-Object-Id")

	// modify to another user
	payload = "{\"spaceId\": \"" + s1.ID + "\", \"userEmail\": \"noobie2@test.com\", \"enter\": \"2030-09-02T11:00:00+02:00\", \"leave\": \"2030-09-02T13:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+bookingID, adminUser.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// user books
	payload = "{\"spaceId\": \"" + s1.ID + "\", \"userEmail\": \"noobie3@test.com\", \"enter\": \"2030-09-03T07:30:00+02:00\", \"leave\": \"2030-09-03T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// user tries to overtake foreign booking
	payload = "{\"spaceId\": \"" + s1.ID + "\", \"userEmail\": \"" + user.Email + "\", \"enter\": \"2030-09-01T11:00:00+02:00\", \"leave\": \"2030-09-01T13:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+bookingID, user.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// user books normal
	payload = "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-04T07:30:00+02:00\", \"leave\": \"2030-09-04T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	bookingID = res.Header().Get("X-Object-Id")

	// user tries to change to new user
	payload = "{\"spaceId\": \"" + s1.ID + "\", \"userEmail\": \"noobie4@test.com\", \"enter\": \"2030-09-04T07:30:00+02:00\", \"leave\": \"2030-09-04T12:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+bookingID, user.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// user tries to change to existing user
	payload = "{\"spaceId\": \"" + s1.ID + "\", \"userEmail\": \"noobie@test.com\", \"enter\": \"2030-09-04T07:30:00+02:00\", \"leave\": \"2030-09-04T12:00:00+02:00\"}"
	req = NewHTTPRequest("PUT", "/booking/"+bookingID, user.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// disallow feature
	GetSettingsRepository().Set(org.ID, SettingAllowBookingsNonExistingUsers.Name, "0")

	payload = "{\"spaceId\": \"" + s1.ID + "\", \"userEmail\": \"noobie5@test.com\", \"enter\": \"2030-09-05T07:30:00+02:00\", \"leave\": \"2030-09-05T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", adminUser.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

}

func TestBookingsListUnauthorized(t *testing.T) {
	ClearTestDB()
	// No auth token → should get 401
	req := NewHTTPRequest("GET", "/booking/", "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestBookingsFilter(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 10,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	// Create a booking
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\"}"
	req := NewHTTPRequest("POST", "/booking/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Filter bookings as admin
	start := "2030-01-01T00:00:00.000000000Z"
	end := "2030-12-31T23:59:59.000000000Z"
	req = NewHTTPRequest("GET", "/booking/filter/?start="+url.QueryEscape(start)+"&end="+url.QueryEscape(end), admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 1 {
		t.Fatalf("Expected 1 booking in filter result, got %d", len(resBody))
	}
}

func TestBookingsFilterForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	start := "2030-01-01T00:00:00.000000000Z"
	end := "2030-12-31T23:59:59.000000000Z"
	req := NewHTTPRequest("GET", "/booking/filter/?start="+url.QueryEscape(start)+"&end="+url.QueryEscape(end), user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsFilterBadRequest(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	// Missing start/end params → 400
	req := NewHTTPRequest("GET", "/booking/filter/", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsFilterMultipleUsers(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)
	user3 := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	CreateTestBooking9To5(user1, space, 1)
	CreateTestBooking9To5(user2, space, 2)
	CreateTestBooking9To5(user3, space, 3)

	start := time.Now().UTC().Format(time.RFC3339Nano)
	end := time.Now().Add(7 * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	base := "/booking/filter/?start=" + url.QueryEscape(start) + "&end=" + url.QueryEscape(end)

	req := NewHTTPRequest("GET", base+"&user="+url.QueryEscape(user1.Email)+"&user="+url.QueryEscape(strings.ToUpper(user2.Email)), admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 2, len(resBody))
	for _, b := range resBody {
		if b.UserID != user1.ID && b.UserID != user2.ID {
			t.Fatalf("Unexpected booking for user %s", b.UserID)
		}
	}

	req = NewHTTPRequest("GET", base+"&user="+url.QueryEscape(user1.Email)+"&user="+url.QueryEscape(user1.Email), admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	resBody = nil
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 1, len(resBody))

	req = NewHTTPRequest("GET", base, admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	resBody = nil
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 3, len(resBody))
}

func TestBookingsFilterSubject(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	b1 := CreateTestBooking9To5(user, space, 1)
	b1.Subject = "Team Meeting"
	GetBookingRepository().Update(b1)
	CreateTestBooking9To5(user, space, 2)

	start := time.Now().UTC().Format(time.RFC3339Nano)
	end := time.Now().Add(7 * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	base := "/booking/filter/?start=" + url.QueryEscape(start) + "&end=" + url.QueryEscape(end)

	req := NewHTTPRequest("GET", base+"&subject="+url.QueryEscape("team meet"), admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 1, len(resBody))
	CheckTestString(t, b1.ID, resBody[0].ID)

	req = NewHTTPRequest("GET", base+"&subject=unknown", admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	resBody = nil
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 0, len(resBody))

	req = NewHTTPRequest("GET", "/booking/current/?subject=meeting", user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsFilterMultipleUsersForeignOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	org2 := CreateTestOrg("other.com")
	admin := CreateTestUserOrgAdmin(org)
	user1 := CreateTestUserInOrg(org)
	foreignUser := CreateTestUserInOrgDomain(org2, "other.com")

	start := "2030-01-01T00:00:00.000000000Z"
	end := "2030-12-31T23:59:59.000000000Z"
	base := "/booking/filter/?start=" + url.QueryEscape(start) + "&end=" + url.QueryEscape(end)
	req := NewHTTPRequest("GET", base+"&user="+url.QueryEscape(user1.Email)+"&user="+url.QueryEscape(foreignUser.Email), admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	req = NewHTTPRequest("GET", "/booking/current/?user="+url.QueryEscape(user1.Email)+"&user="+url.QueryEscape(foreignUser.Email), admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsCurrent(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	req := NewHTTPRequest("GET", "/booking/current/", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if resBody == nil {
		t.Fatal("Expected non-nil array")
	}
}

func TestBookingsCurrentForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	req := NewHTTPRequest("GET", "/booking/current/", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsPendingApprovalsCount(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	req := NewHTTPRequest("GET", "/booking/pendingapprovals/count", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetPendingApprovalsCountResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if resBody == nil {
		t.Fatal("Expected pending approvals count response")
	}
}

func TestBookingsPendingApprovalsCountForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	req := NewHTTPRequest("GET", "/booking/pendingapprovals/count", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsPendingApprovalsList(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	req := NewHTTPRequest("GET", "/booking/pendingapprovals/", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if resBody == nil {
		t.Fatal("Expected non-nil array")
	}
}

func TestBookingsPendingApprovalsListForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	req := NewHTTPRequest("GET", "/booking/pendingapprovals/", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsGetICal(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 10,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\"}"
	req := NewHTTPRequest("POST", "/booking/", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Get iCal as the booking owner
	req = NewHTTPRequest("GET", "/booking/"+id+"/ical", user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	contentType := res.Header().Get("Content-Type")
	if contentType != "text/calendar" {
		t.Fatalf("Expected Content-Type text/calendar, got %s", contentType)
	}
}

func TestBookingsGetICalNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	req := NewHTTPRequest("GET", "/booking/"+uuid.New().String()+"/ical", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestBookingsGetICalForeignUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 10,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	// user1 creates a booking
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// user2 tries to get user1's iCal → should be forbidden
	req = NewHTTPRequest("GET", "/booking/"+id+"/ical", user2.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsApproveNonApprover(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	adminUser := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelWrite,
	})
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")

	// Create a group with an approver that is NOT adminUser
	group := &Group{
		Name:           "Approver Group",
		OrganizationID: org.ID,
	}
	GetGroupRepository().Create(group)
	approver := CreateTestUserOrgAdmin(org)
	GetGroupRepository().AddMembers(group, []string{approver.ID})

	l := &Location{
		Name:           "Test",
		OrganizationID: org.ID,
		Enabled:        true,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)
	GetSpaceRepository().AddApprovers(s1, []string{group.ID})

	// Admin user creates a booking
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\"}"
	req := NewHTTPRequest("POST", "/booking/", adminUser.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// adminUser tries to approve, but is not in the approver group → 403
	payload = `{"approved": true}`
	req = NewHTTPRequest("POST", "/booking/"+id+"/approve", adminUser.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsApproveNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	payload := `{"approved": true}`
	req := NewHTTPRequest("POST", "/booking/"+uuid.New().String()+"/approve", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestBookingsPresenceReportForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	now := time.Now()
	start := now.Format(JsDateTimeFormatWithTimezone)
	end := now.Add(24 * time.Hour).Format(JsDateTimeFormatWithTimezone)
	req := NewHTTPRequest("GET", "/booking/report/presence/?start="+url.QueryEscape(start)+"&end="+url.QueryEscape(end), user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestBookingsPresenceReportInvalidRange(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	now := time.Now()
	// Range > 31 days
	start := now.Format(JsDateTimeFormatWithTimezone)
	end := now.Add(32 * 24 * time.Hour).Format(JsDateTimeFormatWithTimezone)
	req := NewHTTPRequest("GET", "/booking/report/presence/?start="+url.QueryEscape(start)+"&end="+url.QueryEscape(end), admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsApproveLeaveInPastMoreThan24h(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	adminUser := CreateTestUserOrgAdmin(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")

	group := CreateTestGroup(org, adminUser)
	_, space := CreateTestLocationAndSpace(org)
	if err := GetSpaceRepository().AddApprovers(space, []string{group.ID}); err != nil {
		t.Fatal(err)
	}

	booking := CreateTestBooking9To5(adminUser, space, -2)

	// Approve must fail because leave is more than 24h in the past
	req := NewHTTPRequest("POST", "/booking/"+booking.ID+"/approve", adminUser.ID, bytes.NewBufferString(`{"approved": true}`))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsApproveLeaveWithin24hInPast(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	adminUser := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(adminUser.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")

	group := CreateTestGroup(org, adminUser)
	_, space := CreateTestLocationAndSpace(org)
	if err := GetSpaceRepository().AddApprovers(space, []string{group.ID}); err != nil {
		t.Fatal(err)
	}

	// Leave is 12h in the past — within the 24h window, approval must succeed
	booking := &Booking{
		UserID:  loginResponse.UserID,
		SpaceID: space.ID,
		Enter:   time.Now().Add(-13 * time.Hour).UTC(),
		Leave:   time.Now().Add(-12 * time.Hour).UTC(),
	}
	if err := GetBookingRepository().Create(booking); err != nil {
		t.Fatal(err)
	}

	req := NewHTTPRequest("POST", "/booking/"+booking.ID+"/approve", adminUser.ID, bytes.NewBufferString(`{"approved": true}`))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

// TestBookingsMaxBookingsPerUserRaceCondition fires many concurrent booking
// creations for the same user, well above SettingMaxBookingsPerUser. Without
// a lock serializing the check (current booking count) and the insert, every
// request can read the count before any of them commits, so all of them pass
// the check and the limit is not enforced.
func TestBookingsMaxBookingsPerUserRaceCondition(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	limit := 3
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, strconv.Itoa(limit))
	user := CreateTestUserInOrg(org)

	l := &Location{
		Name:           "Test",
		OrganizationID: org.ID,
		Enabled:        true,
	}
	GetLocationRepository().Create(l)

	numAttempts := 15
	spaces := make([]*Space, numAttempts)
	for i := 0; i < numAttempts; i++ {
		s := &Space{Name: fmt.Sprintf("Space %d", i), LocationID: l.ID, Enabled: true}
		GetSpaceRepository().Create(s)
		spaces[i] = s
	}

	var wg sync.WaitGroup
	wg.Add(numAttempts)
	codes := make([]int, numAttempts)
	for i := 0; i < numAttempts; i++ {
		go func(i int) {
			defer wg.Done()
			// Distinct, non-overlapping days/spaces so nothing but the
			// per-user booking count limit can reject a request.
			enter := time.Now().Add(time.Hour * 24 * time.Duration(i+1)).UTC()
			leave := enter.Add(time.Hour * 2)
			payload := fmt.Sprintf(`{"spaceId": "%s", "enter": "%s", "leave": "%s"}`,
				spaces[i].ID, enter.Format(time.RFC3339), leave.Format(time.RFC3339))
			req := NewHTTPRequest("POST", "/booking/", user.ID, bytes.NewBufferString(payload))
			res := ExecuteTestRequest(req)
			codes[i] = res.Code
		}(i)
	}
	wg.Wait()

	successCount := 0
	for _, code := range codes {
		if code == http.StatusCreated {
			successCount++
		}
	}
	CheckTestInt(t, limit, successCount)

	bookings, err := GetBookingRepository().GetAllByUser(user.ID, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, limit, len(bookings))
}

// TestBookingsMaxConcurrentPerUserRaceCondition fires many concurrent
// booking creations for the same user and overlapping time range, well
// above SettingMaxConcurrentBookingsPerUser. This exercises the same
// check-then-insert race as above, but for the per-user concurrency limit
// instead of the total booking count.
func TestBookingsMaxConcurrentPerUserRaceCondition(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
	limit := 3
	GetSettingsRepository().Set(org.ID, SettingMaxConcurrentBookingsPerUser.Name, strconv.Itoa(limit))
	user := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 1000,
		OrganizationID:        org.ID,
		Enabled:               true,
	}
	GetLocationRepository().Create(l)

	numAttempts := 15
	spaces := make([]*Space, numAttempts)
	for i := 0; i < numAttempts; i++ {
		s := &Space{Name: fmt.Sprintf("Space %d", i), LocationID: l.ID, Enabled: true}
		GetSpaceRepository().Create(s)
		spaces[i] = s
	}

	enter := time.Now().Add(time.Hour * 24 * 7).UTC()
	leave := enter.Add(time.Hour * 2)

	var wg sync.WaitGroup
	wg.Add(numAttempts)
	codes := make([]int, numAttempts)
	for i := 0; i < numAttempts; i++ {
		go func(i int) {
			defer wg.Done()
			// Same overlapping time range, different spaces: only the
			// per-user concurrency limit should reject any of these.
			payload := fmt.Sprintf(`{"spaceId": "%s", "enter": "%s", "leave": "%s"}`,
				spaces[i].ID, enter.Format(time.RFC3339), leave.Format(time.RFC3339))
			req := NewHTTPRequest("POST", "/booking/", user.ID, bytes.NewBufferString(payload))
			res := ExecuteTestRequest(req)
			codes[i] = res.Code
		}(i)
	}
	wg.Wait()

	successCount := 0
	for _, code := range codes {
		if code == http.StatusCreated {
			successCount++
		}
	}
	CheckTestInt(t, limit, successCount)
}

// TestBookingsApproveCrossTenant proves (and, once fixed, guards against)
// CWE-285/CWE-639: an approvals admin of org A must not be able to approve
// or decline a pending booking belonging to org B just by putting org B's
// booking ID in the URL, even when org B's space has no approver group
// configured (which would otherwise trivially satisfy the approver check).
func TestBookingsApproveCrossTenant(t *testing.T) {
	ClearTestDB()
	victimOrg := CreateTestOrg("victim.com")
	victimUser := CreateTestUserInOrg(victimOrg)
	victimLocation, victimSpace := CreateTestLocationAndSpace(victimOrg)
	_ = victimLocation
	victimBooking := CreateTestBooking9To5(victimUser, victimSpace, 1)

	attackerOrg := CreateTestOrg("attacker.com")
	attackerAdmin := CreateTestUserWithPermissions(attackerOrg, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelAdmin,
	})

	payload := `{"approved": true}`
	req := NewHTTPRequest("POST", "/booking/"+victimBooking.ID+"/approve", attackerAdmin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	still, err := GetBookingRepository().GetOne(victimBooking.ID)
	if err != nil {
		t.Fatal("victim booking must not have been deleted")
	}
	if still.Approved {
		t.Fatal("victim booking must not have been approved by a cross-tenant caller")
	}
}

func TestBookingsNoConflictBackToBack(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	_, space := CreateTestLocationAndSpace(org)

	// Create #1
	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T09:00:00+02:00\", \"leave\": \"2030-09-01T12:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create #2, starting exactly when #1 ends
	payload = "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T12:00:00+02:00\", \"leave\": \"2030-09-01T15:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create #3, ending exactly when #1 starts
	payload = "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T07:00:00+02:00\", \"leave\": \"2030-09-01T09:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create #4, overlapping #2 by one minute
	payload = "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T14:59:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
}

func TestBookingsApproveAdminLevelWithoutGroupMembership(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	approvalAdmin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelAdmin,
	})
	group := &Group{Name: "Approver Group", OrganizationID: org.ID}
	GetGroupRepository().Create(group)
	_, space := CreateTestLocationAndSpace(org)
	GetSpaceRepository().AddApprovers(space, []string{group.ID})
	booking := CreateTestBooking9To5(user, space, 1)

	payload := `{"approved": true}`
	req := NewHTTPRequest("POST", "/booking/"+booking.ID+"/approve", approvalAdmin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	approved, err := GetBookingRepository().GetOne(booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestBool(t, true, approved.Approved)
}

func TestBookingsPendingApprovalsByLevel(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	groupApprover := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelWrite,
	})
	approvalAdmin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelAdmin,
	})
	group1 := &Group{Name: "Group 1", OrganizationID: org.ID}
	GetGroupRepository().Create(group1)
	GetGroupRepository().AddMembers(group1, []string{groupApprover.ID})
	group2 := &Group{Name: "Group 2", OrganizationID: org.ID}
	GetGroupRepository().Create(group2)
	_, space1 := CreateTestLocationAndSpace(org)
	GetSpaceRepository().AddApprovers(space1, []string{group1.ID})
	_, space2 := CreateTestLocationAndSpace(org)
	GetSpaceRepository().AddApprovers(space2, []string{group2.ID})
	booking1 := CreateTestBooking9To5(user, space1, 1)
	booking2 := CreateTestBooking9To5(user, space2, 1)

	otherOrg := CreateTestOrg("other.com")
	_, otherSpace := CreateTestLocationAndSpace(otherOrg)
	CreateTestBooking9To5(CreateTestUserInOrg(otherOrg), otherSpace, 1)

	getPending := func(userID string) ([]*GetBookingResponse, int) {
		req := NewHTTPRequest("GET", "/booking/pendingapprovals/", userID, nil)
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusOK, res.Code)
		var list []*GetBookingResponse
		json.Unmarshal(res.Body.Bytes(), &list)
		req = NewHTTPRequest("GET", "/booking/pendingapprovals/count", userID, nil)
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusOK, res.Code)
		var count *GetPendingApprovalsCountResponse
		json.Unmarshal(res.Body.Bytes(), &count)
		return list, count.Count
	}

	list, count := getPending(groupApprover.ID)
	CheckTestInt(t, 1, len(list))
	CheckTestInt(t, 1, count)
	CheckTestString(t, booking1.ID, list[0].ID)

	list, count = getPending(approvalAdmin.ID)
	CheckTestInt(t, 2, len(list))
	CheckTestInt(t, 2, count)
	ids := []string{list[0].ID, list[1].ID}
	if !slices.Contains(ids, booking1.ID) || !slices.Contains(ids, booking2.ID) {
		t.Fatalf("expected bookings %s and %s, got %v", booking1.ID, booking2.ID, ids)
	}

	payload := `{"approved": true}`
	req := NewHTTPRequest("POST", "/booking/"+booking2.ID+"/approve", groupApprover.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func setupBookingUpdateApprovalTest(t *testing.T) (*User, *Space, *Space) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	location, freeSpace := CreateTestLocationAndSpace(org)
	approvalSpace := &Space{Name: "Approval", LocationID: location.ID, Enabled: true}
	if err := GetSpaceRepository().Create(approvalSpace); err != nil {
		t.Fatal(err)
	}
	group := CreateTestGroup(org, CreateTestUserInOrg(org))
	if err := GetSpaceRepository().AddApprovers(approvalSpace, []string{group.ID}); err != nil {
		t.Fatal(err)
	}
	return user, freeSpace, approvalSpace
}

func createAndUpdateTestBooking(t *testing.T, user *User, spaceID, newSpaceID, newDay string) string {
	payload := `{"spaceId": "` + spaceID + `", "enter": "2030-09-01T08:30:00Z", "leave": "2030-09-01T17:00:00Z"}`
	res := ExecuteTestRequest(NewHTTPRequest("POST", "/booking/", user.ID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")
	payload = `{"spaceId": "` + newSpaceID + `", "enter": "2030-09-` + newDay + `T08:30:00Z", "leave": "2030-09-` + newDay + `T17:00:00Z"}`
	res = ExecuteTestRequest(NewHTTPRequest("PUT", "/booking/"+id, user.ID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	return id
}

func TestBookingsUpdateIntoApprovalSpaceResetsApproval(t *testing.T) {
	user, freeSpace, approvalSpace := setupBookingUpdateApprovalTest(t)
	id := createAndUpdateTestBooking(t, user, freeSpace.ID, approvalSpace.ID, "01")
	e, _ := GetBookingRepository().GetOne(id)
	CheckTestBool(t, false, e.Approved)
}

func TestBookingsUpdateTimeInApprovalSpaceResetsApproval(t *testing.T) {
	user, _, approvalSpace := setupBookingUpdateApprovalTest(t)
	payload := `{"spaceId": "` + approvalSpace.ID + `", "enter": "2030-09-01T08:30:00Z", "leave": "2030-09-01T17:00:00Z"}`
	res := ExecuteTestRequest(NewHTTPRequest("POST", "/booking/", user.ID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")
	e, _ := GetBookingRepository().GetOne(id)
	e.Approved = true
	GetBookingRepository().Update(&e.Booking)

	payload = `{"spaceId": "` + approvalSpace.ID + `", "enter": "2030-09-02T08:30:00Z", "leave": "2030-09-02T17:00:00Z"}`
	res = ExecuteTestRequest(NewHTTPRequest("PUT", "/booking/"+id, user.ID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	e, _ = GetBookingRepository().GetOne(id)
	CheckTestBool(t, false, e.Approved)
}

func TestBookingsUpdateUnchangedKeepsApproval(t *testing.T) {
	user, _, approvalSpace := setupBookingUpdateApprovalTest(t)
	payload := `{"spaceId": "` + approvalSpace.ID + `", "enter": "2030-09-01T08:30:00Z", "leave": "2030-09-01T17:00:00Z"}`
	res := ExecuteTestRequest(NewHTTPRequest("POST", "/booking/", user.ID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")
	e, _ := GetBookingRepository().GetOne(id)
	e.Approved = true
	GetBookingRepository().Update(&e.Booking)

	payload = `{"spaceId": "` + approvalSpace.ID + `", "enter": "2030-09-01T08:30:00Z", "leave": "2030-09-01T17:00:00Z", "subject": "Changed"}`
	res = ExecuteTestRequest(NewHTTPRequest("PUT", "/booking/"+id, user.ID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	e, _ = GetBookingRepository().GetOne(id)
	CheckTestBool(t, true, e.Approved)
}

func TestBookingsUpdateOutOfApprovalSpaceApproves(t *testing.T) {
	user, freeSpace, approvalSpace := setupBookingUpdateApprovalTest(t)
	id := createAndUpdateTestBooking(t, user, approvalSpace.ID, freeSpace.ID, "01")
	e, _ := GetBookingRepository().GetOne(id)
	CheckTestBool(t, true, e.Approved)
}

func TestBookingsUpdateWithinFreeSpaceStaysApproved(t *testing.T) {
	user, freeSpace, _ := setupBookingUpdateApprovalTest(t)
	id := createAndUpdateTestBooking(t, user, freeSpace.ID, freeSpace.ID, "02")
	e, _ := GetBookingRepository().GetOne(id)
	CheckTestBool(t, true, e.Approved)
}

// newFakeCalDavServer answers CalDAV discovery requests and records the paths
// of all DELETE requests it receives.
func newFakeCalDavServer(t *testing.T) (*httptest.Server, chan string) {
	deleted := make(chan string, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PROPFIND":
			w.Header().Set("Content-Type", "application/xml; charset=utf-8")
			w.WriteHeader(http.StatusMultiStatus)
			fmt.Fprintf(w, `<?xml version="1.0" encoding="utf-8"?>
<d:multistatus xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav">
  <d:response>
    <d:href>%s</d:href>
    <d:propstat>
      <d:prop>
        <d:current-user-principal><d:href>/principal/</d:href></d:current-user-principal>
        <c:calendar-home-set><d:href>/calendars/</d:href></c:calendar-home-set>
      </d:prop>
      <d:status>HTTP/1.1 200 OK</d:status>
    </d:propstat>
  </d:response>
</d:multistatus>`, r.URL.Path)
		case http.MethodDelete:
			deleted <- r.URL.Path
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusCreated)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, deleted
}

func setTestCalDavPreferences(t *testing.T, user *User, srvURL string) {
	pass, err := EncryptString("pass")
	if err != nil {
		t.Fatal(err)
	}
	GetUserPreferencesRepository().Set(user.ID, PreferenceCalDAVURL.Name, srvURL+"/")
	GetUserPreferencesRepository().Set(user.ID, PreferenceCalDAVUser.Name, "user")
	GetUserPreferencesRepository().Set(user.ID, PreferenceCalDAVPass.Name, pass)
	GetUserPreferencesRepository().Set(user.ID, PreferenceCalDAVPath.Name, "/calendars/")
}

func TestBookingsUpdateUserAndResetApprovalDeletesOldUsersCalDavEvent(t *testing.T) {
	oldUser, _, approvalSpace := setupBookingUpdateApprovalTest(t)
	org, _ := GetOrganizationRepository().GetOne(oldUser.OrganizationID)
	admin := CreateTestUserOrgAdmin(org)
	newUser := CreateTestUserInOrg(org)
	oldSrv, oldDeleted := newFakeCalDavServer(t)
	newSrv, newDeleted := newFakeCalDavServer(t)
	setTestCalDavPreferences(t, oldUser, oldSrv.URL)
	setTestCalDavPreferences(t, newUser, newSrv.URL)

	e := &Booking{
		UserID:   oldUser.ID,
		SpaceID:  approvalSpace.ID,
		Enter:    time.Date(2030, 9, 1, 8, 30, 0, 0, time.UTC),
		Leave:    time.Date(2030, 9, 1, 17, 0, 0, 0, time.UTC),
		Approved: true,
	}
	if err := GetBookingRepository().Create(e); err != nil {
		t.Fatal(err)
	}
	if err := GetBookingRepository().UpdateCalDavID(e.ID, "old-event"); err != nil {
		t.Fatal(err)
	}

	payload := `{"spaceId": "` + approvalSpace.ID + `", "enter": "2030-09-02T08:30:00Z", "leave": "2030-09-02T17:00:00Z", "userEmail": "` + newUser.Email + `"}`
	res := ExecuteTestRequest(NewHTTPRequest("PUT", "/booking/"+e.ID, admin.ID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	updated, _ := GetBookingRepository().GetOne(e.ID)
	CheckTestBool(t, false, updated.Approved)
	CheckTestString(t, newUser.ID, updated.UserID)

	done := make(chan struct{})
	service.GetBookingService().EnqueueLifecycleEffect(e.ID, func() { close(done) })
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("lifecycle effects did not finish")
	}
	select {
	case p := <-oldDeleted:
		CheckTestString(t, "/calendars/old-event.ics", p)
	default:
		t.Fatal("expected CalDAV event to be deleted from the previous user's calendar")
	}
	select {
	case p := <-newDeleted:
		t.Fatalf("unexpected CalDAV delete in the new user's calendar: %s", p)
	default:
	}
}

func TestCannotUpdateBookingIntoDisabledSpaceOrLocation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	adminLogin := LoginTestUser(admin.ID)
	location, space := CreateTestLocationAndSpace(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"subject\": \"Test Event\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// disable space after booking exists
	space.Enabled = false
	GetSpaceRepository().Update(space)

	// retime by regular user - should fail
	payload = "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-02T08:30:00Z\", \"leave\": \"2030-09-02T17:00:00Z\", \"subject\": \"Test Event\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// area admin may still update (same as create)
	req = NewHTTPRequest("PUT", "/booking/"+id, adminLogin.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// re-enable space, disable location - should fail for regular user
	space.Enabled = true
	GetSpaceRepository().Update(space)
	location.Enabled = false
	GetLocationRepository().Update(location)
	req = NewHTTPRequest("PUT", "/booking/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// re-enable location - update succeeds again
	location.Enabled = true
	GetLocationRepository().Update(location)
	req = NewHTTPRequest("PUT", "/booking/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestCannotUpdateBookingWithBlankRequiredSubject(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)
	_, space := CreateTestLocationAndSpace(org)
	space.RequireSubject = true
	GetSpaceRepository().Update(space)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	payload := "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"subject\": \"Test Event\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// blank subject - should fail
	payload = "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"subject\": \"\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeBookingSubjectRequired), res.Header().Get("X-Error-Code"))

	// valid subject - should succeed
	payload = "{\"spaceId\": \"" + space.ID + "\", \"enter\": \"2030-09-01T08:30:00Z\", \"leave\": \"2030-09-01T17:00:00Z\", \"subject\": \"New subject\"}"
	req = NewHTTPRequest("PUT", "/booking/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

// A plugin vetoing a booking must reject it on creation, and, if approval is
// required, on approval too: the plugin is asked in both situations.
func TestBookingsRejectedByPlugin(t *testing.T) {
	ClearTestDB()
	defer ResetPluginsForTest()
	org := CreateTestOrg("test.com")
	adminUser := CreateTestUserOrgAdmin(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	group := &Group{Name: "Group 1", OrganizationID: org.ID}
	GetGroupRepository().Create(group)
	GetGroupRepository().AddMembers(group, []string{adminUser.ID})
	location := &Location{Name: "Location 1", OrganizationID: org.ID, Enabled: true}
	if err := GetLocationRepository().Create(location); err != nil {
		t.Fatal(err)
	}
	space := &Space{Name: "H234", Width: 200, Height: 300, LocationID: location.ID, Enabled: true}
	if err := GetSpaceRepository().Create(space); err != nil {
		t.Fatal(err)
	}
	plugin := &fakeBookingValidatorPlugin{}
	RegisterPlugin(plugin)

	payload := `{"spaceId": "` + space.ID + `", "enter": "2030-09-01T08:30:00Z", "leave": "2030-09-01T17:00:00Z"}`

	// Rejected on creation
	plugin.reject = true
	req := NewHTTPRequest("POST", "/booking/", adminUser.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
	CheckTestString(t, strconv.Itoa(service.BookingCodeRejectedByPlugin), res.Header().Get("X-Error-Code"))
	if len(plugin.calls) != 1 || plugin.calls[0].BookingID != "" || plugin.calls[0].SpaceID != space.ID {
		t.Fatalf("unexpected validation calls: %+v", plugin.calls)
	}
	conflicts, _ := GetBookingRepository().GetConflicts(space.ID, time.Date(2030, 9, 1, 8, 30, 0, 0, time.UTC), time.Date(2030, 9, 1, 17, 0, 0, 0, time.UTC), "")
	CheckTestInt(t, 0, len(conflicts))

	// Accepted on creation, approval required
	GetSpaceRepository().AddApprovers(space, []string{group.ID})
	plugin.reject = false
	req = NewHTTPRequest("POST", "/booking/", adminUser.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Rejected on approval: stays unapproved
	plugin.reject = true
	req = NewHTTPRequest("POST", "/booking/"+id+"/approve", adminUser.ID, bytes.NewBufferString(`{"approved": true}`))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
	if last := plugin.calls[len(plugin.calls)-1]; last.BookingID != id {
		t.Fatalf("approval validation did not carry the booking id: %+v", last)
	}
	e, _ := GetBookingRepository().GetOne(id)
	CheckTestBool(t, false, e.Approved)

	// Accepted on approval
	plugin.reject = false
	req = NewHTTPRequest("POST", "/booking/"+id+"/approve", adminUser.ID, bytes.NewBufferString(`{"approved": true}`))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	e, _ = GetBookingRepository().GetOne(id)
	CheckTestBool(t, true, e.Approved)
}

// Plugins are asked when a booking is moved to another time frame, but not
// when only other fields (e.g. the subject) change.
func TestBookingsUpdateRejectedByPlugin(t *testing.T) {
	ClearTestDB()
	defer ResetPluginsForTest()
	org := CreateTestOrg("test.com")
	adminUser := CreateTestUserOrgAdmin(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	location := &Location{Name: "Location 1", OrganizationID: org.ID, Enabled: true}
	if err := GetLocationRepository().Create(location); err != nil {
		t.Fatal(err)
	}
	space := &Space{Name: "H234", Width: 200, Height: 300, LocationID: location.ID, Enabled: true}
	if err := GetSpaceRepository().Create(space); err != nil {
		t.Fatal(err)
	}
	plugin := &fakeBookingValidatorPlugin{}
	RegisterPlugin(plugin)

	body := func(subject, enter, leave string) string {
		return `{"spaceId": "` + space.ID + `", "subject": "` + subject + `", "enter": "` + enter + `", "leave": "` + leave + `"}`
	}
	req := NewHTTPRequest("POST", "/booking/", adminUser.ID, bytes.NewBufferString(body("Meeting", "2030-09-01T08:30:00Z", "2030-09-01T17:00:00Z")))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")
	plugin.calls = nil
	plugin.reject = true

	// Only the subject changes: plugin not asked
	req = NewHTTPRequest("PUT", "/booking/"+id, adminUser.ID, bytes.NewBufferString(body("Renamed", "2030-09-01T08:30:00Z", "2030-09-01T17:00:00Z")))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)
	CheckTestInt(t, 0, len(plugin.calls))

	// Moved: rejected, and the booking stays where it was
	req = NewHTTPRequest("PUT", "/booking/"+id, adminUser.ID, bytes.NewBufferString(body("Renamed", "2030-09-01T09:00:00Z", "2030-09-01T17:00:00Z")))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
	CheckTestString(t, strconv.Itoa(service.BookingCodeRejectedByPlugin), res.Header().Get("X-Error-Code"))
	CheckTestInt(t, 1, len(plugin.calls))
	CheckTestString(t, id, plugin.calls[0].BookingID)
	e, _ := GetBookingRepository().GetOne(id)
	CheckTestInt(t, 8, e.Enter.Hour())

	// Moved, accepted
	plugin.reject = false
	req = NewHTTPRequest("PUT", "/booking/"+id, adminUser.ID, bytes.NewBufferString(body("Renamed", "2030-09-01T09:00:00Z", "2030-09-01T17:00:00Z")))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)
	e, _ = GetBookingRepository().GetOne(id)
	CheckTestInt(t, 9, e.Enter.Hour())
}

// Plugins get wall-clock times labelled UTC on every path, regardless of the
// location's time zone and of whether the booking is stored already.
func TestBookingsPluginValidationTimes(t *testing.T) {
	ClearTestDB()
	defer ResetPluginsForTest()
	org := CreateTestOrg("test.com")
	adminUser := CreateTestUserOrgAdmin(org)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	group := &Group{Name: "Group 1", OrganizationID: org.ID}
	GetGroupRepository().Create(group)
	GetGroupRepository().AddMembers(group, []string{adminUser.ID})
	location := &Location{Name: "Location 1", OrganizationID: org.ID, Enabled: true, Timezone: "Europe/Berlin"}
	if err := GetLocationRepository().Create(location); err != nil {
		t.Fatal(err)
	}
	space := &Space{Name: "H234", LocationID: location.ID, Enabled: true}
	if err := GetSpaceRepository().Create(space); err != nil {
		t.Fatal(err)
	}
	GetSpaceRepository().AddApprovers(space, []string{group.ID})
	plugin := &fakeBookingValidatorPlugin{}
	RegisterPlugin(plugin)

	body := func(enter string) string {
		return `{"spaceId": "` + space.ID + `", "enter": "` + enter + `", "leave": "2030-09-01T17:00:00Z"}`
	}
	req := NewHTTPRequest("POST", "/booking/", adminUser.ID, bytes.NewBufferString(body("2030-09-01T08:30:00Z")))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")
	req = NewHTTPRequest("PUT", "/booking/"+id, adminUser.ID, bytes.NewBufferString(body("2030-09-01T09:30:00Z")))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)
	req = NewHTTPRequest("POST", "/booking/"+id+"/approve", adminUser.ID, bytes.NewBufferString(`{"approved": true}`))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	CheckTestInt(t, 3, len(plugin.calls))
	for i, want := range []string{"08:30", "09:30", "09:30"} {
		CheckTestString(t, "2030-09-01T"+want+":00Z", plugin.calls[i].Enter.Format(time.RFC3339))
		CheckTestString(t, "2030-09-01T17:00:00Z", plugin.calls[i].Leave.Format(time.RFC3339))
	}
}

func TestBookingsPast(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	past := CreateTestBooking9To5(user, space, -3)
	CreateTestBooking9To5(user, space, 3)
	CreateTestBooking9To5(user2, space, -3)

	end := time.Now().Add(7 * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	start := time.Now().Add(-30 * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	req := NewHTTPRequest("GET", "/booking/past/?start="+url.QueryEscape(start)+"&end="+url.QueryEscape(end), user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 1, len(resBody))
	CheckTestString(t, past.ID, resBody[0].ID)
}

func TestBookingsPastBadRequest(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	req := NewHTTPRequest("GET", "/booking/past/?start=x&end=y", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	start := "2020-01-01T00:00:00Z"
	end := "2022-01-01T00:00:00Z"
	req = NewHTTPRequest("GET", "/booking/past/?start="+url.QueryEscape(start)+"&end="+url.QueryEscape(end), user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestBookingsPastUnauthorized(t *testing.T) {
	ClearTestDB()
	req := NewHTTPRequest("GET", "/booking/past/?start=2020-01-01T00:00:00Z&end=2020-02-01T00:00:00Z", "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestBookingsPastPage(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	b1 := CreateTestBooking9To5(user, space, -1)
	b2 := CreateTestBooking9To5(user, space, -2)
	CreateTestBooking9To5(user, space, 1)

	req := NewHTTPRequest("GET", "/booking/past/?offset=0&limit=1", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 1, len(resBody))
	CheckTestString(t, b1.ID, resBody[0].ID)

	req = NewHTTPRequest("GET", "/booking/past/?offset=1&limit=5", user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	resBody = nil
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 1, len(resBody))
	CheckTestString(t, b2.ID, resBody[0].ID)

	for _, q := range []string{"offset=0", "offset=x&limit=5", "offset=0&limit=0", "offset=0&limit=1000"} {
		req = NewHTTPRequest("GET", "/booking/past/?"+q, user.ID, nil)
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}
}
