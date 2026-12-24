package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestGroupsEmptyResult(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	req := NewHTTPRequest("GET", "/group/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []string
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 0 {
		t.Fatalf("Expected empty array")
	}
}

func TestGroupsForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// Create
	payload := `{"name": "G1"}`
	req := NewHTTPRequest("POST", "/location/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// List
	req = NewHTTPRequest("GET", "/group/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestGroupsCRUD(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// 1. A) Create
	payload := `{"name": "G11"}`
	req := NewHTTPRequest("POST", "/group/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// 1. B) Try to create with same name
	payload = `{"name": "G11"}`
	req = NewHTTPRequest("POST", "/group/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeGroupNameAlreadyExists), res.Header().Get("X-Error-Code"))

	// 2. Read
	req = NewHTTPRequest("GET", "/group/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetGroupResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "G11", resBody.Name)

	// 3. Update
	payload = `{"name": "G1.2"}`
	req = NewHTTPRequest("PUT", "/group/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/group/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetGroupResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "G1.2", resBody2.Name)

	// 4. Delete
	req = NewHTTPRequest("DELETE", "/group/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/group/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestGroupsList(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	payload := `{"name": "G 1"}`
	req := NewHTTPRequest("POST", "/group/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	payload = `{"name": "G 2"}`
	req = NewHTTPRequest("POST", "/group/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	payload = `{"name": "G 0"}`
	req = NewHTTPRequest("POST", "/group/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	req = NewHTTPRequest("GET", "/group/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetGroupResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements")
	}
	CheckTestString(t, "G 0", resBody[0].Name)
	CheckTestString(t, "G 1", resBody[1].Name)
	CheckTestString(t, "G 2", resBody[2].Name)
}

func TestGroupsMembersCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	payload := `{"name": "G 1"}`
	req := NewHTTPRequest("POST", "/group/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	u1 := CreateTestUserInOrg(org)
	u2 := CreateTestUserInOrg(org)
	u3 := CreateTestUserInOrg(org)
	u4 := CreateTestUserInOrg(org)

	userIDs := []string{u1.ID, u2.ID, u3.ID}
	userIDsJson, _ := json.Marshal(userIDs)
	req = NewHTTPRequest("PUT", "/group/"+id+"/member", loginResponse.UserID, bytes.NewBuffer(userIDsJson))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	userIDs = []string{u4.ID}
	userIDsJson, _ = json.Marshal(userIDs)
	req = NewHTTPRequest("PUT", "/group/"+id+"/member", loginResponse.UserID, bytes.NewBuffer(userIDsJson))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	userIDs = []string{u2.ID}
	userIDsJson, _ = json.Marshal(userIDs)
	req = NewHTTPRequest("POST", "/group/"+id+"/member/remove", loginResponse.UserID, bytes.NewBuffer(userIDsJson))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/group/"+id+"/member", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetGroupMemberResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements")
	}
}

func createTestGroupWithMember(t *testing.T, org *Organization) (string, *User) {
	admin := CreateTestUserOrgAdmin(org)
	member := CreateTestUserInOrg(org)
	req := NewHTTPRequest("POST", "/group/", admin.ID, bytes.NewBufferString(`{"name": "G 1"}`))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")
	userIDsJson, _ := json.Marshal([]string{member.ID})
	req = NewHTTPRequest("PUT", "/group/"+id+"/member", admin.ID, bytes.NewBuffer(userIDsJson))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	return id, member
}

func TestGroupsMembersReducedView(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	id, member := createTestGroupWithMember(t, org)
	groupReader := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionGroups: PermissionLevelRead})
	userAdmin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionGroups: PermissionLevelRead,
		PermissionUsers:  PermissionLevelAdmin,
	})

	for _, caller := range []*User{groupReader, userAdmin} {
		req := NewHTTPRequest("GET", "/group/"+id+"/member", caller.ID, nil)
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusOK, res.Code)
		var body []map[string]interface{}
		json.Unmarshal(res.Body.Bytes(), &body)
		CheckTestInt(t, 1, len(body))
		CheckTestString(t, member.ID, body[0]["id"].(string))
		CheckTestString(t, member.Email, body[0]["email"].(string))
		for _, k := range []string{"roleIds", "accountType", "authProviderId", "totpEnabled", "hasPasskeys", "requirePassword", "passwordPending", "lastActivity", "createdAt"} {
			if _, ok := body[0][k]; ok {
				t.Fatalf("Expected field %s to be absent", k)
			}
		}
	}
}

func TestGroupsMembersAddForeignOrg(t *testing.T) {
	ClearTestDB()
	org1 := CreateTestOrg("test1.com")
	GetSettingsRepository().Set(org1.ID, SettingFeatureGroups.Name, "1")
	org2 := CreateTestOrg("test2.com")
	GetSettingsRepository().Set(org2.ID, SettingFeatureGroups.Name, "1")
	user := CreateTestUserOrgAdmin(org1)
	loginResponse := LoginTestUser(user.ID)

	payload := `{"name": "G 1"}`
	req := NewHTTPRequest("POST", "/group/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	u1 := CreateTestUserInOrg(org1)
	u2 := CreateTestUserInOrg(org2)

	userIDs := []string{u1.ID, u2.ID}
	userIDsJson, _ := json.Marshal(userIDs)
	req = NewHTTPRequest("PUT", "/group/"+id+"/member", loginResponse.UserID, bytes.NewBuffer(userIDsJson))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestGroupsListForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	// Regular user (not space admin or org admin) → 403
	req := NewHTTPRequest("GET", "/group/", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestGroupsCreateForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	payload := `{"name": "Test Group"}`
	req := NewHTTPRequest("POST", "/group/", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestGroupsUpdateForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)

	// Admin creates group
	payload := `{"name": "Test Group"}`
	req := NewHTTPRequest("POST", "/group/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Regular user tries to update → 403
	payload = `{"name": "Updated"}`
	req = NewHTTPRequest("PUT", "/group/"+id, user.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestGroupsDeleteForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)

	// Admin creates group
	payload := `{"name": "Test Group"}`
	req := NewHTTPRequest("POST", "/group/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Regular user tries to delete → 403
	req = NewHTTPRequest("DELETE", "/group/"+id, user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestGroupsGetNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	fakeID := "00000000-0000-0000-0000-000000000001"
	req := NewHTTPRequest("GET", "/group/"+fakeID, admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestGroupsDeleteLastPublicBookingApprover(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	CreateTestUserOrgAdmin(org)
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	location, space := CreateTestLocationAndSpace(org)
	enablePublicBookingForOrgAndSpace(org, space)
	group := CreateTestGroup(org, nil)
	secondGroup := CreateTestGroup(org, nil)
	if err := GetSpaceRepository().AddApprovers(space, []string{group.ID}); err != nil {
		t.Fatal(err)
	}
	if err := GetSpaceRepository().AddAllowedBookers(space, []string{group.ID}); err != nil {
		t.Fatal(err)
	}
	if err := GetLocationRepository().ReplaceAllowedBookers(location, []string{group.ID}); err != nil {
		t.Fatal(err)
	}
	groupsAdmin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionGroups: PermissionLevelAdmin,
	})

	req := NewHTTPRequest("DELETE", "/group/"+group.ID, groupsAdmin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeGroupLastApproverPublicBooking), res.Header().Get("X-Error-Code"))
	_, err := GetGroupRepository().GetOne(group.ID)
	CheckTestBool(t, true, err == nil)
	approvers, err := GetSpaceRepository().GetApproverGroupIDs(space.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(approvers))
	CheckTestString(t, group.ID, approvers[0])
	allowedBookers, err := GetSpaceRepository().GetAllowedBookersGroupIDs(space)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(allowedBookers))
	locationBookers, err := GetLocationRepository().GetAllAllowedBookersForLocationList([]string{location.ID})
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(locationBookers))
	unchanged, err := GetSpaceRepository().GetOne(space.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, unchanged.PublicBookingEnabled)

	if err := GetSpaceRepository().RemoveAllowedBookers(space, []string{group.ID}); err != nil {
		t.Fatal(err)
	}
	if err := GetLocationRepository().ReplaceAllowedBookers(location, []string{}); err != nil {
		t.Fatal(err)
	}
	if err := GetSpaceRepository().AddApprovers(space, []string{secondGroup.ID}); err != nil {
		t.Fatal(err)
	}
	req = NewHTTPRequest("DELETE", "/group/"+group.ID, groupsAdmin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	approvers, err = GetSpaceRepository().GetApproverGroupIDs(space.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(approvers))
	CheckTestString(t, secondGroup.ID, approvers[0])
}
