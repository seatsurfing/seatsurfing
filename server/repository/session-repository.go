package repository

import (
	"database/sql"
	"strings"
	"sync"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
)

type SessionRepository struct {
}

type Session struct {
	ID           string
	UserID       string
	Device       string
	Created      time.Time
	LastActivity time.Time
	ExpiresAt    time.Time
}

type SessionCreationRefusalReason int

const (
	SessionCreationRefusalNone SessionCreationRefusalReason = iota
	SessionCreationRefusalDisabled
	SessionCreationRefusalCredentialsChanged
)

var sesionRepository *SessionRepository
var sessionRepositoryOnce sync.Once

func GetSessionRepository() *SessionRepository {
	sessionRepositoryOnce.Do(func() {
		sesionRepository = &SessionRepository{}
		_, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS sessions (" +
			"id uuid DEFAULT uuid_generate_v4(), " +
			"user_id uuid NOT NULL, " +
			"device VARCHAR NOT NULL, " +
			"created TIMESTAMP NOT NULL, " +
			"last_activity TIMESTAMP NOT NULL DEFAULT NOW(), " +
			"expires_at TIMESTAMP NOT NULL DEFAULT (NOW() + INTERVAL '90 days'), " +
			"PRIMARY KEY (id))")
		if err != nil {
			panic(err)
		}
		if _, err = GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id)"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at)"); err != nil {
			panic(err)
		}
	})
	return sesionRepository
}

func (r *SessionRepository) RunSchemaUpgrade(curVersion, targetVersion int) {
	// no schema changes yet
}

func (r *SessionRepository) Create(e *Session) error {
	return r.insert(GetDatabase().DB(), e)
}

// CreateIfCredentialsUnchanged creates a session for a login which has verified
// the credentials of user. It returns false and the refusal reason without
// creating a session if the user has been disabled or the password or e-mail
// address has been changed since user was read. The user row stays locked until
// the session is committed, so a credential change either happens before this
// check or deletes the new session afterwards (which is why sessions must only
// be deleted after the credential is updated). The e-mail comparison closes a
// race where an in-flight SSO login reads the user before an admin changes the
// address, then creates a session after the old sessions were revoked — the
// previous identity would otherwise retain access to the renamed account.
// Session limit enforcement (count + evict oldest) happens within the same
// locked transaction so concurrent logins can't both observe a stale count and
// evict each other's freshly created sessions.
func (r *SessionRepository) CreateIfCredentialsUnchanged(e *Session, user *User, maxSessions int) (bool, SessionCreationRefusalReason, error) {
	tx, err := GetDatabase().DB().Begin()
	if err != nil {
		return false, SessionCreationRefusalNone, err
	}
	defer tx.Rollback()
	var disabled bool
	var password NullString
	var email string
	if err := tx.QueryRow("SELECT disabled, password, email FROM users WHERE id = $1 FOR NO KEY UPDATE", user.ID).Scan(&disabled, &password, &email); err != nil {
		return false, SessionCreationRefusalNone, err
	}
	if disabled {
		return false, SessionCreationRefusalDisabled, nil
	}
	if password != user.HashedPassword || !strings.EqualFold(email, user.Email) {
		return false, SessionCreationRefusalCredentialsChanged, nil
	}
	if err := r.insert(tx, e); err != nil {
		return false, SessionCreationRefusalNone, err
	}
	if maxSessions > 0 {
		var count int
		if err := tx.QueryRow("SELECT COUNT(*) FROM sessions WHERE user_id = $1 AND expires_at > NOW()", user.ID).Scan(&count); err != nil {
			return false, SessionCreationRefusalNone, err
		}
		if count > maxSessions {
			if _, err := tx.Exec(
				"WITH oldest_session AS ("+
					"SELECT id FROM sessions WHERE user_id = $1 AND expires_at > NOW() AND id <> $2 "+
					"ORDER BY last_activity ASC LIMIT 1"+
					") "+
					"DELETE FROM sessions WHERE id IN (SELECT id FROM oldest_session)",
				user.ID, e.ID); err != nil {
				return false, SessionCreationRefusalNone, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return false, SessionCreationRefusalNone, err
	}
	return true, SessionCreationRefusalNone, nil
}

func (r *SessionRepository) insert(db interface {
	QueryRow(query string, args ...any) *sql.Row
}, e *Session) error {
	var id string
	if e.ExpiresAt.IsZero() {
		e.ExpiresAt = time.Now().Add(90 * 24 * time.Hour) // 90 days default
	}
	if e.LastActivity.IsZero() {
		e.LastActivity = e.Created
	}
	err := db.QueryRow("INSERT INTO sessions "+
		"(user_id, device, created, last_activity, expires_at) "+
		"VALUES ($1, $2, $3, $4, $5) "+
		"RETURNING id",
		e.UserID, e.Device, e.Created, e.LastActivity, e.ExpiresAt).Scan(&id)
	if err != nil {
		return err
	}
	e.ID = id
	return nil
}

func (r *SessionRepository) GetOne(id string) (*Session, error) {
	e := &Session{}
	err := GetDatabase().DB().QueryRow("SELECT id, user_id, device, created, last_activity, expires_at "+
		"FROM sessions "+
		"WHERE id = $1 AND expires_at > NOW()",
		id).Scan(&e.ID, &e.UserID, &e.Device, &e.Created, &e.LastActivity, &e.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *SessionRepository) GetOfUser(u *User) ([]*Session, error) {
	rows, err := GetDatabase().DB().Query("SELECT id, user_id, device, created, last_activity, expires_at "+
		"FROM sessions "+
		"WHERE user_id = $1 AND expires_at > NOW() "+
		"ORDER BY last_activity DESC",
		u.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*Session
	for rows.Next() {
		e := &Session{}
		err := rows.Scan(&e.ID, &e.UserID, &e.Device, &e.Created, &e.LastActivity, &e.ExpiresAt)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, e)
	}
	return sessions, nil
}

func (r *SessionRepository) Delete(e *Session) error {
	_, err := GetDatabase().DB().Exec("WITH deleted_rows as ("+
		"DELETE FROM sessions WHERE id = $1 RETURNING id) "+
		"DELETE FROM refresh_tokens WHERE session_id IN (SELECT id::uuid FROM deleted_rows)", e.ID)
	return err
}

func (r *SessionRepository) DeleteOfUser(u *User) error {
	return r.deleteOfUser(GetDatabase().DB(), u.ID)
}

func (r *SessionRepository) deleteOfUser(db sqlExecutor, userID string) error {
	_, err := db.Exec("WITH deleted_rows as ("+
		"DELETE FROM sessions WHERE user_id = $1 RETURNING id) "+
		"DELETE FROM refresh_tokens WHERE session_id IN (SELECT id::uuid FROM deleted_rows)", userID)
	return err
}

func (r *SessionRepository) UpdateActivity(sessionID string) error {
	_, err := GetDatabase().DB().Exec("UPDATE sessions SET last_activity = NOW() WHERE id = $1", sessionID)
	return err
}

func (r *SessionRepository) DeleteExpired() error {
	_, err := GetDatabase().DB().Exec("WITH deleted_rows as (" +
		"DELETE FROM sessions WHERE expires_at < NOW() RETURNING id) " +
		"DELETE FROM refresh_tokens WHERE session_id IN (SELECT id::uuid FROM deleted_rows)")
	return err
}

func (r *SessionRepository) GetActiveSessionCount(u *User) (int, error) {
	var count int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(*) FROM sessions WHERE user_id = $1 AND expires_at > NOW()", u.ID).Scan(&count)
	return count, err
}
