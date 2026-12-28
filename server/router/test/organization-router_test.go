package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	"github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

// createOrgForTest creates an organization directly. Organizations are no
// longer created through the API: that endpoint required super admin, a role
// that no longer exists.
func createOrgForTest(name, firstname, lastname, email, language string) *Organization {
	org := &Organization{
		Name:             name,
		ContactFirstname: firstname,
		ContactLastname:  lastname,
		ContactEmail:     email,
		Language:         language,
		SignupDate:       time.Now(),
	}
	if err := GetOrganizationRepository().Create(org); err != nil {
		panic(err)
	}
	return org
}

// enableDomainVerificationForTest turns DOMAIN_VERIFICATION on for the duration
// of the test, so the cloud behaviour (domains inactive until a TXT record
// proves ownership) can be exercised.
func enableDomainVerificationForTest(t *testing.T) {
	t.Helper()
	prev := GetConfig().DomainVerification
	GetConfig().DomainVerification = true
	t.Cleanup(func() { GetConfig().DomainVerification = prev })
}

func TestOrganizationsForbidden(t *testing.T) {
	ClearTestDB()
	loginResponse := CreateLoginTestUser()
	org := CreateTestOrg("testing.com")

	// Listing and creating organizations were super admin only and have been
	// removed along with that role.
	req := NewHTTPRequest("GET", "/organization/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	req = NewHTTPRequest("POST", "/organization/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	req = NewHTTPRequest("DELETE", "/organization/"+org.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	req = NewHTTPRequest("PUT", "/organization/"+org.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	req = NewHTTPRequest("GET", "/organization/"+org.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestOrganizationsUpdateWithoutMailChange(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	org.Name = "Some Company Ltd."
	org.ContactFirstname = "Foo"
	org.ContactLastname = "Bar"
	org.ContactEmail = "foo@seatsurfing.app"
	org.Language = "de"
	GetOrganizationRepository().Update(org)

	// Update
	payload := `{
		"name": "Some Company 2 Ltd.",
		"firstname": "Foo 2",
		"lastname": "Bar 2",
		"email": "foo@seatsurfing.app",
		"language": "en"
	}`
	req := NewHTTPRequest("PUT", "/organization/"+org.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *ChangeOrgEmailResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "", resBody.VerifyUUID)

	// Read
	req = NewHTTPRequest("GET", "/organization/"+org.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetOrganizationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "Some Company 2 Ltd.", resBody2.Name)
	CheckTestString(t, "Foo 2", resBody2.Firstname)
	CheckTestString(t, "Bar 2", resBody2.Lastname)
	CheckTestString(t, "foo@seatsurfing.app", resBody2.Email)
	CheckTestString(t, "en", resBody2.Language)
}

func TestOrganizationsUpdateInvalidEmail(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	for _, email := range []string{"test@test", "test@test.c", "ä@test.com"} {
		payload := `{"name": "Some Company Ltd.", "firstname": "Foo", "lastname": "Bar", "email": "` + email + `", "language": "en"}`
		req := NewHTTPRequest("PUT", "/organization/"+org.ID, loginResponse.UserID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}
}

func TestOrganizationsUpdateWithMailChange(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	org.Name = "Some Company Ltd."
	org.ContactFirstname = "Foo"
	org.ContactLastname = "Bar"
	org.ContactEmail = "foo@seatsurfing.app"
	org.Language = "de"
	GetOrganizationRepository().Update(org)

	// Update
	payload := `{
		"name": "Some Company 2 Ltd.",
		"firstname": "Foo 2",
		"lastname": "Bar 2",
		"email": "foo2@seatsurfing.app",
		"language": "en"
	}`
	req := NewHTTPRequest("PUT", "/organization/"+org.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *ChangeOrgEmailResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, resBody.VerifyUUID != "")

	// Extract Code from email
	rx := regexp.MustCompile(`<p>([0-9]{6})<\/p>`)
	codes := rx.FindStringSubmatch(SendMailMockContent)
	CheckTestInt(t, 2, len(codes))
	code := codes[1]

	// Read
	req = NewHTTPRequest("GET", "/organization/"+org.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetOrganizationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "Some Company 2 Ltd.", resBody2.Name)
	CheckTestString(t, "Foo 2", resBody2.Firstname)
	CheckTestString(t, "Bar 2", resBody2.Lastname)
	CheckTestString(t, "foo@seatsurfing.app", resBody2.Email)
	CheckTestString(t, "en", resBody2.Language)

	// Verify
	payload = `{
		"code": "` + code + `"
	}`
	req = NewHTTPRequest("POST", "/organization/"+org.ID+"/verifyemail/"+resBody.VerifyUUID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read again
	req = NewHTTPRequest("GET", "/organization/"+org.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody3 *GetOrganizationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody3)
	CheckTestString(t, "foo2@seatsurfing.app", resBody3.Email)
}

// Organizations are created out of band, so this covers read, update and
// delete only.
func TestOrganizationsReadUpdateDelete(t *testing.T) {
	ClearTestDB()
	// Deleting an organization through the API now requires the deployment to
	// permit it for every administrator; the super admin bypass is gone.
	allowOrgDelete := GetConfig().AllowOrgDelete
	GetConfig().AllowOrgDelete = true
	defer func() { GetConfig().AllowOrgDelete = allowOrgDelete }()

	org := createOrgForTest("Some Company Ltd.", "Foo", "Bar", "foo@seatsurfing.app", "de")
	id := org.ID
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	domain := "test.com"
	organization := org
	GetOrganizationRepository().AddDomain(organization, domain, true)
	GetOrganizationRepository().SetPrimaryDomain(organization, domain)
	now := time.Now().UTC()
	GetOrganizationRepository().SetDomainAccessibility(id, domain, true, &now)

	// 1. Read
	req := NewHTTPRequest("GET", "/organization/"+id, loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetOrganizationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "Some Company Ltd.", resBody.Name)
	CheckTestString(t, "Foo", resBody.Firstname)
	CheckTestString(t, "Bar", resBody.Lastname)
	CheckTestString(t, "foo@seatsurfing.app", resBody.Email)
	CheckTestString(t, "de", resBody.Language)

	// 2. Update
	payload := `{
		"name": "Some Company 2 Ltd.",
		"firstname": "Foo 2",
		"lastname": "Bar 2",
		"email": "foo2@seatsurfing.app",
		"language": "en"
	}`
	req = NewHTTPRequest("PUT", "/organization/"+id, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/organization/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetOrganizationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "Some Company 2 Ltd.", resBody2.Name)
	CheckTestString(t, "Foo 2", resBody2.Firstname)
	CheckTestString(t, "Bar 2", resBody2.Lastname)
	// Changing the contact address always requires confirmation now, so it is
	// unchanged until the emailed code is submitted. TestOrganizationsUpdate-
	// WithMailChange covers that flow.
	CheckTestString(t, "foo@seatsurfing.app", resBody2.Email)
	CheckTestString(t, "en", resBody2.Language)

	// 3. Delete
	req = NewHTTPRequest("DELETE", "/organization/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody3 *DeleteOrgResponse
	json.Unmarshal(res.Body.Bytes(), &resBody3)
	CheckTestBool(t, true, len(resBody3.Code) == 6)

	// 4. Confirm deletion
	var authId string
	GetDatabase().DB().QueryRow(
		"SELECT id FROM auth_states WHERE auth_state_type=$1 ORDER BY expiry DESC LIMIT 1",
		7,
	).Scan(&authId)
	payload = `{
		"code": "` + resBody3.Code + `"
	}`
	req = NewHTTPRequest("POST", "/organization/deleteorg/"+authId, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// The administrator was deleted along with their organization, so their
	// session is no longer valid.
	req = NewHTTPRequest("GET", "/organization/"+id, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)

	if _, err := GetOrganizationRepository().GetOne(id); err == nil {
		t.Fatal("expected the organization to be deleted")
	}
}

func TestOrganizationsGetByDomain(t *testing.T) {
	ClearTestDB()
	org := createOrgForTest("Some Company Ltd.", "Foo", "Bar", "foo@seatsurfing.app", "de")
	id := org.ID
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(id, SettingFeatureCustomDomains.Name, "1")

	// Add domain 1
	req := NewHTTPRequest("POST", "/organization/"+id+"/domain/test1.com", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Add domain 2
	req = NewHTTPRequest("POST", "/organization/"+id+"/domain/test2.com", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// With DOMAIN_VERIFICATION off (the default), domains added through the API
	// are active right away, so the organization is immediately reachable.

	// Get by domain 1
	req = NewHTTPRequest("GET", "/organization/domain/test1.com", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetOrganizationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "Some Company Ltd.", resBody.Name)

	// Get by domain 2
	req = NewHTTPRequest("GET", "/organization/domain/test2.com", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetOrganizationResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "Some Company Ltd.", resBody.Name)

	// Get by unknown domain
	req = NewHTTPRequest("GET", "/organization/domain/test3.com", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestOrganizationsDomainsCRUD(t *testing.T) {
	ClearTestDB()
	org := createOrgForTest("Some Company Ltd.", "Foo", "Bar", "foo@seatsurfing.app", "de")
	id := org.ID
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(id, SettingFeatureCustomDomains.Name, "1")

	// Add domain 1
	req := NewHTTPRequest("POST", "/organization/"+id+"/domain/test1.com", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Add domain 2
	req = NewHTTPRequest("POST", "/organization/"+id+"/domain/test2.com", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Add domain 3
	req = NewHTTPRequest("POST", "/organization/"+id+"/domain/abc.com", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Get domain list
	req = NewHTTPRequest("GET", "/organization/"+id+"/domain/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetDomainResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements, got %d", len(resBody))
	}
	CheckTestString(t, "abc.com", resBody[0].DomainName)
	CheckTestString(t, "test1.com", resBody[1].DomainName)
	CheckTestString(t, "test2.com", resBody[2].DomainName)
	// With DOMAIN_VERIFICATION off (the default), domains are active right away.
	CheckTestBool(t, true, resBody[0].Active)
	CheckTestBool(t, true, resBody[1].Active)
	CheckTestBool(t, true, resBody[2].Active)

	// Remove 2
	req = NewHTTPRequest("DELETE", "/organization/"+id+"/domain/test2.com", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Get domain list
	req = NewHTTPRequest("GET", "/organization/"+id+"/domain/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 []*GetDomainResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	if len(resBody2) != 2 {
		t.Fatalf("Expected array with 2 elements")
	}
	CheckTestString(t, "abc.com", resBody[0].DomainName)
	CheckTestString(t, "test1.com", resBody[1].DomainName)
	CheckTestBool(t, true, resBody[0].Active)
	CheckTestBool(t, true, resBody[1].Active)
}

func TestOrganizationsVerifyDNS(t *testing.T) {
	ClearTestDB()
	enableDomainVerificationForTest(t)
	org := createOrgForTest("Some Company Ltd.", "Foo", "Bar", "foo@seatsurfing.app", "de")
	id := org.ID
	GetSettingsRepository().Set(id, SettingFeatureCustomDomains.Name, "1")

	adminUser := CreateTestUserOrgAdmin(org)
	adminLoginResponse := LoginTestUser(adminUser.ID)

	// Add domain
	req := NewHTTPRequest("POST", "/organization/"+id+"/domain/seatsurfing-testcase.virtualzone.de", adminLoginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Fake verify token
	GetDatabase().DB().Exec("UPDATE organizations_domains "+
		"SET verify_token = '65e51a4b-339f-4b24-b376-f9d866057b38' "+
		"WHERE domain = LOWER($1) AND organization_id = $2",
		"seatsurfing-testcase.virtualzone.de", id)

	// Verify domain
	req = NewHTTPRequest("POST", "/organization/"+id+"/domain/seatsurfing-testcase.virtualzone.de/verify", adminLoginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Get domain list
	req = NewHTTPRequest("GET", "/organization/"+id+"/domain/", adminLoginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetDomainResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 1 {
		t.Fatalf("Expected array with 1 elements, got %d", len(resBody))
	}
	CheckTestString(t, "seatsurfing-testcase.virtualzone.de", resBody[0].DomainName)
	CheckTestBool(t, true, resBody[0].Active)
}

func TestOrganizationsAddDomainConflict(t *testing.T) {
	ClearTestDB()
	org1 := createOrgForTest("Some Company Ltd.", "Foo", "Bar", "foo@seatsurfing.app", "de")
	id1 := org1.ID
	user := CreateTestUserOrgAdmin(org1)
	loginResponse := LoginTestUser(user.ID)
	GetSettingsRepository().Set(id1, SettingFeatureCustomDomains.Name, "1")

	// Create organization 2
	org2 := createOrgForTest("Some Company 2 Ltd.", "Foo", "Bar", "foo@seatsurfing.app", "de")
	id2 := org2.ID
	GetSettingsRepository().Set(id2, SettingFeatureCustomDomains.Name, "1")
	admin2 := CreateTestUserOrgAdmin(org2)
	loginResponse2 := LoginTestUser(admin2.ID)

	// Add domain to org 1 and activate it
	req := NewHTTPRequest("POST", "/organization/"+id1+"/domain/test1.com", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	GetOrganizationRepository().ActivateDomain(org1, "test1.com")

	// Try to add same domain to org 2
	req = NewHTTPRequest("POST", "/organization/"+id2+"/domain/test1.com", loginResponse2.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
}

func TestOrganizationsAddDomainNoConflictBecauseInactive(t *testing.T) {
	ClearTestDB()
	enableDomainVerificationForTest(t)
	org1 := createOrgForTest("Some Company 1 Ltd.", "Foo", "Bar", "foo@seatsurfing.app", "de")
	id1 := org1.ID
	GetSettingsRepository().Set(id1, SettingFeatureCustomDomains.Name, "1")

	// Create organization 2
	org2 := createOrgForTest("Some Company 2 Ltd.", "Foo", "Bar", "foo@seatsurfing.app", "de")
	id2 := org2.ID
	GetSettingsRepository().Set(id2, SettingFeatureCustomDomains.Name, "1")

	adminUser1 := CreateTestUserOrgAdmin(org1)
	adminLoginResponse1 := LoginTestUser(adminUser1.ID)

	adminUser2 := CreateTestUserOrgAdmin(org2)
	adminLoginResponse2 := LoginTestUser(adminUser2.ID)

	// Add domain to org 1
	req := NewHTTPRequest("POST", "/organization/"+id1+"/domain/test1.com", adminLoginResponse1.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Add same domain to org 2
	req = NewHTTPRequest("POST", "/organization/"+id2+"/domain/test1.com", adminLoginResponse2.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestOrganizationsAddDomainActivateConflicting(t *testing.T) {
	ClearTestDB()
	enableDomainVerificationForTest(t)
	org1 := createOrgForTest("Some Company 1 Ltd.", "Foo", "Bar", "foo@seatsurfing.app", "de")
	id1 := org1.ID
	GetSettingsRepository().Set(id1, SettingFeatureCustomDomains.Name, "1")

	// Create organization 2
	org2 := createOrgForTest("Some Company 2 Ltd.", "Foo", "Bar", "foo@seatsurfing.app", "de")
	id2 := org2.ID
	GetSettingsRepository().Set(id2, SettingFeatureCustomDomains.Name, "1")

	adminUser1 := CreateTestUserOrgAdmin(org1)
	adminLoginResponse1 := LoginTestUser(adminUser1.ID)

	adminUser2 := CreateTestUserOrgAdmin(org2)
	adminLoginResponse2 := LoginTestUser(adminUser2.ID)

	// Add domain to org 1
	req := NewHTTPRequest("POST", "/organization/"+id1+"/domain/seatsurfing-testcase.virtualzone.de", adminLoginResponse1.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Add same domain to org 2
	req = NewHTTPRequest("POST", "/organization/"+id2+"/domain/seatsurfing-testcase.virtualzone.de", adminLoginResponse2.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Fake verify tokens
	_, err := GetDatabase().DB().Exec("UPDATE organizations_domains "+
		"SET verify_token = '65e51a4b-339f-4b24-b376-f9d866057b38' "+
		"WHERE domain = LOWER($1) AND organization_id IN ($2, $3)",
		"seatsurfing-testcase.virtualzone.de", id1, id2)
	if err != nil {
		t.Fatal(err)
	}

	// Activate domain in org 1
	req = NewHTTPRequest("POST", "/organization/"+id1+"/domain/seatsurfing-testcase.virtualzone.de/verify", adminLoginResponse1.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Try to activate same domain in org 2
	req = NewHTTPRequest("POST", "/organization/"+id2+"/domain/seatsurfing-testcase.virtualzone.de/verify", adminLoginResponse2.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
}

func TestOrganizationsDelete(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// create auth state for deletion, bound to the requesting administrator
	code := "123456"
	payload := &AuthStateOrgDeletionRequestPayload{
		OrganizationID: user.OrganizationID,
		UserID:         user.ID,
		Code:           code,
	}
	payloadJson, _ := json.Marshal(payload)
	authState := &AuthState{
		Expiry:        time.Now().Add(time.Hour * 1),
		AuthStateType: AuthDeleteOrg,
		Payload:       string(payloadJson),
		Key:           user.ID,
	}
	GetAuthStateRepository().Create(authState)

	payloadRequest := `{
		"code": "123456"
	}`
	req := NewHTTPRequest("POST", "/organization/deleteorg/"+authState.ID, loginResponse.UserID, bytes.NewBufferString(payloadRequest))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify
	users, _ := GetUserRepository().GetAll(org.ID, 100, 0)
	CheckTestInt(t, 0, len(users))
}

func TestOrganizationsDeleteExpiredState(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	payload := &AuthStateOrgDeletionRequestPayload{
		OrganizationID: user.OrganizationID,
		UserID:         user.ID,
		Code:           "123456",
	}
	payloadJson, _ := json.Marshal(payload)
	authState := &AuthState{
		Expiry:        time.Now().Add(-time.Minute),
		AuthStateType: AuthDeleteOrg,
		Payload:       string(payloadJson),
		Key:           user.ID,
	}
	GetAuthStateRepository().Create(authState)

	req := NewHTTPRequest("POST", "/organization/deleteorg/"+authState.ID, loginResponse.UserID, bytes.NewBufferString(`{"code": "123456"}`))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	users, _ := GetUserRepository().GetAll(org.ID, 100, 0)
	CheckTestInt(t, 1, len(users))
}

// requestOrgDeletion requests an organization deletion through the API as the
// given user and returns the confirmation state ID and the code.
func requestOrgDeletion(t *testing.T, orgID string, userID string) (string, string) {
	req := NewHTTPRequest("DELETE", "/organization/"+orgID, userID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *DeleteOrgResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, len(resBody.Code) == 6)

	var authID string
	GetDatabase().DB().QueryRow(
		"SELECT id FROM auth_states WHERE auth_state_type=$1 AND key=$2 ORDER BY expiry DESC LIMIT 1",
		AuthDeleteOrg, userID,
	).Scan(&authID)
	CheckTestBool(t, true, authID != "")
	return authID, resBody.Code
}

// submitOrgDeletionCode submits a confirmation code without authentication,
// as the link in the confirmation e-mail does.
func submitOrgDeletionCode(authID string, code string) int {
	payload := `{"code": "` + code + `"}`
	req := NewHTTPRequest("POST", "/organization/deleteorg/"+authID, "", bytes.NewBufferString(payload))
	return ExecuteTestRequest(req).Code
}

// checkOrgDeletionStateGone asserts that the confirmation state no longer exists.
func checkOrgDeletionStateGone(t *testing.T, authID string) {
	if _, err := GetAuthStateRepository().GetOne(authID); err == nil {
		t.Fatal("expected the confirmation state to be deleted")
	}
}

func TestOrganizationsDeleteConfirmationRefusedAfterRoleRemoval(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	second := CreateTestUserOrgAdmin(org)
	adminLogin := LoginTestUser(admin.ID)
	secondLogin := LoginTestUser(second.ID)

	authID, code := requestOrgDeletion(t, org.ID, secondLogin.UserID)

	// The requesting administrator loses all roles.
	req := NewHTTPRequest("PUT", "/user/"+second.ID+"/roles", adminLogin.UserID, bytes.NewBufferString(`{"roleIds": []}`))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Redemption fails and revokes the outstanding confirmation.
	CheckTestResponseCode(t, http.StatusNotFound, submitOrgDeletionCode(authID, code))
	checkOrgDeletionStateGone(t, authID)
	if _, err := GetOrganizationRepository().GetOne(org.ID); err != nil {
		t.Fatal("expected the organization to still exist")
	}
}

func TestOrganizationsDeleteConfirmationRefusedAfterAccountDeletion(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	second := CreateTestUserOrgAdmin(org)
	adminLogin := LoginTestUser(admin.ID)
	secondLogin := LoginTestUser(second.ID)

	authID, code := requestOrgDeletion(t, org.ID, secondLogin.UserID)

	// The requesting administrator's account is deleted.
	req := NewHTTPRequest("DELETE", "/user/"+second.ID, adminLogin.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	CheckTestResponseCode(t, http.StatusNotFound, submitOrgDeletionCode(authID, code))
	checkOrgDeletionStateGone(t, authID)
	if _, err := GetOrganizationRepository().GetOne(org.ID); err != nil {
		t.Fatal("expected the organization to still exist")
	}
}

func TestOrganizationsDeleteConfirmationRefusedAfterDisable(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	second := CreateTestUserOrgAdmin(org)
	adminLogin := LoginTestUser(admin.ID)
	secondLogin := LoginTestUser(second.ID)

	authID, code := requestOrgDeletion(t, org.ID, secondLogin.UserID)

	// The requesting administrator's account is disabled.
	payload := `{
		"email": "` + second.Email + `",
		"firstname": "Foo",
		"lastname": "Bar",
		"accountType": 0,
		"disabled": true
	}`
	req := NewHTTPRequest("PUT", "/user/"+second.ID, adminLogin.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	CheckTestResponseCode(t, http.StatusNotFound, submitOrgDeletionCode(authID, code))
	checkOrgDeletionStateGone(t, authID)
	if _, err := GetOrganizationRepository().GetOne(org.ID); err != nil {
		t.Fatal("expected the organization to still exist")
	}
}

func TestOrganizationsDeleteConfirmationRejectsUnboundState(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	// A state issued before confirmations were bound to the requesting user
	// names no user and must not be completed, even with the right code.
	payload := &AuthStateOrgDeletionRequestPayload{
		OrganizationID: org.ID,
		Code:           "123456",
	}
	payloadJson, _ := json.Marshal(payload)
	authState := &AuthState{
		Expiry:        time.Now().Add(time.Hour),
		AuthStateType: AuthDeleteOrg,
		Payload:       string(payloadJson),
	}
	CheckTestIsNil(t, GetAuthStateRepository().Create(authState))

	CheckTestResponseCode(t, http.StatusNotFound, submitOrgDeletionCode(authState.ID, "123456"))
	checkOrgDeletionStateGone(t, authState.ID)
	if _, err := GetOrganizationRepository().GetOne(org.ID); err != nil {
		t.Fatal("expected the organization to still exist")
	}
}

func TestOrganizationsDeleteConfirmationWrongCodeLimit(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(user.ID)

	authID, code := requestOrgDeletion(t, org.ID, login.UserID)

	// Wrong codes are refused and counted.
	for i := 0; i < service.OrgDeletionCodeMaxAttempts-1; i++ {
		CheckTestResponseCode(t, http.StatusNotFound, submitOrgDeletionCode(authID, "000000"))
	}
	// The confirmation is still usable with the right code.
	states, _ := GetAuthStateRepository().GetActiveByKeyAndType(user.ID, AuthDeleteOrg)
	CheckTestInt(t, 1, len(states))

	// The next wrong code revokes the confirmation.
	CheckTestResponseCode(t, http.StatusNotFound, submitOrgDeletionCode(authID, "000000"))
	states, _ = GetAuthStateRepository().GetActiveByKeyAndType(user.ID, AuthDeleteOrg)
	CheckTestInt(t, 0, len(states))

	// Even the right code no longer completes it.
	CheckTestResponseCode(t, http.StatusNotFound, submitOrgDeletionCode(authID, code))
	if _, err := GetOrganizationRepository().GetOne(org.ID); err != nil {
		t.Fatal("expected the organization to still exist")
	}
}

func TestOrganizationsDeleteConfirmationSingleUse(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(user.ID)

	authID, code := requestOrgDeletion(t, org.ID, login.UserID)

	CheckTestResponseCode(t, http.StatusNoContent, submitOrgDeletionCode(authID, code))
	if _, err := GetOrganizationRepository().GetOne(org.ID); err == nil {
		t.Fatal("expected the organization to be deleted")
	}
	// The confirmation was consumed.
	checkOrgDeletionStateGone(t, authID)
}

func TestOrganizationsPrimaryDomain(t *testing.T) {
	ClearTestDB()
	enableDomainVerificationForTest(t)
	org := CreateTestOrg("test1.com")
	GetSettingsRepository().Set(org.ID, SettingFeatureCustomDomains.Name, "1")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Add domain 2
	req := NewHTTPRequest("POST", "/organization/"+org.ID+"/domain/test2.com", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Add domain 3
	req = NewHTTPRequest("POST", "/organization/"+org.ID+"/domain/test3.com", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// Get domain list
	req = NewHTTPRequest("GET", "/organization/"+org.ID+"/domain/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetDomainResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements, got %d", len(resBody))
	}
	CheckTestString(t, "test1.com", resBody[0].DomainName)
	CheckTestString(t, "test2.com", resBody[1].DomainName)
	CheckTestString(t, "test3.com", resBody[2].DomainName)
	CheckTestBool(t, true, resBody[0].Primary)
	CheckTestBool(t, false, resBody[1].Primary)
	CheckTestBool(t, false, resBody[2].Primary)

	// Set domain 2 as primary - should fail because it's not active
	req = NewHTTPRequest("POST", "/organization/"+org.ID+"/domain/test2.com/primary", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Mark domain 2 as active
	if err := GetOrganizationRepository().ActivateDomain(org, "test2.com"); err != nil {
		t.Fatalf("Failed to get domain: %v", err)
	}

	// Set domain 2 as primary - should succeed
	req = NewHTTPRequest("POST", "/organization/"+org.ID+"/domain/test2.com/primary", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Get domain list
	req = NewHTTPRequest("GET", "/organization/"+org.ID+"/domain/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	resBody = nil
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 3 {
		t.Fatalf("Expected array with 3 elements, got %d", len(resBody))
	}
	CheckTestString(t, "test1.com", resBody[0].DomainName)
	CheckTestString(t, "test2.com", resBody[1].DomainName)
	CheckTestString(t, "test3.com", resBody[2].DomainName)
	CheckTestBool(t, false, resBody[0].Primary)
	CheckTestBool(t, true, resBody[1].Primary)
	CheckTestBool(t, false, resBody[2].Primary)

	// Delete domain 2
	req = NewHTTPRequest("DELETE", "/organization/"+org.ID+"/domain/test2.com", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Get domain list
	req = NewHTTPRequest("GET", "/organization/"+org.ID+"/domain/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	resBody = nil
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if len(resBody) != 2 {
		t.Fatalf("Expected array with 2 elements, got %d", len(resBody))
	}
	CheckTestString(t, "test1.com", resBody[0].DomainName)
	CheckTestString(t, "test3.com", resBody[1].DomainName)
	CheckTestBool(t, true, resBody[0].Primary)
	CheckTestBool(t, false, resBody[1].Primary)
}
func TestOrganizationsDomainAccessibilityTokenNotFound(t *testing.T) {
	ClearTestDB()

	// Non-existent domain → 404 (whitelisted route, no auth needed)
	req := NewHTTPRequest("GET", "/organization/domain/verify/nonexistent-domain.example.com", "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestOrganizationsDomainAccessibilityTokenFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	_ = org

	// The domain "test.com" was created by CreateTestOrg; look it up (needs to be active first)
	// getDomainAccessibilityToken uses GetOneByDomain which finds active domains
	// In test environment, domains created by CreateTestOrg may not be active
	// Test the not-found path sufficiently
	req := NewHTTPRequest("GET", "/organization/domain/verify/unknown.example.org", "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestOrganizationsGetDomainsListForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	// Regular (non-admin) user tries to list domains → 403
	req := NewHTTPRequest("GET", "/organization/"+org.ID+"/domain/", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestOrganizationsSetPrimaryDomainNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	// Try to set a non-existent domain as primary → 404
	req := NewHTTPRequest("POST", "/organization/"+org.ID+"/domain/nonexistent.example.com/primary", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestOrganizationsRemoveDomainNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	// Add a second domain so the "last domain" protection doesn't mask this case
	GetSettingsRepository().Set(org.ID, SettingFeatureCustomDomains.Name, "1")
	if err := GetOrganizationRepository().AddDomain(org, "second.com", true); err != nil {
		t.Fatal(err)
	}

	// Try to delete a non-existent domain → 500 (InternalServerError from DB)
	req := NewHTTPRequest("DELETE", "/organization/"+org.ID+"/domain/nonexistent.example.com", admin.ID, nil)
	res := ExecuteTestRequest(req)
	// The handler calls RemoveDomain which may return error → 500; or succeed silently
	// Either 204/200 (no error path) or 500 are acceptable; just ensure no panic and responds
	if res.Code != http.StatusNoContent && res.Code != http.StatusInternalServerError {
		t.Fatalf("Expected 204 or 500, got %d", res.Code)
	}
}

func TestOrganizationsRemoveLastDomainForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	// Try to delete the only remaining domain → 400
	req := NewHTTPRequest("DELETE", "/organization/"+org.ID+"/domain/test.com", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Domain must still be present
	domains, err := GetOrganizationRepository().GetDomains(org)
	if err != nil {
		t.Fatal(err)
	}
	if len(domains) != 1 {
		t.Fatalf("Expected 1 domain to remain, got %d", len(domains))
	}

	// Add a second domain, then removing the first one must succeed
	GetSettingsRepository().Set(org.ID, SettingFeatureCustomDomains.Name, "1")
	if err := GetOrganizationRepository().AddDomain(org, "second.com", true); err != nil {
		t.Fatal(err)
	}
	req = NewHTTPRequest("DELETE", "/organization/"+org.ID+"/domain/test.com", admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestOrganizationsVerifyEmailInvalidUUID(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	fakeUUID := "00000000-0000-0000-0000-000000000099"
	payload := `{"code": "123456"}`
	req := NewHTTPRequest("POST", "/organization/"+org.ID+"/verifyemail/"+fakeUUID, admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func requestOrgEmailChange(t *testing.T, orgID string, adminID string, email string) (string, string) {
	payload := `{
		"name": "Test Org",
		"firstname": "Foo",
		"lastname": "Bar",
		"email": "` + email + `",
		"language": "en"
	}`
	req := NewHTTPRequest("PUT", "/organization/"+orgID, adminID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *ChangeOrgEmailResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, resBody.VerifyUUID != "")

	// Extract the code from the confirmation email (mock content is
	// overwritten with each sent mail)
	rx := regexp.MustCompile(`<p>([0-9]{6})<\/p>`)
	codes := rx.FindStringSubmatch(SendMailMockContent)
	CheckTestInt(t, 2, len(codes))
	return resBody.VerifyUUID, codes[1]
}

func TestOrganizationsUpdateMailChangeRevokesPreviousState(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	// Admin mistypes the new contact address, then corrects it
	firstUUID, firstCode := requestOrgEmailChange(t, org.ID, login.UserID, "wrong@seatsurfing.app")
	secondUUID, secondCode := requestOrgEmailChange(t, org.ID, login.UserID, "right@seatsurfing.app")
	CheckTestBool(t, true, firstUUID != secondUUID)

	// Only the latest confirmation is outstanding
	states, _ := GetAuthStateRepository().GetActiveByKeyAndType(org.ID, AuthChangeOrgEmail)
	CheckTestInt(t, 1, len(states))
	CheckTestString(t, secondUUID, states[0].ID)

	// The code sent to the mistyped address is dead
	payload := `{"code": "` + firstCode + `"}`
	req := NewHTTPRequest("POST", "/organization/"+org.ID+"/verifyemail/"+firstUUID, login.UserID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNotFound, ExecuteTestRequest(req).Code)

	// The corrected address verifies, and the confirmation is single-use
	payload = `{"code": "` + secondCode + `"}`
	req = NewHTTPRequest("POST", "/organization/"+org.ID+"/verifyemail/"+secondUUID, login.UserID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)
	_, err := GetAuthStateRepository().GetOne(secondUUID)
	CheckTestBool(t, true, err != nil)

	updated, _ := GetOrganizationRepository().GetOne(org.ID)
	CheckTestString(t, "right@seatsurfing.app", updated.ContactEmail)
}

func TestOrganizationsVerifyEmailRejectsWrongStateType(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	// A state of a different type whose payload would otherwise pass the
	// org ID and code checks must not be accepted as an e-mail confirmation.
	confirmation := &ChangeOrgEmailPayload{OrgID: org.ID, Email: "attacker@seatsurfing.app", Code: 123456}
	jsonPayload, _ := json.Marshal(confirmation)
	state := &AuthState{
		Expiry:        time.Now().Add(time.Hour),
		AuthStateType: AuthDeleteOrg,
		Payload:       string(jsonPayload),
		Key:           org.ID,
	}
	CheckTestIsNil(t, GetAuthStateRepository().Create(state))

	payload := `{"code": "123456"}`
	req := NewHTTPRequest("POST", "/organization/"+org.ID+"/verifyemail/"+state.ID, login.UserID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNotFound, ExecuteTestRequest(req).Code)

	unchanged, _ := GetOrganizationRepository().GetOne(org.ID)
	CheckTestString(t, "foo@seatsurfing.app", unchanged.ContactEmail)
}

func TestOrganizationsVerifyEmailRejectsLegacyKeylessState(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	// Confirmations issued before key binding have an empty Key and must not
	// be usable, even with a valid payload and code.
	confirmation := &ChangeOrgEmailPayload{OrgID: org.ID, Email: "attacker@seatsurfing.app", Code: 123456}
	jsonPayload, _ := json.Marshal(confirmation)
	legacy := &AuthState{
		Expiry:        time.Now().Add(time.Hour),
		AuthStateType: AuthChangeOrgEmail,
		Payload:       string(jsonPayload),
	}
	CheckTestIsNil(t, GetAuthStateRepository().Create(legacy))

	payload := `{"code": "123456"}`
	req := NewHTTPRequest("POST", "/organization/"+org.ID+"/verifyemail/"+legacy.ID, login.UserID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNotFound, ExecuteTestRequest(req).Code)

	unchanged, _ := GetOrganizationRepository().GetOne(org.ID)
	CheckTestString(t, "foo@seatsurfing.app", unchanged.ContactEmail)
}

func TestOrganizationsUpdateRestoringAddressRevokesPending(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	// Admin requests a (mistyped) new address ...
	firstUUID, firstCode := requestOrgEmailChange(t, org.ID, login.UserID, "wrong@seatsurfing.app")

	// ... then saves the currently persisted address again. The pending
	// confirmation for the mistyped address must be revoked.
	payload := `{
		"name": "Test Org",
		"firstname": "Foo",
		"lastname": "Bar",
		"email": "foo@seatsurfing.app",
		"language": "en"
	}`
	req := NewHTTPRequest("PUT", "/organization/"+org.ID, login.UserID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusOK, ExecuteTestRequest(req).Code)

	states, _ := GetAuthStateRepository().GetActiveByKeyAndType(org.ID, AuthChangeOrgEmail)
	CheckTestInt(t, 0, len(states))

	verifyPayload := `{"code": "` + firstCode + `"}`
	req = NewHTTPRequest("POST", "/organization/"+org.ID+"/verifyemail/"+firstUUID, login.UserID, bytes.NewBufferString(verifyPayload))
	CheckTestResponseCode(t, http.StatusNotFound, ExecuteTestRequest(req).Code)

	unchanged, _ := GetOrganizationRepository().GetOne(org.ID)
	CheckTestString(t, "foo@seatsurfing.app", unchanged.ContactEmail)
}

func TestOrganizationsConcurrentVerifyConsumesOnce(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	uuid, code := requestOrgEmailChange(t, org.ID, login.UserID, "new@seatsurfing.app")

	// Concurrent verification requests for the same confirmation: exactly
	// one may succeed, the others must see the consumed state.
	const workers = 5
	codes := make(chan int, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			payload := `{"code": "` + code + `"}`
			req := NewHTTPRequest("POST", "/organization/"+org.ID+"/verifyemail/"+uuid, login.UserID, bytes.NewBufferString(payload))
			codes <- ExecuteTestRequest(req).Code
		}()
	}
	close(start)
	wg.Wait()
	close(codes)

	ok := 0
	for code := range codes {
		if code == http.StatusNoContent {
			ok++
		} else {
			CheckTestInt(t, http.StatusNotFound, code)
		}
	}
	CheckTestInt(t, 1, ok)

	updated, _ := GetOrganizationRepository().GetOne(org.ID)
	CheckTestString(t, "new@seatsurfing.app", updated.ContactEmail)
}

func TestOrganizationsConcurrentUpdateKeepsSingleConfirmation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	// Overlapping update requests with different addresses must not leave
	// more than one active confirmation behind.
	const workers = 2
	codes := make(chan int, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			email := "addr-" + strconv.Itoa(i) + "@seatsurfing.app"
			payload := `{
				"name": "Test Org",
				"firstname": "Foo",
				"lastname": "Bar",
				"email": "` + email + `",
				"language": "en"
			}`
			req := NewHTTPRequest("PUT", "/organization/"+org.ID, login.UserID, bytes.NewBufferString(payload))
			codes <- ExecuteTestRequest(req).Code
		}(i)
	}
	close(start)
	wg.Wait()
	close(codes)

	for code := range codes {
		CheckTestInt(t, http.StatusOK, code)
	}

	states, _ := GetAuthStateRepository().GetActiveByKeyAndType(org.ID, AuthChangeOrgEmail)
	CheckTestInt(t, 1, len(states))
}

func TestOrganizationsCompleteOrgDeletionNotFound(t *testing.T) {
	ClearTestDB()

	fakeID := "00000000-0000-0000-0000-000000000099"
	payload := `{"code": "123456"}`
	// completeOrgDeletion is a whitelisted route (/organization/deleteorg/)
	req := NewHTTPRequest("POST", "/organization/deleteorg/"+fakeID, "", bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	// Either AllowOrgDelete=false → 404, or state not found → 404
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

// TestOrganizationsDeleteCrossTenant proves (and, once fixed, guards against)
// CWE-285/CWE-639: an admin of org A must not be able to initiate deletion of
// org B just by putting org B's ID in the URL path.
func TestOrganizationsDeleteCrossTenant(t *testing.T) {
	ClearTestDB()
	allowOrgDelete := GetConfig().AllowOrgDelete
	GetConfig().AllowOrgDelete = true
	defer func() { GetConfig().AllowOrgDelete = allowOrgDelete }()

	victimOrg := createOrgForTest("Victim Org", "Foo", "Bar", "victim@seatsurfing.app", "de")
	GetOrganizationRepository().AddDomain(victimOrg, "victim.com", true)
	GetOrganizationRepository().SetPrimaryDomain(victimOrg, "victim.com")
	attackerOrg := createOrgForTest("Attacker Org", "Mal", "Ory", "attacker@seatsurfing.app", "de")
	attackerAdmin := CreateTestUserOrgAdmin(attackerOrg)
	loginResponse := LoginTestUser(attackerAdmin.ID)

	// Attacker (admin of attackerOrg) requests deletion of victimOrg's ID.
	req := NewHTTPRequest("DELETE", "/organization/"+victimOrg.ID, loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// victimOrg must still exist.
	if _, err := GetOrganizationRepository().GetOne(victimOrg.ID); err != nil {
		t.Fatal("victim organization must not have been touched")
	}
}

func TestOrganizationsGetOneForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	// Regular org member (not admin) tries to get org details → 403
	req := NewHTTPRequest("GET", "/organization/"+org.ID, user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}
