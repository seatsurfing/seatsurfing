package service

import (
	"net/url"
	"strings"
	"sync"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
)

// AuthService holds authentication-related business rules shared by the
// login entry points.
type AuthService struct{}

var authService *AuthService
var authServiceOnce sync.Once

func GetAuthService() *AuthService {
	authServiceOnce.Do(func() {
		authService = &AuthService{}
	})
	return authService
}

// IsBoundToAuthProvider reports whether the user's configured authentication
// method is the given auth provider. A user without an auth provider binding
// uses another authentication method (e.g. password) and must not be able to
// sign in via an identity provider; the binding is only ever set explicitly by
// an administrator or when the account is created through that provider.
func (s *AuthService) IsBoundToAuthProvider(user *User, provider *AuthProvider) bool {
	if user == nil || provider == nil {
		return false
	}
	bound := string(user.AuthProviderID)
	if bound == "" || bound == GetSettingsRepository().GetNullUUID() {
		return false
	}
	return bound == provider.ID
}

// ClientSecretMustBeReentered reports whether a stored client secret may no
// longer be reused because the token endpoint it is sent to moves to another
// origin. Unparseable URLs count as a change.
func (s *AuthService) ClientSecretMustBeReentered(oldTokenURL, newTokenURL string) bool {
	oldOrigin, ok1 := urlOrigin(oldTokenURL)
	newOrigin, ok2 := urlOrigin(newTokenURL)
	return !ok1 || !ok2 || oldOrigin != newOrigin
}

func urlOrigin(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Host)
	if (scheme == "https" && u.Port() == "443") || (scheme == "http" && u.Port() == "80") {
		host = strings.TrimSuffix(host, ":"+u.Port())
	}
	return scheme + "://" + host, true
}
