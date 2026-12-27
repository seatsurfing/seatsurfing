package test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

// ssoTestIdP is an auth provider backed by a fake identity provider whose
// userinfo and token responses can be changed between logins.
type ssoTestIdP struct {
	t        *testing.T
	org      *Organization
	provider *AuthProvider
	userInfo string
	idToken  string
}

func newSSOTestIdP(t *testing.T, org *Organization, configure func(*AuthProvider)) *ssoTestIdP {
	idp := &ssoTestIdP{t: t, org: org}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			json.NewEncoder(w).Encode(map[string]string{"access_token": "tok", "token_type": "Bearer", "id_token": idp.idToken})
			return
		}
		w.Write([]byte(idp.userInfo))
	}))
	t.Cleanup(srv.Close)
	clientSecret, _ := EncryptString("secret")
	idp.provider = &AuthProvider{
		OrganizationID:     org.ID,
		Name:               "idp",
		ProviderType:       int(OAuth2),
		AuthURL:            srv.URL + "/auth",
		TokenURL:           srv.URL + "/token",
		UserInfoURL:        srv.URL + "/userinfo",
		UserInfoEmailField: "email",
		ClientID:           "client",
		ClientSecret:       clientSecret,
		Scopes:             "openid",
	}
	if configure != nil {
		configure(idp.provider)
	}
	if err := GetAuthProviderRepository().Create(idp.provider); err != nil {
		t.Fatal(err)
	}
	return idp
}

func (idp *ssoTestIdP) createBoundUser(email string) *User {
	user := &User{OrganizationID: idp.org.ID, Email: email, AuthProviderID: NullUUID(idp.provider.ID)}
	if err := GetUserRepository().Create(user); err != nil {
		idp.t.Fatal(err)
	}
	return user
}

// login runs the callback and, if that succeeds, the verify request. It returns
// the callback's redirect target and the ID of the signed-in user ("" if none).
func (idp *ssoTestIdP) login(userInfo string) (string, string) {
	idp.userInfo = userInfo
	authState := &AuthState{Key: idp.provider.ID, Expiry: time.Now().Add(time.Minute), AuthStateType: AuthRequestState, Payload: "{}"}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		idp.t.Fatal(err)
	}
	res := ExecuteTestRequest(NewHTTPRequest("GET", "/auth/"+idp.provider.ID+"/callback?state="+authState.ID+"&code=abc", "", nil))
	CheckTestResponseCode(idp.t, http.StatusTemporaryRedirect, res.Code)
	location := res.Header().Get("Location")
	_, after, ok := strings.Cut(location, "/ui/login/success/")
	if !ok {
		return location, ""
	}
	res = ExecuteTestRequest(NewHTTPRequest("GET", "/auth/verify/"+strings.TrimSuffix(after, "/"), "", nil))
	CheckTestResponseCode(idp.t, http.StatusOK, res.Code)
	var jwtResponse JWTResponse
	json.Unmarshal(res.Body.Bytes(), &jwtResponse)
	res = ExecuteTestRequest(NewHTTPRequestWithAccessToken("GET", "/user/me", jwtResponse.AccessToken, nil))
	CheckTestResponseCode(idp.t, http.StatusOK, res.Code)
	var me GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &me)
	return location, me.ID
}

func (idp *ssoTestIdP) checkAllowed(user *User, userInfo string) {
	idp.t.Helper()
	_, userID := idp.login(userInfo)
	CheckTestString(idp.t, user.ID, userID)
}

// loginWithToken runs a full SSO login and returns the access token of the
// created session, "" if the login did not succeed.
func (idp *ssoTestIdP) loginWithToken(userInfo string) string {
	idp.t.Helper()
	idp.userInfo = userInfo
	authState := &AuthState{Key: idp.provider.ID, Expiry: time.Now().Add(time.Minute), AuthStateType: AuthRequestState, Payload: "{}"}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		idp.t.Fatal(err)
	}
	res := ExecuteTestRequest(NewHTTPRequest("GET", "/auth/"+idp.provider.ID+"/callback?state="+authState.ID+"&code=abc", "", nil))
	CheckTestResponseCode(idp.t, http.StatusTemporaryRedirect, res.Code)
	location := res.Header().Get("Location")
	_, after, ok := strings.Cut(location, "/ui/login/success/")
	if !ok {
		return ""
	}
	res = ExecuteTestRequest(NewHTTPRequest("GET", "/auth/verify/"+strings.TrimSuffix(after, "/"), "", nil))
	CheckTestResponseCode(idp.t, http.StatusOK, res.Code)
	var jwtResponse JWTResponse
	json.Unmarshal(res.Body.Bytes(), &jwtResponse)
	return jwtResponse.AccessToken
}

func (idp *ssoTestIdP) checkDenied(errorCode, userInfo string) {
	idp.t.Helper()
	GetDatabase().DB().Exec("TRUNCATE auth_attempts")
	location, userID := idp.login(userInfo)
	CheckTestString(idp.t, "", userID)
	CheckTestBool(idp.t, true, strings.Contains(location, "/ui/login/failed/"))
	CheckTestString(idp.t, errorCode, getLastTestAuthAttempt(idp.t, idp.org).ErrorCode)
}

func setupSSOTest(t *testing.T, configure func(*AuthProvider)) *ssoTestIdP {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingAllowAnyUser.Name, "1")
	return newSSOTestIdP(t, org, configure)
}

func TestAuthSSOOtherSubjectCannotTakeOverAccount(t *testing.T) {
	idp := setupSSOTest(t, nil)
	admin := idp.createBoundUser("admin@test.com")
	idp.checkAllowed(admin, `{"sub":"victim","email":"admin@test.com","given_name":"Real"}`)

	idp.userInfo = ""
	idp.provider.UserInfoFirstnameField = "given_name"
	GetAuthProviderRepository().Update(idp.provider)
	attacker := `{"sub":"attacker","email":"ADMIN@test.com","email_verified":true,"given_name":"Evil"}`
	idp.checkDenied(AuthErrorIdpSubjectMismatch, attacker)
	idp.checkDenied(AuthErrorIdpSubjectMismatch, `{"email":"admin@test.com"}`)
	user, _ := GetUserRepository().GetOne(admin.ID)
	CheckTestBool(t, false, user.Firstname == "Evil")

	idp.checkAllowed(admin, `{"sub":"victim","email":"admin@test.com"}`)
}

func TestAuthSSOAccountCreatedByLoginIsLinked(t *testing.T) {
	idp := setupSSOTest(t, nil)
	_, userID := idp.login(`{"sub":"first","email":"new@test.com"}`)
	user, err := GetUserRepository().GetByEmail(idp.org.ID, "new@test.com")
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, user.ID, userID)
	idp.checkDenied(AuthErrorIdpSubjectMismatch, `{"sub":"second","email":"new@test.com"}`)
}

func TestAuthSSOUnverifiedEmail(t *testing.T) {
	idp := setupSSOTest(t, nil)
	user := idp.createBoundUser("user@test.com")

	// neither links an existing account nor creates one
	idp.checkDenied(AuthErrorIdpEmailUnverified, `{"sub":"a","email":"user@test.com","email_verified":false}`)
	idp.checkDenied(AuthErrorIdpEmailUnverified, `{"sub":"a","email":"user@test.com","email_verified":"false"}`)
	idp.checkDenied(AuthErrorIdpEmailUnverified, `{"sub":"b","email":"new@test.com","email_verified":false}`)
	_, err := GetUserRepository().GetByEmail(idp.org.ID, "new@test.com")
	CheckTestBool(t, true, err != nil)

	// once linked, the subject identifies the user
	idp.checkAllowed(user, `{"sub":"a","email":"user@test.com","email_verified":true}`)
	idp.checkAllowed(user, `{"sub":"a","email":"user@test.com","email_verified":false}`)
}

func TestAuthSSOUnverifiedEmailAllowedByProvider(t *testing.T) {
	idp := setupSSOTest(t, func(p *AuthProvider) { p.AllowUnverifiedEmail = true })
	user := idp.createBoundUser("user@test.com")
	idp.checkAllowed(user, `{"sub":"a","email":"user@test.com","email_verified":false}`)
	idp.checkDenied(AuthErrorIdpSubjectMismatch, `{"sub":"b","email":"user@test.com","email_verified":false}`)
}

func TestAuthSSOUnverifiedEmailFromIDToken(t *testing.T) {
	idp := setupSSOTest(t, nil)
	claims, _ := json.Marshal(map[string]interface{}{"sub": "a", "aud": "client", "exp": time.Now().Add(time.Minute).Unix(), "email": "user@test.com", "email_verified": false})
	idp.idToken = "eyJhbGciOiJub25lIn0." + base64.RawURLEncoding.EncodeToString(claims) + ".c2ln"
	idp.checkDenied(AuthErrorIdpEmailUnverified, `{"sub":"a"}`)
}

// Userinfo responses as returned by the providers offered as templates in the
// admin UI, with the field names those templates configure.
func TestAuthSSOProviderTemplates(t *testing.T) {
	templates := map[string]struct {
		allowUnverified bool
		userInfo        string
	}{
		"Google":    {false, `{"sub":"10769150350006150715113082367","name":"Jane Doe","given_name":"Jane","family_name":"Doe","email":"jane@test.com","email_verified":true,"hd":"test.com"}`},
		"Microsoft": {false, `{"sub":"OLu859SGc2Sr9ZsqbkG-QbeLgJlb41KcdiPoLYNpSFA","name":"Jane Doe","given_name":"Jane","family_name":"Doe","email":"jane@test.com","picture":"https://graph.microsoft.com/v1.0/me/photo/$value"}`},
		"Keycloak":  {true, `{"sub":"f:1a2b:jane","email_verified":false,"preferred_username":"jane","given_name":"Jane","family_name":"Doe","email":"jane@test.com"}`},
		"Okta":      {false, `{"sub":"00uid4BxXw6I6TV4m0g3","email":"jane@test.com","email_verified":true,"given_name":"Jane","family_name":"Doe"}`},
	}
	for name, template := range templates {
		t.Run(name, func(t *testing.T) {
			idp := setupSSOTest(t, func(p *AuthProvider) {
				p.UserInfoFirstnameField = "given_name"
				p.UserInfoLastnameField = "family_name"
				p.AllowUnverifiedEmail = template.allowUnverified
			})
			existing := idp.createBoundUser("jane@test.com")
			idp.checkAllowed(existing, template.userInfo)
			idp.checkAllowed(existing, template.userInfo)
			user, _ := GetUserRepository().GetOne(existing.ID)
			CheckTestString(t, "Jane", user.Firstname)
		})
	}
}

func TestAuthSSOProviderWithoutSub(t *testing.T) {
	idp := setupSSOTest(t, nil)
	user := idp.createBoundUser("user@test.com")
	// large numeric IDs must not be rounded
	idp.checkAllowed(user, `{"id":9007199254740993,"email":"user@test.com"}`)
	idp.checkDenied(AuthErrorIdpSubjectMismatch, `{"id":9007199254740992,"email":"user@test.com"}`)

	// without any ID the e-mail address remains the only criterion
	other := idp.createBoundUser("other@test.com")
	idp.checkAllowed(other, `{"email":"other@test.com"}`)
	idp.checkAllowed(other, `{"email":"other@test.com"}`)
}

func TestAuthSSOAdminChangesResetLink(t *testing.T) {
	idp := setupSSOTest(t, nil)
	admin := CreateTestUserOrgAdmin(idp.org)
	login := LoginTestUser(admin.ID)
	user := idp.createBoundUser("user@test.com")
	idp.checkAllowed(user, `{"sub":"a","email":"user@test.com"}`)

	updateUser := func(email, extra string) {
		payload := `{"email":"` + email + `","firstname":"Ada","lastname":"Doe"` + extra + `}`
		res := ExecuteTestRequest(NewHTTPRequest("PUT", "/user/"+user.ID, login.UserID, bytes.NewBufferString(payload)))
		CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	}
	sameProvider := `,"authProviderId":"` + idp.provider.ID + `"`

	// saving without changing e-mail or auth method keeps the link
	updateUser("USER@test.com", sameProvider)
	idp.checkDenied(AuthErrorIdpSubjectMismatch, `{"sub":"b","email":"user@test.com"}`)

	// a new e-mail address resets it
	updateUser("renamed@test.com", sameProvider)
	idp.checkAllowed(user, `{"sub":"b","email":"renamed@test.com"}`)

	// as does switching to a password and back
	updateUser("renamed@test.com", `,"password":"Sup3r!Secret#1"`)
	updateUser("renamed@test.com", sameProvider)
	idp.checkAllowed(user, `{"sub":"c","email":"renamed@test.com"}`)
}

func TestAuthSSOEmailChangeRevokesSessions(t *testing.T) {
	idp := setupSSOTest(t, nil)
	admin := CreateTestUserOrgAdmin(idp.org)
	login := LoginTestUser(admin.ID)
	user := idp.createBoundUser("user@test.com")

	// xena signs in and keeps the session
	token := idp.loginWithToken(`{"sub":"a","email":"user@test.com"}`)
	CheckTestBool(t, true, token != "")
	res := ExecuteTestRequest(NewHTTPRequestWithAccessToken("GET", "/user/me", token, nil))
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// saving without changing the e-mail address keeps the session
	payload := `{"email":"user@test.com","firstname":"Ada","lastname":"Doe","authProviderId":"` + idp.provider.ID + `"}`
	res = ExecuteTestRequest(NewHTTPRequest("PUT", "/user/"+user.ID, login.UserID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	res = ExecuteTestRequest(NewHTTPRequestWithAccessToken("GET", "/user/me", token, nil))
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// changing only the e-mail address revokes the session: the account may be
	// linked to a different identity next, and the old session must not
	// silently inherit that identity's roles
	payload = `{"email":"renamed@test.com","firstname":"Ada","lastname":"Doe","authProviderId":"` + idp.provider.ID + `"}`
	res = ExecuteTestRequest(NewHTTPRequest("PUT", "/user/"+user.ID, login.UserID, bytes.NewBufferString(payload)))
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	res = ExecuteTestRequest(NewHTTPRequestWithAccessToken("GET", "/user/me", token, nil))
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)

	// the next person with the new address lands on the account and gets a
	// fresh session; the old token stays invalid
	newToken := idp.loginWithToken(`{"sub":"b","email":"renamed@test.com"}`)
	CheckTestBool(t, true, newToken != "")
	res = ExecuteTestRequest(NewHTTPRequestWithAccessToken("GET", "/user/me", token, nil))
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
	res = ExecuteTestRequest(NewHTTPRequestWithAccessToken("GET", "/user/me", newToken, nil))
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestAuthSSOProviderChangesResetLinks(t *testing.T) {
	idp := setupSSOTest(t, nil)
	admin := CreateTestUserOrgAdmin(idp.org)
	login := LoginTestUser(admin.ID)
	user := idp.createBoundUser("user@test.com")
	idp.checkAllowed(user, `{"sub":"a","email":"user@test.com"}`)

	updateProvider := func(name, clientID string) {
		p := idp.provider
		payload, _ := json.Marshal(CreateAuthProviderRequest{
			Name: name, ProviderType: p.ProviderType, Scopes: p.Scopes, UserInfoEmailField: "email",
			AuthURL: "https://idp.test/auth", TokenURL: "https://idp.test/token", UserInfoURL: "https://idp.test/userinfo",
			ClientID: clientID, ClientSecret: "secret", AllowUnverifiedEmail: true,
		})
		res := ExecuteTestRequest(NewHTTPRequest("PUT", "/auth-provider/"+p.ID, login.UserID, bytes.NewBuffer(payload)))
		CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	}
	linked := func() string {
		subject, err := GetUserRepository().GetAuthSubject(user.ID)
		CheckTestBool(t, true, err == nil)
		return subject
	}
	relink := func() {
		current, _ := GetAuthProviderRepository().GetOne(idp.provider.ID)
		GetUserRepository().BindAuthSubject(user.ID, user.Email, current, "a")
	}

	// moves the endpoints to https, which the API requires
	updateProvider("idp", "client")
	CheckTestString(t, "", linked())
	relink()
	updateProvider("renamed", "client")
	CheckTestString(t, "a", linked())
	updateProvider("renamed", "other-client")
	CheckTestString(t, "", linked())

	res := ExecuteTestRequest(NewHTTPRequest("GET", "/auth-provider/"+idp.provider.ID, login.UserID, nil))
	var body GetAuthProviderResponse
	json.Unmarshal(res.Body.Bytes(), &body)
	CheckTestBool(t, true, body.AllowUnverifiedEmail)
}
