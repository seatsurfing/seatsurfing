package service

import (
	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
)

// RevokeOrgEmailChangeStates invalidates all outstanding contact e-mail
// change confirmations of an organization. A new address request revokes the
// previous ones, so a verification code sent to a mistyped address cannot be
// used after the administrator corrected the address.
func RevokeOrgEmailChangeStates(orgID string) error {
	return GetAuthStateRepository().DeleteByKeyAndType(orgID, AuthChangeOrgEmail)
}

// OrgDeletionCodeMaxAttempts is how many wrong codes an organization deletion
// confirmation tolerates before it is revoked.
const OrgDeletionCodeMaxAttempts = 5
