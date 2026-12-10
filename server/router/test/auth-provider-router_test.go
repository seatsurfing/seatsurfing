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
	. "github.com/seatsurfing/seatsurfing/server/util"
)

func TestAuthProvidersEmptyResult(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	req := NewHTTPRequest("GET", "/auth-provider/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []string
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 0 {
		t.Fatalf("Expected empty array")
	}
}

func TestAuthProvidersForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	userAdmin := CreateTestUserOrgAdmin(org)
	loginResponseAdmin := LoginTestUser(userAdmin.ID)
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	payload := `{"name": "Test", "providerType": 1, "clientId": "test1", "clientSecret": "test2", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req := NewHTTPRequest("POST", "/auth-provider/", loginResponseAdmin.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	req = NewHTTPRequest("GET", "/auth-provider/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	req = NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	req = NewHTTPRequest("DELETE", "/auth-provider/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	req = NewHTTPRequest("PUT", "/auth-provider/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	req = NewHTTPRequest("GET", "/auth-provider/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestAuthProvidersCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	userAdmin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(userAdmin.ID)

	// 1. Create
	payload := `{"name": "Test", "providerType": 1, "clientId": "test1", "clientSecret": "test2", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req := NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// 2. Read
	req = NewHTTPRequest("GET", "/auth-provider/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetAuthProviderResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "Test", resBody.Name)
	CheckTestString(t, "test1", resBody.ClientID)
	CheckTestString(t, "", resBody.ClientSecret) // secret is not returned
	CheckTestString(t, "https://test.com/1", resBody.AuthURL)
	CheckTestString(t, "https://test.com/2", resBody.TokenURL)
	CheckTestInt(t, 0, resBody.AuthStyle)
	CheckTestString(t, "https://test.com/3", resBody.Scopes)
	CheckTestString(t, org.ID, resBody.OrganizationID)
	CheckTestString(t, "https://test.com/userinfo", resBody.UserInfoURL)
	CheckTestString(t, "email", resBody.UserInfoEmailField)
	CheckTestInt(t, int(OAuth2), resBody.ProviderType)

	// 3. Update
	payload = `{"name": "Test_2", "providerType": 1, "clientId": "test1_2", "clientSecret": "test2_2", "authUrl": "https://test.com/1_2", "tokenUrl": "https://test.com/2_2", "authStyle": 1, "scopes": "https://test.com/3_2", "userInfoUrl": "https://test.com/userinfo_2", "userInfoEmailField": "email_2"}`
	req = NewHTTPRequest("PUT", "/auth-provider/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/auth-provider/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetAuthProviderResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "Test_2", resBody2.Name)
	CheckTestString(t, "test1_2", resBody2.ClientID)
	CheckTestString(t, "", resBody2.ClientSecret) // secret is not returned
	CheckTestString(t, "https://test.com/1_2", resBody2.AuthURL)
	CheckTestString(t, "https://test.com/2_2", resBody2.TokenURL)
	CheckTestInt(t, 1, resBody2.AuthStyle)
	CheckTestString(t, "https://test.com/3_2", resBody2.Scopes)
	CheckTestString(t, org.ID, resBody2.OrganizationID)
	CheckTestString(t, "https://test.com/userinfo_2", resBody2.UserInfoURL)
	CheckTestString(t, "email_2", resBody2.UserInfoEmailField)
	CheckTestInt(t, int(OAuth2), resBody2.ProviderType)

	// Read client secret in database
	dbEntity, err := GetAuthProviderRepository().GetOne(id)
	if err != nil {
		t.Fatalf("Expected auth provider to exist")
	}
	ClientSecretDecrypted, _ := DecryptString(dbEntity.ClientSecret)
	CheckTestString(t, "test2_2", ClientSecretDecrypted)

	// 4. Delete
	req = NewHTTPRequest("DELETE", "/auth-provider/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/auth-provider/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestTryCreateAuthProvidersWithInvalidURLs(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	userAdmin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(userAdmin.ID)

	// 1. Create
	payload := `{"name": "Test", "providerType": 1, "clientId": "test1", "clientSecret": "test2", "authUrl": "INVALID-URÖ", "tokenUrl": "INVALID-URÖ", "authStyle": 0, "scopes": "INVALID-URÖ", "userInfoUrl": "INVALID-URÖ", "userInfoEmailField": "email"}`
	req := NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestTryCreateAuthProvidersWithNonHTTPSURLs(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	userAdmin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(userAdmin.ID)

	base := `"name": "Test", "providerType": 1, "clientId": "test1", "clientSecret": "test2", "authStyle": 0, "scopes": "openid", "userInfoEmailField": "email"`
	validURLs := `"authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "userInfoUrl": "https://test.com/userinfo"`
	payloads := []string{
		`{` + base + `, ` + validURLs + `, "logoutUrl": "javascript://test.com/%0aalert(document.domain)"}`,
		`{` + base + `, ` + validURLs + `, "profilePageUrl": "javascript://test.com/%0aalert(document.domain)"}`,
		`{` + base + `, ` + validURLs + `, "logoutUrl": "data://test.com/text/html,hi"}`,
		`{` + base + `, "authUrl": "ftp://test.com/1", "tokenUrl": "https://test.com/2", "userInfoUrl": "https://test.com/userinfo"}`,
		`{` + base + `, "authUrl": "https://test.com/1", "tokenUrl": "file://test.com/etc/passwd", "userInfoUrl": "https://test.com/userinfo"}`,
		`{` + base + `, "authUrl": "http://test.com/1", "tokenUrl": "https://test.com/2", "userInfoUrl": "https://test.com/userinfo"}`,
		`{` + base + `, "authUrl": "https://test.com/1", "tokenUrl": "http://test.com/2", "userInfoUrl": "https://test.com/userinfo"}`,
		`{` + base + `, "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "userInfoUrl": "http://test.com/userinfo"}`,
		`{` + base + `, ` + validURLs + `, "logoutUrl": "http://test.com/logout"}`,
		`{` + base + `, ` + validURLs + `, "profilePageUrl": "http://test.com/profile"}`,
	}
	for _, payload := range payloads {
		req := NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}

	// https logout and profile page URLs are accepted
	payload := `{` + base + `, ` + validURLs + `, "logoutUrl": "https://test.com/logout?post_logout_redirect_uri={logoutRedirectUri}", "profilePageUrl": "https://test.com/profile"}`
	req := NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestAuthProvidersGetPublicForOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	userAdmin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(userAdmin.ID)

	// Create 1
	payload := `{"name": "Test", "providerType": 1, "clientId": "test1", "clientSecret": "test2", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req := NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id1 := res.Header().Get("X-Object-Id")

	// Create 2
	payload = `{"name": "Test2", "providerType": 1, "clientId": "test2", "clientSecret": "test3", "authUrl": "https://test.com/7", "tokenUrl": "https://test.com/8", "authStyle": 0, "scopes": "https://test.com/9", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req = NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id2 := res.Header().Get("X-Object-Id")

	// Get Public List
	req = NewHTTPRequest("GET", "/auth-provider/org/"+org.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetAuthProviderPublicResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 2 {
		t.Fatalf("Expected array with 2 elements")
	}
	CheckTestString(t, id1, resBody[0].ID)
	CheckTestString(t, "Test", resBody[0].Name)
	CheckTestString(t, id2, resBody[1].ID)
	CheckTestString(t, "Test2", resBody[1].Name)
}

func TestAuthProviderUpdateDuplicateName(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	userAdmin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(userAdmin.ID)

	// Create first provider
	payload := `{"name": "Provider A", "providerType": 1, "clientId": "test1", "clientSecret": "test2", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req := NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	idA := res.Header().Get("X-Object-Id")

	// Create second provider
	payload = `{"name": "Provider B", "providerType": 1, "clientId": "test2", "clientSecret": "test3", "authUrl": "https://test.com/4", "tokenUrl": "https://test.com/5", "authStyle": 0, "scopes": "https://test.com/6", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req = NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Try to rename Provider A to "Provider B" (already taken) - must fail with conflict
	payload = `{"name": "Provider B", "providerType": 1, "clientId": "test1", "clientSecret": "test2", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req = NewHTTPRequest("PUT", "/auth-provider/"+idA, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)

	// Rename Provider A to a unique name - must succeed
	payload = `{"name": "Provider C", "providerType": 1, "clientId": "test1", "clientSecret": "test2", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req = NewHTTPRequest("PUT", "/auth-provider/"+idA, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestAuthProvidersUpdateKeepsExistingClientSecret(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	userAdmin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(userAdmin.ID)

	// Create with secret
	payload := `{"name": "Test", "providerType": 1, "clientId": "test1", "clientSecret": "original-secret", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req := NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Update without clientSecret field
	payload = `{"name": "Test_2", "providerType": 1, "clientId": "test1", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req = NewHTTPRequest("PUT", "/auth-provider/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify secret is preserved via repository
	e, err := GetAuthProviderRepository().GetOne(id)
	if err != nil {
		t.Fatalf("Expected auth provider to exist")
	}

	DecryptedClientSecret, _ := DecryptString(e.ClientSecret)
	CheckTestString(t, "original-secret", DecryptedClientSecret)
	CheckTestString(t, "Test_2", e.Name)
}

func TestAuthProvidersUpdateChangesClientSecret(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	userAdmin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(userAdmin.ID)

	// Create with secret
	payload := `{"name": "Test", "providerType": 1, "clientId": "test1", "clientSecret": "original-secret", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req := NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Update with new clientSecret
	payload = `{"name": "Test", "providerType": 1, "clientId": "test1", "clientSecret": "new-secret", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req = NewHTTPRequest("PUT", "/auth-provider/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify secret was changed via repository
	e, err := GetAuthProviderRepository().GetOne(id)
	if err != nil {
		t.Fatalf("Expected auth provider to exist")
	}
	ClientSecretDecrypted, _ := DecryptString(e.ClientSecret)
	CheckTestString(t, "new-secret", ClientSecretDecrypted)
}

func TestAuthProviderDeletionProtection(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Create auth provider
	payload := `{"name": "Test", "providerType": 1, "clientId": "test1", "clientSecret": "test2", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req := NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	providerID := res.Header().Get("X-Object-Id")

	// Create user bound to this provider
	user := CreateTestUserInOrg(org)
	user.AuthProviderID = NullUUID(providerID)
	GetUserRepository().Update(user)

	// Try to delete provider - should fail
	req = NewHTTPRequest("DELETE", "/auth-provider/"+providerID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeAuthProviderHasUsers), res.Header().Get("X-Error-Code"))

	// Unbind user from provider
	user.AuthProviderID = NullUUID("")
	GetUserRepository().Update(user)

	// Try to delete provider again - should succeed
	req = NewHTTPRequest("DELETE", "/auth-provider/"+providerID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestAuthProvidersUpdateTokenURLOriginRequiresClientSecret(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	userAdmin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(userAdmin.ID)

	payload := `{"name": "Test", "providerType": 1, "clientId": "test1", "clientSecret": "original-secret", "authUrl": "https://test.com/1", "tokenUrl": "https://test.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req := NewHTTPRequest("POST", "/auth-provider/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	// Moving the token endpoint to another host without a new secret is refused.
	payload = `{"name": "Test", "providerType": 1, "clientId": "test1", "authUrl": "https://test.com/1", "tokenUrl": "https://other.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req = NewHTTPRequest("PUT", "/auth-provider/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	e, _ := GetAuthProviderRepository().GetOne(id)
	CheckTestString(t, "https://test.com/2", e.TokenURL)

	// With a new secret it is accepted.
	payload = `{"name": "Test", "providerType": 1, "clientId": "test1", "clientSecret": "new-secret", "authUrl": "https://test.com/1", "tokenUrl": "https://other.com/2", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req = NewHTTPRequest("PUT", "/auth-provider/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	e, _ = GetAuthProviderRepository().GetOne(id)
	CheckTestString(t, "https://other.com/2", e.TokenURL)
	secret, _ := DecryptString(e.ClientSecret)
	CheckTestString(t, "new-secret", secret)

	// A path change on the same origin keeps the stored secret.
	payload = `{"name": "Test", "providerType": 1, "clientId": "test1", "authUrl": "https://test.com/1", "tokenUrl": "https://other.com/v2/token", "authStyle": 0, "scopes": "https://test.com/3", "userInfoUrl": "https://test.com/userinfo", "userInfoEmailField": "email"}`
	req = NewHTTPRequest("PUT", "/auth-provider/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	e, _ = GetAuthProviderRepository().GetOne(id)
	secret, _ = DecryptString(e.ClientSecret)
	CheckTestString(t, "new-secret", secret)
}
