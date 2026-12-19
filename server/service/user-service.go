package service

import (
	"strings"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
)

// UserInvitationLifetime is how long an invitation link stays valid.
const UserInvitationLifetime = 72 * time.Hour

// RevokeUserInvitations invalidates all outstanding invitation links of a user.
func RevokeUserInvitations(userID string) error {
	return GetAuthStateRepository().DeleteByPayloadAndType(userID, AuthInviteUser)
}

// CreateUserInvitation issues a new invitation link for the user. Earlier
// invitations are revoked first, so a user has at most one live invitation.
// The invitation is bound to the user's current e-mail address.
func CreateUserInvitation(user *User) (*AuthState, error) {
	if err := RevokeUserInvitations(user.ID); err != nil {
		return nil, err
	}
	state := &AuthState{
		Expiry:        time.Now().Add(UserInvitationLifetime),
		AuthStateType: AuthInviteUser,
		Payload:       user.ID,
		Key:           strings.ToLower(user.Email),
	}
	if err := GetAuthStateRepository().Create(state); err != nil {
		return nil, err
	}
	return state, nil
}

// IsUserInvitationValidFor reports whether the invitation state may be used
// for the given user: it must have been issued for the user's current e-mail
// address. States without a bound address (issued before binding was
// introduced) are accepted; they are revoked when the address changes.
func IsUserInvitationValidFor(state *AuthState, user *User) bool {
	return state.Key == "" || state.Key == strings.ToLower(user.Email)
}

// CanChangeAccountType reports whether an existing account may be switched to
// the requested type. Persons and service accounts can't be converted into one
// another; switching between read-only and read-write service accounts is allowed.
func CanChangeAccountType(current AccountType, requested AccountType) bool {
	return current.IsServiceAccount() == requested.IsServiceAccount()
}

// CanUsePasskeys reports whether the account's authentication method is local
// password based. Passkeys are a local-credential feature: they may only be
// registered and used by person accounts that own a password and are not bound
// to an external identity provider.
func CanUsePasskeys(user *User) bool {
	return user.HashedPassword != "" && user.AuthProviderID == ""
}

// CanSetPassword reports whether the acting user may write a password for the
// target account. When passwordLoginDisabled is set (DISABLE_PASSWORD_LOGIN)
// no password may be set for person accounts. Self-service writes must not
// switch an IdP-bound or invitation-pending account to password authentication;
// that is an administrative decision.
func CanSetPassword(target *User, self bool, passwordLoginDisabled bool) bool {
	if target.AccountType.IsServiceAccount() {
		return true
	}
	if passwordLoginDisabled {
		return false
	}
	if self && (target.PasswordPending || target.AuthProviderID != "") {
		return false
	}
	return true
}
