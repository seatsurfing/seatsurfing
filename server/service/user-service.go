package service

import (
	. "github.com/seatsurfing/seatsurfing/server/api"
)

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
