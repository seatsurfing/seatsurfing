package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

const loginSecurityTotpSecret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

func createLoginSecurityUser(org *Organization, totpSecret string) *User {
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword(TestPassword))
	if totpSecret != "" {
		encrypted, err := EncryptString(totpSecret)
		if err != nil {
			panic(err)
		}
		user.TotpSecret = NullString(encrypted)
	}
	if err := GetUserRepository().Update(user); err != nil {
		panic(err)
	}
	return user
}

func loginPayload(user *User, password, code string) string {
	payload, _ := json.Marshal(AuthPasswordRequest{
		Email:          user.Email,
		Password:       password,
		OrganizationID: user.OrganizationID,
		Code:           code,
	})
	return string(payload)
}

func doLogin(user *User, password, code string) int {
	req := NewHTTPRequest("POST", "/auth/login", "", bytes.NewBufferString(loginPayload(user, password, code)))
	return ExecuteTestRequest(req).Code
}

func doServiceAccountBasicAuth(user *User, password string) int {
	req, _ := http.NewRequest("GET", "/user/me", nil)
	req.SetBasicAuth(user.OrganizationID+"_"+user.Email, password)
	return ExecuteTestRequest(req).Code
}

func countAuthAttempts(t *testing.T, userID, errorCode string) int {
	var count int
	if err := GetDatabase().DB().QueryRow("SELECT COUNT(id) FROM auth_attempts WHERE user_id = $1 AND error_code = $2",
		userID, errorCode).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func runParallel(n int, f func(i int)) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			<-start
			f(i)
		}()
	}
	close(start)
	wg.Wait()
}

// A burst of parallel logins must not get more wrong TOTP codes evaluated
// than the lockout allows (LOGIN_PROTECTION_MAX_FAILS=3 in tests).
func TestAuthLoginParallelTotpGuessesAreLimited(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createLoginSecurityUser(org, loginSecurityTotpSecret)

	runParallel(20, func(int) { doLogin(user, TestPassword, "abcdef") })

	CheckTestInt(t, 3, countAuthAttempts(t, user.ID, AuthErrorTotpInvalid))
	CheckTestBool(t, true, AuthAttemptRepositoryIsUserDisabled(t, user.ID))
}

func TestAuthLoginParallelPasswordGuessesAreLimited(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createLoginSecurityUser(org, "")

	runParallel(20, func(int) { doLogin(user, "wrong-password", "") })

	CheckTestInt(t, 3, countAuthAttempts(t, user.ID, AuthErrorWrongPassword))
	CheckTestBool(t, true, AuthAttemptRepositoryIsUserDisabled(t, user.ID))
}

func TestServiceAccountBasicAuthPasswordGuessesAreLimited(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestServiceAccountWithPassword(org, "service@test.com", TestPassword, UserRoleServiceAccountRW)

	for i := 0; i < 3; i++ {
		CheckTestInt(t, http.StatusUnauthorized, doServiceAccountBasicAuth(user, "wrong-password"))
	}

	CheckTestInt(t, 3, countAuthAttempts(t, user.ID, AuthErrorWrongPassword))
	CheckTestBool(t, true, AuthAttemptRepositoryIsUserDisabled(t, user.ID))
	CheckTestInt(t, http.StatusUnauthorized, doServiceAccountBasicAuth(user, TestPassword))
}

func TestServiceAccountBasicAuthParallelPasswordGuessesAreLimited(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestServiceAccountWithPassword(org, "service@test.com", TestPassword, UserRoleServiceAccountRW)

	runParallel(20, func(int) { doServiceAccountBasicAuth(user, "wrong-password") })

	CheckTestInt(t, 3, countAuthAttempts(t, user.ID, AuthErrorWrongPassword))
	CheckTestBool(t, true, AuthAttemptRepositoryIsUserDisabled(t, user.ID))
}

func TestServiceAccountBasicAuthSuccessResetsPasswordFailures(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestServiceAccountWithPassword(org, "service@test.com", TestPassword, UserRoleServiceAccountRW)

	for i := 0; i < 2; i++ {
		CheckTestInt(t, http.StatusUnauthorized, doServiceAccountBasicAuth(user, "wrong-password"))
	}
	CheckTestInt(t, http.StatusOK, doServiceAccountBasicAuth(user, TestPassword))
	for i := 0; i < 2; i++ {
		CheckTestInt(t, http.StatusUnauthorized, doServiceAccountBasicAuth(user, "wrong-password"))
	}

	CheckTestBool(t, false, AuthAttemptRepositoryIsUserDisabled(t, user.ID))
	CheckTestInt(t, http.StatusOK, doServiceAccountBasicAuth(user, TestPassword))
}

// Once a ban has expired, a correct login must work again even though the
// failures that led to the ban are still inside the sliding window.
func TestAuthLoginAfterExpiredBan(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createLoginSecurityUser(org, "")

	for i := 0; i < 3; i++ {
		CheckTestInt(t, http.StatusBadRequest, doLogin(user, "wrong-password", ""))
	}
	CheckTestBool(t, true, AuthAttemptRepositoryIsUserDisabled(t, user.ID))
	if _, err := GetDatabase().DB().Exec("UPDATE users SET ban_expiry = $2 WHERE id = $1", user.ID, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := GetUserRepository().EnableUsersWithExpiredBan(); err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, http.StatusOK, doLogin(user, TestPassword, ""))
}

// Parallel logins with the correct password are not failures and must neither
// ban the account nor fail, as long as they stay within the limit.
func TestAuthLoginParallelCorrectLogins(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createLoginSecurityUser(org, "")

	codes := make([]int, 3)
	runParallel(3, func(i int) { codes[i] = doLogin(user, TestPassword, "") })

	for _, code := range codes {
		CheckTestInt(t, http.StatusOK, code)
	}
	CheckTestBool(t, false, AuthAttemptRepositoryIsUserDisabled(t, user.ID))
}

func TestAuthLoginTotpReplayWithWhitespace(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createLoginSecurityUser(org, loginSecurityTotpSecret)
	code, err := totp.GenerateCodeCustom(loginSecurityTotpSecret, time.Now(), *TotpOptions)
	if err != nil {
		t.Fatal(err)
	}

	CheckTestInt(t, http.StatusOK, doLogin(user, TestPassword, code))
	for _, variant := range []string{code + " ", " " + code, "\t" + code + "\n"} {
		// reset the failure counter so only the replay check decides
		GetDatabase().DB().Exec("DELETE FROM auth_attempts")
		CheckTestInt(t, http.StatusBadRequest, doLogin(user, TestPassword, variant))
		CheckTestInt(t, 1, countAuthAttempts(t, user.ID, AuthErrorTotpReplay))
	}
}

func TestAuthLoginTotpParallelReplay(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createLoginSecurityUser(org, loginSecurityTotpSecret)
	code, err := totp.GenerateCodeCustom(loginSecurityTotpSecret, time.Now(), *TotpOptions)
	if err != nil {
		t.Fatal(err)
	}

	codes := make([]int, 3)
	runParallel(3, func(i int) { codes[i] = doLogin(user, TestPassword, code) })

	successful := 0
	for _, c := range codes {
		if c == http.StatusOK {
			successful++
		}
	}
	CheckTestInt(t, 1, successful)
}

func TestLocationsSearchBuddyOnSiteRespectsFeatureSettings(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingShowNames.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	user := CreateTestUserInOrg(org)
	colleague := CreateTestUserInOrg(org)
	buddy := &Buddy{OwnerID: user.ID, BuddyID: colleague.ID}
	if err := GetBuddyRepository().Create(buddy); err != nil {
		t.Fatal(err)
	}
	_, space := CreateTestLocationAndSpace(org)
	booking := CreateTestApprovedBooking9To5(colleague, space, 1)

	search := func() int {
		payload, _ := json.Marshal(map[string]interface{}{
			"enter":      booking.Enter,
			"leave":      booking.Leave,
			"attributes": []SearchAttribute{{AttributeID: SearchAttributeBuddyOnSite, Comparator: "contains", Value: buddy.ID}},
		})
		req := NewHTTPRequest("POST", "/location/search", user.ID, bytes.NewBuffer(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusOK, res.Code)
		var locations []*GetLocationResponse
		json.Unmarshal(res.Body.Bytes(), &locations)
		return len(locations)
	}

	CheckTestInt(t, 1, search())
	for _, setting := range []struct{ showNames, disableBuddies string }{{"0", "0"}, {"1", "1"}, {"0", "1"}} {
		GetSettingsRepository().Set(org.ID, SettingShowNames.Name, setting.showNames)
		GetSettingsRepository().Set(org.ID, SettingDisableBuddies.Name, setting.disableBuddies)
		CheckTestInt(t, 0, search())
	}
}

// A password change that commits while a login with the old password is in
// flight must not leave that login with a session. Holding the user row lock
// keeps the login from getting past its password check until the change is
// done.
func TestAuthLoginDuringPasswordChangeGetsNoSession(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := createLoginSecurityUser(org, "")

	tx, err := GetDatabase().DB().Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("SELECT id FROM users WHERE id = $1 FOR UPDATE", user.ID); err != nil {
		t.Fatal(err)
	}

	result := make(chan int)
	go func() { result <- doLogin(user, TestPassword, "") }()
	time.Sleep(500 * time.Millisecond)

	if _, err := tx.Exec("UPDATE users SET password = $2 WHERE id = $1",
		user.ID, GetUserRepository().GetHashedPassword("N3w!Passw0rd")); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("DELETE FROM sessions WHERE user_id = $1", user.ID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	CheckTestInt(t, http.StatusBadRequest, <-result)
	CheckTestInt(t, 1, countAuthAttempts(t, user.ID, AuthErrorCredentialsChanged))
	CheckTestInt(t, 0, countAuthAttempts(t, user.ID, AuthErrorUserDisabled))
	count, err := GetSessionRepository().GetActiveSessionCount(user)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 0, count)
}
