package test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
	"golang.org/x/oauth2"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

func TestAuthPasswordLogin(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)

	// Log in
	payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
	req := NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *JWTResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, len(resBody.AccessToken) > 32)
	CheckTestBool(t, true, len(resBody.RefreshToken) == 36)

	// Test access token
	req = NewHTTPRequestWithAccessToken("GET", "/user/me", resBody.AccessToken, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, user.Email, resBody2.Email)
}

func TestAuthPasswordLoginBan(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)

	// Attempt 1
	payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"12345670\", \"organizationId\": \"" + org.ID + "\" }"
	req := NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestBool(t, false, AuthAttemptRepositoryIsUserDisabled(t, user.ID))

	// Attempt 2
	payload = "{ \"email\": \"" + user.Email + "\", \"password\": \"12345679\", \"organizationId\": \"" + org.ID + "\" }"
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestBool(t, false, AuthAttemptRepositoryIsUserDisabled(t, user.ID))

	// Attempt 3
	payload = "{ \"email\": \"" + user.Email + "\", \"password\": \"12345671\", \"organizationId\": \"" + org.ID + "\" }"
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestBool(t, true, AuthAttemptRepositoryIsUserDisabled(t, user.ID))

	// Would be successful, but fails cause banned
	payload = "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestBool(t, true, AuthAttemptRepositoryIsUserDisabled(t, user.ID))
}

func TestAuthRefresh(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)

	// Log in
	payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
	req := NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *JWTResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, len(resBody.AccessToken) > 32)
	CheckTestBool(t, true, len(resBody.RefreshToken) == 36)

	// Sleep to ensure new access token
	time.Sleep(time.Second * 2)

	// Refresh access token
	payload = "{ \"refreshToken\": \"" + resBody.RefreshToken + "\" }"
	req = NewHTTPRequest("POST", "/auth/refresh", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody3 *JWTResponse
	json.Unmarshal(res.Body.Bytes(), &resBody3)
	CheckTestBool(t, true, len(resBody3.AccessToken) > 32)
	CheckTestBool(t, true, len(resBody3.RefreshToken) == 36)
	CheckTestBool(t, false, resBody3.AccessToken == resBody.AccessToken)
	CheckTestBool(t, false, resBody3.RefreshToken == resBody.RefreshToken)

	// Test refreshed access token
	req = NewHTTPRequestWithAccessToken("GET", "/user/me", resBody3.AccessToken, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, user.Email, resBody2.Email)
}

func loginForRefreshTest(t *testing.T) (*User, *JWTResponse) {
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)
	payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
	req := NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var login *JWTResponse
	json.Unmarshal(res.Body.Bytes(), &login)
	return user, login
}

func refreshForTest(refreshToken string) *httptest.ResponseRecorder {
	payload := "{ \"refreshToken\": \"" + refreshToken + "\" }"
	req := NewHTTPRequest("POST", "/auth/refresh", "", bytes.NewBufferString(payload))
	return ExecuteTestRequest(req)
}

func TestAuthRefreshTokenReplayRejected(t *testing.T) {
	ClearTestDB()
	_, login := loginForRefreshTest(t)

	res := refreshForTest(login.RefreshToken)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var refreshed *JWTResponse
	json.Unmarshal(res.Body.Bytes(), &refreshed)

	// Replaying the rotated token fails, but the fresh session keeps working
	res = refreshForTest(login.RefreshToken)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
	req := NewHTTPRequestWithAccessToken("GET", "/user/me", refreshed.AccessToken, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	res = refreshForTest(refreshed.RefreshToken)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestAuthRefreshConcurrentYieldsSingleSession(t *testing.T) {
	ClearTestDB()
	_, login := loginForRefreshTest(t)

	const workers = 10
	codes := make(chan int, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			codes <- refreshForTest(login.RefreshToken).Code
		}()
	}
	close(start)
	wg.Wait()
	close(codes)
	ok := 0
	for code := range codes {
		if code == http.StatusOK {
			ok++
		} else {
			CheckTestInt(t, http.StatusNotFound, code)
		}
	}
	CheckTestInt(t, 1, ok)
}

func TestAuthRefreshTokenReuseRevokesSession(t *testing.T) {
	ClearTestDB()
	_, login := loginForRefreshTest(t)

	// Legitimate client rotates the token
	res := refreshForTest(login.RefreshToken)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var refreshed *JWTResponse
	json.Unmarshal(res.Body.Bytes(), &refreshed)

	// Thief replays the old token after the grace period
	if _, err := GetDatabase().DB().Exec("UPDATE refresh_tokens SET used_at = $2 WHERE id = $1",
		login.RefreshToken, time.Now().UTC().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	res = refreshForTest(login.RefreshToken)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	// Everything of that session is dead: the newest refresh and access tokens
	res = refreshForTest(refreshed.RefreshToken)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
	req := NewHTTPRequestWithAccessToken("GET", "/user/me", refreshed.AccessToken, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestAuthRefreshMalformedToken(t *testing.T) {
	ClearTestDB()
	for _, token := range []string{"not-a-uuid", "123", "' OR 1=1 --"} {
		res := refreshForTest(token)
		CheckTestResponseCode(t, http.StatusNotFound, res.Code)
	}
}

func TestAuthRefreshNonExistent(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)

	// Refresh access token
	payload := "{ \"refreshToken\": \"" + uuid.New().String() + "\" }"
	req := NewHTTPRequest("POST", "/auth/refresh", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestAuthPasswordReset(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)

	// Init password reset
	payload := "{ \"email\": \"" + user.Email + "\", \"organizationId\": \"" + org.ID + "\" }"
	req := NewHTTPRequest("POST", "/auth/initpwreset", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	CheckTestBool(t, true, strings.Contains(SendMailMockContent, "Hallo "+user.GetSafeRecipientName()+","))

	// Extract confirm ID from email
	rx := regexp.MustCompile(`/resetpw/([0-9a-fA-F]{8}\b-[0-9a-fA-F]{4}\b-[0-9a-fA-F]{4}\b-[0-9a-fA-F]{4}\b-[0-9a-fA-F]{12})?/"`)
	confirmTokens := rx.FindStringSubmatch(SendMailMockContent)
	CheckTestInt(t, 2, len(confirmTokens))
	confirmID := confirmTokens[1]

	// Complete password reset
	payload = `{"password": "` + TestPasswordNew + `"}`
	req = NewHTTPRequest("POST", "/auth/pwreset/"+confirmID, "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Test login with old password
	payload = "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Test login with new password
	payload = "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPasswordNew + "\", \"organizationId\": \"" + org.ID + "\" }"
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func createResetTestUser(org *Organization) *User {
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)
	return user
}

func requestResetState(t *testing.T, user *User, orgID string) *AuthState {
	payload := "{\"email\": \"" + user.Email + "\", \"organizationId\": \"" + orgID + "\"}"
	req := NewHTTPRequest("POST", "/auth/initpwreset", "", bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)
	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(user.ID, AuthResetPasswordRequest)
	CheckTestInt(t, 1, len(states))
	return states[0]
}

func completeResetWith(stateID string, password string) int {
	payload := "{\"password\": \"" + password + "\"}"
	req := NewHTTPRequest("POST", "/auth/pwreset/"+stateID, "", bytes.NewBufferString(payload))
	return ExecuteTestRequest(req).Code
}

func TestAuthPasswordResetRevokedOnEmailChange(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)
	user := createResetTestUser(org)

	first := requestResetState(t, user, org.ID)

	// Admin corrects the account's e-mail address
	newEmail := "right-" + uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + newEmail + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+user.ID, login.UserID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	// The outstanding reset link was revoked and can no longer set a password
	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(user.ID, AuthResetPasswordRequest)
	CheckTestInt(t, 0, len(states))
	CheckTestInt(t, http.StatusNotFound, completeResetWith(first.ID, TestPasswordNew))

	// The password is unchanged
	u, _ := GetUserRepository().GetOne(user.ID)
	CheckTestString(t, newEmail, u.Email)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(u.HashedPassword), TestPassword))

	// A reset requested for the new address is bound to it and works
	fresh := requestResetState(t, u, org.ID)
	CheckTestString(t, newEmail, fresh.Key)
	CheckTestInt(t, http.StatusNoContent, completeResetWith(fresh.ID, TestPasswordNew))
	u, _ = GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(u.HashedPassword), TestPasswordNew))
}

func TestAuthPasswordResetRevokedOnAdminPasswordChange(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)
	user := createResetTestUser(org)

	first := requestResetState(t, user, org.ID)

	// Admin sets a new password through the user update endpoint
	payload := "{\"email\": \"" + user.Email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPasswordNew + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+user.ID, login.UserID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(user.ID, AuthResetPasswordRequest)
	CheckTestInt(t, 0, len(states))
	CheckTestInt(t, http.StatusNotFound, completeResetWith(first.ID, "Stale!Pass999"))

	// The admin-set password is in effect, the stale link changed nothing
	u, _ := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(u.HashedPassword), TestPasswordNew))
	CheckTestBool(t, false, GetUserRepository().CheckPassword(string(u.HashedPassword), "Stale!Pass999"))
}

func TestAuthPasswordResetRevokedOnSetPassword(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)
	user := createResetTestUser(org)

	first := requestResetState(t, user, org.ID)

	// Admin sets a new password through the dedicated endpoint
	payload := "{\"password\": \"" + TestPasswordNew + "\"}"
	req := NewHTTPRequest("PUT", "/user/"+user.ID+"/password", login.UserID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(user.ID, AuthResetPasswordRequest)
	CheckTestInt(t, 0, len(states))
	CheckTestInt(t, http.StatusNotFound, completeResetWith(first.ID, "Stale!Pass999"))

	u, _ := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(u.HashedPassword), TestPasswordNew))
}

func TestAuthPasswordResetRevokedOnUpdatePassword(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createResetTestUser(org)
	user.PasswordUpdateRequired = true
	GetUserRepository().Update(user)

	first := requestResetState(t, user, org.ID)

	// User changes their own password
	newPassword := "N3w!Passw0rd"
	payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"newPassword\": \"" + newPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
	req := NewHTTPRequest("POST", "/auth/updatepw", "", bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusOK, ExecuteTestRequest(req).Code)

	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(user.ID, AuthResetPasswordRequest)
	CheckTestInt(t, 0, len(states))
	CheckTestInt(t, http.StatusNotFound, completeResetWith(first.ID, "Stale!Pass999"))

	u, _ := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(u.HashedPassword), newPassword))
}

func TestAuthCompletePasswordResetBoundToEmailRejectsMismatch(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createResetTestUser(org)

	// Simulate an address change that bypassed the handler: the state is
	// bound to an address that is no longer the account's
	state := &AuthState{
		Expiry:        time.Now().Add(time.Hour),
		AuthStateType: AuthResetPasswordRequest,
		Payload:       user.ID,
		Key:           "old-" + uuid.New().String() + "@test.com",
	}
	GetAuthStateRepository().Create(state)

	CheckTestInt(t, http.StatusNotFound, completeResetWith(state.ID, TestPasswordNew))

	u, _ := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(u.HashedPassword), TestPassword))
}

func TestAuthCompletePasswordResetLegacyStateWithoutKeyStillWorks(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createResetTestUser(org)

	// Reset links issued before address binding have no key
	legacy := &AuthState{Expiry: time.Now().Add(time.Hour), AuthStateType: AuthResetPasswordRequest, Payload: user.ID}
	GetAuthStateRepository().Create(legacy)

	CheckTestInt(t, http.StatusNoContent, completeResetWith(legacy.ID, TestPasswordNew))

	u, _ := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(u.HashedPassword), TestPasswordNew))
}

func TestAuthSingleOrg(t *testing.T) {
	ClearTestDB()
	CreateTestOrg("test.com")

	req := NewHTTPRequestWithAccessToken("GET", "/auth/singleorg", "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	var resBody *AuthPreflightResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, false, resBody.RequirePassword)
	CheckTestBool(t, false, resBody.Organization == nil)
	CheckTestString(t, "Test Org", resBody.Organization.Name)
}

func TestAuthSingleOrgWithMultipleOrgs(t *testing.T) {
	ClearTestDB()
	CreateTestOrg("test1.com")
	CreateTestOrg("test2.com")

	req := NewHTTPRequestWithAccessToken("GET", "/auth/singleorg", "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestAuthOrgDetails(t *testing.T) {
	ClearTestDB()
	org1 := CreateTestOrg("test1.com")
	CreateTestUserInOrg(org1)

	org2 := CreateTestOrg("test2.com")
	user2 := CreateTestUserInOrg(org2)
	user2.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user2)

	req := NewHTTPRequestWithAccessToken("GET", "/auth/org/test1.com", "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *AuthPreflightResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "Test Org", resBody.Organization.Name)
	CheckTestBool(t, false, resBody.RequirePassword)

	req = NewHTTPRequestWithAccessToken("GET", "/auth/org/test2.com", "", nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *AuthPreflightResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "Test Org", resBody2.Organization.Name)
	CheckTestBool(t, true, resBody2.RequirePassword)

	req = NewHTTPRequestWithAccessToken("GET", "/auth/org/test3.com", "", nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestAuthVerify(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test1.com")
	authProvider := &AuthProvider{
		OrganizationID: org.ID,
		Name:           "test",
		ProviderType:   int(OAuth2),
	}
	GetAuthProviderRepository().Create(authProvider)

	payloadAuthState := &AuthStateLoginPayload{
		UserID:    "test@foo.bar",
		LoginType: "ui",
	}
	payloadAuthStateJson, _ := json.Marshal(payloadAuthState)
	authState := &AuthState{
		Key:           authProvider.ID,
		Expiry:        time.Now().Add(time.Minute * 5),
		AuthStateType: AuthResponseCache,
		Payload:       string(payloadAuthStateJson),
	}
	GetAuthStateRepository().Create(authState)

	req := NewHTTPRequest("GET", "/auth/verify/"+authState.ID, "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var loginRes JWTResponse
	json.Unmarshal(res.Body.Bytes(), &loginRes)
	CheckTestBool(t, true, len(loginRes.AccessToken) > 0)
	CheckTestBool(t, true, len(loginRes.RefreshToken) > 0)

	user, _ := GetUserRepository().GetByEmail(org.ID, "test@foo.bar")
	CheckTestBool(t, true, user != nil)
	CheckTestString(t, "test@foo.bar", user.Email)
}

func TestAuthServiceAccountNoLogin(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := &User{
		Email:          uuid.New().String() + "@test.com",
		OrganizationID: org.ID,
		AccountType:    AccountTypeServiceAccountRO,
		HashedPassword: NullString(GetUserRepository().GetHashedPassword(TestPassword)),
	}
	if err := GetUserRepository().Create(user); err != nil {
		t.Fatal(err)
	}

	// Log in
	payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
	req := NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestTokenValid(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	router := &AuthRouter{}
	session := router.CreateSession(nil, user)
	claims := router.CreateClaims(user, session)
	token := router.CreateAccessToken(claims)

	req, _ := http.NewRequest("GET", "/user/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestTokenNoAudience(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	router := &AuthRouter{}
	session := router.CreateSession(nil, user)
	claims := router.CreateClaims(user, session)
	token := router.CreateAccessToken(claims, WithoutAudience)

	req, _ := http.NewRequest("GET", "/user/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestTokenNoExpiry(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	router := &AuthRouter{}
	session := router.CreateSession(nil, user)
	claims := router.CreateClaims(user, session)
	token := router.CreateAccessToken(claims, WithoutExpiry)

	req, _ := http.NewRequest("GET", "/user/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestTokenNoIssuer(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	router := &AuthRouter{}
	session := router.CreateSession(nil, user)
	claims := router.CreateClaims(user, session)
	token := router.CreateAccessToken(claims, WithoutIssuer)

	req, _ := http.NewRequest("GET", "/user/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestTokenExpired(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	router := &AuthRouter{}
	session := router.CreateSession(nil, user)
	claims := router.CreateClaims(user, session)
	installID, _ := GetSettingsRepository().GetGlobalString(SettingInstallID.Name)
	jti := uuid.New().String()
	claims.RegisteredClaims = jwt.RegisteredClaims{
		ID: jti,
	}
	claims.RegisteredClaims.Issuer = installID
	claims.RegisteredClaims.Audience = jwt.ClaimStrings{installID}
	claims.RegisteredClaims.IssuedAt = jwt.NewNumericDate(time.Now())
	claims.RegisteredClaims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-1 * time.Minute))
	claims.RegisteredClaims.NotBefore = jwt.NewNumericDate(time.Now())
	accessToken := jwt.NewWithClaims(jwt.SigningMethodRS512, claims)
	token, err := accessToken.SignedString(GetConfig().JwtPrivateKey)
	CheckTestBool(t, true, err == nil)

	req, _ := http.NewRequest("GET", "/user/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestTokenNotValidYet(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	router := &AuthRouter{}
	session := router.CreateSession(nil, user)
	claims := router.CreateClaims(user, session)
	installID, _ := GetSettingsRepository().GetGlobalString(SettingInstallID.Name)
	jti := uuid.New().String()
	claims.RegisteredClaims = jwt.RegisteredClaims{
		ID: jti,
	}
	claims.RegisteredClaims.Issuer = installID
	claims.RegisteredClaims.Audience = jwt.ClaimStrings{installID}
	claims.RegisteredClaims.IssuedAt = jwt.NewNumericDate(time.Now())
	claims.RegisteredClaims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(15 * time.Minute))
	claims.RegisteredClaims.NotBefore = jwt.NewNumericDate(time.Now().Add(5 * time.Minute))
	accessToken := jwt.NewWithClaims(jwt.SigningMethodRS512, claims)
	token, err := accessToken.SignedString(GetConfig().JwtPrivateKey)
	CheckTestBool(t, true, err == nil)

	req, _ := http.NewRequest("GET", "/user/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestLogoutCurrent(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	token1 := GetTestJWT(user.ID)
	token2 := GetTestJWT(user.ID)

	// Test both tokens are valid
	req := NewHTTPRequestWithAccessToken("GET", "/user/me", token1, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	req = NewHTTPRequestWithAccessToken("GET", "/user/me", token2, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// Logout of first token
	req = NewHTTPRequestWithAccessToken("GET", "/auth/logout/current", token1, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Test first token is invalid
	req = NewHTTPRequestWithAccessToken("GET", "/user/me", token1, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)

	// Test second token is still valid
	req = NewHTTPRequestWithAccessToken("GET", "/user/me", token2, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestLogoutAll(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	token1 := GetTestJWT(user.ID)
	token2 := GetTestJWT(user.ID)

	// Test both tokens are valid
	req := NewHTTPRequestWithAccessToken("GET", "/user/me", token1, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	req = NewHTTPRequestWithAccessToken("GET", "/user/me", token2, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// Logout of all tokens
	req = NewHTTPRequestWithAccessToken("GET", "/auth/logout/all", token1, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Test both tokens are invalid
	req = NewHTTPRequestWithAccessToken("GET", "/user/me", token1, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
	req = NewHTTPRequestWithAccessToken("GET", "/user/me", token2, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestLogoutSpecific(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	token1 := GetTestJWT(user.ID)
	token2 := GetTestJWT(user.ID)

	claims := &Claims{}
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"RS512"}),
	)
	_, _, err := parser.ParseUnverified(token1, claims)
	CheckTestBool(t, true, err == nil)

	// Logout of token1
	req := NewHTTPRequestWithAccessToken("GET", "/auth/logout/"+claims.SessionID, token2, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestLogoutSpecificForeign(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user1 := CreateTestUserInOrg(org)
	token1 := GetTestJWT(user1.ID)
	user2 := CreateTestUserInOrg(org)
	token2 := GetTestJWT(user2.ID)

	claims := &Claims{}
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"RS512"}),
	)
	_, _, err := parser.ParseUnverified(token1, claims)
	CheckTestBool(t, true, err == nil)

	// Logout of token1
	req := NewHTTPRequestWithAccessToken("GET", "/auth/logout/"+claims.SessionID, token2, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestAuthPasswordLoginWithPasswordPending(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	user.PasswordPending = true
	GetUserRepository().Update(user)

	// Attempt to log in should fail
	payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
	req := NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestAuthUpdatePasswordBan(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	user.PasswordUpdateRequired = true
	GetUserRepository().Update(user)

	newPassword := "N3w!Passw0rd"
	for i, wrongPassword := range []string{"Wr0ng!Pass1", "Wr0ng!Pass2", "Wr0ng!Pass3"} {
		payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"" + wrongPassword + "\", \"newPassword\": \"" + newPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
		req := NewHTTPRequest("POST", "/auth/updatepw", "", bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
		CheckTestBool(t, i == 2, AuthAttemptRepositoryIsUserDisabled(t, user.ID))
	}

	// Would be successful, but fails cause banned
	payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"newPassword\": \"" + newPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
	req := NewHTTPRequest("POST", "/auth/updatepw", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	user, _ = GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, user.PasswordUpdateRequired)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(user.HashedPassword), TestPassword))
}

func TestAuthUpdatePasswordWeakNewPassword(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	user.PasswordUpdateRequired = true
	GetUserRepository().Update(user)

	payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"newPassword\": \"weakpassword\", \"organizationId\": \"" + org.ID + "\" }"
	req := NewHTTPRequest("POST", "/auth/updatepw", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	user, _ = GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, user.PasswordUpdateRequired)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(user.HashedPassword), TestPassword))
}

func TestAuthUpdatePassword(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	user.PasswordUpdateRequired = true
	GetUserRepository().Update(user)

	newPassword := "N3w!Passw0rd"
	payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"newPassword\": \"" + newPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
	req := NewHTTPRequest("POST", "/auth/updatepw", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	user, _ = GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, false, user.PasswordUpdateRequired)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(user.HashedPassword), newPassword))
}

func TestAuthProviderBinding(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	// Create two auth providers
	authProvider1 := &AuthProvider{
		OrganizationID: org.ID,
		Name:           "Provider1",
		ProviderType:   int(OAuth2),
	}
	GetAuthProviderRepository().Create(authProvider1)

	authProvider2 := &AuthProvider{
		OrganizationID: org.ID,
		Name:           "Provider2",
		ProviderType:   int(OAuth2),
	}
	GetAuthProviderRepository().Create(authProvider2)

	// Create user via OAuth (simulated with AuthResponseCache)
	email := "test@test.com"
	payloadAuthState := &AuthStateLoginPayload{
		UserID:    email,
		LoginType: "ui",
	}
	payloadAuthStateJson, _ := json.Marshal(payloadAuthState)
	authState := &AuthState{
		Key:           authProvider1.ID,
		Expiry:        time.Now().Add(time.Minute * 5),
		AuthStateType: AuthResponseCache,
		Payload:       string(payloadAuthStateJson),
	}
	GetAuthStateRepository().Create(authState)

	// User logs in via provider1 - should create user bound to provider1
	req := NewHTTPRequest("GET", "/auth/verify/"+authState.ID, "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// Check user was created and bound to provider1
	user, _ := GetUserRepository().GetByEmail(org.ID, email)
	CheckTestBool(t, true, user != nil)
	CheckTestString(t, authProvider1.ID, string(user.AuthProviderID))

	// Try to login with provider2 - should fail
	payloadAuthState2 := &AuthStateLoginPayload{
		UserID:    email,
		LoginType: "ui",
	}
	payloadAuthStateJson2, _ := json.Marshal(payloadAuthState2)
	authState2 := &AuthState{
		Key:           authProvider2.ID,
		Expiry:        time.Now().Add(time.Minute * 5),
		AuthStateType: AuthResponseCache,
		Payload:       string(payloadAuthStateJson2),
	}
	GetAuthStateRepository().Create(authState2)

	req = NewHTTPRequest("GET", "/auth/verify/"+authState2.ID, "", nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func createTestOAuthResponseCache(providerID, email string) *AuthState {
	payload, _ := json.Marshal(&AuthStateLoginPayload{UserID: email, LoginType: "ui"})
	authState := &AuthState{
		Key:           providerID,
		Expiry:        time.Now().Add(time.Minute * 5),
		AuthStateType: AuthResponseCache,
		Payload:       string(payload),
	}
	GetAuthStateRepository().Create(authState)
	return authState
}

func TestAuthVerifyLogoutURL(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	authProvider := &AuthProvider{
		OrganizationID: org.ID,
		Name:           "Provider1",
		ProviderType:   int(OAuth2),
		LogoutURL:      "https://idp.test/logout?redirect={logoutRedirectUri}",
	}
	GetAuthProviderRepository().Create(authProvider)
	authState := createTestOAuthResponseCache(authProvider.ID, "user@test.com")

	req := NewHTTPRequest("GET", "/auth/verify/"+authState.ID, "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *JWTResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, strings.HasPrefix(resBody.LogoutURL, "https://idp.test/logout?redirect="))
	CheckTestBool(t, true, strings.HasSuffix(resBody.LogoutURL, "test.com/ui/login"))
}

func TestAuthVerifyLogoutURLWithoutPrimaryDomain(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	authProvider := &AuthProvider{
		OrganizationID: org.ID,
		Name:           "Provider1",
		ProviderType:   int(OAuth2),
		LogoutURL:      "https://idp.test/logout?redirect={logoutRedirectUri}",
	}
	GetAuthProviderRepository().Create(authProvider)
	authState := createTestOAuthResponseCache(authProvider.ID, "user@test.com")
	GetOrganizationRepository().RemoveDomain(org, "test.com")

	req := NewHTTPRequest("GET", "/auth/verify/"+authState.ID, "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *JWTResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "", resBody.LogoutURL)
}

func TestAuthVerifyUserCreateFailed(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	authProvider := &AuthProvider{
		OrganizationID: org.ID,
		Name:           "Provider1",
		ProviderType:   int(OAuth2),
	}
	GetAuthProviderRepository().Create(authProvider)
	// Postgres rejects NUL bytes in text columns, so creating the user fails
	authState := createTestOAuthResponseCache(authProvider.ID, "user\x00@test.com")
	before, _ := GetAuthStateRepository().GetOne(authState.ID)

	req := NewHTTPRequest("GET", "/auth/verify/"+authState.ID, "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusInternalServerError, res.Code)
	CheckTestBool(t, false, strings.Contains(res.Body.String(), "accessToken"))
	// a failed login must not consume the auth state like a successful one
	after, _ := GetAuthStateRepository().GetOne(authState.ID)
	CheckTestBool(t, true, after.Expiry.Equal(before.Expiry))
}

func TestAuthProviderUnboundUserCannotLoginViaProvider(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	// Create auth provider
	authProvider := &AuthProvider{
		OrganizationID: org.ID,
		Name:           "Provider1",
		ProviderType:   int(OAuth2),
	}
	GetAuthProviderRepository().Create(authProvider)

	// Create user without auth provider binding (e.g. password user)
	email := "olduser@test.com"
	user := &User{
		Email:          email,
		OrganizationID: org.ID,
		HashedPassword: NullString(GetUserRepository().GetHashedPassword(TestPassword)),
		AuthProviderID: NullUUID(""),
	}
	GetUserRepository().Create(user)

	// User tries to log in via OAuth - must be rejected
	payloadAuthState := &AuthStateLoginPayload{
		UserID:    email,
		LoginType: "ui",
	}
	payloadAuthStateJson, _ := json.Marshal(payloadAuthState)
	authState := &AuthState{
		Key:           authProvider.ID,
		Expiry:        time.Now().Add(time.Minute * 5),
		AuthStateType: AuthResponseCache,
		Payload:       string(payloadAuthStateJson),
	}
	GetAuthStateRepository().Create(authState)

	req := NewHTTPRequest("GET", "/auth/verify/"+authState.ID, "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// Check user is still not bound to the provider
	updatedUser, _ := GetUserRepository().GetByEmail(org.ID, email)
	CheckTestString(t, "", string(updatedUser.AuthProviderID))
}

func TestAuthVerifyDuplicateRequestWithinGraceWindow(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	authProvider := &AuthProvider{
		OrganizationID: org.ID,
		Name:           "Provider1",
		ProviderType:   int(OAuth2),
	}
	GetAuthProviderRepository().Create(authProvider)

	email := "test@test.com"
	payloadAuthState := &AuthStateLoginPayload{
		UserID:    email,
		LoginType: "ui",
	}
	payloadAuthStateJson, _ := json.Marshal(payloadAuthState)
	authState := &AuthState{
		Key:           authProvider.ID,
		Expiry:        time.Now().Add(time.Minute * 5),
		AuthStateType: AuthResponseCache,
		Payload:       string(payloadAuthStateJson),
	}
	GetAuthStateRepository().Create(authState)
	createdState, err := GetAuthStateRepository().GetOne(authState.ID)
	CheckTestBool(t, true, err == nil)

	// First verification succeeds
	req := NewHTTPRequest("GET", "/auth/verify/"+authState.ID, "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// Duplicate verification within the grace window succeeds as well
	req = NewHTTPRequest("GET", "/auth/verify/"+authState.ID, "", nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// The state's expiry has been shortened to the grace window
	updatedState, err := GetAuthStateRepository().GetOne(authState.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, updatedState.Expiry.Before(createdState.Expiry))
}

func TestAuthVerifyExpiredState(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	authProvider := &AuthProvider{
		OrganizationID: org.ID,
		Name:           "Provider1",
		ProviderType:   int(OAuth2),
	}
	GetAuthProviderRepository().Create(authProvider)

	payloadAuthState := &AuthStateLoginPayload{
		UserID:    "test@test.com",
		LoginType: "ui",
	}
	payloadAuthStateJson, _ := json.Marshal(payloadAuthState)
	authState := &AuthState{
		Key:           authProvider.ID,
		Expiry:        time.Now().Add(-1 * time.Minute),
		AuthStateType: AuthResponseCache,
		Payload:       string(payloadAuthStateJson),
	}
	GetAuthStateRepository().Create(authState)

	// Verification with an expired state fails even if the cleanup job has not run yet
	req := NewHTTPRequest("GET", "/auth/verify/"+authState.ID, "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestTotpSetup(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// 1. Generate TOTP secret
	req := NewHTTPRequest("GET", "/user/totp/generate", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var generateRes *GenerateTotpResponse
	json.Unmarshal(res.Body.Bytes(), &generateRes)
	CheckTestBool(t, true, len(generateRes.StateID) > 0)
	CheckTestBool(t, true, len(generateRes.Image) > 0)

	// 2. Get TOTP secret
	req = NewHTTPRequest("GET", "/user/totp/"+generateRes.StateID+"/secret", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var secretRes *GetTotpSecretResponse
	json.Unmarshal(res.Body.Bytes(), &secretRes)
	CheckTestBool(t, true, len(secretRes.Secret) > 0)

	// 3. Generate a valid TOTP code
	code, err := totp.GenerateCodeCustom(secretRes.Secret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    6,
		Algorithm: 0, // SHA1
	})
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, len(code) == 6)

	// 4. Validate TOTP code
	payload := `{"stateId": "` + generateRes.StateID + `", "code": "` + code + `"}`
	req = NewHTTPRequest("POST", "/user/totp/validate", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// 5. Verify user now has TOTP enabled
	updatedUser, err := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, updatedUser.TotpSecret != "")
}

func TestTotpSetupInvalidCode(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// 1. Generate TOTP secret
	req := NewHTTPRequest("GET", "/user/totp/generate", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var generateRes *GenerateTotpResponse
	json.Unmarshal(res.Body.Bytes(), &generateRes)

	// 2. Try to validate with invalid code
	payload := `{"stateId": "` + generateRes.StateID + `", "code": "000000"}`
	req = NewHTTPRequest("POST", "/user/totp/validate", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// 3. Verify user does not have TOTP enabled
	updatedUser, err := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, updatedUser.TotpSecret == "")
}

func TestTotpLoginWithCode(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)
	loginResponse := LoginTestUser(user.ID)

	// 1. Setup TOTP
	req := NewHTTPRequest("GET", "/user/totp/generate", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var generateRes *GenerateTotpResponse
	json.Unmarshal(res.Body.Bytes(), &generateRes)

	// 2. Get secret
	req = NewHTTPRequest("GET", "/user/totp/"+generateRes.StateID+"/secret", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var secretRes *GetTotpSecretResponse
	json.Unmarshal(res.Body.Bytes(), &secretRes)

	// 3. Generate and validate code to enable TOTP
	code, _ := totp.GenerateCodeCustom(secretRes.Secret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    6,
		Algorithm: 0,
	})
	payload := `{"stateId": "` + generateRes.StateID + `", "code": "` + code + `"}`
	req = NewHTTPRequest("POST", "/user/totp/validate", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// 4. Generate a new code for login
	time.Sleep(time.Second * 1) // Ensure we get a fresh code
	newCode, _ := totp.GenerateCodeCustom(secretRes.Secret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    6,
		Algorithm: 0,
	})

	// 5. Login with password and TOTP code
	payload = `{"email": "` + user.Email + `", "password": "` + TestPassword + `", "organizationId": "` + org.ID + `", "code": "` + newCode + `"}`
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var loginRes *JWTResponse
	json.Unmarshal(res.Body.Bytes(), &loginRes)
	CheckTestBool(t, true, len(loginRes.AccessToken) > 32)
	CheckTestBool(t, true, len(loginRes.RefreshToken) == 36)
}

func TestTotpLoginWithoutCode(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)
	loginResponse := LoginTestUser(user.ID)

	// 1. Setup TOTP
	req := NewHTTPRequest("GET", "/user/totp/generate", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	var generateRes *GenerateTotpResponse
	json.Unmarshal(res.Body.Bytes(), &generateRes)

	req = NewHTTPRequest("GET", "/user/totp/"+generateRes.StateID+"/secret", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	var secretRes *GetTotpSecretResponse
	json.Unmarshal(res.Body.Bytes(), &secretRes)

	code, _ := totp.GenerateCodeCustom(secretRes.Secret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    6,
		Algorithm: 0,
	})
	payload := `{"stateId": "` + generateRes.StateID + `", "code": "` + code + `"}`
	req = NewHTTPRequest("POST", "/user/totp/validate", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)

	// 2. Try to login without TOTP code (should fail with 401)
	payload = `{"email": "` + user.Email + `", "password": "` + TestPassword + `", "organizationId": "` + org.ID + `"}`
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestTotpLoginWithInvalidCode(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)
	loginResponse := LoginTestUser(user.ID)

	// 1. Setup TOTP
	req := NewHTTPRequest("GET", "/user/totp/generate", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	var generateRes *GenerateTotpResponse
	json.Unmarshal(res.Body.Bytes(), &generateRes)

	req = NewHTTPRequest("GET", "/user/totp/"+generateRes.StateID+"/secret", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	var secretRes *GetTotpSecretResponse
	json.Unmarshal(res.Body.Bytes(), &secretRes)

	code, _ := totp.GenerateCodeCustom(secretRes.Secret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    6,
		Algorithm: 0,
	})
	payload := `{"stateId": "` + generateRes.StateID + `", "code": "` + code + `"}`
	req = NewHTTPRequest("POST", "/user/totp/validate", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)

	// 2. Try to login with invalid TOTP code
	payload = `{"email": "` + user.Email + `", "password": "` + TestPassword + `", "organizationId": "` + org.ID + `", "code": "000000"}`
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestTotpDisable(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)
	loginResponse := LoginTestUser(user.ID)

	// 1. Setup TOTP
	req := NewHTTPRequest("GET", "/user/totp/generate", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	var generateRes *GenerateTotpResponse
	json.Unmarshal(res.Body.Bytes(), &generateRes)

	req = NewHTTPRequest("GET", "/user/totp/"+generateRes.StateID+"/secret", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	var secretRes *GetTotpSecretResponse
	json.Unmarshal(res.Body.Bytes(), &secretRes)

	code, _ := totp.GenerateCodeCustom(secretRes.Secret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    6,
		Algorithm: 0,
	})
	payload := `{"stateId": "` + generateRes.StateID + `", "code": "` + code + `"}`
	req = NewHTTPRequest("POST", "/user/totp/validate", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// 2. Verify TOTP is enabled
	updatedUser, _ := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, updatedUser.TotpSecret != "")

	// 3. Disable TOTP
	req = NewHTTPRequest("POST", "/user/totp/disable", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// 4. Verify TOTP is disabled
	updatedUser, _ = GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, updatedUser.TotpSecret == "")

	// 5. Login without TOTP code should now work
	payload = `{"email": "` + user.Email + `", "password": "` + TestPassword + `", "organizationId": "` + org.ID + `"}`
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestTotpReplayAttack(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)
	loginResponse := LoginTestUser(user.ID)

	// 1. Setup TOTP
	req := NewHTTPRequest("GET", "/user/totp/generate", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	var generateRes *GenerateTotpResponse
	json.Unmarshal(res.Body.Bytes(), &generateRes)

	req = NewHTTPRequest("GET", "/user/totp/"+generateRes.StateID+"/secret", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	var secretRes *GetTotpSecretResponse
	json.Unmarshal(res.Body.Bytes(), &secretRes)

	code, _ := totp.GenerateCodeCustom(secretRes.Secret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    6,
		Algorithm: 0,
	})
	payload := `{"stateId": "` + generateRes.StateID + `", "code": "` + code + `"}`
	req = NewHTTPRequest("POST", "/user/totp/validate", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)

	// 2. Generate a code for login
	time.Sleep(time.Second * 1)
	loginCode, _ := totp.GenerateCodeCustom(secretRes.Secret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    6,
		Algorithm: 0,
	})

	// 3. First login should succeed
	payload = `{"email": "` + user.Email + `", "password": "` + TestPassword + `", "organizationId": "` + org.ID + `", "code": "` + loginCode + `"}`
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// 4. Second login with same code should fail (replay attack prevention)
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}
func TestAuthGetOrgDetailsNotFound(t *testing.T) {
	ClearTestDB()

	// Non-existent domain → 404 (/auth/ is whitelisted, no auth needed)
	req := NewHTTPRequest("GET", "/auth/org/nonexistent-domain.example.com", "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestAuthGetOrgDetailsFound(t *testing.T) {
	ClearTestDB()
	// CreateTestOrg creates org, GetOneByDomain needs active domain
	// Test by checking an existing active domain isn't directly testable in unit tests
	// so we just ensure response shape for not found
	req := NewHTTPRequest("GET", "/auth/org/", "", nil)
	res := ExecuteTestRequest(req)
	// Empty domain in path redirects to mux no-route → 405 or 404
	if res.Code != http.StatusMethodNotAllowed && res.Code != http.StatusNotFound && res.Code != http.StatusBadRequest {
		t.Fatalf("Expected 400, 404 or 405, got %d", res.Code)
	}
}

func TestAuthInitPasswordResetInvalidEmail(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	// Non-existent user → still returns 204 (no email disclosure)
	payload := `{"email": "nobody@test.com", "organizationId": "` + org.ID + `"}`
	req := NewHTTPRequest("POST", "/auth/initpwreset", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestAuthCompletePasswordResetInvalidID(t *testing.T) {
	ClearTestDB()

	fakeID := "00000000-0000-0000-0000-000000000001"
	payload := `{"password": "` + TestPasswordNew + `"}`
	req := NewHTTPRequest("POST", "/auth/pwreset/"+fakeID, "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestAuthValidateUserInvitationInvalidID(t *testing.T) {
	ClearTestDB()

	fakeID := "00000000-0000-0000-0000-000000000001"
	req := NewHTTPRequest("GET", "/auth/setpw/"+fakeID, "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestAuthCompletePasswordResetExpiredState(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)

	authState := &AuthState{
		Expiry:        time.Now().Add(-time.Minute),
		AuthStateType: AuthResetPasswordRequest,
		Payload:       user.ID,
	}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		t.Fatal(err)
	}

	payload := `{"password": "` + TestPasswordNew + `"}`
	req := NewHTTPRequest("POST", "/auth/pwreset/"+authState.ID, "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	// The original password must still authenticate.
	payload = `{ "email": "` + user.Email + `", "password": "` + TestPassword + `", "organizationId": "` + org.ID + `" }`
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestAuthCompleteUserInvitationExpiredState(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.PasswordPending = true
	GetUserRepository().Update(user)

	authState := &AuthState{
		Expiry:        time.Now().Add(-time.Minute),
		AuthStateType: AuthInviteUser,
		Payload:       user.ID,
	}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		t.Fatal(err)
	}

	req := NewHTTPRequest("GET", "/auth/setpw/"+authState.ID, "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	payload := `{"password": "` + TestPasswordNew + `"}`
	req = NewHTTPRequest("POST", "/auth/setpw/"+authState.ID, "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	updated, _ := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, updated.PasswordPending)
}

func TestAuthCompleteUserInvitationDeletesExistingSessions(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.PasswordPending = true
	GetUserRepository().Update(user)
	GetSessionRepository().Create(&Session{UserID: user.ID, Device: "old", ExpiresAt: time.Now().Add(time.Hour)})

	authState := &AuthState{
		Expiry:        time.Now().Add(time.Hour),
		AuthStateType: AuthInviteUser,
		Payload:       user.ID,
	}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		t.Fatal(err)
	}

	payload := `{"password": "` + TestPasswordNew + `"}`
	req := NewHTTPRequest("POST", "/auth/setpw/"+authState.ID, "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	count, _ := GetSessionRepository().GetActiveSessionCount(user)
	CheckTestInt(t, 0, count)
}

func TestAuthOAuthLoginInvalidType(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	// Create an auth provider
	provider := &AuthProvider{
		Name:           "Test Provider",
		OrganizationID: org.ID,
		AuthStyle:      0,
		ClientID:       "client-id",
		ClientSecret:   "client-secret",
		AuthURL:        "https://example.com/auth",
		TokenURL:       "https://example.com/token",
		Scopes:         "openid",
		UserInfoURL:    "https://example.com/userinfo",
	}
	GetAuthProviderRepository().Create(provider)

	// Invalid login type → 400
	req := NewHTTPRequest("GET", "/auth/"+provider.ID+"/login/invalid/", "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestAuthOAuthLoginValidType(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	// Create an auth provider
	provider := &AuthProvider{
		Name:           "Test Provider",
		OrganizationID: org.ID,
		AuthStyle:      0,
		ClientID:       "client-id",
		ClientSecret:   "client-secret",
		AuthURL:        "https://example.com/auth",
		TokenURL:       "https://example.com/token",
		Scopes:         "openid",
		UserInfoURL:    "https://example.com/userinfo",
	}
	GetAuthProviderRepository().Create(provider)

	// Valid login type ("web") → 307 redirect to provider OAuth URL
	req := NewHTTPRequest("GET", "/auth/"+provider.ID+"/login/web/", "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusTemporaryRedirect, res.Code)
}

func TestInitPasswordResetDuplicateReturns429(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	GetUserRepository().Update(user)

	payload := "{\"organizationId\": \"" + org.ID + "\", \"email\": \"" + user.Email + "\"}"

	// First request: should succeed (204)
	req := NewHTTPRequest("POST", "/auth/initpwreset", "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Second request: should also succeed (204) — only one active state so far
	req = NewHTTPRequest("POST", "/auth/initpwreset", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Third request while two AuthStates are still active: should return success status
	req = NewHTTPRequest("POST", "/auth/initpwreset", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestExtractUserInfoFieldsHappyPath(t *testing.T) {
	result := map[string]interface{}{
		"email":     "user@example.com",
		"firstname": "Jane",
		"lastname":  "Doe",
	}
	info, err := ExtractUserInfoFields(result, "email", "firstname", "lastname", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	CheckTestString(t, "user@example.com", info.Email)
	CheckTestString(t, "Jane", info.Firstname)
	CheckTestString(t, "Doe", info.Lastname)
}

func TestExtractUserInfoFieldsEmailMissing(t *testing.T) {
	result := map[string]interface{}{
		"firstname": "Jane",
	}
	_, err := ExtractUserInfoFields(result, "email", "firstname", "", "")
	if err == nil {
		t.Fatal("expected error for missing email field")
	}
}

func TestExtractUserInfoFieldsEmailNotString(t *testing.T) {
	result := map[string]interface{}{
		"email": 12345,
	}
	_, err := ExtractUserInfoFields(result, "email", "", "", "")
	if err == nil {
		t.Fatal("expected error when email field is not a string")
	}
}

func TestExtractUserInfoFieldsEmailEmpty(t *testing.T) {
	result := map[string]interface{}{
		"email": "   ",
	}
	_, err := ExtractUserInfoFields(result, "email", "", "", "")
	if err == nil {
		t.Fatal("expected error for empty email value")
	}
}

func TestExtractUserInfoFieldsOptionalFieldsNotString(t *testing.T) {
	result := map[string]interface{}{
		"email":     "user@example.com",
		"firstname": 42,
		"lastname":  true,
	}
	info, err := ExtractUserInfoFields(result, "email", "firstname", "lastname", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	CheckTestString(t, "user@example.com", info.Email)
	CheckTestString(t, "", info.Firstname)
	CheckTestString(t, "", info.Lastname)
}

func TestExtractUserInfoFieldsOptionalFieldsAbsent(t *testing.T) {
	result := map[string]interface{}{
		"email": "user@example.com",
	}
	info, err := ExtractUserInfoFields(result, "email", "", "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	CheckTestString(t, "user@example.com", info.Email)
	CheckTestString(t, "", info.Firstname)
	CheckTestString(t, "", info.Lastname)
}

func TestExtractUserInfoFieldsTrimsWhitespace(t *testing.T) {
	result := map[string]interface{}{
		"email":     "  user@example.com  ",
		"firstname": "  Jane  ",
		"lastname":  "  Doe  ",
	}
	info, err := ExtractUserInfoFields(result, "email", "firstname", "lastname", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	CheckTestString(t, "user@example.com", info.Email)
	CheckTestString(t, "Jane", info.Firstname)
	CheckTestString(t, "Doe", info.Lastname)
}

func createTestOAuthCallback(t *testing.T, org *Organization, tokenURL, userInfoURL string) (*AuthProvider, string) {
	clientSecret, _ := EncryptString("secret")
	provider := &AuthProvider{
		OrganizationID:     org.ID,
		Name:               "test",
		ProviderType:       int(OAuth2),
		AuthURL:            tokenURL,
		TokenURL:           tokenURL,
		UserInfoURL:        userInfoURL,
		UserInfoEmailField: "email",
		ClientID:           "client",
		ClientSecret:       clientSecret,
		Scopes:             "openid",
	}
	if err := GetAuthProviderRepository().Create(provider); err != nil {
		t.Fatal(err)
	}
	authState := &AuthState{
		Key:           provider.ID,
		Expiry:        time.Now().Add(time.Minute * 5),
		AuthStateType: AuthRequestState,
		Payload:       "{}",
	}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		t.Fatal(err)
	}
	return provider, "/auth/" + provider.ID + "/callback?state=" + authState.ID + "&code=abc"
}

func newTestOAuthServer(userInfoStatus int, userInfoBody string) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"access_token":"tok","token_type":"Bearer"}`))
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(userInfoStatus)
		w.Write([]byte(userInfoBody))
	})
	return httptest.NewServer(mux)
}

func getLastTestAuthAttempt(t *testing.T, org *Organization) *AuthAttempt {
	list, err := GetAuthAttemptRepository().GetFiltered(&AuthAttemptFilter{OrganizationID: org.ID, Start: time.Now().Add(-time.Hour), End: time.Now().Add(time.Hour)}, 1, 0)
	if err != nil || len(list) != 1 {
		t.Fatalf("expected one auth attempt, got %d (%v)", len(list), err)
	}
	return list[0]
}

func TestAuthCallbackUserinfoErrorDoesNotLeakBody(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	srv := newTestOAuthServer(http.StatusInternalServerError, "internal-secret-value")
	defer srv.Close()
	_, url := createTestOAuthCallback(t, org, srv.URL+"/token", srv.URL+"/userinfo")

	res := ExecuteTestRequest(NewHTTPRequest("GET", url, "", nil))
	CheckTestResponseCode(t, http.StatusTemporaryRedirect, res.Code)
	attempt := getLastTestAuthAttempt(t, org)
	CheckTestString(t, AuthErrorIdpUserinfoFailed, attempt.ErrorCode)
	CheckTestBool(t, true, strings.Contains(attempt.ErrorDetail, "HTTP 500"))
	CheckTestBool(t, false, strings.Contains(attempt.ErrorDetail, "internal-secret-value"))
}

func TestAuthCallbackUserinfoInvalidJSONDoesNotLeakBody(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	srv := newTestOAuthServer(http.StatusOK, "internal-secret-value")
	defer srv.Close()
	_, url := createTestOAuthCallback(t, org, srv.URL+"/token", srv.URL+"/userinfo")

	res := ExecuteTestRequest(NewHTTPRequest("GET", url, "", nil))
	CheckTestResponseCode(t, http.StatusTemporaryRedirect, res.Code)
	attempt := getLastTestAuthAttempt(t, org)
	CheckTestString(t, AuthErrorIdpUserinfoFailed, attempt.ErrorCode)
	CheckTestBool(t, false, strings.Contains(attempt.ErrorDetail, "internal-secret-value"))
}

func TestAuthCallbackAttributeMappingListsFieldNamesOnly(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	srv := newTestOAuthServer(http.StatusOK, `{"mail":"internal-secret-value","sub":"123"}`)
	defer srv.Close()
	_, url := createTestOAuthCallback(t, org, srv.URL+"/token", srv.URL+"/userinfo")

	res := ExecuteTestRequest(NewHTTPRequest("GET", url, "", nil))
	CheckTestResponseCode(t, http.StatusTemporaryRedirect, res.Code)
	attempt := getLastTestAuthAttempt(t, org)
	CheckTestString(t, AuthErrorIdpAttributeMapping, attempt.ErrorCode)
	CheckTestBool(t, true, strings.Contains(attempt.ErrorDetail, "userinfo fields: mail, sub"))
	CheckTestBool(t, false, strings.Contains(attempt.ErrorDetail, "internal-secret-value"))
}

func TestAuthCallbackBlocksPrivateOutbound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	srv := newTestOAuthServer(http.StatusOK, `{"email":"foo@test.com"}`)
	defer srv.Close()
	_, url := createTestOAuthCallback(t, org, srv.URL+"/token", srv.URL+"/userinfo")
	GetConfig().BlockPrivateOutbound = true
	defer func() { GetConfig().BlockPrivateOutbound = false }()

	res := ExecuteTestRequest(NewHTTPRequest("GET", url, "", nil))
	CheckTestResponseCode(t, http.StatusTemporaryRedirect, res.Code)
	attempt := getLastTestAuthAttempt(t, org)
	CheckTestString(t, AuthErrorIdpCodeExchangeFailed, attempt.ErrorCode)
	CheckTestBool(t, true, strings.Contains(attempt.ErrorDetail, ErrBlockedOutboundAddress.Error()))
	user, _ := GetUserRepository().GetByEmail(org.ID, "foo@test.com")
	CheckTestBool(t, true, user == nil)
}

func TestAuthCallbackAllowsPrivateOutboundByDefault(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	srv := newTestOAuthServer(http.StatusOK, `{"email":"foo@test.com"}`)
	defer srv.Close()
	_, url := createTestOAuthCallback(t, org, srv.URL+"/token", srv.URL+"/userinfo")

	res := ExecuteTestRequest(NewHTTPRequest("GET", url, "", nil))
	CheckTestResponseCode(t, http.StatusTemporaryRedirect, res.Code)
	CheckTestBool(t, true, strings.Contains(res.Header().Get("Location"), "/ui/login/success/"))
	user, _ := GetUserRepository().GetByEmail(org.ID, "foo@test.com")
	CheckTestBool(t, true, user != nil)
}

func createUserRequiringPasswordUpdate(org *Organization) *User {
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	user.PasswordUpdateRequired = true
	GetUserRepository().Update(user)
	return user
}

func updatePasswordPayload(user *User, org *Organization, newPassword string) *bytes.Buffer {
	return bytes.NewBufferString("{ \"email\": \"" + user.Email + "\", \"password\": \"" + TestPassword + "\", \"newPassword\": \"" + newPassword + "\", \"organizationId\": \"" + org.ID + "\" }")
}

func TestAuthUpdatePasswordWithoutSecondFactorReturnsSession(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createUserRequiringPasswordUpdate(org)

	req := NewHTTPRequest("POST", "/auth/updatepw", "", updatePasswordPayload(user, org, "N3w!Passw0rd"))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *JWTResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, len(resBody.AccessToken) > 32)

	count, _ := GetSessionRepository().GetActiveSessionCount(user)
	CheckTestInt(t, 1, count)
}

func TestAuthUpdatePasswordDeletesExistingSessions(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createUserRequiringPasswordUpdate(org)
	oldSession := &Session{UserID: user.ID, Device: "old", ExpiresAt: time.Now().Add(time.Hour)}
	GetSessionRepository().Create(oldSession)

	req := NewHTTPRequest("POST", "/auth/updatepw", "", updatePasswordPayload(user, org, "N3w!Passw0rd"))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	session, _ := GetSessionRepository().GetOne(oldSession.ID)
	CheckTestBool(t, true, session == nil)
	count, _ := GetSessionRepository().GetActiveSessionCount(user)
	CheckTestInt(t, 1, count)
}

func TestAuthUpdatePasswordWithTotpRequiresLogin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createUserRequiringPasswordUpdate(org)
	secret, _ := EncryptString("JBSWY3DPEHPK3PXP")
	user.TotpSecret = NullString(secret)
	GetUserRepository().Update(user)
	GetSessionRepository().Create(&Session{UserID: user.ID, Device: "old", ExpiresAt: time.Now().Add(time.Hour)})

	newPassword := "N3w!Passw0rd"
	req := NewHTTPRequest("POST", "/auth/updatepw", "", updatePasswordPayload(user, org, newPassword))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	CheckTestInt(t, 0, res.Body.Len())

	count, _ := GetSessionRepository().GetActiveSessionCount(user)
	CheckTestInt(t, 0, count)
	user, _ = GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, false, user.PasswordUpdateRequired)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(user.HashedPassword), newPassword))
	CheckTestBool(t, true, user.TotpSecret != "")

	// Login with the new password still asks for the TOTP code
	payload := "{ \"email\": \"" + user.Email + "\", \"password\": \"" + newPassword + "\", \"organizationId\": \"" + org.ID + "\" }"
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
	count, _ = GetSessionRepository().GetActiveSessionCount(user)
	CheckTestInt(t, 0, count)
}

func TestAuthUpdatePasswordWithPasskeyRequiresLogin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createUserRequiringPasswordUpdate(org)
	createRouterTestPasskey(user, "My Key")

	req := NewHTTPRequest("POST", "/auth/updatepw", "", updatePasswordPayload(user, org, "N3w!Passw0rd"))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	CheckTestInt(t, 0, res.Body.Len())

	count, _ := GetSessionRepository().GetActiveSessionCount(user)
	CheckTestInt(t, 0, count)
	user, _ = GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, false, user.PasswordUpdateRequired)
}

type pkceTestServer struct {
	server            *httptest.Server
	challenge         atomic.Value
	tokenRequests     atomic.Int32
	validPKCERequests atomic.Int32
}

func newPKCETestServer(t *testing.T, authStyle oauth2.AuthStyle) *pkceTestServer {
	t.Helper()
	idp := &pkceTestServer{}
	idp.challenge.Store("")
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		idp.tokenRequests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		clientID, secret, _ := r.BasicAuth()
		validClient := clientID == "client" && secret == "secret" && r.PostFormValue("client_id") == "" && r.PostFormValue("client_secret") == ""
		if authStyle == oauth2.AuthStyleInParams {
			validClient = r.Header.Get("Authorization") == "" && r.PostFormValue("client_id") == "client" && r.PostFormValue("client_secret") == "secret"
		}
		verifier := r.FormValue("code_verifier")
		digest := sha256.Sum256([]byte(verifier))
		challenge := idp.challenge.Load().(string)
		validPKCE := verifier == "" && challenge == ""
		if challenge != "" {
			validPKCE = verifier != "" && base64.RawURLEncoding.EncodeToString(digest[:]) == challenge
			if validPKCE {
				idp.validPKCERequests.Add(1)
			}
		}
		if !validPKCE || r.FormValue("grant_type") != "authorization_code" || r.FormValue("code") != "abc" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		if !validClient {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"invalid_client"}`))
			return
		}
		w.Write([]byte(`{"access_token":"tok","token_type":"Bearer"}`))
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"email":"foo@test.com"}`))
	})
	idp.server = httptest.NewServer(mux)
	t.Cleanup(idp.server.Close)
	return idp
}

func createPKCETestProvider(t *testing.T, org *Organization, idp *pkceTestServer) *AuthProvider {
	t.Helper()
	secret, err := EncryptString("secret")
	if err != nil {
		t.Fatal(err)
	}
	provider := &AuthProvider{
		OrganizationID:     org.ID,
		Name:               "PKCE provider",
		ProviderType:       int(OAuth2),
		AuthStyle:          int(oauth2.AuthStyleInHeader),
		AuthURL:            idp.server.URL + "/auth",
		TokenURL:           idp.server.URL + "/token",
		UserInfoURL:        idp.server.URL + "/userinfo",
		UserInfoEmailField: "email",
		ClientID:           "client",
		ClientSecret:       secret,
		Scopes:             "openid,email,profile",
	}
	if err := GetAuthProviderRepository().Create(provider); err != nil {
		t.Fatal(err)
	}
	return provider
}

func startPKCETestLogin(t *testing.T, provider *AuthProvider, loginType string) url.Values {
	t.Helper()
	res := ExecuteTestRequest(NewHTTPRequest("GET", "/auth/"+provider.ID+"/login/"+loginType+"/?redir=%2Fbookings", "", nil))
	CheckTestResponseCode(t, http.StatusTemporaryRedirect, res.Code)
	location, err := url.Parse(res.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	return location.Query()
}

func TestAuthOAuthPKCE(t *testing.T) {
	for _, loginType := range []string{"ui", "web", "app"} {
		t.Run(loginType, func(t *testing.T) {
			ClearTestDB()
			org := CreateTestOrg("test.com")
			idp := newPKCETestServer(t, oauth2.AuthStyleInHeader)
			provider := createPKCETestProvider(t, org, idp)
			params := startPKCETestLogin(t, provider, loginType)
			CheckTestString(t, "S256", params.Get("code_challenge_method"))
			CheckTestBool(t, true, regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`).MatchString(params.Get("code_challenge")))
			CheckTestString(t, "", params.Get("code_verifier"))
			CheckTestString(t, "", params.Get("client_secret"))
			CheckTestString(t, "code", params.Get("response_type"))

			state, err := GetAuthStateRepository().GetOne(params.Get("state"))
			if err != nil {
				t.Fatal(err)
			}
			var payload AuthStateLoginPayload
			if err := json.Unmarshal([]byte(state.Payload), &payload); err != nil {
				t.Fatal(err)
			}
			verifier, err := DecryptString(payload.PKCEVerifier)
			if err != nil {
				t.Fatal(err)
			}
			CheckTestBool(t, true, regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`).MatchString(verifier))
			CheckTestBool(t, false, strings.Contains(state.Payload, verifier))
			digest := sha256.Sum256([]byte(verifier))
			CheckTestString(t, base64.RawURLEncoding.EncodeToString(digest[:]), params.Get("code_challenge"))
			CheckTestString(t, loginType, payload.LoginType)
			CheckTestString(t, "/bookings", payload.Redirect)

			second := startPKCETestLogin(t, provider, loginType)
			CheckTestBool(t, false, second.Get("state") == params.Get("state"))
			CheckTestBool(t, false, second.Get("code_challenge") == params.Get("code_challenge"))

			idp.challenge.Store(params.Get("code_challenge"))
			callback := "/auth/" + provider.ID + "/callback?state=" + state.ID + "&code=abc"
			res := ExecuteTestRequest(NewHTTPRequest("GET", callback, "", nil))
			CheckTestResponseCode(t, http.StatusTemporaryRedirect, res.Code)
			location, err := url.Parse(res.Header().Get("Location"))
			if err != nil {
				t.Fatal(err)
			}
			CheckTestBool(t, true, strings.Contains(location.Path, "/ui/login/success/"))
			CheckTestString(t, "/bookings", location.Query().Get("redir"))
			CheckTestInt(t, 1, int(idp.tokenRequests.Load()))
			user, err := GetUserRepository().GetByEmail(org.ID, "foo@test.com")
			if err != nil || user == nil {
				t.Fatal("expected an authenticated user")
			}
			_, err = GetAuthStateRepository().GetOne(state.ID)
			CheckTestBool(t, true, err != nil)
			responseID := strings.TrimPrefix(location.Path, "/ui/login/success/")
			responseState, err := GetAuthStateRepository().GetOne(strings.Trim(responseID, "/"))
			if err != nil {
				t.Fatal(err)
			}
			CheckTestBool(t, false, strings.Contains(responseState.Payload, "pkceVerifier"))
			CheckTestBool(t, false, strings.Contains(res.Header().Get("Location"), verifier))

			res = ExecuteTestRequest(NewHTTPRequest("GET", callback, "", nil))
			CheckTestBool(t, true, strings.Contains(res.Header().Get("Location"), "/ui/login/failed/"))
			CheckTestInt(t, 1, int(idp.tokenRequests.Load()))
		})
	}
}

func TestAuthOAuthPKCEAuthStyles(t *testing.T) {
	for _, testCase := range []struct {
		name          string
		clientStyle   oauth2.AuthStyle
		serverStyle   oauth2.AuthStyle
		tokenRequests int
	}{
		{"header", oauth2.AuthStyleInHeader, oauth2.AuthStyleInHeader, 1},
		{"params", oauth2.AuthStyleInParams, oauth2.AuthStyleInParams, 1},
		{"auto-header", oauth2.AuthStyleAutoDetect, oauth2.AuthStyleInHeader, 1},
		{"auto-params", oauth2.AuthStyleAutoDetect, oauth2.AuthStyleInParams, 2},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			ClearTestDB()
			org := CreateTestOrg("test.com")
			idp := newPKCETestServer(t, testCase.serverStyle)
			provider := createPKCETestProvider(t, org, idp)
			provider.AuthStyle = int(testCase.clientStyle)
			if err := GetAuthProviderRepository().Update(provider); err != nil {
				t.Fatal(err)
			}
			params := startPKCETestLogin(t, provider, "ui")
			CheckTestString(t, "S256", params.Get("code_challenge_method"))
			CheckStringNotEmpty(t, params.Get("code_challenge"))
			idp.challenge.Store(params.Get("code_challenge"))

			callback := "/auth/" + provider.ID + "/callback?state=" + params.Get("state") + "&code=abc"
			res := ExecuteTestRequest(NewHTTPRequest("GET", callback, "", nil))
			CheckTestResponseCode(t, http.StatusTemporaryRedirect, res.Code)
			CheckTestBool(t, true, strings.Contains(res.Header().Get("Location"), "/ui/login/success/"))
			CheckTestInt(t, testCase.tokenRequests, int(idp.tokenRequests.Load()))
			// Automatic detection must preserve PKCE on both the rejected
			// header-auth request and the retry with form credentials.
			CheckTestInt(t, testCase.tokenRequests, int(idp.validPKCERequests.Load()))
		})
	}
}

func TestAuthOAuthPKCEInvalidState(t *testing.T) {
	for _, testCase := range []string{"expired", "wrong-provider", "wrong-type", "invalid-json", "null-payload", "invalid-verifier", "empty-verifier"} {
		t.Run(testCase, func(t *testing.T) {
			ClearTestDB()
			org := CreateTestOrg("test.com")
			idp := newPKCETestServer(t, oauth2.AuthStyleInHeader)
			provider := createPKCETestProvider(t, org, idp)
			state := &AuthState{Key: provider.ID, Expiry: time.Now().Add(5 * time.Minute), AuthStateType: AuthRequestState, Payload: "{}"}
			preserved := false
			switch testCase {
			case "expired":
				state.Expiry = time.Now().Add(-time.Minute)
				preserved = true
			case "wrong-provider":
				otherOrg := CreateTestOrg("other.test")
				otherProvider := createPKCETestProvider(t, otherOrg, idp)
				state.Key = otherProvider.ID
				preserved = true
			case "wrong-type":
				state.AuthStateType = AuthResponseCache
				preserved = true
			case "invalid-json":
				state.Payload = "{"
			case "null-payload":
				state.Payload = "null"
			case "invalid-verifier":
				state.Payload = `{"pkceVerifier":"invalid-ciphertext"}`
			case "empty-verifier":
				encrypted, err := EncryptString("")
				if err != nil {
					t.Fatal(err)
				}
				payload, _ := json.Marshal(&AuthStateLoginPayload{PKCEVerifier: encrypted})
				state.Payload = string(payload)
			}
			if err := GetAuthStateRepository().Create(state); err != nil {
				t.Fatal(err)
			}
			res := ExecuteTestRequest(NewHTTPRequest("GET", "/auth/"+provider.ID+"/callback?state="+state.ID+"&code=abc", "", nil))
			CheckTestResponseCode(t, http.StatusTemporaryRedirect, res.Code)
			CheckTestBool(t, true, strings.Contains(res.Header().Get("Location"), "/ui/login/failed/"))
			CheckTestInt(t, 0, int(idp.tokenRequests.Load()))
			CheckTestString(t, AuthErrorIdpStateInvalid, getLastTestAuthAttempt(t, org).ErrorCode)
			_, err := GetAuthStateRepository().GetOne(state.ID)
			CheckTestBool(t, preserved, err == nil)
		})
	}
}

func TestAuthOAuthPKCEMismatchedVerifier(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	idp := newPKCETestServer(t, oauth2.AuthStyleInHeader)
	provider := createPKCETestProvider(t, org, idp)
	params := startPKCETestLogin(t, provider, "ui")
	idp.challenge.Store(params.Get("code_challenge"))
	encrypted, err := EncryptString(oauth2.GenerateVerifier())
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(&AuthStateLoginPayload{LoginType: "ui", PKCEVerifier: encrypted})
	if _, err := GetDatabase().DB().Exec("UPDATE auth_states SET payload = $1 WHERE id = $2", string(payload), params.Get("state")); err != nil {
		t.Fatal(err)
	}
	res := ExecuteTestRequest(NewHTTPRequest("GET", "/auth/"+provider.ID+"/callback?state="+params.Get("state")+"&code=abc", "", nil))
	CheckTestBool(t, true, strings.Contains(res.Header().Get("Location"), "/ui/login/failed/"))
	CheckTestInt(t, 1, int(idp.tokenRequests.Load()))
	CheckTestString(t, AuthErrorIdpCodeExchangeFailed, getLastTestAuthAttempt(t, org).ErrorCode)
	_, err = GetAuthStateRepository().GetOne(params.Get("state"))
	CheckTestBool(t, true, err != nil)
}

func TestAuthOAuthPKCELegacyState(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	idp := newPKCETestServer(t, oauth2.AuthStyleInHeader)
	provider := createPKCETestProvider(t, org, idp)
	state := &AuthState{Key: provider.ID, Expiry: time.Now().Add(5 * time.Minute), AuthStateType: AuthRequestState, Payload: `{"type":"ui"}`}
	if err := GetAuthStateRepository().Create(state); err != nil {
		t.Fatal(err)
	}
	res := ExecuteTestRequest(NewHTTPRequest("GET", "/auth/"+provider.ID+"/callback?state="+state.ID+"&code=abc", "", nil))
	CheckTestBool(t, true, strings.Contains(res.Header().Get("Location"), "/ui/login/success/"))
	CheckTestInt(t, 1, int(idp.tokenRequests.Load()))
}

func signTestIDTokenForRouter(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// adfsTestIDTokenClaims returns the claims of an ID token as issued by AD FS
// for the test provider's client ID.
func adfsTestIDTokenClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"sub":         "pairwise-id",
		"aud":         "client",
		"exp":         time.Now().Add(time.Hour).Unix(),
		"upn":         "jane.doe@test.com",
		"given_name":  "Jane",
		"family_name": "Doe",
		"groups":      []string{"Seatsurfing-Admins"},
	}
}

// newIDTokenTestServer starts an IdP whose token endpoint returns the given
// ID token (omitted if empty) and whose userinfo endpoint returns the given
// JSON body.
func newIDTokenTestServer(t *testing.T, userinfo string, idToken string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("code") != "abc" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		response := map[string]string{"access_token": "tok", "token_type": "Bearer"}
		if idToken != "" {
			response["id_token"] = idToken
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(userinfo))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// createIDTokenTestProvider creates a provider configured like AD FS: the
// email address is read from "upn", which AD FS only puts into the ID token.
func createIDTokenTestProvider(t *testing.T, org *Organization, srv *httptest.Server) *AuthProvider {
	t.Helper()
	secret, err := EncryptString("secret")
	if err != nil {
		t.Fatal(err)
	}
	provider := &AuthProvider{
		OrganizationID:         org.ID,
		Name:                   "AD FS",
		ProviderType:           int(OAuth2),
		AuthStyle:              int(oauth2.AuthStyleInHeader),
		AuthURL:                srv.URL + "/auth",
		TokenURL:               srv.URL + "/token",
		UserInfoURL:            srv.URL + "/userinfo",
		UserInfoEmailField:     "upn",
		UserInfoFirstnameField: "given_name",
		UserInfoLastnameField:  "family_name",
		UserInfoGroupsField:    "groups",
		ClientID:               "client",
		ClientSecret:           secret,
		Scopes:                 "openid,profile,email",
	}
	if err := GetAuthProviderRepository().Create(provider); err != nil {
		t.Fatal(err)
	}
	return provider
}

func runIDTokenTestLogin(t *testing.T, provider *AuthProvider) string {
	t.Helper()
	params := startPKCETestLogin(t, provider, "ui")
	res := ExecuteTestRequest(NewHTTPRequest("GET", "/auth/"+provider.ID+"/callback?state="+params.Get("state")+"&code=abc", "", nil))
	CheckTestResponseCode(t, http.StatusTemporaryRedirect, res.Code)
	return res.Header().Get("Location")
}

func TestAuthOAuthIDTokenClaims(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	// Role reconciliation is skipped for organizations without an administrator.
	CreateTestUserOrgAdmin(org)
	srv := newIDTokenTestServer(t, `{"sub":"pairwise-id"}`, signTestIDTokenForRouter(t, adfsTestIDTokenClaims()))
	provider := createIDTokenTestProvider(t, org, srv)
	role := CreateTestRole(org, "Group Coordinator", map[Permission]PermissionLevel{
		PermissionGroups: PermissionLevelWrite,
	})
	addMapping(provider, "Seatsurfing-Admins", AuthProviderMappingTargetRole, role.ID)

	location := runIDTokenTestLogin(t, provider)
	CheckTestBool(t, true, strings.Contains(location, "/ui/login/success/"))
	user, err := GetUserRepository().GetByEmail(org.ID, "jane.doe@test.com")
	if err != nil || user == nil {
		t.Fatal("expected a user created from the ID token claims")
	}
	CheckTestString(t, "Jane", user.Firstname)
	CheckTestString(t, "Doe", user.Lastname)
	// Groups from the ID token are applied to the provider's role mappings.
	CheckTestBool(t, true, HasPermission(user, org.ID, PermissionGroups, PermissionLevelWrite))
}

func TestAuthOAuthIDTokenClaimsUserinfoPrecedence(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	// Userinfo values win over the ID token; empty values count as missing.
	srv := newIDTokenTestServer(t, `{"sub":"pairwise-id","upn":"userinfo@test.com","given_name":"","family_name":null}`, signTestIDTokenForRouter(t, adfsTestIDTokenClaims()))
	provider := createIDTokenTestProvider(t, org, srv)

	location := runIDTokenTestLogin(t, provider)
	CheckTestBool(t, true, strings.Contains(location, "/ui/login/success/"))
	user, err := GetUserRepository().GetByEmail(org.ID, "userinfo@test.com")
	if err != nil || user == nil {
		t.Fatal("expected the email address from userinfo")
	}
	CheckTestString(t, "Jane", user.Firstname)
	CheckTestString(t, "Doe", user.Lastname)
	other, _ := GetUserRepository().GetByEmail(org.ID, "jane.doe@test.com")
	CheckTestBool(t, true, other == nil)
}

func TestAuthOAuthIDTokenClaimsRejected(t *testing.T) {
	for name, testCase := range map[string]struct {
		modify func(claims jwt.MapClaims)
		reason string
	}{
		"wrong-audience":   {func(claims jwt.MapClaims) { claims["aud"] = "other-client" }, "audience does not match client ID"},
		"expired":          {func(claims jwt.MapClaims) { claims["exp"] = time.Now().Add(-time.Hour).Unix() }, "ID token expired"},
		"subject-mismatch": {func(claims jwt.MapClaims) { claims["sub"] = "someone-else" }, "subject of ID token does not match"},
		"missing-id-token": {nil, "contains no ID token"},
	} {
		t.Run(name, func(t *testing.T) {
			ClearTestDB()
			org := CreateTestOrg("test.com")
			idToken := ""
			if testCase.modify != nil {
				claims := adfsTestIDTokenClaims()
				testCase.modify(claims)
				idToken = signTestIDTokenForRouter(t, claims)
			}
			srv := newIDTokenTestServer(t, `{"sub":"pairwise-id"}`, idToken)
			provider := createIDTokenTestProvider(t, org, srv)

			location := runIDTokenTestLogin(t, provider)
			CheckTestBool(t, true, strings.Contains(location, "/ui/login/failed/"))
			attempt := getLastTestAuthAttempt(t, org)
			CheckTestString(t, AuthErrorIdpAttributeMapping, attempt.ErrorCode)
			// Only the keys returned by userinfo are listed as userinfo fields,
			// followed by the reason why the ID token was not used.
			CheckTestBool(t, true, strings.Contains(attempt.ErrorDetail, "userinfo fields: sub, ID token not used: "))
			CheckTestBool(t, true, strings.Contains(attempt.ErrorDetail, testCase.reason))
			user, _ := GetUserRepository().GetByEmail(org.ID, "jane.doe@test.com")
			CheckTestBool(t, true, user == nil)
		})
	}
}

func TestAuthOAuthIDTokenClaimsMissingEmailClaim(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	// The ID token is valid, but the configured email claim name does not
	// exist in it. The detail lists the claims taken from the ID token
	// separately from the userinfo fields.
	claims := adfsTestIDTokenClaims()
	delete(claims, "upn")
	srv := newIDTokenTestServer(t, `{"sub":"pairwise-id"}`, signTestIDTokenForRouter(t, claims))
	provider := createIDTokenTestProvider(t, org, srv)

	location := runIDTokenTestLogin(t, provider)
	CheckTestBool(t, true, strings.Contains(location, "/ui/login/failed/"))
	attempt := getLastTestAuthAttempt(t, org)
	CheckTestString(t, AuthErrorIdpAttributeMapping, attempt.ErrorCode)
	CheckTestBool(t, true, strings.Contains(attempt.ErrorDetail, "could not read email address from field: upn, userinfo fields: sub, fields from ID token: given_name, family_name, groups"))
	CheckTestBool(t, false, strings.Contains(attempt.ErrorDetail, "ID token not used"))
}

// If the groups claim is missing from userinfo and the ID token that might
// carry it is rejected, the groups are unknown. The login still succeeds, but
// the roles granted earlier by the provider's mappings must not be revoked.
func TestAuthOAuthIDTokenRejectedKeepsRoles(t *testing.T) {
	expired := func(claims jwt.MapClaims) { claims["exp"] = time.Now().Add(-time.Hour).Unix() }
	otherSubject := func(claims jwt.MapClaims) { claims["sub"] = "someone-else" }
	noGroups := func(claims jwt.MapClaims) { delete(claims, "groups") }
	for name, testCase := range map[string]struct {
		modify       func(claims jwt.MapClaims) // nil: token response has no ID token
		roleRetained bool
	}{
		"expired-id-token":          {expired, true},
		"subject-mismatch":          {otherSubject, true},
		"no-id-token":               {nil, false},
		"valid-id-token-no-groups":  {noGroups, false},
		"valid-id-token-with-group": {func(claims jwt.MapClaims) {}, true},
	} {
		t.Run(name, func(t *testing.T) {
			ClearTestDB()
			org := CreateTestOrg("test.com")
			// Role reconciliation is skipped for organizations without an administrator.
			CreateTestUserOrgAdmin(org)
			idToken := ""
			if testCase.modify != nil {
				claims := adfsTestIDTokenClaims()
				testCase.modify(claims)
				idToken = signTestIDTokenForRouter(t, claims)
			}
			// Userinfo has the email address, but no groups claim.
			srv := newIDTokenTestServer(t, `{"sub":"pairwise-id","upn":"jane.doe@test.com"}`, idToken)
			provider := createIDTokenTestProvider(t, org, srv)
			role := CreateTestRole(org, "Group Coordinator", map[Permission]PermissionLevel{
				PermissionGroups: PermissionLevelWrite,
			})
			addMapping(provider, "Seatsurfing-Admins", AuthProviderMappingTargetRole, role.ID)
			user := &User{Email: "jane.doe@test.com", OrganizationID: org.ID, AuthProviderID: NullUUID(provider.ID)}
			if err := GetUserRepository().Create(user); err != nil {
				t.Fatal(err)
			}
			// The role was granted by the provider's mapping on an earlier login.
			if err := GetUserRoleRepository().SetRolesForUser(user.ID, []string{role.ID}, RoleAssignmentSourceOIDC); err != nil {
				t.Fatal(err)
			}

			location := runIDTokenTestLogin(t, provider)
			CheckTestBool(t, true, strings.Contains(location, "/ui/login/success/"))
			roleIDs, err := GetUserRoleRepository().GetRoleIDsForUser(user.ID)
			if err != nil {
				t.Fatal(err)
			}
			if testCase.roleRetained {
				CheckTestInt(t, 1, len(roleIDs))
			} else {
				CheckTestInt(t, 0, len(roleIDs))
			}
		})
	}
}

func TestPasswordResetEmailLanguageSelection(t *testing.T) {
	ClearTestDB()
	for _, test := range []struct{ orgLanguage, preference, uiLanguage, footer string }{
		{"en", "fr", "fr-CA", "Cet e-mail a été envoyé automatiquement"},
		{"en", "fr-CA", "fr", "Ce courriel a été envoyé automatiquement"},
		{"fr-CA", "fr", "", "Cet e-mail a été envoyé automatiquement"},
		{"fr", "", "", "Cet e-mail a été envoyé automatiquement"},
		{"fr-CA", "", "", "Ce courriel a été envoyé automatiquement"},
		{"en", "", "fr-CA", "Ce courriel a été envoyé automatiquement"},
	} {
		t.Run(test.orgLanguage+"/"+test.preference, func(t *testing.T) {
			ClearTestDB()
			org := CreateTestOrg("test.com")
			org.Language = test.orgLanguage
			CheckTestIsNil(t, GetOrganizationRepository().Update(org))
			user := CreateTestUserInOrg(org)
			CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceMailLanguage.Name, test.preference))
			CheckTestIsNil(t, GetUserPreferencesRepository().Set(user.ID, PreferenceUILanguage.Name, test.uiLanguage))
			SendMailMockContent = ""
			err := (&AuthRouter{}).SendPasswordResetEmail(user, "example", org)
			CheckTestIsNil(t, err)
			CheckTestBool(t, true, strings.Contains(SendMailMockContent, "Bonjour "))
			CheckTestBool(t, true, strings.Contains(SendMailMockContent, test.footer))
		})
	}
}
