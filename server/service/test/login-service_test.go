package test

import (
	"errors"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

func createLoginTestUser(t *testing.T) *User {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword("Sea!surf1ng"))
	if err := GetUserRepository().Update(user); err != nil {
		t.Fatal(err)
	}
	return user
}

func beginCheck(t *testing.T, user *User) (func(), bool) {
	done, allowed, err := GetAuthService().BeginCredentialCheck(user)
	if err != nil {
		t.Fatal(err)
	}
	return done, allowed
}

func recordFailedLogin(t *testing.T, user *User) {
	if err := GetAuthAttemptRepository().RecordAuthEvent(&AuthEvent{User: user, Method: AuthMethodPassword, ErrorCode: AuthErrorWrongPassword, BanCheck: true}); err != nil {
		t.Fatal(err)
	}
}

// LOGIN_PROTECTION_MAX_FAILS is 3 in tests.
func TestLoginServiceCredentialChecksAreLimited(t *testing.T) {
	user := createLoginTestUser(t)

	done, allowed := beginCheck(t, user)
	CheckTestBool(t, true, allowed)
	for i := 0; i < 2; i++ {
		_, allowed = beginCheck(t, user)
		CheckTestBool(t, true, allowed)
	}
	_, allowed = beginCheck(t, user)
	CheckTestBool(t, false, allowed)

	done()
	_, allowed = beginCheck(t, user)
	CheckTestBool(t, true, allowed)
}

func TestLoginServiceCredentialChecksConsiderFailures(t *testing.T) {
	user := createLoginTestUser(t)
	recordFailedLogin(t, user)
	recordFailedLogin(t, user)

	// One failure left until the ban, so only one check at a time.
	_, allowed := beginCheck(t, user)
	CheckTestBool(t, true, allowed)
	_, allowed = beginCheck(t, user)
	CheckTestBool(t, false, allowed)
}

func TestLoginServiceAbandonedCredentialChecksExpire(t *testing.T) {
	user := createLoginTestUser(t)
	for i := 0; i < 3; i++ {
		beginCheck(t, user)
	}
	if _, err := GetDatabase().DB().Exec("UPDATE auth_reservations SET created = $2 WHERE user_id = $1",
		user.ID, time.Now().Add(-2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	_, allowed := beginCheck(t, user)
	CheckTestBool(t, true, allowed)
}

func TestLoginServiceNoCredentialChecksForDisabledUser(t *testing.T) {
	user := createLoginTestUser(t)
	user.Disabled = true
	GetUserRepository().Update(user)

	_, allowed := beginCheck(t, user)
	CheckTestBool(t, false, allowed)
}

func TestLoginServiceCreateSession(t *testing.T) {
	user := createLoginTestUser(t)

	session, err := GetAuthService().CreateLoginSession(user, "Test")
	if err != nil {
		t.Fatal(err)
	}
	CheckStringNotEmpty(t, session.ID)
}

func TestLoginServiceNoSessionAfterPasswordChange(t *testing.T) {
	user := createLoginTestUser(t)
	stale := *user
	user.HashedPassword = NullString(GetUserRepository().GetHashedPassword("N3w!Passw0rd"))
	GetUserRepository().Update(user)

	_, err := GetAuthService().CreateLoginSession(&stale, "Test")
	CheckTestBool(t, true, errors.Is(err, ErrLoginCredentialsChanged))
	CheckTestBool(t, false, errors.Is(err, ErrLoginNoLongerValid))
	CheckTestString(t, AuthErrorCredentialsChanged, GetLoginSessionErrorCode(err))
	count, _ := GetSessionRepository().GetActiveSessionCount(user)
	CheckTestInt(t, 0, count)
}

func TestLoginServiceNoSessionAfterEmailChange(t *testing.T) {
	user := createLoginTestUser(t)
	stale := *user
	user.Email = "renamed@test.com"
	GetUserRepository().Update(user)

	_, err := GetAuthService().CreateLoginSession(&stale, "Test")
	CheckTestBool(t, true, errors.Is(err, ErrLoginCredentialsChanged))
	CheckTestBool(t, false, errors.Is(err, ErrLoginNoLongerValid))
	CheckTestString(t, AuthErrorCredentialsChanged, GetLoginSessionErrorCode(err))
	count, _ := GetSessionRepository().GetActiveSessionCount(user)
	CheckTestInt(t, 0, count)
}

func TestLoginServiceNoSessionForDisabledUser(t *testing.T) {
	user := createLoginTestUser(t)
	stale := *user
	user.Disabled = true
	GetUserRepository().Update(user)

	_, err := GetAuthService().CreateLoginSession(&stale, "Test")
	CheckTestBool(t, true, errors.Is(err, ErrLoginNoLongerValid))
	CheckTestBool(t, false, errors.Is(err, ErrLoginCredentialsChanged))
	CheckTestString(t, AuthErrorUserDisabled, GetLoginSessionErrorCode(err))
}

func TestLoginServiceVerifyTotpCode(t *testing.T) {
	user := createLoginTestUser(t)
	secret := "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	encrypted, err := EncryptString(secret)
	if err != nil {
		t.Fatal(err)
	}
	user.TotpSecret = NullString(encrypted)
	code, err := totp.GenerateCodeCustom(secret, time.Now(), *TotpOptions)
	if err != nil {
		t.Fatal(err)
	}

	errorCode, _ := GetAuthService().VerifyTotpCode(user, "abcdef")
	CheckTestString(t, AuthErrorTotpInvalid, errorCode)
	errorCode, _ = GetAuthService().VerifyTotpCode(user, " "+code)
	CheckTestString(t, "", errorCode)
	errorCode, _ = GetAuthService().VerifyTotpCode(user, code)
	CheckTestString(t, AuthErrorTotpReplay, errorCode)
}
