package service

import (
	"errors"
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

var (
	// ErrIdpSubjectMismatch means the account is linked to another identity of
	// the auth provider than the one signing in.
	ErrIdpSubjectMismatch = errors.New("subject does not match the one linked to the user")
	// ErrIdpEmailUnverified means the auth provider does not vouch for the
	// e-mail address an account would be found or created by.
	ErrIdpEmailUnverified = errors.New("auth provider reports the e-mail address as unverified")
)

// ProviderIdentity is what an auth provider reports about who signed in,
// besides the e-mail address.
type ProviderIdentity struct {
	// Subject is the provider's stable user ID, "" if it reports none.
	Subject string
	// EmailUnverified is set if the provider explicitly says so.
	EmailUnverified bool
}

// CheckProviderIdentity decides whether the identity may sign in as the user,
// who must have been looked up by the reported e-mail address. A nil user
// stands for an account about to be created.
//
// Once a subject is linked it alone decides. Until then the e-mail address is
// all that connects the identity to the account, so it must not be unverified.
func (s *AuthService) CheckProviderIdentity(user *User, provider *AuthProvider, identity ProviderIdentity) error {
	if user != nil {
		linked, err := GetUserRepository().GetAuthSubject(user.ID)
		if err != nil {
			return err
		}
		if linked != "" {
			if linked != identity.Subject {
				return ErrIdpSubjectMismatch
			}
			return nil
		}
	}
	if identity.EmailUnverified && !provider.AllowUnverifiedEmail {
		return ErrIdpEmailUnverified
	}
	return nil
}

// LinkProviderIdentity runs CheckProviderIdentity for an existing user and
// links the subject to the account on the first login.
func (s *AuthService) LinkProviderIdentity(user *User, provider *AuthProvider, identity ProviderIdentity) error {
	if err := s.CheckProviderIdentity(user, provider, identity); err != nil {
		return err
	}
	if identity.Subject == "" {
		return nil
	}
	linked, err := GetUserRepository().BindAuthSubject(user.ID, provider.ID, identity.Subject)
	if err != nil {
		return err
	}
	if !linked {
		return ErrIdpSubjectMismatch
	}
	return nil
}

// ResetIdentitiesOnProviderChange unlinks all subjects if the provider is
// pointed at another client or endpoint. Subjects are only unique per issuer,
// and some providers (e.g. Microsoft) issue different ones per client, so
// keeping them would lock the users out.
func (s *AuthService) ResetIdentitiesOnProviderChange(before, after *AuthProvider) error {
	if before.ClientID == after.ClientID && before.AuthURL == after.AuthURL &&
		before.TokenURL == after.TokenURL && before.UserInfoURL == after.UserInfoURL {
		return nil
	}
	return GetUserRepository().ResetAuthSubjects(before.ID)
}
