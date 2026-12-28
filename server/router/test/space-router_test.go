package test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	"github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestSpacesSameOrgForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user2 := CreateTestUserOrgAdmin(org)
	loginResponse2 := LoginTestUser(user2.ID)

	// Create location
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+id+"/space/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Switch to non-admin user
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	payload = `{"name": "Location 1", "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+id+"/space/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	payload = `{"name": "Location 1", "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("PUT", "/location/"+id+"/space/"+spaceID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	req = NewHTTPRequest("DELETE", "/location/"+id+"/space/"+spaceID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestSpacesEmptyResult(t *testing.T) {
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

	// Get spaces
	req = NewHTTPRequest("GET", "/location/"+id+"/space/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []string
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 0 {
		t.Fatalf("Expected empty array")
	}
}

func TestSpacesCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Create location
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// 1. Create
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "enabled": true, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// 2. Read
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "H234", resBody.Name)
	CheckTestUint(t, 50, resBody.X)
	CheckTestUint(t, 100, resBody.Y)
	CheckTestUint(t, 200, resBody.Width)
	CheckTestUint(t, 300, resBody.Height)
	CheckTestUint(t, 90, resBody.Rotation)
	CheckTestBool(t, false, resBody.RequireSubject)
	CheckTestBool(t, true, resBody.Enabled)

	// 3. Update
	payload = `{"name": "H235", "x": 51, "y": 101, "width": 201, "height": 301, "rotation": 91, "requireSubject": true, "enabled": false, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("PUT", "/location/"+locationID+"/space/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "H235", resBody2.Name)
	CheckTestUint(t, 51, resBody2.X)
	CheckTestUint(t, 101, resBody2.Y)
	CheckTestUint(t, 201, resBody2.Width)
	CheckTestUint(t, 301, resBody2.Height)
	CheckTestUint(t, 91, resBody2.Rotation)
	CheckTestBool(t, true, resBody2.RequireSubject)
	CheckTestBool(t, false, resBody2.Enabled)

	// 4. Delete
	req = NewHTTPRequest("DELETE", "/location/"+locationID+"/space/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestSpacesApproversCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Create group 1
	payload := `{"name": "G 1"}`
	req := NewHTTPRequest("POST", "/group/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	group1ID := res.Header().Get("X-Object-Id")

	// Create group 2
	payload = `{"name": "G 2"}`
	req = NewHTTPRequest("POST", "/group/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	group2ID := res.Header().Get("X-Object-Id")

	// Create location
	payload = `{"name": "Location 1"}`
	req = NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Add approvers
	approverIDs := []string{group1ID, group2ID}
	approverIDsJson, _ := json.Marshal(approverIDs)
	req = NewHTTPRequest("PUT", "/location/"+locationID+"/space/"+spaceID+"/approver", loginResponse.UserID, bytes.NewBuffer(approverIDsJson))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// List approvers
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/"+spaceID+"/approver", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetGroupResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 2, len(resBody))
	CheckTestString(t, group1ID, resBody[0].ID)
	CheckTestString(t, group2ID, resBody[1].ID)

	// Remove one approver
	approverIDs = []string{group1ID}
	approverIDsJson, _ = json.Marshal(approverIDs)
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/"+spaceID+"/approver/remove", loginResponse.UserID, bytes.NewBuffer(approverIDsJson))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// List approvers
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/"+spaceID+"/approver", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 []*GetGroupResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestInt(t, 1, len(resBody2))
	CheckTestString(t, group2ID, resBody2[0].ID)
}

func TestSpacesAllowedSpaceBookersCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Create group 1
	payload := `{"name": "G 1"}`
	req := NewHTTPRequest("POST", "/group/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	group1ID := res.Header().Get("X-Object-Id")

	// Create group 2
	payload = `{"name": "G 2"}`
	req = NewHTTPRequest("POST", "/group/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	group2ID := res.Header().Get("X-Object-Id")

	// Create location
	payload = `{"name": "Location 1"}`
	req = NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create space
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Add allowed bookers
	approverIDs := []string{group1ID, group2ID}
	approverIDsJson, _ := json.Marshal(approverIDs)
	req = NewHTTPRequest("PUT", "/location/"+locationID+"/space/"+spaceID+"/allowedbooker", loginResponse.UserID, bytes.NewBuffer(approverIDsJson))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// List allowed bookers
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/"+spaceID+"/allowedbooker", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetGroupResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 2, len(resBody))
	CheckTestString(t, group1ID, resBody[0].ID)
	CheckTestString(t, group2ID, resBody[1].ID)

	// Remove one allowed booker
	approverIDs = []string{group1ID}
	approverIDsJson, _ = json.Marshal(approverIDs)
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/"+spaceID+"/allowedbooker/remove", loginResponse.UserID, bytes.NewBuffer(approverIDsJson))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// List allowed bookers
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/"+spaceID+"/allowedbooker", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 []*GetGroupResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestInt(t, 1, len(resBody2))
	CheckTestString(t, group2ID, resBody2[0].ID)
}

func TestSpacesBulkUpdate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Create location
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// 1. Create 3 spaces
	payload = `{
		"creates": [
			{"name": "H1", "x": 50, "y": 110, "width": 210, "height": 310, "rotation": 90, "shape": "rect", "fontSize": "normal"},
			{"name": "H2", "x": 60, "y": 120, "width": 220, "height": 320, "rotation": 91, "shape": "rect", "fontSize": "normal"},
			{"name": "H3", "x": 70, "y": 130, "width": 230, "height": 330, "rotation": 92, "shape": "rect", "fontSize": "normal"}
		]
	}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *BulkUpdateResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 3, len(resBody.Creates))
	CheckTestInt(t, 0, len(resBody.Updates))
	CheckTestInt(t, 0, len(resBody.Deletes))
	CheckTestBool(t, true, resBody.Creates[0].Success)
	CheckTestBool(t, true, resBody.Creates[1].Success)
	CheckTestBool(t, true, resBody.Creates[2].Success)

	// 2. Create, Update, Delete
	payload = `{
		"creates": [
			{"name": "H4", "x": 80, "y": 140, "width": 240, "height": 340, "rotation": 93, "shape": "rect", "fontSize": "normal"}
		],
		"updates": [
			{"id": "` + resBody.Creates[1].ID + `", "name": "H2.2", "x": 69, "y": 129, "width": 229, "height": 329, "rotation": 99, "shape": "rect", "fontSize": "normal"}
		],
		"deleteIds": [
			"` + resBody.Creates[2].ID + `"
		]
	}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 1, len(resBody.Creates))
	CheckTestInt(t, 1, len(resBody.Updates))
	CheckTestInt(t, 1, len(resBody.Deletes))
	CheckTestBool(t, true, resBody.Creates[0].Success)
	CheckTestBool(t, true, resBody.Updates[0].Success)
	CheckTestBool(t, true, resBody.Deletes[0].Success)

	// 3. List
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	if len(resBody2) != 3 {
		t.Fatalf("Expected array with 3 elements")
	}
	CheckTestString(t, "H1", resBody2[0].Name)
	CheckTestString(t, "H2.2", resBody2[1].Name)
	CheckTestString(t, "H4", resBody2[2].Name)
}

func TestSpacesList(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	locationID, _, _, _ := createTestSpaces(t, loginResponse)

	req := NewHTTPRequest("GET", "/location/"+locationID+"/space/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements")
	}
	CheckTestString(t, "H234", resBody[0].Name)
	CheckTestString(t, "H235", resBody[1].Name)
	CheckTestString(t, "H236", resBody[2].Name)
}

func TestSpacesAvailabilityOuter(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	locationID, spaceID, _, _ := createTestSpaces(t, loginResponse)

	// Create booking
	payload := "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T06:00:00+02:00\", \"leave\": \"2030-09-01T18:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Check
	enter := "2030-09-01T08:30:00+02:00"
	leave := "2030-09-01T17:00:00+02:00"
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements")
	}
	CheckTestString(t, "H234", resBody[0].Name)
	CheckTestString(t, "H235", resBody[1].Name)
	CheckTestString(t, "H236", resBody[2].Name)
	CheckTestBool(t, false, resBody[0].Available)
	CheckTestBool(t, true, resBody[1].Available)
	CheckTestBool(t, true, resBody[2].Available)
}

func TestSpacesAvailabilityInner(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	locationID, spaceID, _, _ := createTestSpaces(t, loginResponse)

	// Create booking
	payload := "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T09:00:00+02:00\", \"leave\": \"2030-09-01T11:00:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Check
	enter := "2030-09-01T08:30:00+02:00"
	leave := "2030-09-01T17:00:00+02:00"
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements")
	}
	CheckTestString(t, "H234", resBody[0].Name)
	CheckTestString(t, "H235", resBody[1].Name)
	CheckTestString(t, "H236", resBody[2].Name)
	CheckTestBool(t, false, resBody[0].Available)
	CheckTestBool(t, true, resBody[1].Available)
	CheckTestBool(t, true, resBody[2].Available)
}

func TestSpacesAvailabilityStart(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	locationID, spaceID, _, _ := createTestSpaces(t, loginResponse)

	// Create booking
	payload := "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T07:00:00Z\", \"leave\": \"2030-09-01T09:00:00Z\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Check
	enter := "2030-09-01T08:30:00+02:00"
	leave := "2030-09-01T17:00:00+02:00"
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements")
	}
	CheckTestString(t, "H234", resBody[0].Name)
	CheckTestString(t, "H235", resBody[1].Name)
	CheckTestString(t, "H236", resBody[2].Name)
	CheckTestBool(t, false, resBody[0].Available)
	CheckTestBool(t, true, resBody[1].Available)
	CheckTestBool(t, true, resBody[2].Available)
}

func TestSpacesAvailabilityEnd(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	locationID, spaceID, _, _ := createTestSpaces(t, loginResponse)

	// Create booking
	payload := "{\"spaceId\": \"" + spaceID + "\", \"enter\": \"2030-09-01T16:30:00+02:00\", \"leave\": \"2030-09-01T17:30:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Check
	enter := "2030-09-01T08:30:00+02:00"
	leave := "2030-09-01T17:00:00+02:00"
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements")
	}
	CheckTestString(t, "H234", resBody[0].Name)
	CheckTestString(t, "H235", resBody[1].Name)
	CheckTestString(t, "H236", resBody[2].Name)
	CheckTestBool(t, false, resBody[0].Available)
	CheckTestBool(t, true, resBody[1].Available)
	CheckTestBool(t, true, resBody[2].Available)
}

func TestSpacesAvailabilityNoBookings(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	locationID, _, _, _ := createTestSpaces(t, loginResponse)

	enter := "2020-09-01T08:30:00+02:00"
	leave := "2020-09-01T17:00:00+02:00"
	req := NewHTTPRequest("GET", "/location/"+locationID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements")
	}
	CheckTestString(t, "H234", resBody[0].Name)
	CheckTestString(t, "H235", resBody[1].Name)
	CheckTestString(t, "H236", resBody[2].Name)
	CheckTestBool(t, true, resBody[0].Available)
	CheckTestBool(t, true, resBody[1].Available)
	CheckTestBool(t, true, resBody[2].Available)
}

func createTestSpaces(t *testing.T, loginResponse *LoginResponse) (lID, s1ID, s2ID, s3ID string) {
	// Create location
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locationID := res.Header().Get("X-Object-Id")

	// Create #1
	payload = `{"name": "H234", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	space1ID := res.Header().Get("X-Object-Id")

	// Create #2
	payload = `{"name": "H236", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	space2ID := res.Header().Get("X-Object-Id")

	// Create #3
	payload = `{"name": "H235", "x": 50, "y": 100, "width": 200, "height": 300, "rotation": 90, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locationID+"/space/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	space3ID := res.Header().Get("X-Object-Id")

	return locationID, space1ID, space2ID, space3ID
}

func TestSpacesAvailabilitySingleSpace(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	locationID, spaceID1, spaceID2, _ := createTestSpaces(t, loginResponse)

	// Create booking
	payload := "{\"spaceId\": \"" + spaceID1 + "\", \"enter\": \"2030-09-01T07:00:00Z\", \"leave\": \"2030-09-01T09:00:00Z\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Check #1
	enter := "2030-09-01T08:30:00+02:00"
	leave := "2030-09-01T17:00:00+02:00"
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/"+spaceID1+"/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginResponse.UserID, nil)

	/*
		payload = `{"enter": "2030-09-01T08:30:00Z", "leave": "2030-09-01T17:00:00Z"}`
		req = NewHTTPRequest("POST", "/location/"+locationID+"/space/"+spaceID1+"/availability", loginResponse.UserID, bytes.NewBufferString(payload))
	*/
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 1 {
		t.Fatalf("Expected array with 1 element")
	}
	CheckTestString(t, "H234", resBody[0].Name)
	CheckTestBool(t, false, resBody[0].Available)

	// Check #2
	enter = "2030-09-01T08:30:00+02:00"
	leave = "2030-09-01T17:00:00+02:00"
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/"+spaceID2+"/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	if len(resBody2) != 1 {
		t.Fatalf("Expected array with 1 element")
	}
	CheckTestString(t, "H236", resBody2[0].Name)
	CheckTestBool(t, true, resBody2[0].Available)
}

func TestSpacesListForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	org2 := CreateTestOrg("test2.com")
	admin := CreateTestUserOrgAdmin(org)
	user2 := CreateTestUserInOrg(org2)

	// Create location and space in org
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locID := res.Header().Get("X-Object-Id")

	// User from a different org tries to list spaces → 403
	req = NewHTTPRequest("GET", "/location/"+locID+"/space/", user2.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestSpacesAvailabilityForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	org2 := CreateTestOrg("test2.com")
	admin := CreateTestUserOrgAdmin(org)
	user2 := CreateTestUserInOrg(org2)

	// Create location and space in org
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locID := res.Header().Get("X-Object-Id")

	// User from a different org tries to get availability → 403
	enter := url.QueryEscape("2030-09-01T08:30:00+02:00")
	leave := url.QueryEscape("2030-09-01T17:00:00+02:00")
	req = NewHTTPRequest("GET", "/location/"+locID+"/space/availability?enter="+enter+"&leave="+leave, user2.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestSpacesBulkUpdateForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)

	// Create location
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locID := res.Header().Get("X-Object-Id")

	// Non-admin tries bulk update → 403
	req = NewHTTPRequest("POST", "/location/"+locID+"/space/bulk", user.ID, bytes.NewBufferString(`{"creates":[],"updates":[],"deleteIds":[]}`))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestSpacesApproverForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)

	// Create location and space
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locID := res.Header().Get("X-Object-Id")

	payload = `{"name": "Space 1", "x": 0, "y": 0, "width": 100, "height": 100, "rotation": 0, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locID+"/space/", admin.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Non-admin tries to get approvers → 403
	req = NewHTTPRequest("GET", "/location/"+locID+"/space/"+spaceID+"/approver", user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// Non-admin tries to set approvers → 403
	req = NewHTTPRequest("PUT", "/location/"+locID+"/space/"+spaceID+"/approver", user.ID, bytes.NewBufferString(`[]`))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestSpacesAllowedBookerForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)

	// Create location and space
	payload := `{"name": "Location 1"}`
	req := NewHTTPRequest("POST", "/location/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	locID := res.Header().Get("X-Object-Id")

	payload = `{"name": "Space 1", "x": 0, "y": 0, "width": 100, "height": 100, "rotation": 0, "shape": "rect", "fontSize": "normal"}`
	req = NewHTTPRequest("POST", "/location/"+locID+"/space/", admin.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	spaceID := res.Header().Get("X-Object-Id")

	// Non-admin tries to get allowed bookers → 403
	req = NewHTTPRequest("GET", "/location/"+locID+"/space/"+spaceID+"/allowedbooker", user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// Non-admin tries to set allowed bookers → 403
	req = NewHTTPRequest("PUT", "/location/"+locID+"/space/"+spaceID+"/allowedbooker", user.ID, bytes.NewBufferString(`[]`))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestSpacesAvailabilityShowNamesOrgSetting(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	booker := CreateTestUserInOrg(org)
	booker.Email = "john.doe@seatsurfing.io"
	booker.Firstname = "John"
	booker.Lastname = "Doe"
	GetUserRepository().Update(booker)

	viewer := CreateTestUserInOrg(org)
	loginViewer := LoginTestUser(viewer.ID)

	location, space := CreateTestLocationAndSpace(org)
	CreateTestBooking9To5(booker, space, 1)

	now := time.Now()
	enter := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.Local).UTC().Format(time.RFC3339)
	leave := time.Date(now.Year(), now.Month(), now.Day()+2, 0, 0, 0, 0, time.Local).UTC().Format(time.RFC3339)

	// ShowNames is off — user properties must be empty when querying as viewer
	req := NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginViewer.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceAvailabilityResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 1 {
		t.Fatalf("Expected array with 1 element")
	}
	if len(resBody[0].Bookings) != 1 {
		t.Fatalf("Expected 1 booking")
	}
	CheckTestString(t, "", resBody[0].Bookings[0].UserEmail)
	CheckTestString(t, "", resBody[0].Bookings[0].UserFirstname)
	CheckTestString(t, "", resBody[0].Bookings[0].UserLastname)

	// Enable ShowNames — user properties must now be populated when querying as viewer
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")

	req = NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginViewer.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 1 {
		t.Fatalf("Expected array with 1 element")
	}
	if len(resBody[0].Bookings) != 1 {
		t.Fatalf("Expected 1 booking")
	}
	CheckTestString(t, booker.Email, resBody[0].Bookings[0].UserEmail)
	CheckTestString(t, booker.Firstname, resBody[0].Bookings[0].UserFirstname)
	CheckTestString(t, booker.Lastname, resBody[0].Bookings[0].UserLastname)
}

func TestLocationAllowedBookerForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user1 := CreateTestUserInOrg(org)
	loginResponse1 := LoginTestUser(user1.ID)
	user2 := CreateTestUserInOrg(org)
	loginResponse2 := LoginTestUser(user2.ID)

	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	// create restricted location
	location, _ := CreateTestLocationAndSpace(org)
	group := CreateTestGroup(org, user2)
	GetLocationRepository().ReplaceAllowedBookers(location, []string{group.ID})

	enter := "2030-09-01T08:30:00+02:00"
	leave := "2030-09-01T17:00:00+02:00"

	// Check availability (for user 1)
	req := NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginResponse1.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceAvailabilityResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, false, resBody[0].IsAllowed)

	// Check availability (for user 2)
	req = NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginResponse2.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, resBody[0].IsAllowed)
}

// The booking entries returned by the availability endpoint used to be packed
// into '@@@'-delimited strings and re-parsed in Go. This pins every field of an
// entry so the typed representation keeps returning identical values, including
// a NULL recurring ID (which must surface as an empty string) and an
// unapproved booking.
func TestSpacesAvailabilityBookingDetails(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	booker := CreateTestUserInOrg(org)
	booker.Firstname = "Jane"
	booker.Lastname = "Roe"
	GetUserRepository().Update(booker)

	admin := CreateTestUserOrgAdmin(org)
	loginAdmin := LoginTestUser(admin.ID)

	location := &Location{OrganizationID: org.ID, Timezone: "UTC", Enabled: true}
	GetLocationRepository().Create(location)
	space := &Space{LocationID: location.ID, Name: "S1", Enabled: true}
	GetSpaceRepository().Create(space)

	enter := time.Date(2030, 9, 1, 9, 0, 0, 0, time.UTC)
	leave := time.Date(2030, 9, 1, 17, 0, 0, 0, time.UTC)
	recurringID := uuid.New().String()
	booking := &Booking{
		UserID:      booker.ID,
		SpaceID:     space.ID,
		Enter:       enter,
		Leave:       leave,
		Subject:     "Team sync",
		Approved:    false,
		RecurringID: NullUUID(recurringID),
	}
	CheckTestIsNil(t, GetBookingRepository().Create(booking))

	qEnter := url.QueryEscape(time.Date(2030, 9, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339))
	qLeave := url.QueryEscape(time.Date(2030, 9, 1, 23, 0, 0, 0, time.UTC).Format(time.RFC3339))
	req := NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+qEnter+"&leave="+qLeave, loginAdmin.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	var resBody []*GetSpaceAvailabilityResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 1 {
		t.Fatalf("Expected array with 1 element, got %d", len(resBody))
	}
	CheckTestBool(t, false, resBody[0].Available)
	if len(resBody[0].Bookings) != 1 {
		t.Fatalf("Expected 1 booking, got %d", len(resBody[0].Bookings))
	}
	e := resBody[0].Bookings[0]
	CheckTestString(t, booking.ID, e.BookingID)
	CheckTestString(t, recurringID, e.RecurringID)
	CheckTestString(t, booker.ID, e.UserID)
	CheckTestString(t, booker.Email, e.UserEmail)
	CheckTestString(t, "Jane", e.UserFirstname)
	CheckTestString(t, "Roe", e.UserLastname)
	CheckTestString(t, "Team sync", e.Subject)
	CheckTestBool(t, false, e.Approved)
	CheckTestString(t, enter.Format("2006-01-02T15:04:05"), e.Enter.Format("2006-01-02T15:04:05"))
	CheckTestString(t, leave.Format("2006-01-02T15:04:05"), e.Leave.Format("2006-01-02T15:04:05"))

	// A booking without a recurring ID must yield an empty string, not "<nil>".
	space2 := &Space{LocationID: location.ID, Name: "S2", Enabled: true}
	GetSpaceRepository().Create(space2)
	plain := &Booking{UserID: booker.ID, SpaceID: space2.ID, Enter: enter, Leave: leave, Approved: true}
	CheckTestIsNil(t, GetBookingRepository().Create(plain))

	req = NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+qEnter+"&leave="+qLeave, loginAdmin.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 2 {
		t.Fatalf("Expected array with 2 elements, got %d", len(resBody))
	}
	if len(resBody[1].Bookings) != 1 {
		t.Fatalf("Expected 1 booking on second space, got %d", len(resBody[1].Bookings))
	}
	CheckTestString(t, "", resBody[1].Bookings[0].RecurringID)
	CheckTestBool(t, true, resBody[1].Bookings[0].Approved)
	CheckTestString(t, "", resBody[1].Bookings[0].Subject)
}

// Bookings of several spaces at the same location must be attached to the
// correct space, and spaces without bookings must stay available.
func TestSpacesAvailabilityBookingsGroupedPerSpace(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	admin := CreateTestUserOrgAdmin(org)
	loginAdmin := LoginTestUser(admin.ID)

	location := &Location{OrganizationID: org.ID, Timezone: "UTC", Enabled: true}
	GetLocationRepository().Create(location)
	spaceA := &Space{LocationID: location.ID, Name: "A", Enabled: true}
	GetSpaceRepository().Create(spaceA)
	spaceB := &Space{LocationID: location.ID, Name: "B", Enabled: true}
	GetSpaceRepository().Create(spaceB)
	spaceC := &Space{LocationID: location.ID, Name: "C", Enabled: true}
	GetSpaceRepository().Create(spaceC)

	day := func(h int) time.Time { return time.Date(2030, 9, 1, h, 0, 0, 0, time.UTC) }
	// Space A has two bookings, space B one, space C none.
	GetBookingRepository().Create(&Booking{UserID: user.ID, SpaceID: spaceA.ID, Enter: day(13), Leave: day(15)})
	GetBookingRepository().Create(&Booking{UserID: user.ID, SpaceID: spaceA.ID, Enter: day(9), Leave: day(11)})
	GetBookingRepository().Create(&Booking{UserID: user.ID, SpaceID: spaceB.ID, Enter: day(10), Leave: day(12)})

	qEnter := url.QueryEscape(day(0).Format(time.RFC3339))
	qLeave := url.QueryEscape(day(23).Format(time.RFC3339))
	req := NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+qEnter+"&leave="+qLeave, loginAdmin.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	var resBody []*GetSpaceAvailabilityResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements, got %d", len(resBody))
	}
	CheckTestString(t, "A", resBody[0].Name)
	CheckTestString(t, "B", resBody[1].Name)
	CheckTestString(t, "C", resBody[2].Name)

	CheckTestInt(t, 2, len(resBody[0].Bookings))
	CheckTestInt(t, 1, len(resBody[1].Bookings))
	CheckTestInt(t, 0, len(resBody[2].Bookings))
	CheckTestBool(t, false, resBody[0].Available)
	CheckTestBool(t, false, resBody[1].Available)
	CheckTestBool(t, true, resBody[2].Available)

	// Bookings are ordered by enter time ascending.
	CheckTestString(t, "09", resBody[0].Bookings[0].Enter.Format("15"))
	CheckTestString(t, "13", resBody[0].Bookings[1].Enter.Format("15"))
}

// TestSpaceRouterUpdateCrossTenant proves (and, once fixed, guards against)
// CWE-285/CWE-639: an area admin of org A must not be able to hijack org B's
// space (overwriting it and reparenting it into org A's location) just by
// putting org B's space ID in the URL under org A's own location.
func TestSpaceRouterUpdateCrossTenant(t *testing.T) {
	ClearTestDB()
	victimOrg := CreateTestOrg("victim.com")
	_, victimSpace := CreateTestLocationAndSpace(victimOrg)

	attackerOrg := CreateTestOrg("attacker.com")
	attackerAdmin := CreateTestUserOrgAdmin(attackerOrg)
	attackerLocation, _ := CreateTestLocationAndSpace(attackerOrg)
	loginResponse := LoginTestUser(attackerAdmin.ID)

	payload := `{"name": "Hijacked", "shape": "rect", "fontSize": "normal"}`
	req := NewHTTPRequest("PUT", "/location/"+attackerLocation.ID+"/space/"+victimSpace.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	unchanged, err := GetSpaceRepository().GetOne(victimSpace.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unchanged.LocationID != victimSpace.LocationID {
		t.Fatal("victim space must not have been reparented into the attacker's location")
	}
	if unchanged.Name == "Hijacked" {
		t.Fatal("victim space must not have been overwritten")
	}
}

// TestSpaceRouterBulkUpdateCrossTenant proves (and, once fixed, guards
// against) CWE-285/CWE-639: an area admin of org A must not be able to
// delete or reparent org B's spaces via the bulk endpoint just by listing
// org B's space IDs while authorized only for org A's own location.
func TestSpaceRouterBulkUpdateCrossTenant(t *testing.T) {
	ClearTestDB()
	victimOrg := CreateTestOrg("victim.com")
	_, victimSpace := CreateTestLocationAndSpace(victimOrg)

	attackerOrg := CreateTestOrg("attacker.com")
	attackerAdmin := CreateTestUserOrgAdmin(attackerOrg)
	attackerLocation, _ := CreateTestLocationAndSpace(attackerOrg)
	loginResponse := LoginTestUser(attackerAdmin.ID)

	payload := `{"updates": [{"id": "` + victimSpace.ID + `", "name": "Hijacked", "shape": "rect", "fontSize": "normal"}], "deleteIds": ["` + victimSpace.ID + `"]}`
	req := NewHTTPRequest("POST", "/location/"+attackerLocation.ID+"/space/bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	still, err := GetSpaceRepository().GetOne(victimSpace.ID)
	if err != nil {
		t.Fatal("victim space must not have been deleted")
	}
	if still.LocationID != victimSpace.LocationID {
		t.Fatal("victim space must not have been reparented into the attacker's location")
	}
	if still.Name == "Hijacked" {
		t.Fatal("victim space must not have been overwritten")
	}
}

// TestSpaceRouterApproversCrossTenant proves (and, once fixed, guards
// against) an area admin of org A tampering with org B's space approvers or
// allowed bookers by putting org B's space ID under org A's own location.
func TestSpaceRouterApproversCrossTenant(t *testing.T) {
	ClearTestDB()
	victimOrg := CreateTestOrg("victim.com")
	_, victimSpace := CreateTestLocationAndSpace(victimOrg)
	victimGroup := CreateTestGroup(victimOrg, nil)
	GetSpaceRepository().AddApprovers(victimSpace, []string{victimGroup.ID})

	attackerOrg := CreateTestOrg("attacker.com")
	attackerAdmin := CreateTestUserOrgAdmin(attackerOrg)
	attackerLocation, _ := CreateTestLocationAndSpace(attackerOrg)
	loginResponse := LoginTestUser(attackerAdmin.ID)

	req := NewHTTPRequest("POST", "/location/"+attackerLocation.ID+"/space/"+victimSpace.ID+"/approver/remove", loginResponse.UserID, bytes.NewBufferString(`["`+victimGroup.ID+`"]`))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	approvers, err := GetSpaceRepository().GetApproverGroupIDs(victimSpace.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(approvers) != 1 {
		t.Fatal("victim space's approvers must not have been removed by a cross-tenant caller")
	}
}

// TestSpaceRouterBulkUpdateForeignOrgApproverGroup proves that the bulk
// create/update endpoint cannot be used to attach another organization's
// group as an approver group for public booking, since applyApprovers()
// (unlike addApprovers()) did not validate group ownership.
func TestSpaceRouterBulkUpdateForeignOrgApproverGroup(t *testing.T) {
	ClearTestDB()
	foreignOrg := CreateTestOrg("foreign.com")
	foreignGroup := CreateTestGroup(foreignOrg, nil)

	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	location, space := CreateTestLocationAndSpace(org)

	// Attempt to create a space with a foreign org's group as approver
	payload := `{
		"creates": [
			{"name": "H1", "x": 50, "y": 110, "width": 210, "height": 310, "rotation": 90, "shape": "rect", "fontSize": "normal", "publicBookingEnabled": true, "approverGroupIds": ["` + foreignGroup.ID + `"]}
		]
	}`
	req := NewHTTPRequest("POST", "/location/"+location.ID+"/space/bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *BulkUpdateResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, false, resBody.Creates[0].Success)
	spaces, err := GetSpaceRepository().GetAll(location.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, len(spaces))

	// Attempt to update an existing space to use a foreign org's group as approver
	payload = `{
		"updates": [
			{"id": "` + space.ID + `", "name": "H1", "x": 50, "y": 110, "width": 210, "height": 310, "rotation": 90, "shape": "rect", "fontSize": "normal", "publicBookingEnabled": true, "approverGroupIds": ["` + foreignGroup.ID + `"]}
		]
	}`
	req = NewHTTPRequest("POST", "/location/"+location.ID+"/space/bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, false, resBody.Updates[0].Success)

	approvers, err := GetSpaceRepository().GetApproverGroupIDs(space.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(approvers) != 0 {
		t.Fatal("space must not have a foreign organization's group attached as approver")
	}
	unchanged, err := GetSpaceRepository().GetOne(space.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestBool(t, false, unchanged.PublicBookingEnabled)
}

func TestSpacesAvailabilityTouching(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")

	locationID, spaceID1, spaceID2, _ := createTestSpaces(t, loginResponse)

	// Booking ending exactly when the requested window starts
	payload := "{\"spaceId\": \"" + spaceID1 + "\", \"enter\": \"2030-09-01T07:00:00+02:00\", \"leave\": \"2030-09-01T08:30:00+02:00\"}"
	req := NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Booking starting exactly when the requested window ends
	payload = "{\"spaceId\": \"" + spaceID2 + "\", \"enter\": \"2030-09-01T17:00:00+02:00\", \"leave\": \"2030-09-01T19:00:00+02:00\"}"
	req = NewHTTPRequest("POST", "/booking/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Check
	enter := "2030-09-01T08:30:00+02:00"
	leave := "2030-09-01T17:00:00+02:00"
	req = NewHTTPRequest("GET", "/location/"+locationID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements")
	}
	CheckTestBool(t, true, resBody[0].Available)
	CheckTestBool(t, true, resBody[1].Available)
	CheckTestBool(t, true, resBody[2].Available)
}

func TestSpacesImage(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureSpaceImages.Name, "1")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)
	location, space := CreateTestLocationAndSpace(org)
	url := "/location/" + location.ID + "/space/" + space.ID + "/image"
	data := CreateTestPNG(40, 30)

	req := NewHTTPRequest("GET", url, user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	req = NewHTTPRequest("POST", url, user.ID, bytes.NewBuffer(data))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	req = NewHTTPRequest("POST", url, admin.ID, bytes.NewBuffer(data))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", url, user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var image *GetSpaceImageResponse
	json.Unmarshal(res.Body.Bytes(), &image)
	CheckTestString(t, "image/png", image.MimeType)
	CheckTestUint(t, 40, image.Width)
	CheckTestUint(t, 30, image.Height)
	decoded, _ := base64.StdEncoding.DecodeString(image.Data)
	CheckTestBool(t, true, bytes.Equal(data, decoded))

	req = NewHTTPRequest("GET", "/location/"+location.ID+"/space/"+space.ID, user.ID, nil)
	res = ExecuteTestRequest(req)
	var single *GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &single)
	CheckTestBool(t, true, single.HasImage)

	req = NewHTTPRequest("GET", "/location/"+location.ID+"/space/", user.ID, nil)
	res = ExecuteTestRequest(req)
	var list []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &list)
	CheckTestInt(t, 1, len(list))
	CheckTestBool(t, true, list[0].HasImage)

	req = NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability", user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var availability []*GetSpaceAvailabilityResponse
	json.Unmarshal(res.Body.Bytes(), &availability)
	CheckTestInt(t, 1, len(availability))
	CheckTestBool(t, true, availability[0].HasImage)

	req = NewHTTPRequest("DELETE", url, user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	req = NewHTTPRequest("DELETE", url, admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", url, user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestSpacesImageFeatureDisabled(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	location, space := CreateTestLocationAndSpace(org)
	url := "/location/" + location.ID + "/space/" + space.ID + "/image"

	req := NewHTTPRequest("POST", url, admin.ID, bytes.NewBuffer(CreateTestPNG(1, 1)))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusPaymentRequired, res.Code)
}

func TestSpacesImageInvalid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureSpaceImages.Name, "1")
	admin := CreateTestUserOrgAdmin(org)
	location, space := CreateTestLocationAndSpace(org)
	url := "/location/" + location.ID + "/space/" + space.ID + "/image"

	req := NewHTTPRequest("POST", url, admin.ID, bytes.NewBufferString("no image"))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeSpaceImageInvalidFormat), res.Header().Get("X-Error-Code"))

	req = NewHTTPRequest("POST", url, admin.ID, bytes.NewBuffer(make([]byte, service.SpaceImageMaxBytes+10)))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeSpaceImageTooLarge), res.Header().Get("X-Error-Code"))
}

func TestSpacesImageForeignOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureSpaceImages.Name, "1")
	admin := CreateTestUserOrgAdmin(org)
	location, space := CreateTestLocationAndSpace(org)
	org2 := CreateTestOrg("test2.com")
	admin2 := CreateTestUserOrgAdmin(org2)
	location2, _ := CreateTestLocationAndSpace(org2)
	data := CreateTestPNG(1, 1)

	req := NewHTTPRequest("POST", "/location/"+location.ID+"/space/"+space.ID+"/image", admin.ID, bytes.NewBuffer(data))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	for _, url := range []string{
		"/location/" + location.ID + "/space/" + space.ID + "/image",
		"/location/" + location2.ID + "/space/" + space.ID + "/image",
	} {
		req = NewHTTPRequest("GET", url, admin2.ID, nil)
		res = ExecuteTestRequest(req)
		CheckTestBool(t, true, res.Code == http.StatusForbidden || res.Code == http.StatusNotFound)

		req = NewHTTPRequest("POST", url, admin2.ID, bytes.NewBuffer(data))
		res = ExecuteTestRequest(req)
		CheckTestBool(t, true, res.Code == http.StatusForbidden || res.Code == http.StatusNotFound)

		req = NewHTTPRequest("DELETE", url, admin2.ID, nil)
		res = ExecuteTestRequest(req)
		CheckTestBool(t, true, res.Code == http.StatusForbidden || res.Code == http.StatusNotFound)
	}

	req = NewHTTPRequest("GET", "/location/"+location.ID+"/space/"+space.ID+"/image", admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestSpaceRouterBulkUpdateForeignOrgAllowedBookerGroup(t *testing.T) {
	ClearTestDB()
	foreignOrg := CreateTestOrg("foreign.com")
	foreignGroup := CreateTestGroup(foreignOrg, nil)

	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	location, space := CreateTestLocationAndSpace(org)

	// Attempt to create a space with a foreign org's group as allowed booker
	payload := `{
		"creates": [
			{"name": "H1", "x": 50, "y": 110, "width": 210, "height": 310, "rotation": 90, "shape": "rect", "fontSize": "normal", "allowedBookerGroupIds": ["` + foreignGroup.ID + `"]}
		]
	}`
	req := NewHTTPRequest("POST", "/location/"+location.ID+"/space/bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *BulkUpdateResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, false, resBody.Creates[0].Success)
	spaces, err := GetSpaceRepository().GetAll(location.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, len(spaces))

	// Attempt to update an existing space to use a foreign org's group as allowed booker
	payload = `{
		"updates": [
			{"id": "` + space.ID + `", "name": "Changed", "x": 50, "y": 110, "width": 210, "height": 310, "rotation": 90, "shape": "rect", "fontSize": "normal", "allowedBookerGroupIds": ["` + foreignGroup.ID + `"]}
		]
	}`
	req = NewHTTPRequest("POST", "/location/"+location.ID+"/space/bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, false, resBody.Updates[0].Success)

	allowedBookers, err := GetSpaceRepository().GetAllowedBookersGroupIDs(space)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, len(allowedBookers))
	unchanged, err := GetSpaceRepository().GetOne(space.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, space.Name, unchanged.Name)
}

func TestSpaceRouterBulkUpdateDuplicateApproverGroup(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	location, space := CreateTestLocationAndSpace(org)
	group := CreateTestGroup(org, nil)

	// Attempt to create a public space with a duplicated approver group
	payload := `{
		"creates": [
			{"name": "H1", "x": 50, "y": 110, "width": 210, "height": 310, "rotation": 90, "shape": "rect", "fontSize": "normal", "publicBookingEnabled": true, "approverGroupIds": ["` + group.ID + `", "` + group.ID + `"]}
		]
	}`
	req := NewHTTPRequest("POST", "/location/"+location.ID+"/space/bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *BulkUpdateResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 1, len(resBody.Creates))
	CheckTestBool(t, false, resBody.Creates[0].Success)
	spaces, err := GetSpaceRepository().GetAll(location.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, len(spaces))

	// Attempt to update an existing space with a duplicated approver group
	payload = `{
		"updates": [
			{"id": "` + space.ID + `", "name": "Changed", "x": 50, "y": 110, "width": 210, "height": 310, "rotation": 90, "shape": "rect", "fontSize": "normal", "publicBookingEnabled": true, "approverGroupIds": ["` + group.ID + `", "` + group.ID + `"]}
		]
	}`
	req = NewHTTPRequest("POST", "/location/"+location.ID+"/space/bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 1, len(resBody.Updates))
	CheckTestBool(t, false, resBody.Updates[0].Success)
	unchanged, err := GetSpaceRepository().GetOne(space.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, space.Name, unchanged.Name)
	CheckTestBool(t, false, unchanged.PublicBookingEnabled)
	approvers, err := GetSpaceRepository().GetApproverGroupIDs(space.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, len(approvers))

	// Same request with a single approver group succeeds
	payload = `{
		"creates": [
			{"name": "H1", "x": 50, "y": 110, "width": 210, "height": 310, "rotation": 90, "shape": "rect", "fontSize": "normal", "publicBookingEnabled": true, "approverGroupIds": ["` + group.ID + `"]}
		]
	}`
	req = NewHTTPRequest("POST", "/location/"+location.ID+"/space/bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	resBody = nil
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, resBody.Creates[0].Success)
	approvers, err = GetSpaceRepository().GetApproverGroupIDs(resBody.Creates[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, len(approvers))
}

func TestSpacesBlockedPeriod(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	location := &Location{Name: "Location 1", OrganizationID: org.ID}
	GetLocationRepository().Create(location)
	baseURL := "/location/" + location.ID + "/space/"

	payload := `{"name": "H1", "shape": "rect", "fontSize": "normal", "blockedFrom": "2030-09-04", "blockedUntil": "2030-09-06"}`
	req := NewHTTPRequest("POST", baseURL, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	req = NewHTTPRequest("GET", baseURL+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "2030-09-04", resBody.BlockedFrom)
	CheckTestString(t, "2030-09-06", resBody.BlockedUntil)

	// Only end date
	payload = `{"name": "H1", "shape": "rect", "fontSize": "normal", "blockedUntil": "2030-09-06"}`
	req = NewHTTPRequest("PUT", baseURL+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	req = NewHTTPRequest("GET", baseURL, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	var list []*GetSpaceResponse
	json.Unmarshal(res.Body.Bytes(), &list)
	CheckTestInt(t, 1, len(list))
	CheckTestString(t, "", list[0].BlockedFrom)
	CheckTestString(t, "2030-09-06", list[0].BlockedUntil)

	req = NewHTTPRequest("GET", baseURL+"availability?enter=2030-09-05T08:00:00Z&leave=2030-09-05T17:00:00Z", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var availability []*GetSpaceAvailabilityResponse
	json.Unmarshal(res.Body.Bytes(), &availability)
	CheckTestInt(t, 1, len(availability))
	CheckTestString(t, "2030-09-06", availability[0].BlockedUntil)
	CheckTestBool(t, false, availability[0].IsAllowed)

	// Bulk update clears the period
	payload = `{"updates": [{"id": "` + id + `", "name": "H1", "shape": "rect", "fontSize": "normal"}]}`
	req = NewHTTPRequest("POST", baseURL+"bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var bulkRes *BulkUpdateResponse
	json.Unmarshal(res.Body.Bytes(), &bulkRes)
	CheckTestBool(t, true, bulkRes.Updates[0].Success)
	space, _ := GetSpaceRepository().GetOne(id)
	CheckTestBool(t, true, space.BlockedFrom == nil)
	CheckTestBool(t, true, space.BlockedUntil == nil)
}

func TestSpacesBlockedPeriodInvalid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	location, space := CreateTestLocationAndSpace(org)
	baseURL := "/location/" + location.ID + "/space/"

	payloads := []string{
		`{"name": "H1", "shape": "rect", "fontSize": "normal", "blockedFrom": "2030-09-06", "blockedUntil": "2030-09-04"}`,
		`{"name": "H1", "shape": "rect", "fontSize": "normal", "blockedFrom": "04.09.2030"}`,
		`{"name": "H1", "shape": "rect", "fontSize": "normal", "blockedUntil": "2030-09-04T00:00:00Z"}`,
	}
	for _, payload := range payloads {
		req := NewHTTPRequest("POST", baseURL, loginResponse.UserID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
		req = NewHTTPRequest("PUT", baseURL+space.ID, loginResponse.UserID, bytes.NewBufferString(payload))
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}

	payload := `{"creates": [` + payloads[0] + `], "updates": [{"id": "` + space.ID + `", "name": "H1", "shape": "rect", "fontSize": "normal", "blockedFrom": "2030-09-06", "blockedUntil": "2030-09-04"}]}`
	req := NewHTTPRequest("POST", baseURL+"bulk", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var bulkRes *BulkUpdateResponse
	json.Unmarshal(res.Body.Bytes(), &bulkRes)
	CheckTestBool(t, false, bulkRes.Creates[0].Success)
	CheckTestBool(t, false, bulkRes.Updates[0].Success)
	spaces, _ := GetSpaceRepository().GetAll(location.ID)
	CheckTestInt(t, 1, len(spaces))
	CheckTestBool(t, true, spaces[0].BlockedFrom == nil)
}

func TestSpacesPublicBookingWithoutApprovers(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	location, _ := CreateTestLocationAndSpace(org)
	baseURL := "/location/" + location.ID + "/space/"
	checkEnabled := func(id string) {
		t.Helper()
		space, err := GetSpaceRepository().GetOne(id)
		if err != nil {
			t.Fatal(err)
		}
		CheckTestBool(t, true, space.PublicBookingEnabled)
	}

	// Create and update
	payload := `{"name": "H1", "enabled": true, "shape": "rect", "fontSize": "normal", "publicBookingEnabled": true}`
	res := ExecuteTestRequest(NewHTTPRequest("POST", baseURL, loginResponse.UserID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")
	checkEnabled(id)
	res = ExecuteTestRequest(NewHTTPRequest("PUT", baseURL+id, loginResponse.UserID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	checkEnabled(id)

	// Bulk create and update
	payload = `{
		"creates": [{"name": "H2", "enabled": true, "shape": "rect", "fontSize": "normal", "publicBookingEnabled": true, "approverGroupIds": []}],
		"updates": [{"id": "` + id + `", "name": "H1", "enabled": true, "shape": "rect", "fontSize": "normal", "publicBookingEnabled": true, "approverGroupIds": []}]
	}`
	res = ExecuteTestRequest(NewHTTPRequest("POST", baseURL+"bulk", loginResponse.UserID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *BulkUpdateResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, resBody.Creates[0].Success)
	CheckTestBool(t, true, resBody.Updates[0].Success)
	checkEnabled(resBody.Creates[0].ID)
	checkEnabled(id)

	// The last approver group can be removed
	group := CreateTestGroup(org, user)
	GetSpaceRepository().AddApprovers(&Space{ID: id}, []string{group.ID})
	res = ExecuteTestRequest(NewHTTPRequest("POST", baseURL+id+"/approver/remove", loginResponse.UserID, bytes.NewBufferString(`["`+group.ID+`"]`)))
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	checkEnabled(id)
}

func TestSpacesAvailabilityRangeTooLong(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginAdmin := LoginTestUser(admin.ID)
	member := CreateTestUserInOrg(org)
	loginMember := LoginTestUser(member.ID)

	location, _ := CreateTestLocationAndSpace(org)

	now := time.Now().UTC().Truncate(time.Second)
	enter := now.AddDate(0, 0, 1).Format(time.RFC3339)

	// With the default maximum booking duration the cap is 48 days.
	leaveTooLong := now.AddDate(0, 0, 101).Format(time.RFC3339)
	for _, userID := range []string{loginAdmin.UserID, loginMember.UserID} {
		req := NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leaveTooLong), userID, nil)
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}

	// A month-calendar-sized window (a month plus a week on either side)
	// must keep working for every user.
	leaveMonthView := now.AddDate(0, 0, 47).Format(time.RFC3339)
	for _, userID := range []string{loginAdmin.UserID, loginMember.UserID} {
		req := NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leaveMonthView), userID, nil)
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusOK, res.Code)
	}
}

func TestSpacesAvailabilityRangeInvalid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginAdmin := LoginTestUser(admin.ID)

	location, _ := CreateTestLocationAndSpace(org)

	now := time.Now().UTC().Truncate(time.Second)
	enter := now.AddDate(0, 0, 1).Format(time.RFC3339)

	// leave equal to enter
	req := NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(enter), loginAdmin.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// leave before enter
	leave := now.Format(time.RFC3339)
	req = NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginAdmin.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestSpacesAvailabilityRangeFollowsMaxBookingDuration(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	// 90 days maximum booking duration -> cap is 90 days plus slack
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "2160")
	admin := CreateTestUserOrgAdmin(org)
	loginAdmin := LoginTestUser(admin.ID)

	location, _ := CreateTestLocationAndSpace(org)

	now := time.Now().UTC().Truncate(time.Second)
	enter := now.AddDate(0, 0, 1).Format(time.RFC3339)

	// 60 days: above the default cap, within the organization's maximum
	// booking duration
	leave := now.AddDate(0, 0, 61).Format(time.RFC3339)
	req := NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginAdmin.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// 100 days: beyond the maximum booking duration plus slack
	leave = now.AddDate(0, 0, 101).Format(time.RFC3339)
	req = NewHTTPRequest("GET", "/location/"+location.ID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), loginAdmin.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func createTestBookingsAroundToday(t *testing.T, booker *User, space *Space) {
	now := time.Now()
	for _, offsetDay := range []int{-10, 10} {
		day := now.AddDate(0, 0, offsetDay)
		booking := &Booking{
			UserID:  booker.ID,
			SpaceID: space.ID,
			Enter:   time.Date(day.Year(), day.Month(), day.Day(), 9, 0, 0, 0, time.UTC),
			Leave:   time.Date(day.Year(), day.Month(), day.Day(), 17, 0, 0, 0, time.UTC),
			Subject: strconv.Itoa(offsetDay),
		}
		CheckTestIsNil(t, GetBookingRepository().Create(booking))
	}
}

func getTestAvailabilityBookings(t *testing.T, locationID, userID, enter, leave string) []*GetSpaceAvailabilityBookingsResponse {
	req := NewHTTPRequest("GET", "/location/"+locationID+"/space/availability?enter="+url.QueryEscape(enter)+"&leave="+url.QueryEscape(leave), userID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetSpaceAvailabilityResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	bookings := []*GetSpaceAvailabilityBookingsResponse{}
	for _, space := range resBody {
		bookings = append(bookings, space.Bookings...)
	}
	return bookings
}

func TestSpacesAvailabilityPastBookingsMember(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	booker := CreateTestUserInOrg(org)
	booker.Email = "jane.roe@seatsurfing.io"
	booker.Firstname = "Jane"
	booker.Lastname = "Roe"
	GetUserRepository().Update(booker)

	member := CreateTestUserInOrg(org)
	loginMember := LoginTestUser(member.ID)

	location, space := CreateTestLocationAndSpace(org)
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")
	createTestBookingsAroundToday(t, booker, space)

	now := time.Now().UTC().Truncate(time.Second)

	// A window reaching from the past into the future only returns the
	// future booking to a member without booking read access.
	enter := now.AddDate(0, 0, -20).Format(time.RFC3339)
	leave := now.AddDate(0, 0, 20).Format(time.RFC3339)
	bookings := getTestAvailabilityBookings(t, location.ID, loginMember.UserID, enter, leave)
	CheckTestInt(t, 1, len(bookings))
	CheckTestString(t, "10", bookings[0].Subject)
	CheckTestString(t, booker.Email, bookings[0].UserEmail)

	// A window entirely in the past returns no bookings at all.
	enter = now.AddDate(0, 0, -20).Format(time.RFC3339)
	leave = now.AddDate(0, 0, -5).Format(time.RFC3339)
	bookings = getTestAvailabilityBookings(t, location.ID, loginMember.UserID, enter, leave)
	CheckTestInt(t, 0, len(bookings))
}

func TestSpacesAvailabilityPastBookingsAdmin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	booker := CreateTestUserInOrg(org)
	admin := CreateTestUserOrgAdmin(org)
	loginAdmin := LoginTestUser(admin.ID)

	location, space := CreateTestLocationAndSpace(org)
	createTestBookingsAroundToday(t, booker, space)

	now := time.Now().UTC().Truncate(time.Second)

	// Users with booking read access keep seeing past bookings within the
	// allowed range.
	enter := now.AddDate(0, 0, -20).Format(time.RFC3339)
	leave := now.AddDate(0, 0, 20).Format(time.RFC3339)
	bookings := getTestAvailabilityBookings(t, location.ID, loginAdmin.UserID, enter, leave)
	CheckTestInt(t, 2, len(bookings))
}
