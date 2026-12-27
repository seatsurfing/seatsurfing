package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func putTestUser(adminID string, u *User, disabled *bool) int {
	body, _ := json.Marshal(CreateUserRequest{
		Email:     u.Email,
		Firstname: "Jane",
		Lastname:  "Renamed",
		Disabled:  disabled,
	})
	return ExecuteTestRequest(NewHTTPRequest("PUT", "/user/"+u.ID, adminID, bytes.NewBuffer(body))).Code
}

func getTestUser(t *testing.T, adminID, userID string) GetUserDetailResponse {
	res := ExecuteTestRequest(NewHTTPRequest("GET", "/user/"+userID, adminID, nil))
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var m GetUserDetailResponse
	json.Unmarshal(res.Body.Bytes(), &m)
	return m
}

func setTestUserState(t *testing.T, userID string, disabled bool, banExpiry *time.Time) {
	u, err := GetUserRepository().GetOne(userID)
	if err != nil {
		t.Fatal(err)
	}
	u.Disabled = disabled
	u.BanExpiry = banExpiry
	if err := GetUserRepository().Update(u); err != nil {
		t.Fatal(err)
	}
}

func loginForSession(t *testing.T, u *User) string {
	res := ExecuteTestRequest(NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(loginPayload(u, TestPassword, ""))))
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var m JWTResponse
	json.Unmarshal(res.Body.Bytes(), &m)
	return m.AccessToken
}

func requestSelf(accessToken string) int {
	return ExecuteTestRequest(NewHTTPRequestWithAccessToken("GET", "/user/me", accessToken, nil)).Code
}

func TestUsersUpdateKeepsDisabledState(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	u := createLoginSecurityUser(org, "")
	token := loginForSession(t, u)
	lastActivity := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := GetUserRepository().UpdateLastActivity(u.ID, lastActivity); err != nil {
		t.Fatal(err)
	}

	setTestUserState(t, u.ID, true, nil)
	CheckTestResponseCode(t, http.StatusNoContent, putTestUser(admin.ID, u, nil))

	after, _ := GetUserRepository().GetOne(u.ID)
	CheckTestBool(t, true, after.Disabled)
	CheckTestBool(t, true, after.LastActivityAtUTC != nil && after.LastActivityAtUTC.Equal(lastActivity))
	CheckTestInt(t, http.StatusBadRequest, doLogin(u, TestPassword, ""))
	CheckTestInt(t, http.StatusUnauthorized, requestSelf(token))

	// Sending the current value changes nothing either
	disabled := true
	CheckTestResponseCode(t, http.StatusNoContent, putTestUser(admin.ID, u, &disabled))
	CheckTestBool(t, true, getTestUser(t, admin.ID, u.ID).Disabled != nil && *getTestUser(t, admin.ID, u.ID).Disabled)
}

func TestUsersUpdateDisableAndEnable(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	u := createLoginSecurityUser(org, "")
	token := loginForSession(t, u)

	disabled := true
	CheckTestResponseCode(t, http.StatusNoContent, putTestUser(admin.ID, u, &disabled))
	CheckTestBool(t, true, *getTestUser(t, admin.ID, u.ID).Disabled)
	CheckTestInt(t, http.StatusBadRequest, doLogin(u, TestPassword, ""))

	disabled = false
	CheckTestResponseCode(t, http.StatusNoContent, putTestUser(admin.ID, u, &disabled))
	CheckTestBool(t, false, *getTestUser(t, admin.ID, u.ID).Disabled)
	CheckTestInt(t, http.StatusOK, doLogin(u, TestPassword, ""))
	// Sessions from before the account was disabled stay ended
	CheckTestInt(t, http.StatusUnauthorized, requestSelf(token))
}

func TestUsersUpdateKeepsTemporaryLock(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	u := createLoginSecurityUser(org, "")
	banExpiry := time.Now().Add(time.Hour)
	setTestUserState(t, u.ID, true, &banExpiry)

	m := getTestUser(t, admin.ID, u.ID)
	CheckTestBool(t, false, *m.Disabled)
	CheckTestBool(t, true, m.BanExpiry != nil && m.BanExpiry.Sub(banExpiry).Abs() < time.Minute)

	// Saving what was read back must neither lift the lock nor make it permanent
	CheckTestResponseCode(t, http.StatusNoContent, putTestUser(admin.ID, u, m.Disabled))
	after, _ := GetUserRepository().GetOne(u.ID)
	CheckTestBool(t, true, after.Disabled)
	CheckTestBool(t, true, after.BanExpiry != nil)

	// Disabling a locked account makes it permanent
	disabled := true
	CheckTestResponseCode(t, http.StatusNoContent, putTestUser(admin.ID, u, &disabled))
	after, _ = GetUserRepository().GetOne(u.ID)
	CheckTestBool(t, true, after.Disabled)
	CheckTestBool(t, true, after.BanExpiry == nil)
}

func TestUsersUnlock(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	u := createLoginSecurityUser(org, "")
	unlock := func(callerID string) int {
		return ExecuteTestRequest(NewHTTPRequest("DELETE", "/user/"+u.ID+"/lock", callerID, nil)).Code
	}
	banExpiry := time.Now().Add(time.Hour)
	setTestUserState(t, u.ID, true, &banExpiry)

	CheckTestResponseCode(t, http.StatusForbidden, unlock(CreateTestUserInOrg(org).ID))
	otherOrg := CreateTestOrg("other.com")
	CheckTestResponseCode(t, http.StatusNotFound, unlock(CreateTestUserOrgAdminDomain(otherOrg, "other.com").ID))
	CheckTestInt(t, http.StatusBadRequest, doLogin(u, TestPassword, ""))

	CheckTestResponseCode(t, http.StatusNoContent, unlock(admin.ID))
	CheckTestInt(t, http.StatusOK, doLogin(u, TestPassword, ""))

	// A disabled account is not re-enabled by unlocking
	setTestUserState(t, u.ID, true, nil)
	CheckTestResponseCode(t, http.StatusNoContent, unlock(admin.ID))
	CheckTestInt(t, http.StatusBadRequest, doLogin(u, TestPassword, ""))
}

func TestUsersDisableGuards(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	disabled := true

	// Own account: ignored
	CheckTestResponseCode(t, http.StatusNoContent, putTestUser(admin.ID, admin, &disabled))
	after, _ := GetUserRepository().GetOne(admin.ID)
	CheckTestBool(t, false, after.Disabled)

	// Another administrator can be disabled
	second := CreateTestUserOrgAdmin(org)
	CheckTestResponseCode(t, http.StatusNoContent, putTestUser(admin.ID, second, &disabled))

	// The last active administrator can't. Service accounts don't count as one,
	// so one holding the administrator role must be stopped.
	serviceAccount := CreateTestUserOrgAdmin(org)
	serviceAccount.AccountType = AccountTypeServiceAccountRW
	if err := GetUserRepository().Update(serviceAccount); err != nil {
		t.Fatal(err)
	}
	res := ExecuteTestRequest(NewHTTPRequest("PUT", "/user/"+admin.ID, serviceAccount.ID, bytes.NewBufferString(
		`{"email": "`+admin.Email+`", "firstname": "Jane", "lastname": "Doe", "disabled": true}`)))
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeRoleWouldLeaveOrgWithoutAdmin), res.Header().Get("X-Error-Code"))
	after, _ = GetUserRepository().GetOne(admin.ID)
	CheckTestBool(t, false, after.Disabled)
}
