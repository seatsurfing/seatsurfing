package test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	"github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestLocationsEmptyResult(t *testing.T) {
	ClearTestDB()
	loginResponse := CreateLoginTestUser()

	req := NewHTTPRequest("GET", "/location/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []string
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 0 {
		t.Fatalf("Expected empty array")
	}
}

func TestLocationsForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Create
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	org2 := CreateTestOrg("test2.com")
	user2 := CreateTestUserOrgAdmin(org2)
	loginResponse2 := LoginTestUser(user2.ID)

	// Get from other org
	req = NewHTTPRequest("GET", "/location/"+id, loginResponse2.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// Update location from other org
	payload = `{"name": "Location 2"}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// Delete location from other org
	req = NewHTTPRequest("DELETE", "/location/"+id, loginResponse2.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestLocationsCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// 1. Create
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// 2. Read
	req = NewHTTPRequest("GET", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "Location 1", resBody.Name)
	CheckTestString(t, "", resBody.Description)
	CheckTestString(t, "", resBody.Timezone)
	CheckTestInt(t, 0, int(resBody.MaxConcurrentBookings))

	// 3. Update
	payload = `{"name": "Location 2", "description": "Test 123", "maxConcurrentBookings": 20, "timezone": "Africa/Cairo"}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "Location 2", resBody2.Name)
	CheckTestString(t, "Test 123", resBody2.Description)
	CheckTestString(t, "Africa/Cairo", resBody2.Timezone)
	CheckTestInt(t, 20, int(resBody2.MaxConcurrentBookings))

	// 4. Delete
	req = NewHTTPRequest("DELETE", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestLocationsList(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	payload = `{"name": "Location 2"}`
	req = NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	payload = `{"name": "Location 0"}`
	req = NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	req = NewHTTPRequest("GET", "/location/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements")
	}
	CheckTestString(t, "Location 0", resBody[0].Name)
	CheckTestString(t, "Location 1", resBody[1].Name)
	CheckTestString(t, "Location 2", resBody[2].Name)
}

func TestLocationsUpload(t *testing.T) {
	data, err := os.ReadFile("../../res/floorplan.jpg")
	if err != nil {
		t.Fatal("Could not load example image")
	}

	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Create location
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Upload
	req = NewHTTPRequest("POST", "/location/"+id+"/map", loginResponse.UserID, bytes.NewBuffer(data))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Get metadata
	req = NewHTTPRequest("GET", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "jpeg", resBody.MapMimeType)
	CheckTestUint(t, 2047, resBody.MapWidth)
	CheckTestUint(t, 802, resBody.MapHeight)

	// Retrieve
	req = NewHTTPRequest("GET", "/location/"+id+"/map", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBodyMap *GetMapResponse
	json.Unmarshal(res.Body.Bytes(), &resBodyMap)
	data2, err := base64.StdEncoding.DecodeString(resBodyMap.Data)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestUint(t, uint(len(data)), uint(len(data2)))
	CheckTestUint(t, 0, uint(bytes.Compare(data, data2)))
}

func TestLocationsUploadInvalid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	location := &Location{Name: "Location 1", OrganizationID: org.ID}
	GetLocationRepository().Create(location)

	req := NewHTTPRequest("POST", "/location/"+location.ID+"/map", loginResponse.UserID, bytes.NewBuffer(make([]byte, service.MaxLocationMapSize+1)))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	req = NewHTTPRequest("POST", "/location/"+location.ID+"/map", loginResponse.UserID, bytes.NewBufferString("no image"))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	req = NewHTTPRequest("GET", "/location/"+location.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "", resBody.MapMimeType)
}

func TestLocationsBlockedPeriod(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	payload := `{"name": "Location 1", "blockedFrom": "2030-09-04", "blockedUntil": "2030-09-06"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	req = NewHTTPRequest("GET", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "2030-09-04", resBody.BlockedFrom)
	CheckTestString(t, "2030-09-06", resBody.BlockedUntil)

	// Only start date
	payload = `{"name": "Location 1", "blockedFrom": "2030-09-04"}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	req = NewHTTPRequest("GET", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	var resBody2 *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "2030-09-04", resBody2.BlockedFrom)
	CheckTestString(t, "", resBody2.BlockedUntil)

	// Clear
	payload = `{"name": "Location 1"}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	location, _ := GetLocationRepository().GetOne(id)
	CheckTestBool(t, true, location.BlockedFrom == nil)
	CheckTestBool(t, true, location.BlockedUntil == nil)
}

func TestLocationsBlockedPeriodInvalid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	payloads := []string{
		`{"name": "Location 1", "blockedFrom": "2030-09-06", "blockedUntil": "2030-09-04"}`,
		`{"name": "Location 1", "blockedFrom": "04.09.2030"}`,
		`{"name": "Location 1", "blockedUntil": "2030-09-04T00:00:00Z"}`,
	}
	for _, payload := range payloads {
		req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}

	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(`{"name": "Location 1"}`))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payloads[0]))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestLocationsAnnouncement(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	payload := `{"name": "Location 1", "announcement": "**Heads up:** the kitchen is closed."}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Regular users can read the announcement
	regularUser := CreateTestUserInOrg(org)
	req = NewHTTPRequest("GET", "/location/", regularUser.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resList []*GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resList)
	CheckTestInt(t, 1, len(resList))
	CheckTestString(t, "**Heads up:** the kitchen is closed.", resList[0].Announcement)

	// Update
	payload = `{"name": "Location 1", "announcement": "Updated"}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	req = NewHTTPRequest("GET", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "Updated", resBody.Announcement)

	// Clear
	payload = `{"name": "Location 1"}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	location, _ := GetLocationRepository().GetOne(id)
	CheckTestString(t, "", location.Announcement)
}

func TestLocationsAnnouncementTooLong(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	payload := `{"name": "Location 1", "announcement": "` + strings.Repeat("a", 513) + `"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	payload = `{"name": "Location 1", "announcement": "` + strings.Repeat("a", 512) + `"}`
	req = NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	payload = `{"name": "Location 1", "announcement": "` + strings.Repeat("a", 513) + `"}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestLocationsInvalidTimezone(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Create with invalid
	payload := `{"name": "Location 1", "timezone": "Europe/Hamburg"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Create with valid
	payload = `{"name": "Location 1", "timezone": "Europe/Berlin"}`
	req = NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Update with invalid
	payload = `{"name": "Location 2", "description": "Test 123", "maxConcurrentBookings": 20, "timezone": "Africa/Dubai"}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Update with valid
	payload = `{"name": "Location 2", "description": "Test 123", "maxConcurrentBookings": 20, "timezone": "Africa/Cairo"}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestLocationsInvalidName(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Create with whitespace-only name
	payload := `{"name": "   "}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Create with name exceeding max length
	payload = `{"name": "` + strings.Repeat("a", 129) + `"}`
	req = NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Create with valid name of max length
	payload = `{"name": "` + strings.Repeat("a", 128) + `"}`
	req = NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Update with whitespace-only name
	payload = `{"name": " \t "}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Update with valid name
	payload = `{"name": "Location 2"}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestLocationsSearch(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// Create a location
	admin := CreateTestUserOrgAdmin(org)
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Search with empty attributes → falls back to getAll
	payload = `{"enter": "2030-09-01T08:00:00Z", "leave": "2030-09-01T17:00:00Z", "attributes": []}`
	req = NewHTTPRequest("POST", "/location/search", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) < 1 {
		t.Fatalf("Expected at least 1 location in search result, got %d", len(resBody))
	}
}

func TestLocationsSearchEmpty(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// No locations created, search with attributes that don't match anything → empty result
	// Use an attribute ID that won't match
	payload := `{"enter": "2030-09-01T08:00:00Z", "leave": "2030-09-01T17:00:00Z", "attributes": [{"attributeId": "` + uuid.New().String() + `", "value": "some-value"}]}`
	req := NewHTTPRequest("POST", "/location/search", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 0 {
		t.Fatalf("Expected empty search result, got %d", len(resBody))
	}
}

func searchBuddyOnSite(t *testing.T, userID, buddyID string, enter, leave time.Time) []*GetLocationResponse {
	t.Helper()
	payload, _ := json.Marshal(map[string]interface{}{
		"enter":      enter,
		"leave":      leave,
		"attributes": []SearchAttribute{{AttributeID: SearchAttributeBuddyOnSite, Comparator: "contains", Value: buddyID}},
	})
	req := NewHTTPRequest("POST", "/location/search", userID, bytes.NewBuffer(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var locations []*GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &locations)
	return locations
}

func TestLocationsSearchBuddyOnSitePastBookingsMember(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")

	victim := CreateTestUserInOrg(org)
	member := CreateTestUserInOrg(org)
	buddy := &Buddy{OwnerID: member.ID, BuddyID: victim.ID}
	if err := GetBuddyRepository().Create(buddy); err != nil {
		t.Fatal(err)
	}

	_, space := CreateTestLocationAndSpace(org)
	pastBooking := CreateTestApprovedBooking9To5(victim, space, -10)
	futureBooking := CreateTestApprovedBooking9To5(victim, space, 10)

	// A window entirely in the past must not disclose where a colleague was.
	CheckTestInt(t, 0, len(searchBuddyOnSite(t, member.ID, buddy.ID, pastBooking.Enter, pastBooking.Leave)))
	// A window reaching from the past into the future still matches through
	// the future booking.
	CheckTestInt(t, 1, len(searchBuddyOnSite(t, member.ID, buddy.ID, pastBooking.Enter, futureBooking.Leave)))
	// Future windows keep working.
	CheckTestInt(t, 1, len(searchBuddyOnSite(t, member.ID, buddy.ID, futureBooking.Enter, futureBooking.Leave)))
}

func TestLocationsSearchBuddyOnSitePastBookingsAdmin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")

	victim := CreateTestUserInOrg(org)
	admin := CreateTestUserOrgAdmin(org)
	buddy := &Buddy{OwnerID: admin.ID, BuddyID: victim.ID}
	if err := GetBuddyRepository().Create(buddy); err != nil {
		t.Fatal(err)
	}

	_, space := CreateTestLocationAndSpace(org)
	pastBooking := CreateTestApprovedBooking9To5(victim, space, -10)

	// Users with booking read access keep seeing past bookings.
	CheckTestInt(t, 1, len(searchBuddyOnSite(t, admin.ID, buddy.ID, pastBooking.Enter, pastBooking.Leave)))
}

func TestLocationsLoadSampleData(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	req := NewHTTPRequest("POST", "/location/loadsampledata", admin.ID, nil)
	res := ExecuteTestRequest(req)
	// Should succeed without response body (handler calls GetOrganizationRepository().CreateSampleData)
	// Returns 200 OK without a body (no explicit response send)
	if res.Code != http.StatusOK && res.Code != http.StatusNoContent {
		t.Fatalf("Expected 200 or 204, got %d", res.Code)
	}
}

func TestLocationsLoadSampleDataForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	req := NewHTTPRequest("POST", "/location/loadsampledata", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestLocationsGetAttributes(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Create location
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Get attributes (should be empty initially)
	req = NewHTTPRequest("GET", "/location/"+id+"/attribute", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceAttributeValueResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 0 {
		t.Fatalf("Expected empty attribute list, got %d", len(resBody))
	}
}

func TestLocationsGetAttributesNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	req := NewHTTPRequest("GET", "/location/"+uuid.New().String()+"/attribute", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestLocationsAddAttribute(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Create location
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locID := res.Header().Get("X-Object-Id")

	// Create a location-applicable space attribute
	attr := &SpaceAttribute{
		OrganizationID:     org.ID,
		Label:              "TestAttr",
		Type:               3, // SettingTypeString
		LocationApplicable: true,
		SpaceApplicable:    false,
	}
	GetSpaceAttributeRepository().Create(attr)

	// Set the attribute value on the location
	payload = `{"value": "test-value"}`
	req = NewHTTPRequest("POST", "/location/"+locID+"/attribute/"+attr.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify attribute was set
	req = NewHTTPRequest("GET", "/location/"+locID+"/attribute", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceAttributeValueResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 1 {
		t.Fatalf("Expected 1 attribute, got %d", len(resBody))
	}
}

func TestLocationsAddAttributeInvalid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Create location
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locID := res.Header().Get("X-Object-Id")

	// Try to set non-existent attribute → 404
	payload = `{"value": "test-value"}`
	req = NewHTTPRequest("POST", "/location/"+locID+"/attribute/"+uuid.New().String(), loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestLocationsDeleteAttribute(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Create location
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locID := res.Header().Get("X-Object-Id")

	// Create a location-applicable space attribute and set it
	attr := &SpaceAttribute{
		OrganizationID:     org.ID,
		Label:              "DeleteTestAttr",
		Type:               3, // SettingTypeString
		LocationApplicable: true,
		SpaceApplicable:    false,
	}
	GetSpaceAttributeRepository().Create(attr)

	payload = `{"value": "to-be-deleted"}`
	req = NewHTTPRequest("POST", "/location/"+locID+"/attribute/"+attr.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Delete the attribute
	req = NewHTTPRequest("DELETE", "/location/"+locID+"/attribute/"+attr.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestLocationsGetMapNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Try to get map for a non-existent location → 404
	fakeID := "00000000-0000-0000-0000-000000000001"
	req := NewHTTPRequest("GET", "/location/"+fakeID+"/map", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestLocationsPostMapForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)

	// Create location
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Non-admin tries to upload map → 403
	req = NewHTTPRequest("POST", "/location/"+id+"/map", user.ID, bytes.NewBufferString("fake-image-data"))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}
func TestLocationsPostMapInvalid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	req = NewHTTPRequest("POST", "/location/"+id+"/map", admin.ID, bytes.NewBuffer(make([]byte, service.MaxLocationMapSize+1)))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	req = NewHTTPRequest("POST", "/location/"+id+"/map", admin.ID, bytes.NewBufferString(`<svg xmlns="http://www.w3.org/2000/svg" width="20000" height="100"></svg>`))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	req = NewHTTPRequest("POST", "/location/"+id+"/map", admin.ID, bytes.NewBufferString("fake-image-data"))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	req = NewHTTPRequest("GET", "/location/"+id, admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "", resBody.MapMimeType)
}

func TestLocationFloorPlanDesignCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Create location
	payload := `{"name": "Location FP"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// GET floorplan-design on new location → 200 with empty designData
	req = NewHTTPRequest("GET", "/location/"+id+"/floorplan-design", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var getResp GetFloorPlanDesignResponse
	json.Unmarshal(res.Body.Bytes(), &getResp)
	CheckTestString(t, "", getResp.DesignData)

	// POST floorplan-design with invalid JSON → 400
	invalidPayload := `{"designData": "not-json"}`
	req = NewHTTPRequest("POST", "/location/"+id+"/floorplan-design", loginResponse.UserID, bytes.NewBufferString(invalidPayload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// POST floorplan-design with valid JSON → 204
	designData := `{"version":1,"elements":[]}`
	validPayload := `{"designData": "{\"version\":1,\"elements\":[]}"}`
	req = NewHTTPRequest("POST", "/location/"+id+"/floorplan-design", loginResponse.UserID, bytes.NewBufferString(validPayload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// GET floorplan-design → should return stored design
	req = NewHTTPRequest("GET", "/location/"+id+"/floorplan-design", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	json.Unmarshal(res.Body.Bytes(), &getResp)
	CheckTestString(t, designData, getResp.DesignData)
}

func TestLocationFloorPlanDesignForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	regularUser := CreateTestUserInOrg(org)

	// Create location as admin
	payload := `{"name": "Location FP"}`
	req := NewHTTPRequest("POST", "/location/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Regular user can GET (CanAccessOrg)
	req = NewHTTPRequest("GET", "/location/"+id+"/floorplan-design", regularUser.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// Regular user cannot POST (CanSpaceAdminOrg required)
	validPayload := `{"designData": "{\"version\":1,\"elements\":[]}"}`
	req = NewHTTPRequest("POST", "/location/"+id+"/floorplan-design", regularUser.ID, bytes.NewBufferString(validPayload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestLocationMapTypeDesigned(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Create location with mapType=designed
	payload := `{"name": "FP Location", "mapType": "designed", "enabled": true}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Read back: mapType should be "designed"
	req = NewHTTPRequest("GET", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var locResp GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &locResp)
	CheckTestString(t, "designed", locResp.MapType)

	// Save a floor plan design
	designData := `{"version":1,"elements":[{"id":"w1","type":"wall","x1":0,"y1":0,"x2":200,"y2":0,"thickness":8}]}`
	designPayload := `{"designData": "{\"version\":1,\"elements\":[{\"id\":\"w1\",\"type\":\"wall\",\"x1\":0,\"y1\":0,\"x2\":200,\"y2\":0,\"thickness\":8}]}"}`
	req = NewHTTPRequest("POST", "/location/"+id+"/floorplan-design", loginResponse.UserID, bytes.NewBufferString(designPayload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify stored design
	req = NewHTTPRequest("GET", "/location/"+id+"/floorplan-design", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var getResp GetFloorPlanDesignResponse
	json.Unmarshal(res.Body.Bytes(), &getResp)
	CheckTestString(t, designData, getResp.DesignData)

	// GET map → should return SVG
	req = NewHTTPRequest("GET", "/location/"+id+"/map", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var mapResp GetMapResponse
	json.Unmarshal(res.Body.Bytes(), &mapResp)
	CheckTestString(t, "svg+xml", mapResp.MimeType)
	CheckTestBool(t, true, mapResp.Width > 0)
	CheckTestBool(t, true, mapResp.Height > 0)

	// Decode and verify it's valid SVG
	svgData, err := base64.StdEncoding.DecodeString(mapResp.Data)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, len(svgData) > 0)
	CheckTestBool(t, true, string(svgData[:4]) == "<svg")
}

func TestLocationMapTypeSwitchKeepsUploadedMap(t *testing.T) {
	data, err := os.ReadFile("../../res/floorplan.jpg")
	if err != nil {
		t.Fatal("Could not load example image")
	}

	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	payload := `{"name": "Location 1", "mapScale": 1.0}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	req = NewHTTPRequest("POST", "/location/"+id+"/map", loginResponse.UserID, bytes.NewBuffer(data))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	payload = `{"name": "Location 1", "mapScale": 1.0, "mapType": "designed"}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	designPayload := `{"designData": "{\"version\":1,\"elements\":[{\"id\":\"w1\",\"type\":\"wall\",\"x1\":0,\"y1\":0,\"x2\":200,\"y2\":0,\"thickness\":8}]}"}`
	req = NewHTTPRequest("POST", "/location/"+id+"/floorplan-design", loginResponse.UserID, bytes.NewBufferString(designPayload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var locResp *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &locResp)
	CheckTestString(t, "svg+xml", locResp.MapMimeType)

	payload = `{"name": "Location 1", "mapScale": 0.5, "mapType": ""}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	locResp = nil
	json.Unmarshal(res.Body.Bytes(), &locResp)
	CheckTestString(t, "", locResp.MapType)
	CheckTestString(t, "jpeg", locResp.MapMimeType)
	CheckTestUint(t, 2047, locResp.MapWidth)
	CheckTestUint(t, 802, locResp.MapHeight)

	req = NewHTTPRequest("GET", "/location/"+id+"/map", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var mapResp *GetMapResponse
	json.Unmarshal(res.Body.Bytes(), &mapResp)
	CheckTestString(t, "jpeg", mapResp.MimeType)
	CheckTestBool(t, true, mapResp.Scale == 0.5)
	data2, err := base64.StdEncoding.DecodeString(mapResp.Data)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestUint(t, 0, uint(bytes.Compare(data, data2)))
}

func TestLocationMapTypeSwitchWithoutUploadedMap(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	payload := `{"name": "Location 1", "mapScale": 1.0, "mapType": "designed"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	designPayload := `{"designData": "{\"version\":1,\"elements\":[]}"}`
	req = NewHTTPRequest("POST", "/location/"+id+"/floorplan-design", loginResponse.UserID, bytes.NewBufferString(designPayload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	payload = `{"name": "Location 1", "mapScale": 1.0, "mapType": ""}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/location/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var locResp *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &locResp)
	CheckTestString(t, "", locResp.MapMimeType)
	CheckTestUint(t, 0, locResp.MapWidth)
	CheckTestUint(t, 0, locResp.MapHeight)
}

// TestLocationGetAttributesCrossTenant proves (and, once fixed, guards
// against) CWE-285/CWE-639: any authenticated user must not be able to read
// another organization's location attribute values just by putting that
// location's ID in the URL.
func TestLocationGetAttributesCrossTenant(t *testing.T) {
	ClearTestDB()
	victimOrg := CreateTestOrg("victim.com")
	victimLocation, _ := CreateTestLocationAndSpace(victimOrg)

	attackerOrg := CreateTestOrg("attacker.com")
	attackerUser := CreateTestUserInOrg(attackerOrg)
	loginResponse := LoginTestUser(attackerUser.ID)

	req := NewHTTPRequest("GET", "/location/"+victimLocation.ID+"/attribute", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func createTestRestrictedLocation(org *Organization, name string, allowedBookers []string) *Location {
	location := &Location{
		OrganizationID: org.ID,
		Name:           name,
		Enabled:        true,
	}
	if err := GetLocationRepository().Create(location); err != nil {
		panic(err)
	}
	space := &Space{
		LocationID: location.ID,
		Name:       "Space " + name,
		Enabled:    true,
	}
	if err := GetSpaceRepository().Create(space); err != nil {
		panic(err)
	}
	if err := GetLocationRepository().ReplaceAllowedBookers(location, allowedBookers); err != nil {
		panic(err)
	}
	return location
}

func getTestLocationNames(t *testing.T, userID string, bookingContext bool) []string {
	url := "/location/"
	if bookingContext {
		url += "?context=booking"
	}
	req := NewHTTPRequest("GET", url, userID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	names := []string{}
	for _, e := range resBody {
		names = append(names, e.Name)
	}
	return names
}

func searchTestLocationNames(t *testing.T, userID string, payload string) []string {
	req := NewHTTPRequest("POST", "/location/search", userID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	names := []string{}
	for _, e := range resBody {
		names = append(names, e.Name)
	}
	return names
}

func TestLocationsHideDisallowedList(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingHideDisallowedLocations.Name, "1")
	userA := CreateTestUserInOrg(org)
	userB := CreateTestUserInOrg(org)
	areasReader := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionAreas: PermissionLevelRead})
	groupA := CreateTestGroup(org, userA)
	groupB := CreateTestGroup(org, userB)

	createTestRestrictedLocation(org, "1 Unrestricted", []string{})
	createTestRestrictedLocation(org, "2 Restricted A", []string{groupA.ID})
	createTestRestrictedLocation(org, "3 Restricted B", []string{groupB.ID})

	// Users only see unrestricted locations and those they are allowed to book, regardless of context
	for _, bookingContext := range []bool{false, true} {
		names := getTestLocationNames(t, userA.ID, bookingContext)
		CheckTestInt(t, 2, len(names))
		CheckTestString(t, "1 Unrestricted", names[0])
		CheckTestString(t, "2 Restricted A", names[1])

		names = getTestLocationNames(t, userB.ID, bookingContext)
		CheckTestInt(t, 2, len(names))
		CheckTestString(t, "1 Unrestricted", names[0])
		CheckTestString(t, "3 Restricted B", names[1])
	}

	// Users with areas permission see all locations outside the booking context
	names := getTestLocationNames(t, areasReader.ID, false)
	CheckTestInt(t, 3, len(names))

	// Users with areas permission don't see hidden locations in the booking context
	names = getTestLocationNames(t, areasReader.ID, true)
	CheckTestInt(t, 1, len(names))
	CheckTestString(t, "1 Unrestricted", names[0])

	// Search endpoint always applies the booking context filter, also for users with areas permission
	payloads := []string{
		`{"enter": "2030-09-01T08:30:00Z", "leave": "2030-09-01T17:00:00Z", "attributes": [{"attributeId": "numSpaces", "comparator": "gt", "value": "0"}]}`,
		`{"enter": "2030-09-01T08:30:00Z", "leave": "2030-09-01T17:00:00Z", "attributes": []}`,
	}
	for _, payload := range payloads {
		names = searchTestLocationNames(t, userA.ID, payload)
		CheckTestInt(t, 2, len(names))
		CheckTestString(t, "1 Unrestricted", names[0])
		CheckTestString(t, "2 Restricted A", names[1])

		names = searchTestLocationNames(t, areasReader.ID, payload)
		CheckTestInt(t, 1, len(names))
		CheckTestString(t, "1 Unrestricted", names[0])
	}
}

func TestLocationsHideDisallowedSettingDisabled(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	userA := CreateTestUserInOrg(org)
	userB := CreateTestUserInOrg(org)
	groupA := CreateTestGroup(org, userA)
	location := createTestRestrictedLocation(org, "Restricted A", []string{groupA.ID})

	// Without the setting, restricted locations are visible (but not bookable) for everyone
	for _, bookingContext := range []bool{false, true} {
		names := getTestLocationNames(t, userB.ID, bookingContext)
		CheckTestInt(t, 1, len(names))
	}
	names := searchTestLocationNames(t, userB.ID, `{"enter": "2030-09-01T08:30:00Z", "leave": "2030-09-01T17:00:00Z", "attributes": []}`)
	CheckTestInt(t, 1, len(names))
	req := NewHTTPRequest("GET", "/location/"+location.ID+"?context=booking", userB.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	GetSettingsRepository().Set(org.ID, SettingHideDisallowedLocations.Name, "0")
	names = getTestLocationNames(t, userB.ID, true)
	CheckTestInt(t, 1, len(names))
}

func TestLocationsHideDisallowedSingle(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingHideDisallowedLocations.Name, "1")
	allowedUser := CreateTestUserInOrg(org)
	otherUser := CreateTestUserInOrg(org)
	admin := CreateTestUserOrgAdmin(org)
	group := CreateTestGroup(org, allowedUser)
	location := createTestRestrictedLocation(org, "Hidden", []string{group.ID})

	paths := []string{
		"/location/" + location.ID,
		"/location/" + location.ID + "/attribute",
		"/location/" + location.ID + "/floorplan-design",
		"/location/" + location.ID + "/space/",
		"/location/" + location.ID + "/space/availability",
	}
	for _, path := range paths {
		req := NewHTTPRequest("GET", path, otherUser.ID, nil)
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusNotFound, res.Code)

		req = NewHTTPRequest("GET", path, allowedUser.ID, nil)
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusOK, res.Code)

		req = NewHTTPRequest("GET", path+"?context=booking", otherUser.ID, nil)
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusNotFound, res.Code)

		req = NewHTTPRequest("GET", path+"?context=booking", allowedUser.ID, nil)
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusOK, res.Code)

		req = NewHTTPRequest("GET", path, admin.ID, nil)
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusOK, res.Code)

		req = NewHTTPRequest("GET", path+"?context=booking", admin.ID, nil)
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusNotFound, res.Code)
	}

	spaces, _ := GetSpaceRepository().GetAll(location.ID)
	req := NewHTTPRequest("GET", "/location/"+location.ID+"/space/"+spaces[0].ID, otherUser.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
	req = NewHTTPRequest("GET", "/location/"+location.ID+"/space/"+spaces[0].ID, allowedUser.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// After disabling the setting, the location is visible (but not bookable) for everyone
	GetSettingsRepository().Set(org.ID, SettingHideDisallowedLocations.Name, "0")
	for _, path := range paths {
		req := NewHTTPRequest("GET", path, otherUser.ID, nil)
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusOK, res.Code)
	}
}

func TestLocationsAddAttributeForeignOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)
	org2 := CreateTestOrg("test2.com")

	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locID := res.Header().Get("X-Object-Id")

	attr := &SpaceAttribute{
		OrganizationID:     org2.ID,
		Label:              "ForeignAttr",
		Type:               3,
		LocationApplicable: true,
		SpaceApplicable:    false,
	}
	GetSpaceAttributeRepository().Create(attr)

	payload = `{"value": "test-value"}`
	req = NewHTTPRequest("POST", "/location/"+locID+"/attribute/"+attr.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	req = NewHTTPRequest("GET", "/location/"+locID+"/attribute", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceAttributeValueResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 0 {
		t.Fatalf("Expected 0 attributes, got %d", len(resBody))
	}
}

func TestLocationsForeignOrgAllowedBookerGroup(t *testing.T) {
	ClearTestDB()
	foreignOrg := CreateTestOrg("foreign.com")
	foreignGroup := CreateTestGroup(foreignOrg, nil)

	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	ownGroup := CreateTestGroup(org, nil)

	// Create with a foreign org's group must be rejected and must not create the location
	payload := `{"name": "L1", "allowedBookerGroupIds": ["` + foreignGroup.ID + `"]}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	locations, err := GetLocationRepository().GetAll(org.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, len(locations))

	// Create with own group succeeds
	payload = `{"name": "L1", "allowedBookerGroupIds": ["` + ownGroup.ID + `"]}`
	req = NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Update with a foreign org's group must be rejected and leave the location unchanged
	payload = `{"name": "L2", "allowedBookerGroupIds": ["` + ownGroup.ID + `", "` + foreignGroup.ID + `"]}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	location, err := GetLocationRepository().GetOne(id)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, "L1", location.Name)
	allowedBookers, err := GetLocationRepository().GetAllAllowedBookersForLocation(id)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, len(allowedBookers))
	CheckTestString(t, ownGroup.ID, allowedBookers[0].GroupID)
}

func TestLocationsMapNoDarkInvert(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Defaults to false
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")
	location, _ := GetLocationRepository().GetOne(id)
	CheckTestBool(t, false, location.MapNoDarkInvert)

	// Enable on update
	payload = `{"name": "Location 1", "mapNoDarkInvert": true}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Regular users can read the flag
	regularUser := CreateTestUserInOrg(org)
	req = NewHTTPRequest("GET", "/location/"+id, regularUser.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, resBody.MapNoDarkInvert)

	// Disable again
	payload = `{"name": "Location 1", "mapNoDarkInvert": false}`
	req = NewHTTPRequest("PUT", "/location/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	location, _ = GetLocationRepository().GetOne(id)
	CheckTestBool(t, false, location.MapNoDarkInvert)

	// Create with flag set
	payload = `{"name": "Location 2", "mapNoDarkInvert": true}`
	req = NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	location, _ = GetLocationRepository().GetOne(res.Header().Get("X-Object-Id"))
	CheckTestBool(t, true, location.MapNoDarkInvert)
}

func TestLocationsDeleteDefaultLocation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	defaultLocation, _ := CreateTestLocationAndSpace(org)
	otherLocation, _ := CreateTestLocationAndSpace(org)
	GetSettingsRepository().Set(org.ID, SettingDefaultLocationID.Name, defaultLocation.ID)

	req := NewHTTPRequest("DELETE", "/location/"+otherLocation.ID, loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	value, _ := GetSettingsRepository().Get(org.ID, SettingDefaultLocationID.Name)
	CheckTestString(t, defaultLocation.ID, value)

	req = NewHTTPRequest("DELETE", "/location/"+defaultLocation.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	_, err := GetSettingsRepository().Get(org.ID, SettingDefaultLocationID.Name)
	CheckTestBool(t, true, err != nil)
}

func TestLocationsNumSpaces(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	l1 := &Location{OrganizationID: org.ID, Name: "Location 1", Enabled: true}
	GetLocationRepository().Create(l1)
	GetSpaceRepository().Create(&Space{LocationID: l1.ID, Name: "S1.1"})
	GetSpaceRepository().Create(&Space{LocationID: l1.ID, Name: "S1.2"})
	l2 := &Location{OrganizationID: org.ID, Name: "Location 2", Enabled: true}
	GetLocationRepository().Create(l2)

	// Spaces of another organization must not be counted
	org2 := CreateTestOrg("test2.com")
	l3 := &Location{OrganizationID: org2.ID, Name: "Location 3", Enabled: true}
	GetLocationRepository().Create(l3)
	GetSpaceRepository().Create(&Space{LocationID: l3.ID, Name: "S3.1"})

	req := NewHTTPRequest("GET", "/location/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var list []*GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &list)
	CheckTestInt(t, 2, len(list))
	CheckTestString(t, l1.ID, list[0].ID)
	CheckTestInt(t, 2, list[0].NumSpaces)
	CheckTestString(t, l2.ID, list[1].ID)
	CheckTestInt(t, 0, list[1].NumSpaces)

	req = NewHTTPRequest("GET", "/location/"+l1.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var one *GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &one)
	CheckTestInt(t, 2, one.NumSpaces)

	req = NewHTTPRequest("GET", "/location/"+l2.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	json.Unmarshal(res.Body.Bytes(), &one)
	CheckTestInt(t, 0, one.NumSpaces)

	// Filtered search (non-empty attributes) must report the space count too
	payload := `{"enter": "2030-09-01T08:30:00Z", "leave": "2030-09-01T17:00:00Z", "attributes": [{"attributeId": "numSpaces", "comparator": "gt", "value": "0"}]}`
	req = NewHTTPRequest("POST", "/location/search", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var searchList []*GetLocationResponse
	json.Unmarshal(res.Body.Bytes(), &searchList)
	CheckTestInt(t, 1, len(searchList))
	CheckTestString(t, l1.ID, searchList[0].ID)
	CheckTestInt(t, 2, searchList[0].NumSpaces)

	// Unfiltered search must report the space count
	payload = `{"enter": "2030-09-01T08:30:00Z", "leave": "2030-09-01T17:00:00Z", "attributes": []}`
	req = NewHTTPRequest("POST", "/location/search", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	searchList = nil
	json.Unmarshal(res.Body.Bytes(), &searchList)
	CheckTestInt(t, 2, len(searchList))
	CheckTestInt(t, 2, searchList[0].NumSpaces)
	CheckTestInt(t, 0, searchList[1].NumSpaces)
}
