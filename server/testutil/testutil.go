package testutil

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/app"
	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
)

const TestPassword = "Sea!surf1ng"
const TestPasswordNew = "Changed!Pass1"

type LoginResponse struct {
	RequireOTP   bool   `json:"otpRequired"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	UserID       string `json:"userId"`
}

var DatabaseTables = [...]string{
	"spaces_user_approvers",
	"auth_attempts",
	"auth_providers",
	"auth_reservations",
	"auth_states",
	"booking_attribute_values",
	"booking_attributes",
	"bookings",
	"buddies",
	"debug_time_issues",
	"groups",
	"locations_allowed_bookers",
	"locations",
	"mail_logs",
	"organizations",
	"organizations_domains",
	"passkeys",
	"public_bookings",
	"recurring_bookings",
	"refresh_tokens",
	"role_permissions",
	"roles",
	"sessions",
	"settings",
	"space_attribute_values",
	"space_attributes",
	"spaces",
	"spaces_allowed_bookers",
	"spaces_approvers",
	"spaces_attributes",
	"spaces_attributes_values",
	"space_images",
	"user_roles",
	"users",
	"users_groups",
	"users_preferences",
}

func GetTestJWT(userID string) string {
	user := &User{
		ID:    userID,
		Email: userID,
	}
	router := &AuthRouter{}
	// No login takes place here, so there are no credentials to check.
	session := &Session{UserID: userID, Device: router.GetDeviceInfo(nil), Created: time.Now().UTC()}
	if err := GetSessionRepository().Create(session); err != nil {
		panic(err)
	}
	claims := router.CreateClaims(user, session)
	accessToken := router.CreateAccessToken(claims)
	return accessToken
}

func NewHTTPRequest(method, url, userID string, body io.Reader) *http.Request {
	req, _ := http.NewRequest(method, url, body)
	if userID != "" {
		req.Header.Set("Authorization", "Bearer "+GetTestJWT(userID))
	}
	return req
}

func NewHTTPRequestWithAccessToken(method, url, accessToken string, body io.Reader) *http.Request {
	req, _ := http.NewRequest(method, url, body)
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}
	return req
}

func CreateTestUser(orgDomain string) *User {
	return CreateTestUserParams(orgDomain)
}

func CreateTestUserParams(orgDomain string) *User {
	org := CreateTestOrg(orgDomain)
	user := &User{
		Email:          uuid.New().String() + "@" + orgDomain,
		OrganizationID: org.ID,
	}
	if err := GetUserRepository().Create(user); err != nil {
		panic(err)
	}
	return user
}

func CreateTestRole(org *Organization, name string, perms map[Permission]PermissionLevel) *Role {
	role := &Role{
		OrganizationID: org.ID,
		Name:           name,
		Permissions:    perms,
	}
	if err := GetRoleRepository().Create(role); err != nil {
		panic(err)
	}
	return role
}

// CreateTestUserWithPermissions creates a user in the organization holding a
// freshly created role that grants the given permissions.
func CreateTestUserWithPermissions(org *Organization, perms map[Permission]PermissionLevel) *User {
	user := &User{
		Email:          uuid.New().String() + "@" + GetTestOrgDomain(org),
		OrganizationID: org.ID,
	}
	if err := GetUserRepository().Create(user); err != nil {
		panic(err)
	}
	role := CreateTestRole(org, "Test Role "+uuid.New().String(), perms)
	AssignTestRole(user, role)
	return user
}

// AssignTestRole assigns an existing role to a user.
func AssignTestRole(user *User, role *Role) {
	if err := GetUserRoleRepository().Add(user.ID, role.ID, RoleAssignmentSourceManual); err != nil {
		panic(err)
	}
}

// GetTestOrgDomain returns the organization's primary domain, falling back to
// a placeholder when none is set.
func GetTestOrgDomain(org *Organization) string {
	domain, err := GetOrganizationRepository().GetPrimaryDomain(org)
	if err != nil || domain == nil {
		return "test.com"
	}
	return domain.DomainName
}

func CreateTestOrg(orgDomain string) *Organization {
	org := &Organization{
		Name:             "Test Org",
		ContactEmail:     "foo@seatsurfing.app",
		ContactFirstname: "Foo",
		ContactLastname:  "Bar",
		Language:         "de",
		SignupDate:       time.Now(),
	}
	if err := GetOrganizationRepository().Create(org); err != nil {
		panic(err)
	}
	if err := GetOrganizationRepository().AddDomain(org, orgDomain, true); err != nil {
		panic(err)
	}
	if err := GetOrganizationRepository().SetPrimaryDomain(org, orgDomain); err != nil {
		panic(err)
	}
	return org
}

func CreateTestUserInOrgWithName(org *Organization, email string, role UserRole) *User {
	user := &User{
		Email:          email,
		OrganizationID: org.ID,
	}
	if err := GetUserRepository().Create(user); err != nil {
		panic(err)
	}
	return applyLegacyRole(user, role)
}

func CreateTestUserInOrgDomain(org *Organization, domain string) *User {
	return CreateTestUserInOrgWithName(org, uuid.New().String()+"@"+domain, UserRoleUser)
}

func CreateTestUserInOrg(org *Organization) *User {
	return CreateTestUserInOrgDomain(org, "test.com")
}

func CreateTestUserDomain(org *Organization, domain string, role UserRole) *User {
	user := &User{
		Email:          uuid.New().String() + "@" + domain,
		OrganizationID: org.ID,
	}
	if err := GetUserRepository().Create(user); err != nil {
		panic(err)
	}
	return applyLegacyRole(user, role)
}

// applyLegacyRole puts a freshly created test user into the same state the
// schema upgrade produces for a user who held the given legacy role: the
// matching account type, plus an assignment of the equivalent seeded role.
//
// Tests keep naming the old ladder because it reads well as shorthand for
// "a user with this much access"; nothing at runtime consults it.
func applyLegacyRole(user *User, role UserRole) *User {
	switch role {
	case UserRoleServiceAccountRO:
		user.AccountType = AccountTypeServiceAccountRO
	case UserRoleServiceAccountRW:
		user.AccountType = AccountTypeServiceAccountRW
	}
	if user.AccountType != AccountTypePerson {
		if err := GetUserRepository().Update(user); err != nil {
			panic(err)
		}
	}
	var roleName string
	switch role {
	case UserRoleOrgAdmin:
		roleName = RoleNameOrgAdmin
	case UserRoleSpaceAdmin:
		roleName = RoleNameFloorPlanAdmin
	case UserRoleServiceAccountRO, UserRoleServiceAccountRW:
		roleName = RoleNameApiAccess
	default:
		return user
	}
	builtIn, err := GetRoleRepository().GetByName(user.OrganizationID, roleName)
	if err != nil {
		panic(err)
	}
	if err := GetUserRoleRepository().Add(user.ID, builtIn.ID, RoleAssignmentSourceManual); err != nil {
		panic(err)
	}
	return user
}

func CreateTestUserOrgAdminDomain(org *Organization, domain string) *User {
	return CreateTestUserDomain(org, domain, UserRoleOrgAdmin)
}

func CreateTestUserOrgAdmin(org *Organization) *User {
	return CreateTestUserOrgAdminDomain(org, "test.com")
}

func CreateTestUserOrgSpaceAdmin(org *Organization) *User {
	return CreateTestUserDomain(org, "test.com", UserRoleSpaceAdmin)
}

func CreateTestString(length int) string {
	return strings.Repeat("a", 1000)
}

func LoginTestUserParams(userID string) *LoginResponse {
	// TODO
	res := &LoginResponse{
		AccessToken:  "abc",
		RefreshToken: "def",
		RequireOTP:   false,
		UserID:       userID,
	}
	return res
}

func LoginTestUser(userID string) *LoginResponse {
	return LoginTestUserParams(userID)
}

func CreateLoginTestUser() *LoginResponse {
	user := CreateTestUser("test.com")
	return LoginTestUser(user.ID)
}

func CreateLoginTestUserParams() *LoginResponse {
	user := CreateTestUserParams("test.com")
	return LoginTestUserParams(user.ID)
}

func CreateTestLocationAndSpace(org *Organization) (*Location, *Space) {
	location := &Location{
		OrganizationID: org.ID,
		Enabled:        true,
	}
	if err := GetLocationRepository().Create(location); err != nil {
		panic(err)
	}
	space := &Space{
		LocationID: location.ID,
		Enabled:    true,
	}
	if err := GetSpaceRepository().Create(space); err != nil {
		panic(err)
	}
	return location, space
}

func CreateTestGroup(org *Organization, user *User) *Group {
	group := &Group{
		OrganizationID: org.ID,
	}
	if err := GetGroupRepository().Create(group); err != nil {
		panic(err)
	}
	if user != nil {
		GetGroupRepository().AddMembers(group, []string{user.ID})
	}

	return group
}

func CreateTestBooking9To5(user *User, space *Space, offsetDay int) *Booking {
	now := time.Now()
	enterTime := time.Date(now.Year(), now.Month(), now.Day()+offsetDay, 9, 0, 0, 0, time.Local)
	leaveTime := time.Date(now.Year(), now.Month(), now.Day()+offsetDay, 17, 0, 0, 0, time.Local)

	booking := &Booking{
		UserID:  user.ID,
		SpaceID: space.ID,
		Enter:   enterTime,
		Leave:   leaveTime,
	}
	GetBookingRepository().Create(booking)

	return booking
}

// CreateTestApprovedBooking9To5 is CreateTestBooking9To5 with the booking
// already approved.
func CreateTestApprovedBooking9To5(user *User, space *Space, offsetDay int) *Booking {
	booking := CreateTestBooking9To5(user, space, offsetDay)
	booking.Approved = true
	if err := GetBookingRepository().Update(booking); err != nil {
		panic(err)
	}
	return booking
}

func CreateTestPNG(width, height int) []byte {
	var buf bytes.Buffer
	png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, width, height)))
	return buf.Bytes()
}

func DropTestDB() {
	// Two passes: tables referenced by foreign keys can only be dropped once
	// the tables referencing them are gone.
	for pass := 0; pass < 2; pass++ {
		for _, s := range DatabaseTables {
			GetDatabase().DB().Exec("DROP TABLE IF EXISTS " + s)
		}
	}
}

func ClearTestDB() {
	for _, s := range DatabaseTables {
		GetDatabase().DB().Exec("TRUNCATE " + s + " CASCADE")
	}
	SetGlobalInstallID()
}

func ExecuteTestRequest(req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	GetApp().Router.ServeHTTP(rr, req)
	return rr
}

func CheckTestResponseCode(t *testing.T, expected, actual int) {
	if expected != actual {
		t.Fatalf("Expected HTTP Status %d, but got %d at:\n%s", expected, actual, debug.Stack())
	}
}

func CheckTestString(t *testing.T, expected, actual string) {
	if expected != actual {
		t.Fatalf("Expected '%s', but got '%s' at:\n%s", expected, actual, debug.Stack())
	}
}

func CheckTestBool(t *testing.T, expected, actual bool) {
	if expected != actual {
		t.Fatalf("Expected '%t', but got '%t' at:\n%s", expected, actual, debug.Stack())
	}
}

func CheckTestIsNil(t *testing.T, obj any) {
	if obj == nil {
		return
	}

	v := reflect.ValueOf(obj)
	if !v.IsValid() || (v.Kind() == reflect.Pointer && v.IsNil()) {
		return
	}

	t.Fatalf("Expected '%v' to be nil at:\n%s", obj, debug.Stack())
}
func CheckTestUint(t *testing.T, expected, actual uint) {
	if expected != actual {
		t.Fatalf("Expected '%d', but got '%d' at:\n%s", expected, actual, debug.Stack())
	}
}

func CheckTestInt(t *testing.T, expected, actual int) {
	if expected != actual {
		t.Fatalf("Expected '%d', but got '%d' at:\n%s", expected, actual, debug.Stack())
	}
}

func CheckStringNotEmpty(t *testing.T, s string) {
	if strings.TrimSpace(s) == "" {
		t.Fatalf("Expected non-empty string at:\n%s", debug.Stack())
	}
}

func Contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}

	return false
}

func AuthAttemptRepositoryIsUserDisabled(t *testing.T, userID string) bool {
	user, err := GetUserRepository().GetOne(userID)
	if err != nil {
		t.Error(err)
	}
	return user.Disabled
}

func TestRunner(m *testing.M) {
	if os.Getenv("POSTGRES_URL") == "" {
		os.Setenv("POSTGRES_URL", "postgres://postgres:root@localhost/seatsurfing_test?sslmode=disable")
	}
	os.Setenv("MOCK_SENDMAIL", "1")
	os.Setenv("ALLOW_ORG_DELETE", "1")
	os.Setenv("LOGIN_PROTECTION_MAX_FAILS", "3")
	GetConfig().ReadConfig()
	db := GetDatabase()
	DropTestDB()
	a := GetApp()
	a.InitializeDatabases()
	a.InitializeRouter()
	code := m.Run()
	DropTestDB()
	db.Close()
	os.Exit(code)
}

// CreateTestServiceAccountWithPassword creates a service account that can
// authenticate with HTTP Basic auth, assigned the seeded API access role.
func CreateTestServiceAccountWithPassword(org *Organization, email, password string, role UserRole) *User {
	user := &User{
		Email:          email,
		OrganizationID: org.ID,
		HashedPassword: NullString(GetUserRepository().GetHashedPassword(password)),
	}
	if err := GetUserRepository().Create(user); err != nil {
		panic(err)
	}
	return applyLegacyRole(user, role)
}

func CreateTestServiceAccountRW(org *Organization) *User {
	user := &User{
		Email:          uuid.New().String() + "@test.com",
		OrganizationID: org.ID,
	}
	if err := GetUserRepository().Create(user); err != nil {
		panic(err)
	}
	return applyLegacyRole(user, UserRoleServiceAccountRW)
}

func GenerateTestApiToken(userID string) string {
	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		panic(err)
	}
	rawToken := hex.EncodeToString(rawBytes)
	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])
	if err := GetUserRepository().SetApiToken(userID, NullString(tokenHash)); err != nil {
		panic(err)
	}
	return rawToken
}

func NewHTTPRequestBearer(method, url, rawToken string, body io.Reader) *http.Request {
	req, _ := http.NewRequest(method, url, body)
	if rawToken != "" {
		req.Header.Set("Authorization", "Bearer "+rawToken)
	}
	return req
}
