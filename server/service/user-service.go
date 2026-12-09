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
