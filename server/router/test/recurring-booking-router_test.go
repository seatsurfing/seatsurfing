package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	"github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

func TestRecurringBookingsPrecheckFeatureDisabled(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "0")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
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

	payload := `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-09-03T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req := NewHTTPRequest("POST", "/recurring-booking/precheck", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusPaymentRequired, res.Code)
}

func TestRecurringBookingsCreateFeatureDisabled(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "0")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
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

	payload := `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-09-03T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusPaymentRequired, res.Code)
}

func TestRecurringBookingsPrecheck(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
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

	// Create booking 1
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 2
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-02T07:30:00+02:00\", \"leave\": \"2030-09-02T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	payload = `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-09-03T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req = NewHTTPRequest("POST", "/recurring-booking/precheck", user3.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []CreateRecurringBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 6, len(resBody))

	CheckTestBool(t, true, resBody[0].Success)  // 28
	CheckTestBool(t, true, resBody[1].Success)  // 29
	CheckTestBool(t, true, resBody[2].Success)  // 30
	CheckTestBool(t, true, resBody[3].Success)  // 31
	CheckTestBool(t, false, resBody[4].Success) // 01
	CheckTestBool(t, true, resBody[5].Success)  // 02
}

func TestRecurringBookingsBookableDaysRestriction(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
	user1 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true,
		BookableDays:          "1,2,3,4,5", // Monday - Friday only
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	// Daily cadence from Saturday (08-31) to Monday (09-02)
	payload := `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-31T09:00:00+02:00",
	"leave": "2030-08-31T15:00:00+02:00",
	"end": "2030-09-03T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req := NewHTTPRequest("POST", "/recurring-booking/precheck", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []CreateRecurringBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 3, len(resBody))

	CheckTestBool(t, false, resBody[0].Success) // 31 - Saturday
	CheckTestInt(t, ResponseCodeBookingInvalidWeekday, resBody[0].ErrorCode)
	CheckTestBool(t, false, resBody[1].Success) // 01 - Sunday
	CheckTestInt(t, ResponseCodeBookingInvalidWeekday, resBody[1].ErrorCode)
	CheckTestBool(t, true, resBody[2].Success) // 02 - Monday
}

func TestRecurringBookingsBlockedPeriod(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
	user1 := CreateTestUserInOrg(org)

	blockedFrom := time.Date(2030, 8, 30, 0, 0, 0, 0, time.UTC)
	blockedUntil := time.Date(2030, 8, 31, 0, 0, 0, 0, time.UTC)
	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true,
		BlockedFrom:           &blockedFrom,
		BlockedUntil:          &blockedUntil,
	}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	// Daily cadence from 08-28 to 09-02; 08-30 and 08-31 are blocked
	payload := `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-09-03T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`

	// Precheck
	req := NewHTTPRequest("POST", "/recurring-booking/precheck", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []CreateRecurringBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 6, len(resBody))
	CheckTestBool(t, true, resBody[0].Success)  // 28
	CheckTestBool(t, true, resBody[1].Success)  // 29
	CheckTestBool(t, false, resBody[2].Success) // 30
	CheckTestInt(t, ResponseCodeBookingLocationBlocked, resBody[2].ErrorCode)
	CheckTestBool(t, false, resBody[3].Success) // 31
	CheckTestInt(t, ResponseCodeBookingLocationBlocked, resBody[3].ErrorCode)
	CheckTestBool(t, true, resBody[4].Success) // 01
	CheckTestBool(t, true, resBody[5].Success) // 02

	// Create: blocked occurrences must not be persisted
	req = NewHTTPRequest("POST", "/recurring-booking/", user1.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	resBody = nil
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 6, len(resBody))
	for idx, b := range resBody {
		blocked := idx == 2 || idx == 3
		CheckTestBool(t, !blocked, b.Success)
		booking, _ := GetBookingRepository().GetOne(b.ID)
		CheckTestBool(t, !blocked, booking != nil)
		if blocked {
			CheckTestInt(t, ResponseCodeBookingLocationBlocked, b.ErrorCode)
		}
	}
}

func TestRecurringBookingsBlockedPeriodSetAfterCreation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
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

	payload := `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-09-03T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	var created []CreateRecurringBookingResponse
	json.Unmarshal(res.Body.Bytes(), &created)
	CheckTestInt(t, 6, len(created))
	for _, b := range created {
		CheckTestBool(t, true, b.Success)
	}
	first, _ := GetBookingRepository().GetOne(created[0].ID)
	recurringID := string(first.RecurringID)

	// Block 08-30 and 08-31 after the series already exists
	blockedFrom := time.Date(2030, 8, 30, 0, 0, 0, 0, time.UTC)
	blockedUntil := time.Date(2030, 8, 31, 0, 0, 0, 0, time.UTC)
	l.BlockedFrom = &blockedFrom
	l.BlockedUntil = &blockedUntil
	CheckTestIsNil(t, GetLocationRepository().Update(l))

	// Already existing occurrences are kept untouched
	for _, b := range created {
		booking, err := GetBookingRepository().GetOne(b.ID)
		CheckTestBool(t, true, err == nil && booking != nil)
	}

	// The series definition is still readable and deletable
	req = NewHTTPRequest("GET", "/recurring-booking/"+recurringID, user1.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// A new series over the same days is checked against the blocked period
	req = NewHTTPRequest("POST", "/recurring-booking/precheck", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var pre []CreateRecurringBookingResponse
	json.Unmarshal(res.Body.Bytes(), &pre)
	CheckTestInt(t, 6, len(pre))
	CheckTestInt(t, ResponseCodeBookingLocationBlocked, pre[2].ErrorCode)
	CheckTestInt(t, ResponseCodeBookingLocationBlocked, pre[3].ErrorCode)

	req = NewHTTPRequest("DELETE", "/recurring-booking/"+recurringID, user1.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestRecurringBookingsCreateDelete(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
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

	// Create booking 1
	payload := "{\"spaceId\": \"" + s1.ID + "\", \"enter\": \"2030-09-01T08:30:00+02:00\", \"leave\": \"2030-09-01T17:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Create booking 2
	payload = "{\"spaceId\": \"" + s2.ID + "\", \"enter\": \"2030-09-02T07:30:00+02:00\", \"leave\": \"2030-09-02T12:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", user2.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	payload = `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-09-03T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req = NewHTTPRequest("POST", "/recurring-booking/", user3.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	var resBody []CreateRecurringBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 6, len(resBody))

	CheckTestBool(t, true, resBody[0].Success)  // 28
	CheckTestBool(t, true, resBody[1].Success)  // 29
	CheckTestBool(t, true, resBody[2].Success)  // 30
	CheckTestBool(t, true, resBody[3].Success)  // 31
	CheckTestBool(t, false, resBody[4].Success) // 01
	CheckTestBool(t, true, resBody[5].Success)  // 02

	for idx, b := range resBody {
		if idx != 4 { // 01 is not created
			CheckTestBool(t, true, b.ID != "")
			booking, err := GetBookingRepository().GetOne(b.ID)
			CheckTestBool(t, true, err == nil)
			CheckTestBool(t, true, booking != nil)
		}
	}

	booking, _ := GetBookingRepository().GetOne(resBody[0].ID)
	req = NewHTTPRequest("DELETE", "/recurring-booking/"+string(booking.RecurringID), user3.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestRecurringBookingsDeleteRespectsMaxHoursBeforeDelete(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingAllowRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
	GetSettingsRepository().Set(org.ID, SettingEnableMaxHourBeforeDelete.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxHoursBeforeDelete.Name, "24")

	admin := CreateTestUserOrgAdmin(org)
	adminLogin := LoginTestUser(admin.ID)
	user := CreateTestUserInOrg(org)

	l := &Location{Name: "Test", OrganizationID: org.ID, Enabled: true, Timezone: "UTC"}
	GetLocationRepository().Create(l)
	s := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s)

	// Create a recurring series whose first occurrence starts in 2 hours
	// (inside the 24-hour cancellation window), recurring daily.
	enter := time.Now().UTC().Add(2 * time.Hour)
	leave := enter.Add(time.Hour)
	end := enter.Add(72 * time.Hour)
	rb := &RecurringBooking{
		UserID:  user.ID,
		SpaceID: s.ID,
		Enter:   enter,
		Leave:   leave,
		Subject: "Test",
		Cadence: CadenceDaily,
		Details: &CadenceDailyDetails{Cycle: 1},
		End:     end,
	}
	GetRecurringBookingRepository().Create(rb)
	bookings, err := GetRecurringBookingRepository().CreateBookings(rb)
	CheckTestBool(t, true, err == nil)
	for _, b := range bookings {
		b.Approved = true
		GetBookingRepository().Create(b)
	}

	// Deleting the series must be refused because the first occurrence is
	// inside the cancellation window — same rule as deleting it alone.
	req := NewHTTPRequest("DELETE", "/recurring-booking/"+rb.ID, user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// The bookings must still exist
	for _, b := range bookings {
		_, err := GetBookingRepository().GetOne(b.ID)
		CheckTestBool(t, true, err == nil)
	}

	// With "no admin restrictions" enabled, a bookings admin may delete
	// the series — same bypass as DeleteBooking grants.
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	req = NewHTTPRequest("DELETE", "/recurring-booking/"+rb.ID, adminLogin.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestRecurringBookingsGet(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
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

	payload := `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-08-30T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-ID")

	// Get the recurring booking by ID
	req = NewHTTPRequest("GET", "/recurring-booking/"+id, user1.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetRecurringBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if resBody == nil {
		t.Fatal("Expected non-nil recurring booking response")
	}
	CheckTestString(t, s1.ID, resBody.SpaceID)
}

func TestRecurringBookingsGetNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user1 := CreateTestUserInOrg(org)

	req := NewHTTPRequest("GET", "/recurring-booking/nonexistent-id", user1.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestRecurringBookingsGetForeign(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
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

	// user1 creates a recurring booking
	payload := `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-08-30T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-ID")

	// user2 tries to get user1's recurring booking → should be forbidden
	req = NewHTTPRequest("GET", "/recurring-booking/"+id, user2.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestRecurringBookingsGetICal(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
	user1 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	payload := `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-08-30T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-ID")

	// Get iCal for the recurring booking
	req = NewHTTPRequest("GET", "/recurring-booking/"+id+"/ical", user1.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	contentType := res.Header().Get("Content-Type")
	if contentType != "text/calendar" {
		t.Fatalf("Expected Content-Type text/calendar, got %s", contentType)
	}
}

func TestRecurringBookingsGetICalNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user1 := CreateTestUserInOrg(org)

	req := NewHTTPRequest("GET", "/recurring-booking/nonexistent-id/ical", user1.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestRecurringBookingsDeleteNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user1 := CreateTestUserInOrg(org)

	req := NewHTTPRequest("DELETE", "/recurring-booking/nonexistent-id", user1.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestRecurringBookingsDeleteForeign(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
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

	// user1 creates a recurring booking
	payload := `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-08-30T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-ID")

	// user2 tries to delete user1's recurring booking → should be forbidden
	req = NewHTTPRequest("DELETE", "/recurring-booking/"+id, user2.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestCannotCreateRecurringBookingsInDisabledLocation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
	user1 := CreateTestUserInOrg(org)

	location, space := CreateTestLocationAndSpace(org)

	location.Enabled = false
	GetLocationRepository().Update(location)

	payload := `{
	"spaceId": "` + space.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-08-30T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestCannotCreateRecurringBookingsInDisabledSpace(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
	user1 := CreateTestUserInOrg(org)

	_, space := CreateTestLocationAndSpace(org)

	space.Enabled = false
	GetSpaceRepository().Update(space)

	payload := `{
	"spaceId": "` + space.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-08-30T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestRecurringBookingsGetICalForeignOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
	user1 := CreateTestUserInOrg(org)

	org2 := CreateTestOrg("test2.com")
	admin2 := CreateTestUserOrgAdmin(org2)
	user2 := CreateTestUserInOrg(org)

	l := &Location{
		Name:                  "Test",
		MaxConcurrentBookings: 2,
		OrganizationID:        org.ID,
		Enabled:               true}
	GetLocationRepository().Create(l)
	s1 := &Space{Name: "Test 1", LocationID: l.ID, Enabled: true}
	GetSpaceRepository().Create(s1)

	payload := `{
	"spaceId": "` + s1.ID + `",
	"subject": "Test",
	"enter": "2030-08-28T09:00:00+02:00",
	"leave": "2030-08-28T15:00:00+02:00",
	"end": "2030-08-30T00:00:00+02:00",
	"cadence": 1,
	"cycle": 1
	}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user1.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-ID")

	req = NewHTTPRequest("GET", "/recurring-booking/"+id+"/ical", admin2.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	req = NewHTTPRequest("GET", "/recurring-booking/"+id+"/ical", user2.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

// Every occurrence of a recurring booking is validated by plugins, and only
// the accepted ones are created.
func TestRecurringBookingsRejectedByPlugin(t *testing.T) {
	ClearTestDB()
	defer ResetPluginsForTest()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	plugin := &fakeBookingValidatorPlugin{reject: true}
	RegisterPlugin(plugin)

	payload := `{"spaceId": "` + space.ID + `", "enter": "2030-08-28T09:00:00Z", "leave": "2030-08-28T15:00:00Z", "end": "2030-08-30T00:00:00Z", "cadence": 1, "cycle": 1}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	var resBody []CreateRecurringBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, len(resBody), len(plugin.calls))
	CheckTestBool(t, true, len(resBody) > 0)
	for _, item := range resBody {
		CheckTestBool(t, false, item.Success)
		CheckTestInt(t, service.BookingCodeRejectedByPlugin, item.ErrorCode)
		CheckTestString(t, "", item.ID)
	}
}

func createRecurringBookingForApproval(t *testing.T, notificationsEnabled bool, firstDayTaken bool) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1000")
	user := CreateTestUserInOrg(org)
	approver := CreateTestUserInOrg(org)
	if notificationsEnabled {
		GetUserPreferencesRepository().Set(approver.ID, PreferenceApprovalNotifications.Name, "1")
	}
	_, space := CreateTestLocationAndSpace(org)
	group := CreateTestGroup(org, approver)
	if err := GetSpaceRepository().AddApprovers(space, []string{group.ID}); err != nil {
		t.Fatal(err)
	}
	if firstDayTaken {
		if err := GetBookingRepository().Create(&Booking{
			UserID:   approver.ID,
			SpaceID:  space.ID,
			Enter:    time.Date(2030, 8, 28, 9, 0, 0, 0, time.UTC),
			Leave:    time.Date(2030, 8, 28, 15, 0, 0, 0, time.UTC),
			Approved: true,
		}); err != nil {
			t.Fatal(err)
		}
	}

	SendMailMockContent = ""
	payload := `{"spaceId": "` + space.ID + `", "subject": "Series", "enter": "2030-08-28T09:00:00Z", "leave": "2030-08-28T15:00:00Z", "end": "2030-08-31T00:00:00Z", "cadence": 1, "cycle": 1}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	var resBody []CreateRecurringBookingResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 3, len(resBody))
	CheckTestBool(t, !firstDayTaken, resBody[0].Success)
}

func TestRecurringBookingsApprovalNotification(t *testing.T) {
	createRecurringBookingForApproval(t, true, false)
	mail := waitForSendMailMockContent(t, 2*time.Second)
	CheckTestBool(t, true, strings.Contains(mail, "eine neue wiederkehrende Buchung benötigt deine Genehmigung."))
	CheckTestBool(t, true, strings.Contains(mail, "Anzahl der Termine: 3"))
	CheckTestBool(t, true, strings.Contains(mail, "2030-08-28"))
	CheckTestBool(t, true, strings.Contains(mail, "Betreff: Series"))
	CheckTestBool(t, true, strings.Contains(mail, "/ui/admin/approvals/"))
	CheckTestBool(t, false, strings.Contains(mail, "{{"))
}

func TestRecurringBookingsApprovalNotificationSkipsFailedOccurrences(t *testing.T) {
	createRecurringBookingForApproval(t, true, true)
	mail := waitForSendMailMockContent(t, 2*time.Second)
	CheckTestBool(t, true, strings.Contains(mail, "Anzahl der Termine: 2"))
	CheckTestBool(t, true, strings.Contains(mail, "2030-08-29"))
	CheckTestBool(t, false, strings.Contains(mail, "2030-08-28"))
}

func TestRecurringBookingsApprovalNotificationDisabled(t *testing.T) {
	createRecurringBookingForApproval(t, false, false)
	time.Sleep(300 * time.Millisecond)
	CheckTestString(t, "", SendMailMockContent)
}

func TestRecurringBookingsApprovalNotificationAllOccurrencesFailed(t *testing.T) {
	defer ResetPluginsForTest()
	RegisterPlugin(&fakeBookingValidatorPlugin{reject: true})
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, strconv.Itoa(365*10))
	user := CreateTestUserInOrg(org)
	approver := CreateTestUserInOrg(org)
	GetUserPreferencesRepository().Set(approver.ID, PreferenceApprovalNotifications.Name, "1")
	_, space := CreateTestLocationAndSpace(org)
	group := CreateTestGroup(org, approver)
	GetSpaceRepository().AddApprovers(space, []string{group.ID})

	SendMailMockContent = ""
	payload := `{"spaceId": "` + space.ID + `", "enter": "2030-08-28T09:00:00Z", "leave": "2030-08-28T15:00:00Z", "end": "2030-08-31T00:00:00Z", "cadence": 1, "cycle": 1}`
	req := NewHTTPRequest("POST", "/recurring-booking/", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	time.Sleep(300 * time.Millisecond)
	CheckTestString(t, "", SendMailMockContent)
}
