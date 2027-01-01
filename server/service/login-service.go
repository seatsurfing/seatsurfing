package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

// ErrLoginNoLongerValid and ErrLoginCredentialsChanged report why a login
// could not create a session after its credentials were verified.
var (
	ErrLoginNoLongerValid      = errors.New("account disabled during login")
	ErrLoginCredentialsChanged = errors.New("credentials changed during login")
)

func GetLoginSessionErrorCode(err error) string {
	switch {
	case errors.Is(err, ErrLoginCredentialsChanged):
		return AuthErrorCredentialsChanged
	case errors.Is(err, ErrLoginNoLongerValid):
		return AuthErrorUserDisabled
	default:
		return ""
	}
}

var TotpOptions *totp.ValidateOpts = &totp.ValidateOpts{
	Period:    30,
	Skew:      1,
	Digits:    6,
	Algorithm: otp.AlgorithmSHA1, // SHA1
}

// totpReplayCache holds the codes which have been used for a login.
type totpReplayCache struct {
	mu    sync.Mutex
	codes map[string]time.Time
}

var usedTotpCodes = &totpReplayCache{
	codes: make(map[string]time.Time),
}

// claim marks the code as used. It returns false if it already was, checking and
// marking in one step so parallel logins can't both use the same code.
func (c *totpReplayCache) claim(userID, code string) bool {
	hash := sha256.Sum256([]byte(userID + ":" + code))
	key := hex.EncodeToString(hash[:])

	c.mu.Lock()
	defer c.mu.Unlock()

	// Clean up old entries (older than 90 seconds)
	cutoff := time.Now().Add(-90 * time.Second)
	for k, used := range c.codes {
		if used.Before(cutoff) {
			delete(c.codes, k)
		}
	}
	if _, exists := c.codes[key]; exists {
		return false
	}
	c.codes[key] = time.Now()
	return true
}

// BeginCredentialCheck must be called before a password or one-time code of user
// is evaluated. If allowed is false, it must not be evaluated. Otherwise, done
// must be called once the result has been recorded.
func (s *AuthService) BeginCredentialCheck(user *User) (done func(), allowed bool, err error) {
	id, err := GetAuthAttemptRepository().ReserveCheck(user.ID)
	if err != nil || id == "" {
		return nil, false, err
	}
	return func() {
		if err := GetAuthAttemptRepository().ReleaseCheck(id); err != nil {
			log.Println("Error releasing credential check: " + err.Error())
		}
	}, true, nil
}

func (s *AuthService) CheckServiceAccountPassword(user *User, password, device string) (bool, error) {
	done, allowed, err := s.BeginCredentialCheck(user)
	if err != nil {
		return false, err
	}
	recordEvent := func(successful bool, errorCode string, banCheck bool) {
		err := GetAuthAttemptRepository().RecordAuthEvent(&AuthEvent{
			User:       user,
			Method:     AuthMethodPassword,
			Successful: successful,
			ErrorCode:  errorCode,
			Device:     device,
			BanCheck:   banCheck,
		})
		if err != nil {
			log.Println("Error recording auth event: " + err.Error())
		}
	}
	if !allowed {
		recordEvent(false, AuthErrorTooManyAttempts, false)
		return false, nil
	}
	defer done()
	if !GetUserRepository().CheckPassword(string(user.HashedPassword), password) {
		recordEvent(false, AuthErrorWrongPassword, true)
		return false, nil
	}
	recordEvent(true, "", true)
	return true, nil
}

// VerifyTotpCode checks the one-time code of a login and consumes it. It returns
// an empty errorCode if the code is accepted, and an AuthError* code otherwise.
func (s *AuthService) VerifyTotpCode(user *User, code string) (errorCode string, err error) {
	// The TOTP library ignores surrounding whitespace, so the replay check has
	// to do the same.
	code = strings.TrimSpace(code)
	secret, err := DecryptString(string(user.TotpSecret))
	if err != nil {
		return AuthErrorInternal, errors.New("failed to decrypt TOTP secret: " + err.Error())
	}
	valid, err := totp.ValidateCustom(code, secret, time.Now(), *TotpOptions)
	if err != nil || !valid {
		return AuthErrorTotpInvalid, err
	}
	if !usedTotpCodes.claim(user.ID, code) {
		return AuthErrorTotpReplay, nil
	}
	return "", nil
}

// CreateLoginSession creates a session for user after a successful login,
// removing the least recently used one if the limit of sessions is exceeded.
// The limit enforcement happens atomically within the same per-user locked
// transaction as the insert. It returns a refusal error if the login must not
// succeed anymore.
func (s *AuthService) CreateLoginSession(user *User, device string) (*Session, error) {
	session := &Session{
		UserID:  user.ID,
		Device:  device,
		Created: time.Now().UTC(),
	}
	maxSessions := 10
	if maxSessionsConfig := GetConfig().MaxSessionsPerUser; maxSessionsConfig > 0 {
		maxSessions = maxSessionsConfig
	}
	created, refusalReason, err := GetSessionRepository().CreateIfCredentialsUnchanged(session, user, maxSessions)
	if err != nil {
		return nil, err
	}
	if !created {
		switch refusalReason {
		case SessionCreationRefusalDisabled:
			return nil, ErrLoginNoLongerValid
		case SessionCreationRefusalCredentialsChanged:
			return nil, ErrLoginCredentialsChanged
		default:
			return nil, errors.New("session creation refused without a reason")
		}
	}
	return session, nil
}
