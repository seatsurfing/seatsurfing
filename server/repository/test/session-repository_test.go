package test

import (
	"strings"
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

// TestSessionRepositoryCreateIfCredentialsUnchangedEmailChanged verifies that
// a session cannot be created from a stale user snapshot after the account's
// e-mail address was changed. This closes a TOCTOU race where an in-flight
// SSO login reads the user before an admin renames the account, then creates
// a session after the old sessions were revoked — the previous identity would
// otherwise retain access to the renamed account.
func TestSessionRepositoryCreateIfCredentialsUnchangedEmailChanged(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	// Simulate an in-flight login: the user is read before the e-mail change.
	stale, err := GetUserRepository().GetOne(user.ID)
	CheckTestIsNil(t, err)

	// Admin changes the e-mail address (session revocation happens in the
	// router; here we only need the credential change itself).
	updated := *stale
	updated.Email = "renamed@test.com"
	CheckTestIsNil(t, GetUserRepository().Update(&updated))

	// Session creation from the pre-update snapshot must be refused.
	session := &Session{UserID: user.ID, Device: "test", Created: time.Now().UTC()}
	created, refusalReason, err := GetSessionRepository().CreateIfCredentialsUnchanged(session, stale, 0)
	CheckTestIsNil(t, err)
	CheckTestBool(t, false, created)
	CheckTestInt(t, int(SessionCreationRefusalCredentialsChanged), int(refusalReason))

	// Control: a fresh snapshot of the same user can still create a session.
	fresh, err := GetUserRepository().GetOne(user.ID)
	CheckTestIsNil(t, err)
	session2 := &Session{UserID: user.ID, Device: "test", Created: time.Now().UTC()}
	created, refusalReason, err = GetSessionRepository().CreateIfCredentialsUnchanged(session2, fresh, 0)
	CheckTestIsNil(t, err)
	CheckTestBool(t, true, created)
	CheckTestInt(t, int(SessionCreationRefusalNone), int(refusalReason))
}

// TestSessionRepositoryCreateIfCredentialsUnchangedEmailCaseOnly verifies that
// the e-mail comparison ignores casing in the login snapshot.
func TestSessionRepositoryCreateIfCredentialsUnchangedEmailCaseOnly(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	stale, err := GetUserRepository().GetOne(user.ID)
	CheckTestIsNil(t, err)
	snapshot := *stale
	snapshot.Email = strings.ToUpper(stale.Email)

	session := &Session{UserID: user.ID, Device: "test", Created: time.Now().UTC()}
	created, refusalReason, err := GetSessionRepository().CreateIfCredentialsUnchanged(session, &snapshot, 0)
	CheckTestIsNil(t, err)
	CheckTestBool(t, true, created)
	CheckTestInt(t, int(SessionCreationRefusalNone), int(refusalReason))
}

func TestSessionRepositoryCreateIfCredentialsUnchangedDisabled(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	stale, err := GetUserRepository().GetOne(user.ID)
	CheckTestIsNil(t, err)
	updated := *stale
	updated.Disabled = true
	CheckTestIsNil(t, GetUserRepository().Update(&updated))

	session := &Session{UserID: user.ID, Device: "test", Created: time.Now().UTC()}
	created, refusalReason, err := GetSessionRepository().CreateIfCredentialsUnchanged(session, stale, 0)
	CheckTestIsNil(t, err)
	CheckTestBool(t, false, created)
	CheckTestInt(t, int(SessionCreationRefusalDisabled), int(refusalReason))
}
