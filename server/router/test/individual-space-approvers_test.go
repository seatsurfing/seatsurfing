package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestIndividualSpaceApproversAPICompatibility(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionAreas: PermissionLevelAdmin})
	user := CreateTestUserInOrg(org)
	location, space := CreateTestLocationAndSpace(org)
	group := CreateTestGroup(org, user)
	CheckTestIsNil(t, GetSpaceRepository().AddApprovers(space, []string{group.ID}))
	path := "/location/" + location.ID + "/space/"
	body := func(extra string) string {
		return `{"name":"Desk","enabled":true,"shape":"rect","fontSize":"normal"` + extra + `}`
	}
	update := func(extra string, status int) {
		t.Helper()
		res := ExecuteTestRequest(NewHTTPRequest("PUT", path+space.ID, admin.ID, bytes.NewBufferString(body(extra))))
		CheckTestResponseCode(t, status, res.Code)
	}
	read := func(actor string) *GetSpaceResponse {
		t.Helper()
		res := ExecuteTestRequest(NewHTTPRequest("GET", path+space.ID, actor, nil))
		CheckTestResponseCode(t, http.StatusOK, res.Code)
		var result GetSpaceResponse
		CheckTestIsNil(t, json.Unmarshal(res.Body.Bytes(), &result))
		return &result
	}
	update(fmt.Sprintf(`,"approverGroupIds":[%q],"approverUserIds":[%q]`, group.ID, user.ID), http.StatusNoContent)
	got := read(admin.ID)
	CheckTestInt(t, 1, len(*got.ApproverUserIDs))
	CheckTestInt(t, 1, len(got.ApproverUsers))
	CheckTestString(t, user.Email, got.ApproverUsers[0].Email)
	// Older clients retain direct assignments through PUT and bulk updates.
	update(``, http.StatusNoContent)
	update(`,"approverUserIds":null`, http.StatusNoContent)
	update(`,"approverGroupIds":[]`, http.StatusNoContent)
	CheckTestInt(t, 1, len(read(admin.ID).ApproverGroupIDs))
	bulk := `{"updates":[` + body(fmt.Sprintf(`,"id":%q,"approverGroupIds":[%q]`, space.ID, group.ID)) + `]}`
	res := ExecuteTestRequest(NewHTTPRequest("POST", path+"bulk", admin.ID, bytes.NewBufferString(bulk)))
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	CheckTestInt(t, 1, len(*read(admin.ID).ApproverUserIDs))
	bulk = `{"updates":[` + body(fmt.Sprintf(`,"id":%q,"approverGroupIds":[%q],"approverUserIds":[%q]`, space.ID, group.ID, user.ID)) + `]}`
	res = ExecuteTestRequest(NewHTTPRequest("POST", path+"bulk", admin.ID, bytes.NewBufferString(bulk)))
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var mixed BulkUpdateResponse
	CheckTestIsNil(t, json.Unmarshal(res.Body.Bytes(), &mixed))
	CheckTestBool(t, true, mixed.Updates[0].Success)
	CheckTestInt(t, 1, len(read(admin.ID).ApproverGroupIDs))
	CheckTestInt(t, 1, len(*read(admin.ID).ApproverUserIDs))
	// Group endpoints leave individual assignments intact.
	res = ExecuteTestRequest(NewHTTPRequest("POST", path+space.ID+"/approver/remove", admin.ID, bytes.NewBufferString(fmt.Sprintf(`[%q]`, group.ID))))
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	CheckTestInt(t, 1, len(*read(admin.ID).ApproverUserIDs))
	hidden := read(user.ID)
	CheckTestBool(t, true, hidden.ApproverUserIDs == nil)
	CheckTestInt(t, 0, len(hidden.ApproverUsers))
	update(`,"approverUserIds":[]`, http.StatusNoContent)
	CheckTestInt(t, 0, len(*read(admin.ID).ApproverUserIDs))
	// Single-space creation accepts direct approvers.
	res = ExecuteTestRequest(NewHTTPRequest("POST", path, admin.ID, bytes.NewBufferString(body(fmt.Sprintf(`,"approverUserIds":[%q]`, user.ID)))))
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	created, err := GetSpaceRepository().GetUserApproversForSpaces(org.ID, []string{res.Header().Get("X-Object-Id")})
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(created))
	// The area administrator's picker needs no separate Users permission.
	res = ExecuteTestRequest(NewHTTPRequest("GET", "/search/?query="+user.Email+"&includeUsers=1", admin.ID, nil))
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var search GetSearchResultsResponse
	CheckTestIsNil(t, json.Unmarshal(res.Body.Bytes(), &search))
	CheckTestInt(t, 1, len(search.Users))
}

func TestIndividualSpaceApproversAPIRejectsReferencesAtomically(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)
	foreign := CreateTestUserInOrg(CreateTestOrg("foreign.com"))
	location, space := CreateTestLocationAndSpace(org)
	group := CreateTestGroup(org, user)
	CheckTestIsNil(t, GetSpaceRepository().ReplaceApprovers(org.ID, space.ID, []string{group.ID}, []string{user.ID}))
	path := "/location/" + location.ID + "/space/"
	for _, refs := range []string{fmt.Sprintf(`[%q]`, foreign.ID), fmt.Sprintf(`[%q,%q]`, user.ID, user.ID), `["invalid"]`, `["00000000-0000-0000-0000-000000000001"]`} {
		body := `{"name":"Changed","shape":"rect","fontSize":"normal","approverGroupIds":[],"approverUserIds":` + refs + `}`
		res := ExecuteTestRequest(NewHTTPRequest("PUT", path+space.ID, admin.ID, bytes.NewBufferString(body)))
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
		groups, err := GetSpaceRepository().GetApproverGroupIDs(space.ID)
		CheckTestIsNil(t, err)
		CheckTestInt(t, 1, len(groups))
		users, err := GetSpaceRepository().GetUserApproversForSpaces(org.ID, []string{space.ID})
		CheckTestIsNil(t, err)
		CheckTestInt(t, 1, len(users))
	}
	res := ExecuteTestRequest(NewHTTPRequest("PUT", path+space.ID, user.ID, bytes.NewBufferString(`{"name":"Denied","shape":"rect","fontSize":"normal","approverUserIds":[]}`)))
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
	bulk := fmt.Sprintf(`{"updates":[{"id":%q,"name":"Changed","shape":"rect","fontSize":"normal","approverGroupIds":[],"approverUserIds":[%q]}]}`, space.ID, foreign.ID)
	res = ExecuteTestRequest(NewHTTPRequest("POST", path+"bulk", admin.ID, bytes.NewBufferString(bulk)))
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var result BulkUpdateResponse
	CheckTestIsNil(t, json.Unmarshal(res.Body.Bytes(), &result))
	CheckTestBool(t, false, result.Updates[0].Success)
	groups, err := GetSpaceRepository().GetApproverGroupIDs(space.ID)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(groups))
}

func TestIndividualSpaceApproversRecurringAndPublic(t *testing.T) {
	for _, public := range []bool{false, true} {
		t.Run(fmt.Sprint(public), func(t *testing.T) {
			ClearTestDB()
			org := CreateTestOrg("test.com")
			user := CreateTestUserInOrg(org)
			approver := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionApprovals: PermissionLevelWrite})
			_, space := CreateTestLocationAndSpace(org)
			CheckTestIsNil(t, GetSpaceRepository().ReplaceApprovers(org.ID, space.ID, nil, []string{approver.ID}))
			CheckTestIsNil(t, GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1"))
			CheckTestIsNil(t, GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000"))
			if public {
				enablePublicBookingForOrgAndSpace(org, space)
				id := createTestPublicBookingAuthState(t, space, time.Date(2030, 9, 2, 9, 0, 0, 0, time.UTC), time.Date(2030, 9, 2, 17, 0, 0, 0, time.UTC))
				res := ExecuteTestRequest(NewHTTPRequest("POST", "/public-booking/confirm/"+id, "", nil))
				CheckTestResponseCode(t, http.StatusOK, res.Code)
			} else {
				CheckTestIsNil(t, GetSettingsRepository().Set(org.ID, SettingFeatureRecurringBookings.Name, "1"))
				body := fmt.Sprintf(`{"spaceId":%q,"subject":"Recurring","enter":"2030-09-02T09:00:00Z","leave":"2030-09-02T17:00:00Z","end":"2030-09-03T00:00:00Z","cadence":1,"cycle":1}`, space.ID)
				res := ExecuteTestRequest(NewHTTPRequest("POST", "/recurring-booking/", user.ID, bytes.NewBufferString(body)))
				CheckTestResponseCode(t, http.StatusCreated, res.Code)
			}
			pending, err := GetBookingRepository().GetBookingsRequiringApproval(approver.ID)
			CheckTestIsNil(t, err)
			if len(pending) == 0 {
				t.Fatal("expected pending booking")
			}
			for _, booking := range pending {
				CheckTestBool(t, false, booking.Approved)
				res := ExecuteTestRequest(NewHTTPRequest("POST", "/booking/"+booking.ID+"/approve", user.ID, bytes.NewBufferString(`{"approved":true}`)))
				CheckTestResponseCode(t, http.StatusForbidden, res.Code)
				res = ExecuteTestRequest(NewHTTPRequest("POST", "/booking/"+booking.ID+"/approve", approver.ID, bytes.NewBufferString(`{"approved":false}`)))
				CheckTestResponseCode(t, http.StatusNoContent, res.Code)
			}
		})
	}
}
