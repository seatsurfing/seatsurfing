package test

import (
	"bytes"
	"net/http"
	"strconv"
	"testing"

	"github.com/google/uuid"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func withDisablePasswordLogin(t *testing.T) {
	t.Helper()
	GetConfig().DisablePasswordLogin = true
	t.Cleanup(func() { GetConfig().DisablePasswordLogin = false })
}

func createPasswordUserWithPasskey(org *Organization) (*User, *Passkey) {
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)
	return user, createRouterTestPasskey(user, "Key")
}

func createTestOAuthProvider(org *Organization) *AuthProvider {
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	ap := &AuthProvider{OrganizationID: org.ID, Name: "TestProvider", ProviderType: int(OAuth2)}
	GetAuthProviderRepository().Create(ap)
	return ap
}

func TestPasskeyEndpointsDisabledWithDisablePasswordLogin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user, _ := createPasswordUserWithPasskey(org)
	withDisablePasswordLogin(t)

	req := NewHTTPRequest("POST", "/auth/passkey/login/begin", "", bytes.NewBufferString(`{"organizationId": "`+org.ID+`"}`))
	CheckTestResponseCode(t, http.StatusNotFound, ExecuteTestRequest(req).Code)

	req = NewHTTPRequest("POST", "/auth/passkey/login/finish", "", bytes.NewBufferString(`{"stateId": "`+uuid.New().String()+`", "credential": {}}`))
	CheckTestResponseCode(t, http.StatusNotFound, ExecuteTestRequest(req).Code)

	req = newWebAuthnRequest("POST", "/user/passkey/registration/begin", user.ID, nil)
	CheckTestResponseCode(t, http.StatusNotFound, ExecuteTestRequest(req).Code)

	req = newWebAuthnRequest("POST", "/user/passkey/registration/finish", user.ID, bytes.NewBufferString(`{"stateId": "`+uuid.New().String()+`", "name": "x", "credential": {}}`))
	CheckTestResponseCode(t, http.StatusNotFound, ExecuteTestRequest(req).Code)
}

func TestPasskeyLoginBeginEnabledByDefault(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	req := NewHTTPRequest("POST", "/auth/passkey/login/begin", "", bytes.NewBufferString(`{"organizationId": "`+org.ID+`"}`))
	CheckTestResponseCode(t, http.StatusOK, ExecuteTestRequest(req).Code)
}

func TestPasskeyRegistrationFinishRejectsIdPBoundUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user, _ := createPasswordUserWithPasskey(org)
	user.AuthProviderID = NullUUID(uuid.New().String())
	GetUserRepository().Update(user)

	req := newWebAuthnRequest("POST", "/user/passkey/registration/finish", user.ID, bytes.NewBufferString(`{"stateId": "`+uuid.New().String()+`", "name": "x", "credential": {}}`))
	CheckTestResponseCode(t, http.StatusForbidden, ExecuteTestRequest(req).Code)
}

func TestUserMigrateToIdPDeletesPasskeys(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	ap := createTestOAuthProvider(org)
	user, _ := createPasswordUserWithPasskey(org)
	other, _ := createPasswordUserWithPasskey(org)

	payload := `{"email": "` + user.Email + `", "firstname": "John", "lastname": "Doe", "authProviderId": "` + ap.ID + `", "accountType": ` + strconv.Itoa(int(AccountTypePerson)) + `}`
	req := NewHTTPRequest("PUT", "/user/"+user.ID, admin.ID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	count, _ := GetPasskeyRepository().GetCountByUserID(user.ID)
	CheckTestInt(t, 0, count)
	count, _ = GetPasskeyRepository().GetCountByUserID(other.ID)
	CheckTestInt(t, 1, count)
}

func TestUserResetToInvitationDeletesPasskeys(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user, _ := createPasswordUserWithPasskey(org)

	payload := `{"email": "` + user.Email + `", "firstname": "John", "lastname": "Doe", "sendInvitation": true, "accountType": ` + strconv.Itoa(int(AccountTypePerson)) + `}`
	req := NewHTTPRequest("PUT", "/user/"+user.ID, admin.ID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	count, _ := GetPasskeyRepository().GetCountByUserID(user.ID)
	CheckTestInt(t, 0, count)
}

func TestUserUpdateWithoutAuthChangeKeepsPasskeys(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user, _ := createPasswordUserWithPasskey(org)

	payload := `{"email": "` + user.Email + `", "firstname": "Jane", "lastname": "Doe", "accountType": ` + strconv.Itoa(int(AccountTypePerson)) + `}`
	req := NewHTTPRequest("PUT", "/user/"+user.ID, admin.ID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	count, _ := GetPasskeyRepository().GetCountByUserID(user.ID)
	CheckTestInt(t, 1, count)
}

func TestUserUpdateEmailChangeByAdminDeletesPasskeys(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user, _ := createPasswordUserWithPasskey(org)

	payload := `{"email": "updated-` + uuid.New().String() + `@test.com", "firstname": "Jane", "lastname": "Doe", "accountType": ` + strconv.Itoa(int(AccountTypePerson)) + `}`
	req := NewHTTPRequest("PUT", "/user/"+user.ID, admin.ID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	count, _ := GetPasskeyRepository().GetCountByUserID(user.ID)
	CheckTestInt(t, 0, count)
}

func TestUserUpdatePasswordChangeByAdminDeletesPasskeys(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user, _ := createPasswordUserWithPasskey(org)

	payload := `{"email": "` + user.Email + `", "firstname": "Jane", "lastname": "Doe", "password": "` + TestPasswordNew + `", "accountType": ` + strconv.Itoa(int(AccountTypePerson)) + `}`
	req := NewHTTPRequest("PUT", "/user/"+user.ID, admin.ID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	count, _ := GetPasskeyRepository().GetCountByUserID(user.ID)
	CheckTestInt(t, 0, count)
}

func TestUserUpdateOwnPasswordKeepsPasskeys(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)
	createRouterTestPasskey(user, "Key")

	payload := `{"email": "` + user.Email + `", "firstname": "Jane", "lastname": "Doe", "password": "` + TestPasswordNew + `", "accountType": ` + strconv.Itoa(int(AccountTypePerson)) + `}`
	req := NewHTTPRequest("PUT", "/user/"+user.ID, user.ID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	count, _ := GetPasskeyRepository().GetCountByUserID(user.ID)
	CheckTestInt(t, 1, count)
}

func TestSetPasswordSelfRejectedForIdPUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.AuthProviderID = NullUUID(uuid.New().String())
	GetUserRepository().Update(user)

	for _, id := range []string{"me", user.ID} {
		req := NewHTTPRequest("PUT", "/user/"+id+"/password", user.ID, bytes.NewBufferString(`{"password": "`+TestPassword+`"}`))
		CheckTestResponseCode(t, http.StatusForbidden, ExecuteTestRequest(req).Code)
	}
	user, _ = GetUserRepository().GetOne(user.ID)
	CheckTestString(t, "", string(user.HashedPassword))
}

func TestSetPasswordSelfRejectedForPendingUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.PasswordPending = true
	GetUserRepository().Update(user)

	req := NewHTTPRequest("PUT", "/user/me/password", user.ID, bytes.NewBufferString(`{"password": "`+TestPassword+`"}`))
	CheckTestResponseCode(t, http.StatusForbidden, ExecuteTestRequest(req).Code)
}

func TestSetPasswordSelfAllowedForLocalUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user, _ := createPasswordUserWithPasskey(org)

	req := NewHTTPRequest("PUT", "/user/me/password", user.ID, bytes.NewBufferString(`{"password": "`+TestPassword+`"}`))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	count, _ := GetPasskeyRepository().GetCountByUserID(user.ID)
	CheckTestInt(t, 1, count)
}

func TestSetPasswordByAdminDeletesPasskeys(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user, _ := createPasswordUserWithPasskey(org)

	req := NewHTTPRequest("PUT", "/user/"+user.ID+"/password", admin.ID, bytes.NewBufferString(`{"password": "`+TestPasswordNew+`"}`))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	count, _ := GetPasskeyRepository().GetCountByUserID(user.ID)
	CheckTestInt(t, 0, count)
}

func TestSetPasswordByAdminClearsAuthProvider(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)
	user.AuthProviderID = NullUUID(uuid.New().String())
	GetUserRepository().Update(user)

	req := NewHTTPRequest("PUT", "/user/"+user.ID+"/password", admin.ID, bytes.NewBufferString(`{"password": "`+TestPassword+`"}`))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	user, _ = GetUserRepository().GetOne(user.ID)
	CheckTestString(t, "", string(user.AuthProviderID))
	CheckTestBool(t, true, user.HashedPassword != "")
}

func TestSetPasswordRejectedWithDisablePasswordLogin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user, _ := createPasswordUserWithPasskey(org)
	withDisablePasswordLogin(t)

	for _, actor := range []string{user.ID, admin.ID} {
		req := NewHTTPRequest("PUT", "/user/"+user.ID+"/password", actor, bytes.NewBufferString(`{"password": "`+TestPassword+`"}`))
		CheckTestResponseCode(t, http.StatusNotFound, ExecuteTestRequest(req).Code)
	}
}
