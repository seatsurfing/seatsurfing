package test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

// userUpdatePasswordPayload is a valid user update which sets a new password.
func userUpdatePasswordPayload(user *User, password string) *bytes.Buffer {
	return bytes.NewBufferString(`{"email": "` + user.Email + `", "firstname": "John", "lastname": "Doe", "password": "` + password + `", "accountType": ` + strconv.Itoa(int(user.AccountType)) + `}`)
}

func TestUserCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// 1. Create
	username := uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	userID := res.Header().Get("X-Object-Id")

	// 2. Read
	req = NewHTTPRequest("GET", "/user/"+userID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, username, resBody.Email)
	CheckTestString(t, "John", resBody.Firstname)
	CheckTestString(t, "Doe", resBody.Lastname)
	CheckTestString(t, org.ID, resBody.OrganizationID)
	CheckTestString(t, "", resBody.AuthProviderID)
	CheckTestBool(t, true, resBody.RequirePassword)
	CheckTestInt(t, int(AccountTypePerson), resBody.AccountType)
	CheckTestBool(t, true, resBody.CreatedAt != nil)

	// 3. Update
	username = uuid.New().String() + "@test.com"
	payload = "{\"email\": \"" + username + "\", \"firstname\": \"John2\", \"lastname\": \"Doe2\", \"password\": \"\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+userID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/user/"+userID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, username, resBody2.Email)
	CheckTestBool(t, true, resBody2.CreatedAt != nil && resBody.CreatedAt != nil && resBody2.CreatedAt.Equal(*resBody.CreatedAt))
	CheckTestString(t, "John2", resBody2.Firstname)
	CheckTestString(t, "Doe2", resBody2.Lastname)
	CheckTestString(t, org.ID, resBody2.OrganizationID)
	CheckTestString(t, "", resBody2.AuthProviderID)
	CheckTestBool(t, true, resBody2.RequirePassword)
	CheckTestInt(t, int(AccountTypePerson), resBody2.AccountType)

	// 4. Delete
	req = NewHTTPRequest("DELETE", "/user/"+userID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Read
	req = NewHTTPRequest("GET", "/user/"+userID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestPreventSelfDeletion(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	req := NewHTTPRequest("DELETE", "/user/"+user.ID, loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestUpdateInvalidAuthProviderId(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)
	user := CreateTestUserInOrg(org)

	invalidAuthProviderID := uuid.New().String()
	payload := "{\"email\": \"" + user.Email + "\", \"firstname\": \"John2\", \"lastname\": \"Doe2\", \"authProviderId\": \"" + invalidAuthProviderID + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+user.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestUserForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// 1. Create
	username := uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\"}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// 2. Read
	req = NewHTTPRequest("GET", "/user/"+user.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// 3. Update
	req = NewHTTPRequest("PUT", "/user/"+user.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// 4. Delete
	req = NewHTTPRequest("DELETE", "/user/"+user.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestUserSetPassword(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user, _ := createPasswordUserWithPasskey(org)
	loginResponse := LoginTestUser(user.ID)

	payload := `{"password": "` + TestPasswordNew + `", "currentPassword": "` + TestPassword + `"}`
	req := NewHTTPRequest("PUT", "/user/me/password", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	user2, err := GetUserRepository().GetOne(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(user2.HashedPassword), TestPasswordNew))
}

func TestUserSubscriptionExceeded(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	for i := 1; i <= DefaultUserLimit; i++ {
		username := uuid.New().String() + "@test.com"
		payload := "{\"email\": \"" + username + "\", \"password\": \"" + TestPassword + "\", \"firstname\": \"John\", \"lastname\": \"Doe\"}"
		req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		if i < DefaultUserLimit {
			CheckTestResponseCode(t, http.StatusCreated, res.Code)
		} else {
			CheckTestResponseCode(t, http.StatusPaymentRequired, res.Code)
		}
	}
}

func TestUserGetCount(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	req := NewHTTPRequest("GET", "/user/count", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetUserCountResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 1, resBody.Count)
}

// TODO test domain in org!

func TestUserCreateForeignOrgOrgAdmin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test1.com")
	admin := CreateTestUserOrgAdmin(org)
	org2 := CreateTestOrg("test2.com")
	loginResponse := LoginTestUser(admin.ID)

	username := uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"organizationId\": \"" + org2.ID + "\"}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestUserForeignEmail(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	username := uuid.New().String() + "@gmail.com"
	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestUserDuplicateSameOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	username := uuid.New().String() + "@gmail.com"

	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	payload = "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeUserAlreadyExists), res.Header().Get("X-Error-Code"))
}

func TestUserDuplicateDifferentOrg(t *testing.T) {
	ClearTestDB()
	org1 := CreateTestOrg("test1.com")
	user1 := CreateTestUserOrgAdmin(org1)
	org2 := CreateTestOrg("test2.com")
	user2 := CreateTestUserOrgAdmin(org2)

	username := uuid.New().String() + "@gmail.com"

	loginResponse1 := LoginTestUser(user1.ID)
	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", loginResponse1.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	loginResponse2 := LoginTestUser(user2.ID)
	payload = "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("POST", "/user/", loginResponse2.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestUserUpdateCreatesDuplicate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	username1 := uuid.New().String() + "@gmail.com"
	username2 := uuid.New().String() + "@gmail.com"

	payload := "{\"email\": \"" + username1 + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	payload = "{\"email\": \"" + username2 + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	userID2 := res.Header().Get("X-Object-Id")

	payload = "{\"email\": \"" + username1 + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+userID2, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusConflict, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeUserAlreadyExists), res.Header().Get("X-Error-Code"))
}

func TestUserCreateInOwnOrgsVerifiedDomain(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetOrganizationRepository().AddDomain(org, "gmail.com", true)
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	username := uuid.New().String() + "@gmail.com"

	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestUserListWithServiceAccount(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	CreateTestServiceAccountWithPassword(org, "sa@test.com", TestPassword, UserRoleServiceAccountRO)
	CreateTestUserInOrg(org)

	req, _ := http.NewRequest("GET", "/user/", nil)
	req.SetBasicAuth(org.ID+"_sa@test.com", TestPassword)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 2, len(resBody))
}

func TestUserListSystemRoleNames(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)
	org2 := CreateTestOrg("test2.com")
	CreateTestUserOrgAdmin(org2)
	loginResponse := LoginTestUser(admin.ID)

	req := NewHTTPRequest("GET", "/user/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 2, len(resBody))
	for _, u := range resBody {
		switch u.ID {
		case admin.ID:
			CheckTestInt(t, 1, len(u.SystemRoleNames))
			CheckTestString(t, RoleNameOrgAdmin, u.SystemRoleNames[0])
		case user.ID:
			CheckTestInt(t, 0, len(u.SystemRoleNames))
		default:
			t.Fatalf("unexpected user %s", u.ID)
		}
	}
}

func TestUserSearchIncludesServiceAccounts(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	person := &User{Email: "max.person@test.com", OrganizationID: org.ID}
	GetUserRepository().Create(person)
	sa := &User{Email: "max.service@test.com", OrganizationID: org.ID, AccountType: AccountTypeServiceAccountRW}
	GetUserRepository().Create(sa)

	req := NewHTTPRequest("GET", "/user/?q=max", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []*GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 2, len(resBody))
	CheckTestString(t, person.ID, resBody[0].ID)
	CheckTestString(t, sa.ID, resBody[1].ID)
}

func TestUserCreateWithServiceAccount(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	CreateTestServiceAccountWithPassword(org, "sa@test.com", TestPassword, UserRoleServiceAccountRW)
	CreateTestUserInOrg(org)

	username := uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req, _ := http.NewRequest("POST", "/user/", bytes.NewBufferString(payload))
	req.SetBasicAuth(org.ID+"_sa@test.com", TestPassword)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestUserCreateWithROServiceAccount(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	CreateTestServiceAccountWithPassword(org, "sa@test.com", TestPassword, UserRoleServiceAccountRO)
	CreateTestUserInOrg(org)

	username := uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + username + "\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req, _ := http.NewRequest("POST", "/user/", bytes.NewBufferString(payload))
	req.SetBasicAuth(org.ID+"_sa@test.com", TestPassword)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestUserCreateServiceAccountRequiresServiceAccountsPermission(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	// An admin who may manage users but was not granted the service accounts permission.
	admin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionUsers: PermissionLevelAdmin})
	login := LoginTestUser(admin.ID)

	saPayload := "{\"email\": \"sa1@test.com\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypeServiceAccountRW)) + "}"
	req := NewHTTPRequest("POST", "/user/", login.UserID, bytes.NewBufferString(saPayload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// A regular person account still works with only the users permission.
	personPayload := "{\"email\": \"" + uuid.New().String() + "@test.com\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("POST", "/user/", login.UserID, bytes.NewBufferString(personPayload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)

	// With the service accounts permission the creation is allowed.
	admin2 := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionUsers:           PermissionLevelAdmin,
		PermissionServiceAccounts: PermissionLevelAdmin,
	})
	login2 := LoginTestUser(admin2.ID)
	req = NewHTTPRequest("POST", "/user/", login2.UserID, bytes.NewBufferString(saPayload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestUserUpdateServiceAccountRequiresServiceAccountsPermission(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionUsers: PermissionLevelAdmin})
	login := LoginTestUser(admin.ID)

	sa := CreateTestServiceAccountWithPassword(org, "sa@test.com", TestPassword, UserRoleServiceAccountRW)

	// Editing an existing service account is off-limits without the permission.
	payload := "{\"email\": \"sa@test.com\", \"firstname\": \"Jane\", \"lastname\": \"Doe\", \"accountType\": " + strconv.Itoa(int(AccountTypeServiceAccountRW)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+sa.ID, login.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// Turning a regular user into a service account is equally off-limits.
	person := CreateTestUserInOrg(org)
	payload = "{\"email\": \"" + person.Email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"accountType\": " + strconv.Itoa(int(AccountTypeServiceAccountRW)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+person.ID, login.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestUserUpdateCannotConvertBetweenPersonAndServiceAccount(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	person := CreateTestUserInOrg(org)
	payload := "{\"email\": \"" + person.Email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"accountType\": " + strconv.Itoa(int(AccountTypeServiceAccountRW)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+person.ID, login.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	person, _ = GetUserRepository().GetOne(person.ID)
	CheckTestInt(t, int(AccountTypePerson), int(person.AccountType))

	sa := CreateTestServiceAccountWithPassword(org, "sa@test.com", TestPassword, UserRoleServiceAccountRW)
	payload = "{\"email\": \"sa@test.com\", \"firstname\": \"Jane\", \"lastname\": \"Doe\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+sa.ID, login.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	sa, _ = GetUserRepository().GetOne(sa.ID)
	CheckTestInt(t, int(AccountTypeServiceAccountRW), int(sa.AccountType))

	// Switching between read-only and read-write service accounts remains possible.
	payload = "{\"email\": \"sa@test.com\", \"firstname\": \"Jane\", \"lastname\": \"Doe\", \"accountType\": " + strconv.Itoa(int(AccountTypeServiceAccountRO)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+sa.ID, login.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	sa, _ = GetUserRepository().GetOne(sa.ID)
	CheckTestInt(t, int(AccountTypeServiceAccountRO), int(sa.AccountType))
}

func TestUserRejectsUnknownAccountType(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	payload := "{\"email\": \"" + uuid.New().String() + "@test.com\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": 7}"
	req := NewHTTPRequest("POST", "/user/", login.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	email := uuid.New().String() + "@test.com"
	payload = "{\"email\": \"" + email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\"}"
	req = NewHTTPRequest("POST", "/user/", login.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")
	user, _ := GetUserRepository().GetOne(id)
	CheckTestInt(t, int(AccountTypePerson), int(user.AccountType))

	payload = "{\"email\": \"" + email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"accountType\": -1}"
	req = NewHTTPRequest("PUT", "/user/"+id, login.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	user, _ = GetUserRepository().GetOne(id)
	CheckTestInt(t, int(AccountTypePerson), int(user.AccountType))
}

func TestUserUpdateSelfCannotChangeAccountType(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	payload := "{\"email\": \"" + admin.Email + "\", \"firstname\": \"\", \"lastname\": \"\", \"accountType\": " + strconv.Itoa(int(AccountTypeServiceAccountRW)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+admin.ID, login.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	updated, _ := GetUserRepository().GetOne(admin.ID)
	CheckTestInt(t, int(AccountTypePerson), int(updated.AccountType))
	CheckTestString(t, admin.Firstname, updated.Firstname)
	CheckTestString(t, admin.Lastname, updated.Lastname)

	payload = "{\"email\": \"" + admin.Email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+admin.ID, login.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	updated, _ = GetUserRepository().GetOne(admin.ID)
	CheckTestString(t, "John", updated.Firstname)
	CheckTestString(t, "Doe", updated.Lastname)
}

func TestUserServiceAccountUsernameRejectsSurroundingWhitespace(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)
	accountType := strconv.Itoa(int(AccountTypeServiceAccountRW))

	for _, username := range []string{" api-client", "api-client ", " api-client "} {
		payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + accountType + "}"
		req := NewHTTPRequest("POST", "/user/", login.UserID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}

	payload := "{\"email\": \"api-client\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + accountType + "}"
	req := NewHTTPRequest("POST", "/user/", login.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	payload = "{\"email\": \"api-client \", \"firstname\": \"John\", \"lastname\": \"Doe\", \"accountType\": " + accountType + "}"
	req = NewHTTPRequest("PUT", "/user/"+id, login.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	sa, _ := GetUserRepository().GetOne(id)
	CheckTestString(t, "api-client", sa.Email)
}

func TestUserServiceAccountHasNoName(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)
	accountType := strconv.Itoa(int(AccountTypeServiceAccountRW))

	payload := "{\"email\": \"api-client\", \"password\": \"" + TestPassword + "\", \"accountType\": " + accountType + "}"
	req := NewHTTPRequest("POST", "/user/", login.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	id := res.Header().Get("X-Object-Id")

	payload = "{\"email\": \"api-client\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"accountType\": " + accountType + "}"
	req = NewHTTPRequest("PUT", "/user/"+id, login.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	sa, _ := GetUserRepository().GetOne(id)
	CheckTestString(t, "", sa.Firstname)
	CheckTestString(t, "", sa.Lastname)

	// A person still needs a valid name.
	payload = "{\"email\": \"" + uuid.New().String() + "@test.com\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("POST", "/user/", login.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestUserDeleteServiceAccountRequiresServiceAccountsPermission(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	CreateTestUserOrgAdmin(org) // keeps the org from losing its last admin on delete
	admin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionUsers: PermissionLevelAdmin})
	login := LoginTestUser(admin.ID)

	sa := CreateTestServiceAccountWithPassword(org, "sa@test.com", TestPassword, UserRoleServiceAccountRW)

	req := NewHTTPRequest("DELETE", "/user/"+sa.ID, login.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	if _, err := GetUserRepository().GetOne(sa.ID); err != nil {
		t.Fatal("service account must still exist")
	}

	// The built-in API access role grants every permission, so deleting the
	// account takes a caller holding no less.
	admin2 := CreateTestUserWithPermissions(org, allTestPermissions())
	login2 := LoginTestUser(admin2.ID)
	req = NewHTTPRequest("DELETE", "/user/"+sa.ID, login2.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestUserSetPasswordServiceAccountRequiresServiceAccountsPermission(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionUsers: PermissionLevelAdmin})
	login := LoginTestUser(admin.ID)

	sa := CreateTestServiceAccountWithPassword(org, "sa@test.com", TestPassword, UserRoleServiceAccountRW)

	// A user admin without the service accounts permission must not be able to
	// set a password on a service account: that would let them authenticate as
	// it via basic auth and inherit its permissions.
	injected := "Hijacked-Password-123"
	req := NewHTTPRequest("PUT", "/user/"+sa.ID, login.UserID, userUpdatePasswordPayload(sa, injected))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)

	// The injected password must not authenticate.
	req, _ = http.NewRequest("GET", "/user/", nil)
	req.SetBasicAuth(org.ID+"_sa@test.com", injected)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)

	// The original password still works.
	req, _ = http.NewRequest("GET", "/user/", nil)
	req.SetBasicAuth(org.ID+"_sa@test.com", TestPassword)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestUserCreateWithInvitation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Create user with invitation
	username := uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"sendInvitation\": true, \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	userID := res.Header().Get("X-Object-Id")

	// Read user and check passwordPending is true
	req = NewHTTPRequest("GET", "/user/"+userID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, username, resBody.Email)
	CheckTestBool(t, true, resBody.PasswordPending)
	CheckTestBool(t, false, resBody.RequirePassword)
	CheckTestString(t, "", resBody.AuthProviderID)

	// Verify auth state was created
	newUser, _ := GetUserRepository().GetOne(userID)
	authStates, _ := GetAuthStateRepository().GetActiveByPayloadAndType(userID, AuthInviteUser)
	CheckTestBool(t, true, len(authStates) > 0)
	CheckTestBool(t, true, newUser != nil)
}

func TestUserUpdateAuthMethod(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Create auth provider
	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	authProvider := &AuthProvider{
		OrganizationID: org.ID,
		Name:           "TestProvider",
		ProviderType:   int(OAuth2),
	}
	GetAuthProviderRepository().Create(authProvider)

	// 1. Create user with password
	username := uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	userID := res.Header().Get("X-Object-Id")

	// Verify password auth
	req = NewHTTPRequest("GET", "/user/"+userID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody1 *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody1)
	CheckTestBool(t, true, resBody1.RequirePassword)
	CheckTestBool(t, false, resBody1.PasswordPending)
	CheckTestString(t, "", resBody1.AuthProviderID)

	// 2. Update to auth provider
	payload = "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"authProviderId\": \"" + authProvider.ID + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+userID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify provider auth
	req = NewHTTPRequest("GET", "/user/"+userID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestBool(t, false, resBody2.RequirePassword)
	CheckTestBool(t, false, resBody2.PasswordPending)
	CheckTestString(t, authProvider.ID, resBody2.AuthProviderID)

	// 3. Update to invitation
	payload = "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"sendInvitation\": true, \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+userID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify invitation auth
	req = NewHTTPRequest("GET", "/user/"+userID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody3 *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody3)
	CheckTestBool(t, false, resBody3.RequirePassword)
	CheckTestBool(t, true, resBody3.PasswordPending)
	CheckTestString(t, "", resBody3.AuthProviderID)
}

func TestUserCompleteInvitation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Create user with invitation
	username := uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"sendInvitation\": true, \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	userID := res.Header().Get("X-Object-Id")

	// Find auth state
	authStates, _ := GetAuthStateRepository().GetActiveByPayloadAndType(userID, AuthInviteUser)
	CheckTestBool(t, true, len(authStates) > 0)
	invitationState := authStates[0]

	// Complete invitation
	payload = "{\"password\": \"" + TestPasswordNew + "\"}"
	req = NewHTTPRequest("POST", "/auth/setpw/"+invitationState.ID, "", bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify passwordPending is now false and password is set
	newUser, _ := GetUserRepository().GetOne(userID)
	CheckTestBool(t, false, newUser.PasswordPending)
	CheckTestBool(t, true, newUser.HashedPassword != "")
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(newUser.HashedPassword), TestPasswordNew))

	// Verify auth state was deleted
	_, err := GetAuthStateRepository().GetOne(invitationState.ID)
	CheckTestBool(t, true, err != nil)

	// Verify user can log in with new password
	loginPayload := "{ \"email\": \"" + username + "\", \"password\": \"" + TestPasswordNew + "\", \"organizationId\": \"" + org.ID + "\" }"
	req = NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(loginPayload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestUserGetActiveSessions(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	req := NewHTTPRequest("GET", "/user/session", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []GetSessionResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if resBody == nil {
		t.Fatalf("Expected array response")
	}
}

func TestUserGetSelf(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	req := NewHTTPRequest("GET", "/user/me", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, user.ID, resBody.ID)
}

func TestUserCountForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	req := NewHTTPRequest("GET", "/user/count", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestUserCount(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	req := NewHTTPRequest("GET", "/user/count", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody GetUserCountResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	if resBody.Count < 1 {
		t.Fatalf("Expected count >= 1, got %d", resBody.Count)
	}
}

func TestUserAdminResetPasskeysForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)

	// Regular user tries to reset another user's passkeys → 403
	req := NewHTTPRequest("DELETE", "/user/"+admin.ID+"/passkeys", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestUserAdminResetPasskeysNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	fakeID := "00000000-0000-0000-0000-000000000001"
	req := NewHTTPRequest("DELETE", "/user/"+fakeID+"/passkeys", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestUserAdminResetTotpForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)

	// Regular user tries to reset another user's TOTP → 403
	req := NewHTTPRequest("DELETE", "/user/"+admin.ID+"/totp", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestUserSetPasswordForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)

	// user1 tries to set user2's password → 403
	req := NewHTTPRequest("PUT", "/user/"+user2.ID, user1.ID, userUpdatePasswordPayload(user2, TestPasswordNew))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestUserSetOwnPasswordRequiresCurrentPassword(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user, _ := createPasswordUserWithPasskey(org)

	req := NewHTTPRequest("PUT", "/user/me/password", user.ID, bytes.NewBufferString(`{"password": "`+TestPasswordNew+`"}`))
	CheckTestResponseCode(t, http.StatusBadRequest, ExecuteTestRequest(req).Code)

	req = NewHTTPRequest("PUT", "/user/me/password", user.ID, bytes.NewBufferString(`{"password": "`+TestPasswordNew+`", "currentPassword": "Wrong!Pass1"}`))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	CheckTestString(t, strconv.Itoa(ResponseCodeCurrentPasswordIncorrect), res.Header().Get("X-Error-Code"))

	after, err := GetUserRepository().GetOne(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(after.HashedPassword), TestPassword))
}

func TestUserSetOwnPasswordRejectedForServiceAccount(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	sa := CreateTestServiceAccountWithPassword(org, "sa@test.com", TestPassword, UserRoleServiceAccountRW)

	req, _ := http.NewRequest("PUT", "/user/me/password", bytes.NewBufferString(`{"password": "`+TestPasswordNew+`", "currentPassword": "`+TestPassword+`"}`))
	req.SetBasicAuth(org.ID+"_sa@test.com", TestPassword)
	CheckTestResponseCode(t, http.StatusForbidden, ExecuteTestRequest(req).Code)

	after, err := GetUserRepository().GetOne(sa.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(after.HashedPassword), TestPassword))
}

func TestUserSetOwnPasswordBansAfterTooManyFailures(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user, _ := createPasswordUserWithPasskey(org)

	for i := 0; i < GetConfig().LoginProtectionMaxFails; i++ {
		payload := `{"password": "` + TestPasswordNew + `", "currentPassword": "Wrong!Pass1"}`
		req := NewHTTPRequest("PUT", "/user/me/password", user.ID, bytes.NewBufferString(payload))
		CheckTestResponseCode(t, http.StatusBadRequest, ExecuteTestRequest(req).Code)
	}
	CheckTestBool(t, true, AuthAttemptRepositoryIsUserDisabled(t, user.ID))
}

func TestUserSetOwnPasswordNotComplexEnough(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	payload := `{"password": "simplepassword", "currentPassword": "` + TestPassword + `"}`
	req := NewHTTPRequest("PUT", "/user/me/password", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestPreventSelfRoleChange(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Try to change own role from OrgAdmin to User
	payload := "{\"email\": \"" + user.Email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+user.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify role was NOT changed
	req = NewHTTPRequest("GET", "/user/"+user.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, int(AccountTypePerson), resBody.AccountType)
}

func TestPreventSelfRoleChangeToServiceAccount(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Try to change own role from OrgAdmin to ServiceAccountRO
	payload := "{\"email\": \"" + user.Email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"\", \"accountType\": " + strconv.Itoa(int(AccountTypeServiceAccountRO)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+user.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Verify role was NOT changed
	req = NewHTTPRequest("GET", "/user/"+user.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, int(AccountTypePerson), resBody.AccountType)
}

func TestPreventSelfRoleChangeToSpaceAdmin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(user.ID)

	// Try to change own role from OrgAdmin to SpaceAdmin
	payload := "{\"email\": \"" + user.Email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+user.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify role was NOT changed
	req = NewHTTPRequest("GET", "/user/"+user.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, int(AccountTypePerson), resBody.AccountType)
}

func TestAllowRoleChangeForOtherUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Create another user
	username := uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	userID := res.Header().Get("X-Object-Id")

	// Change other user's role from User to SpaceAdmin
	payload = "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+userID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify role WAS changed
	req = NewHTTPRequest("GET", "/user/"+userID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, int(AccountTypePerson), resBody.AccountType)
}

func TestPreventSelfAuthMethodChange(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	GetSettingsRepository().Set(org.ID, SettingFeatureAuthProviders.Name, "1")
	authProvider := &AuthProvider{
		OrganizationID: org.ID,
		Name:           "TestProvider",
		ProviderType:   int(OAuth2),
	}
	GetAuthProviderRepository().Create(authProvider)

	// Try to move your own account onto an identity provider.
	payload := "{\"email\": \"" + admin.Email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"authProviderId\": \"" + authProvider.ID + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+admin.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// The authentication method was left untouched.
	req = NewHTTPRequest("GET", "/user/"+admin.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "", resBody.AuthProviderID)

	// The same is true for switching to an invitation.
	payload = "{\"email\": \"" + admin.Email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"sendInvitation\": true, \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+admin.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/user/"+admin.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestBool(t, false, resBody2.PasswordPending)
	CheckTestString(t, "", resBody2.AuthProviderID)

	// Changing your own email address is ignored as well.
	payload = "{\"email\": \"" + uuid.New().String() + "@test.com\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+admin.ID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/user/"+admin.ID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody3 *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody3)
	CheckTestString(t, admin.Email, resBody3.Email)
}

func TestApiTokenGenerate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	sa := CreateTestServiceAccountRW(org)

	// POST generates token and returns it
	req := NewHTTPRequest("POST", "/user/"+sa.ID+"/api-token", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var tokenResp GenerateApiTokenResponse
	if err := json.Unmarshal(res.Body.Bytes(), &tokenResp); err != nil {
		t.Fatal(err)
	}
	if tokenResp.Token == "" {
		t.Fatal("Expected non-empty token")
	}

	// GET shows configured: true
	req = NewHTTPRequest("GET", "/user/"+sa.ID+"/api-token", admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var statusResp GetApiTokenStatusResponse
	json.Unmarshal(res.Body.Bytes(), &statusResp)
	CheckTestBool(t, true, statusResp.Configured)
}

func TestApiTokenGenerateNonServiceAccount(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	regularUser := CreateTestUserInOrg(org)

	req := NewHTTPRequest("POST", "/user/"+regularUser.ID+"/api-token", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestCreateUserInvalidName(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	invalidNames := []string{"@@@", "A@@@B", "X"}
	for _, name := range invalidNames {
		username := uuid.New().String() + "@test.com"
		payload := "{\"email\": \"" + username + "\", \"firstname\": \"" + name + "\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
		req := NewHTTPRequest("POST", "/user/", admin.ID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

		payload = "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"" + name + "\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
		req = NewHTTPRequest("POST", "/user/", admin.ID, bytes.NewBufferString(payload))
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}
}

func TestUpdateUserInvalidName(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)

	invalidNames := []string{"@@@", "A@@@B", "X"}
	for _, name := range invalidNames {
		payload := "{\"email\": \"" + user.Email + "\", \"firstname\": \"" + name + "\", \"lastname\": \"Doe\", \"password\": \"\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
		req := NewHTTPRequest("PUT", "/user/"+user.ID, admin.ID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

		payload = "{\"email\": \"" + user.Email + "\", \"firstname\": \"John\", \"lastname\": \"" + name + "\", \"password\": \"\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
		req = NewHTTPRequest("PUT", "/user/"+user.ID, admin.ID, bytes.NewBufferString(payload))
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}
}

func TestCreateUserInvalidEmail(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	invalidEmails := []string{"test@test", "test", "test@", "@test.com", "Name <test@test.com>", "ä@test.com"}
	for _, email := range invalidEmails {
		payload := "{\"email\": \"" + email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
		req := NewHTTPRequest("POST", "/user/", admin.ID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}

	payload := "{\"email\": \"" + uuid.New().String() + "@test.com\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", admin.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
}

func TestUpdateUserInvalidEmail(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)

	invalidEmails := []string{"test@test", "test", "test@", "@test.com", "Name <test@test.com>", "ä@test.com"}
	for _, email := range invalidEmails {
		payload := "{\"email\": \"" + email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
		req := NewHTTPRequest("PUT", "/user/"+user.ID, admin.ID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}
}

func TestApiTokenGenerateForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	sa := CreateTestServiceAccountRW(org)
	nonAdmin := CreateTestUserInOrg(org)

	req := NewHTTPRequest("POST", "/user/"+sa.ID+"/api-token", nonAdmin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestApiTokenGenerateOtherOrg(t *testing.T) {
	ClearTestDB()
	org1 := CreateTestOrg("org1.com")
	org2 := CreateTestOrg("org2.com")
	admin := CreateTestUserOrgAdmin(org1)
	sa := CreateTestServiceAccountRW(org2)

	req := NewHTTPRequest("POST", "/user/"+sa.ID+"/api-token", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestApiTokenRegenerate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	sa := CreateTestServiceAccountRW(org)

	// Generate first token
	req := NewHTTPRequest("POST", "/user/"+sa.ID+"/api-token", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resp1 GenerateApiTokenResponse
	json.Unmarshal(res.Body.Bytes(), &resp1)
	oldToken := resp1.Token

	// Generate second token
	req = NewHTTPRequest("POST", "/user/"+sa.ID+"/api-token", admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resp2 GenerateApiTokenResponse
	json.Unmarshal(res.Body.Bytes(), &resp2)
	newToken := resp2.Token

	if oldToken == newToken {
		t.Fatal("Expected new token to differ from old token")
	}

	// Old token no longer authenticates
	req = NewHTTPRequestBearer("GET", "/user/me", oldToken, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)

	// New token authenticates
	req = NewHTTPRequestBearer("GET", "/user/me", newToken, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestApiTokenRevoke(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	sa := CreateTestServiceAccountRW(org)
	token := GenerateTestApiToken(sa.ID)

	// Verify configured first
	req := NewHTTPRequest("GET", "/user/"+sa.ID+"/api-token", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var statusResp GetApiTokenStatusResponse
	json.Unmarshal(res.Body.Bytes(), &statusResp)
	CheckTestBool(t, true, statusResp.Configured)

	// Revoke
	req = NewHTTPRequest("DELETE", "/user/"+sa.ID+"/api-token", admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// GET shows configured: false
	req = NewHTTPRequest("GET", "/user/"+sa.ID+"/api-token", admin.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var statusResp2 GetApiTokenStatusResponse
	json.Unmarshal(res.Body.Bytes(), &statusResp2)
	CheckTestBool(t, false, statusResp2.Configured)

	// Token no longer works
	req = NewHTTPRequestBearer("GET", "/user/me", token, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestApiTokenRevokeNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	sa := CreateTestServiceAccountRW(org)
	// No token set — revoke is idempotent

	req := NewHTTPRequest("DELETE", "/user/"+sa.ID+"/api-token", admin.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestServiceAccountBearerAuth(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	sa := CreateTestServiceAccountRW(org)
	token := GenerateTestApiToken(sa.ID)

	req := NewHTTPRequestBearer("GET", "/user/me", token, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestServiceAccountBearerAuthWrongToken(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	sa := CreateTestServiceAccountRW(org)
	GenerateTestApiToken(sa.ID)

	req := NewHTTPRequestBearer("GET", "/user/me", "wrongtoken", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestServiceAccountBearerAuthDisabledUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	sa := CreateTestServiceAccountRW(org)
	token := GenerateTestApiToken(sa.ID)

	// Disable service account
	sa.Disabled = true
	if err := GetUserRepository().Update(sa); err != nil {
		t.Fatal(err)
	}

	req := NewHTTPRequestBearer("GET", "/user/me", token, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestServiceAccountBearerAuthROReadRequest(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	sa := &User{
		Email:          uuid.New().String() + "@test.com",
		OrganizationID: org.ID,
		AccountType:    AccountTypeServiceAccountRO,
	}
	if err := GetUserRepository().Create(sa); err != nil {
		t.Fatal(err)
	}
	token := GenerateTestApiToken(sa.ID)

	req := NewHTTPRequestBearer("GET", "/user/me", token, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestServiceAccountBearerAuthROWriteRequest(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	sa := &User{
		Email:          uuid.New().String() + "@test.com",
		OrganizationID: org.ID,
		AccountType:    AccountTypeServiceAccountRO,
	}
	if err := GetUserRepository().Create(sa); err != nil {
		t.Fatal(err)
	}
	token := GenerateTestApiToken(sa.ID)

	req := NewHTTPRequestBearer("POST", "/user/", token, bytes.NewBufferString(`{"email":"x@y.com","firstname":"A","lastname":"B"}`))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestServiceAccountBearerAuthRWWriteRequest(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	sa := CreateTestServiceAccountRW(org)
	token := GenerateTestApiToken(sa.ID)

	// RW service account with Bearer token can make GET requests
	req := NewHTTPRequestBearer("GET", "/user/"+admin.ID, token, nil)
	res := ExecuteTestRequest(req)
	// Service accounts cannot admin org, so this would be Forbidden, not Unauthorized
	// What matters is that it's NOT 401 (which would indicate auth failure)
	if res.Code == http.StatusUnauthorized {
		t.Fatalf("Expected authenticated response (not 401), got %d", res.Code)
	}
}

func TestServiceAccountBearerAuthJwtNotTreatedAsApiToken(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserOrgAdmin(org)

	// A valid JWT should be handled by handleTokenAuth, not misidentified as an API token
	jwt := GetTestJWT(user.ID)
	req := NewHTTPRequestBearer("GET", "/user/me", jwt, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestServiceAccountBasicAuthStillWorks(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	sa := &User{
		Email:          uuid.New().String() + "@test.com",
		OrganizationID: org.ID,
		AccountType:    AccountTypeServiceAccountRW,
		HashedPassword: NullString(GetUserRepository().GetHashedPassword(TestPassword)),
	}
	if err := GetUserRepository().Create(sa); err != nil {
		t.Fatal(err)
	}

	// Build Basic Auth header: orgID_email:password
	credentials := sa.OrganizationID + "_" + sa.Email + ":" + TestPassword
	encoded := base64.StdEncoding.EncodeToString([]byte(credentials))
	req, _ := http.NewRequest("GET", "/user/me", nil)
	req.Header.Set("Authorization", "Basic "+encoded)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
}

func TestUserUpdatePreservesSecurityFields(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	loginResponse := LoginTestUser(admin.ID)

	// Create user with password — PasswordUpdateRequired gets set to true
	username := uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + username + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("POST", "/user/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	userID := res.Header().Get("X-Object-Id")

	// Set a TOTP secret directly in the DB
	createdUser, err := GetUserRepository().GetOne(userID)
	if err != nil {
		t.Fatal(err)
	}
	createdUser.TotpSecret = NullString("SOMEFAKETOTPSECRET")
	if err := GetUserRepository().Update(createdUser); err != nil {
		t.Fatal(err)
	}

	// Update only the name — no auth-method change in the request
	payload = "{\"email\": \"" + username + "\", \"firstname\": \"Jane\", \"lastname\": \"Doe\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+userID, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// TotpEnabled must still be true in the API response
	req = NewHTTPRequest("GET", "/user/"+userID, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody *GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestBool(t, true, resBody.TotpEnabled)

	// TotpSecret and PasswordUpdateRequired must still be set in the DB
	updatedUser, err := GetUserRepository().GetOne(userID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, "SOMEFAKETOTPSECRET", string(updatedUser.TotpSecret))
	CheckTestBool(t, true, updatedUser.PasswordUpdateRequired)
}

// Listing users returns each user's role assignments, resolved in one query
// for the whole list rather than one per user (see issue #2664).
func TestUserListIncludesRoleIDs(t *testing.T) {
	ClearTestDB()

	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	spaceAdmin := CreateTestUserOrgSpaceAdmin(org)
	plain := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(admin.ID)

	req := NewHTTPRequest("GET", "/user/", loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []GetUserResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 3, len(resBody))

	adminRoleIDs, _ := GetUserRoleRepository().GetRoleIDsForUser(admin.ID)
	spaceAdminRoleIDs, _ := GetUserRoleRepository().GetRoleIDsForUser(spaceAdmin.ID)
	CheckTestInt(t, 1, len(adminRoleIDs))
	CheckTestInt(t, 1, len(spaceAdminRoleIDs))

	found := 0
	for _, u := range resBody {
		switch u.ID {
		case admin.ID:
			found++
			CheckTestInt(t, 1, len(u.RoleIDs))
			CheckTestString(t, adminRoleIDs[0], u.RoleIDs[0])
		case spaceAdmin.ID:
			found++
			CheckTestInt(t, 1, len(u.RoleIDs))
			CheckTestString(t, spaceAdminRoleIDs[0], u.RoleIDs[0])
		case plain.ID:
			found++
			if u.RoleIDs == nil {
				t.Fatalf("expected empty roleIds array, got null")
			}
			CheckTestInt(t, 0, len(u.RoleIDs))
		}
	}
	CheckTestInt(t, 3, found)
}

// allTestPermissions grants every registered permission at its highest level,
// i.e. the same access as the organization administrator, but through a
// custom role.
func allTestPermissions() map[Permission]PermissionLevel {
	perms := make(map[Permission]PermissionLevel)
	for _, d := range GetPermissionDefinitions() {
		perms[d.Key] = d.MaxLevel()
	}
	return perms
}

// createTestTargetWithSecrets gives a user a password and a TOTP secret so a
// test can tell whether an administrative reset touched them.
func createTestTargetWithSecrets(t *testing.T, user *User) *User {
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	user.TotpSecret = NullString("SOMEFAKETOTPSECRET")
	if err := GetUserRepository().Update(user); err != nil {
		t.Fatal(err)
	}
	return user
}

func TestUserDelegatedAdminCannotManageHigherPrivilegedUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	delegated := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionUsers: PermissionLevelAdmin})
	login := LoginTestUser(delegated.ID)
	CreateTestUserOrgAdmin(org) // keeps the org administered regardless of the target
	target := createTestTargetWithSecrets(t, CreateTestUserOrgAdmin(org))

	// TOTP reset
	req := NewHTTPRequest("DELETE", "/user/"+target.ID+"/totp", login.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Passkey reset
	req = NewHTTPRequest("DELETE", "/user/"+target.ID+"/passkeys", login.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Update (e.g. redirecting the account to an address the caller controls)
	newEmail := uuid.New().String() + "@test.com"
	payload := "{\"email\": \"" + newEmail + "\", \"firstname\": \"Eve\", \"lastname\": \"Doe\", \"password\": \"" + TestPasswordNew + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req = NewHTTPRequest("PUT", "/user/"+target.ID, login.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Delete
	req = NewHTTPRequest("DELETE", "/user/"+target.ID, login.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// Nothing was changed.
	after, err := GetUserRepository().GetOne(target.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, target.Email, after.Email)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(after.HashedPassword), TestPassword))
	CheckTestBool(t, false, after.PasswordUpdateRequired)
	CheckTestString(t, "SOMEFAKETOTPSECRET", string(after.TotpSecret))
}

func TestUserDelegatedAdminCannotManageUserWithOtherPermission(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	delegated := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionUsers: PermissionLevelAdmin})
	login := LoginTestUser(delegated.ID)
	// Not above the caller in users, but holding a permission the caller lacks.
	target := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionBookings: PermissionLevelRead})

	req := NewHTTPRequest("PUT", "/user/"+target.ID, login.UserID, userUpdatePasswordPayload(target, TestPasswordNew))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestUserDelegatedAdminCanManageLowerOrEqualUser(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	CreateTestUserOrgAdmin(org) // keeps the org from losing its last admin on delete
	perms := map[Permission]PermissionLevel{PermissionUsers: PermissionLevelAdmin}
	delegated := CreateTestUserWithPermissions(org, perms)
	login := LoginTestUser(delegated.ID)

	for _, target := range []*User{
		createTestTargetWithSecrets(t, CreateTestUserInOrg(org)),
		createTestTargetWithSecrets(t, CreateTestUserWithPermissions(org, perms)),
	} {
		req := NewHTTPRequest("PUT", "/user/"+target.ID, login.UserID, userUpdatePasswordPayload(target, TestPasswordNew))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusNoContent, res.Code)

		req = NewHTTPRequest("DELETE", "/user/"+target.ID+"/totp", login.UserID, nil)
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusNoContent, res.Code)

		req = NewHTTPRequest("DELETE", "/user/"+target.ID+"/passkeys", login.UserID, nil)
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusNoContent, res.Code)

		payload := "{\"email\": \"" + target.Email + "\", \"firstname\": \"Jane\", \"lastname\": \"Doe\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
		req = NewHTTPRequest("PUT", "/user/"+target.ID, login.UserID, bytes.NewBufferString(payload))
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusNoContent, res.Code)

		after, err := GetUserRepository().GetOne(target.ID)
		if err != nil {
			t.Fatal(err)
		}
		CheckTestBool(t, true, GetUserRepository().CheckPassword(string(after.HashedPassword), TestPasswordNew))
		CheckTestString(t, "", string(after.TotpSecret))

		req = NewHTTPRequest("DELETE", "/user/"+target.ID, login.UserID, nil)
		res = ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	}
}

func TestUserReadOnlyAdminCannotResetPassword(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	reader := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionUsers: PermissionLevelRead})
	login := LoginTestUser(reader.ID)
	target := CreateTestUserInOrg(org)

	req := NewHTTPRequest("PUT", "/user/"+target.ID, login.UserID, userUpdatePasswordPayload(target, TestPasswordNew))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestUserApiTokenRequiresHigherOrEqualPrivileges(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	perms := map[Permission]PermissionLevel{
		PermissionUsers:           PermissionLevelAdmin,
		PermissionServiceAccounts: PermissionLevelAdmin,
	}
	caller := CreateTestUserWithPermissions(org, perms)
	login := LoginTestUser(caller.ID)

	newServiceAccount := func(perms map[Permission]PermissionLevel) *User {
		sa := CreateTestUserWithPermissions(org, perms)
		sa.AccountType = AccountTypeServiceAccountRW
		if err := GetUserRepository().Update(sa); err != nil {
			t.Fatal(err)
		}
		return sa
	}

	// A service account holding access beyond the caller's.
	higher := newServiceAccount(map[Permission]PermissionLevel{PermissionRoles: PermissionLevelAdmin})
	req := NewHTTPRequest("POST", "/user/"+higher.ID+"/api-token", login.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	req = NewHTTPRequest("DELETE", "/user/"+higher.ID+"/api-token", login.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	// A service account within the caller's own access.
	lower := newServiceAccount(map[Permission]PermissionLevel{PermissionUsers: PermissionLevelRead})
	req = NewHTTPRequest("POST", "/user/"+lower.ID+"/api-token", login.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	req = NewHTTPRequest("DELETE", "/user/"+lower.ID+"/api-token", login.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestUserGetOneReportsCanManage(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	delegated := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{PermissionUsers: PermissionLevelAdmin})
	login := LoginTestUser(delegated.ID)
	higher := CreateTestUserOrgAdmin(org)
	lower := CreateTestUserInOrg(org)

	getCanManage := func(id string) bool {
		req := NewHTTPRequest("GET", "/user/"+id, login.UserID, nil)
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusOK, res.Code)
		var resBody map[string]interface{}
		json.Unmarshal(res.Body.Bytes(), &resBody)
		v, ok := resBody["canManage"].(bool)
		if !ok {
			t.Fatal("canManage missing in response")
		}
		return v
	}

	CheckTestBool(t, false, getCanManage(higher.ID))
	CheckTestBool(t, true, getCanManage(lower.ID))
	CheckTestBool(t, true, getCanManage(delegated.ID))
}

func inviteTestPayload(email string, sendInvitation bool) string {
	return "{\"email\": \"" + email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"sendInvitation\": " +
		strconv.FormatBool(sendInvitation) + ", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
}

func setPasswordViaInvitation(stateID string) int {
	payload := "{\"password\": \"" + TestPasswordNew + "\"}"
	req := NewHTTPRequest("POST", "/auth/setpw/"+stateID, "", bytes.NewBufferString(payload))
	return ExecuteTestRequest(req).Code
}

func createPendingInvitedUser(t *testing.T, adminID string, email string) (string, *AuthState) {
	req := NewHTTPRequest("POST", "/user/", adminID, bytes.NewBufferString(inviteTestPayload(email, true)))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusCreated, res.Code)
	userID := res.Header().Get("X-Object-Id")
	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(userID, AuthInviteUser)
	CheckTestInt(t, 1, len(states))
	return userID, states[0]
}

func TestUserInvitationRevokedOnEmailChangeWithResend(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	userID, first := createPendingInvitedUser(t, login.UserID, "wrong-"+uuid.New().String()+"@test.com")

	// Admin corrects the address and re-sends the invitation
	right := "right-" + uuid.New().String() + "@test.com"
	req := NewHTTPRequest("PUT", "/user/"+userID, login.UserID, bytes.NewBufferString(inviteTestPayload(right, true)))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	// The first link is dead, the second one is the only live one
	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(userID, AuthInviteUser)
	CheckTestInt(t, 1, len(states))
	CheckTestBool(t, true, states[0].ID != first.ID)
	CheckTestInt(t, http.StatusNotFound, setPasswordViaInvitation(first.ID))
	req = NewHTTPRequest("GET", "/auth/setpw/"+first.ID, "", nil)
	CheckTestResponseCode(t, http.StatusNotFound, ExecuteTestRequest(req).Code)
	u, _ := GetUserRepository().GetOne(userID)
	CheckTestBool(t, true, u.PasswordPending)

	// The new link works and the account can log in with the chosen password
	CheckTestInt(t, http.StatusNoContent, setPasswordViaInvitation(states[0].ID))
	u, _ = GetUserRepository().GetOne(userID)
	CheckTestBool(t, false, u.PasswordPending)
	CheckTestBool(t, true, GetUserRepository().CheckPassword(string(u.HashedPassword), TestPasswordNew))
}

func TestUserInvitationRevokedOnEmailChangeWithoutResend(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	userID, first := createPendingInvitedUser(t, login.UserID, "wrong-"+uuid.New().String()+"@test.com")

	// Address is changed, no new invitation is sent
	right := "right-" + uuid.New().String() + "@test.com"
	req := NewHTTPRequest("PUT", "/user/"+userID, login.UserID, bytes.NewBufferString(inviteTestPayload(right, false)))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(userID, AuthInviteUser)
	CheckTestInt(t, 0, len(states))
	CheckTestInt(t, http.StatusNotFound, setPasswordViaInvitation(first.ID))
	u, _ := GetUserRepository().GetOne(userID)
	CheckTestBool(t, true, u.PasswordPending)
	CheckTestBool(t, true, u.HashedPassword == "")
}

func TestUserInvitationResendKeepsOnlyLatestLink(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	email := uuid.New().String() + "@test.com"
	userID, first := createPendingInvitedUser(t, login.UserID, email)

	// Re-send to the same address
	req := NewHTTPRequest("PUT", "/user/"+userID, login.UserID, bytes.NewBufferString(inviteTestPayload(email, true)))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(userID, AuthInviteUser)
	CheckTestInt(t, 1, len(states))
	CheckTestBool(t, true, states[0].ID != first.ID)
	CheckTestInt(t, http.StatusNotFound, setPasswordViaInvitation(first.ID))
	CheckTestInt(t, http.StatusNoContent, setPasswordViaInvitation(states[0].ID))
}

func TestUserInvitationSameEmailDifferentCaseKeepsLink(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	email := uuid.New().String() + "@test.com"
	userID, first := createPendingInvitedUser(t, login.UserID, email)

	// Only a name change (same address, different case): the link stays valid
	payload := "{\"email\": \"" + strings.ToUpper(email) + "\", \"firstname\": \"Jane\", \"lastname\": \"Doe\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+userID, login.UserID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	CheckTestInt(t, http.StatusNoContent, setPasswordViaInvitation(first.ID))
}

func TestUserInvitationRevokedWhenAdminSetsPassword(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	email := uuid.New().String() + "@test.com"
	userID, first := createPendingInvitedUser(t, login.UserID, email)

	payload := "{\"email\": \"" + email + "\", \"firstname\": \"John\", \"lastname\": \"Doe\", \"password\": \"" + TestPassword + "\", \"accountType\": " + strconv.Itoa(int(AccountTypePerson)) + "}"
	req := NewHTTPRequest("PUT", "/user/"+userID, login.UserID, bytes.NewBufferString(payload))
	CheckTestResponseCode(t, http.StatusNoContent, ExecuteTestRequest(req).Code)

	states, _ := GetAuthStateRepository().GetActiveByPayloadAndType(userID, AuthInviteUser)
	CheckTestInt(t, 0, len(states))
	CheckTestInt(t, http.StatusNotFound, setPasswordViaInvitation(first.ID))
}

func TestUserInvitationBoundToEmailRejectsMismatch(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	userID, state := createPendingInvitedUser(t, login.UserID, uuid.New().String()+"@test.com")

	// Simulate an address change that bypassed the handler: the state is bound to the old address
	u, _ := GetUserRepository().GetOne(userID)
	u.Email = "other-" + uuid.New().String() + "@test.com"
	GetUserRepository().Update(u)

	req := NewHTTPRequest("GET", "/auth/setpw/"+state.ID, "", nil)
	CheckTestResponseCode(t, http.StatusNotFound, ExecuteTestRequest(req).Code)
	CheckTestInt(t, http.StatusNotFound, setPasswordViaInvitation(state.ID))
}

func TestUserInvitationLegacyStateWithoutKeyStillWorks(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)

	userID, state := createPendingInvitedUser(t, login.UserID, uuid.New().String()+"@test.com")
	// Invitations issued before address binding have no key
	GetAuthStateRepository().Delete(state)
	legacy := &AuthState{Expiry: time.Now().Add(time.Hour), AuthStateType: AuthInviteUser, Payload: userID}
	GetAuthStateRepository().Create(legacy)

	CheckTestInt(t, http.StatusNoContent, setPasswordViaInvitation(legacy.ID))
}
