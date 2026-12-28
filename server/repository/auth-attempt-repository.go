package repository

import (
	"database/sql"
	"errors"
	"strconv"
	"sync"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/config"
)

type AuthAttemptRepository struct {
}

type AuthAttempt struct {
	ID               string
	OrganizationID   string
	UserID           string
	Email            string
	Timestamp        time.Time
	Successful       bool
	Method           string
	AuthProviderID   string
	AuthProviderName string
	ErrorCode        string
	ErrorDetail      string
	Device           string
}

const (
	AuthMethodPassword   = "password"
	AuthMethodTOTP       = "totp"
	AuthMethodPasskey    = "passkey"
	AuthMethodPasskey2FA = "passkey_2fa"
	AuthMethodOAuth      = "oauth"
)

const (
	AuthErrorUserNotFound          = "user_not_found"
	AuthErrorPasswordPending       = "password_pending"
	AuthErrorNoPasswordSet         = "no_password_set"
	AuthErrorBoundToAuthProvider   = "bound_to_auth_provider"
	AuthErrorUserDisabled          = "user_disabled"
	AuthErrorCredentialsChanged    = "credentials_changed"
	AuthErrorServiceAccount        = "service_account"
	AuthErrorWrongPassword         = "wrong_password"
	AuthErrorPasswordUpdateReq     = "password_update_required"
	AuthErrorTotpMissing           = "totp_missing"
	AuthErrorTotpReplay            = "totp_replay"
	AuthErrorTotpInvalid           = "totp_invalid"
	AuthErrorPasskeyStateInvalid   = "passkey_state_invalid"
	AuthErrorPasskeyAssertion      = "passkey_assertion_invalid"
	AuthErrorPasskeyCloneDetected  = "passkey_clone_detected"
	AuthErrorIdpProviderNotFound   = "idp_provider_not_found"
	AuthErrorIdpConfigInvalid      = "idp_config_invalid"
	AuthErrorIdpStateInvalid       = "idp_state_invalid"
	AuthErrorIdpCodeExchangeFailed = "idp_code_exchange_failed"
	AuthErrorIdpUserinfoFailed     = "idp_userinfo_failed"
	AuthErrorIdpAttributeMapping   = "idp_attribute_mapping_failed"
	AuthErrorIdpProviderMismatch   = "idp_provider_mismatch"
	AuthErrorIdpSubjectMismatch    = "idp_subject_mismatch"
	AuthErrorIdpEmailUnverified    = "idp_email_unverified"
	AuthErrorUserLimitReached      = "user_limit_reached"
	AuthErrorUserCreateFailed      = "user_create_failed"
	AuthErrorOrgMismatch           = "org_mismatch"
	AuthErrorInternal              = "internal_error"
	AuthErrorTooManyAttempts       = "too_many_attempts"
)

const maxAuthErrorDetailLength = 2000

type AuthEvent struct {
	User           *User
	OrganizationID string
	Email          string
	AuthProviderID string
	Method         string
	Successful     bool
	ErrorCode      string
	ErrorDetail    string
	Device         string
	BanCheck       bool
}

type AuthAttemptFilter struct {
	OrganizationID string
	Start          time.Time
	End            time.Time
	EmailLike      string
	Method         string
	ErrorCode      string
	Successful     *bool
}

var authAttemptRepository *AuthAttemptRepository
var authAttemptRepositoryOnce sync.Once

func GetAuthAttemptRepository() *AuthAttemptRepository {
	authAttemptRepositoryOnce.Do(func() {
		authAttemptRepository = &AuthAttemptRepository{}
		_, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS auth_attempts (" +
			"id uuid DEFAULT uuid_generate_v4(), " +
			"user_id uuid NULL, " +
			"email VARCHAR NOT NULL, " +
			"timestamp TIMESTAMP NOT NULL, " +
			"successful BOOLEAN, " +
			"PRIMARY KEY (id))")
		if err != nil {
			panic(err)
		}
		_, err = GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_auth_attempts_user_id ON auth_attempts(user_id)")
		if err != nil {
			panic(err)
		}
		_, err = GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_auth_attempts_email ON auth_attempts(email)")
		if err != nil {
			panic(err)
		}
	})
	return authAttemptRepository
}

func (r *AuthAttemptRepository) RunSchemaUpgrade(curVersion, targetVersion int) {
	if curVersion < 50 {
		_, err := GetDatabase().DB().Exec("ALTER TABLE auth_attempts " +
			"ADD COLUMN IF NOT EXISTS organization_id uuid NULL, " +
			"ADD COLUMN IF NOT EXISTS method VARCHAR NOT NULL DEFAULT '', " +
			"ADD COLUMN IF NOT EXISTS auth_provider_id uuid NULL, " +
			"ADD COLUMN IF NOT EXISTS error_code VARCHAR NOT NULL DEFAULT '', " +
			"ADD COLUMN IF NOT EXISTS error_detail VARCHAR NOT NULL DEFAULT '', " +
			"ADD COLUMN IF NOT EXISTS device VARCHAR NOT NULL DEFAULT ''")
		if err != nil {
			panic(err)
		}
		_, err = GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_auth_attempts_org_ts ON auth_attempts(organization_id, timestamp DESC)")
		if err != nil {
			panic(err)
		}
		// columns are added by GetAuthAttemptRepository(); backfill org for existing rows
		if _, err := GetDatabase().DB().Exec("UPDATE auth_attempts a SET organization_id = u.organization_id " +
			"FROM users u WHERE a.user_id = u.id AND a.organization_id IS NULL"); err != nil {
			panic(err)
		}
	}
	if curVersion < 73 {
		// Credential checks which are currently being evaluated, see ReserveCheck.
		if _, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS auth_reservations (" +
			"id uuid DEFAULT uuid_generate_v4(), " +
			"user_id uuid NOT NULL, " +
			"created TIMESTAMP NOT NULL, " +
			"PRIMARY KEY (id))"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_auth_reservations_user_id ON auth_reservations(user_id)"); err != nil {
			panic(err)
		}
	}
}

func (r *AuthAttemptRepository) Create(e *AuthAttempt) error {
	var id string
	err := GetDatabase().DB().QueryRow("INSERT INTO auth_attempts "+
		"(organization_id, user_id, email, timestamp, successful, method, auth_provider_id, error_code, error_detail, device) "+
		"VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) "+
		"RETURNING id",
		CheckNullUUID(NullUUID(e.OrganizationID)), CheckNullUUID(NullUUID(e.UserID)), e.Email, e.Timestamp, e.Successful,
		e.Method, CheckNullUUID(NullUUID(e.AuthProviderID)), e.ErrorCode, e.ErrorDetail, e.Device).Scan(&id)
	if err != nil {
		return err
	}
	e.ID = id
	return nil
}

func (r *AuthAttemptRepository) RecordAuthEvent(e *AuthEvent) error {
	attempt := &AuthAttempt{
		OrganizationID: e.OrganizationID,
		Email:          e.Email,
		Timestamp:      time.Now(),
		Successful:     e.Successful,
		Method:         e.Method,
		AuthProviderID: e.AuthProviderID,
		ErrorCode:      e.ErrorCode,
		ErrorDetail:    e.ErrorDetail,
		Device:         e.Device,
	}
	if e.User != nil {
		attempt.UserID = e.User.ID
		attempt.OrganizationID = e.User.OrganizationID
		if attempt.Email == "" {
			attempt.Email = e.User.Email
		}
	}
	if len(attempt.ErrorDetail) > maxAuthErrorDetailLength {
		attempt.ErrorDetail = attempt.ErrorDetail[:maxAuthErrorDetailLength]
	}
	if err := r.Create(attempt); err != nil {
		return err
	}
	if e.BanCheck && e.User != nil {
		if err := r.checkBanUser(e.User); err != nil {
			return err
		}
	}
	return nil
}

func (r *AuthAttemptRepository) buildFilterQuery(f *AuthAttemptFilter) (string, []interface{}) {
	where := "WHERE a.organization_id = $1 AND a.timestamp BETWEEN $2 AND $3"
	args := []interface{}{f.OrganizationID, f.Start, f.End}
	if f.EmailLike != "" {
		args = append(args, "%"+f.EmailLike+"%")
		where += " AND a.email ILIKE $" + strconv.Itoa(len(args))
	}
	if f.Method != "" {
		args = append(args, f.Method)
		where += " AND a.method = $" + strconv.Itoa(len(args))
	}
	if f.ErrorCode != "" {
		args = append(args, f.ErrorCode)
		where += " AND a.error_code = $" + strconv.Itoa(len(args))
	}
	if f.Successful != nil {
		args = append(args, *f.Successful)
		where += " AND a.successful = $" + strconv.Itoa(len(args))
	}
	return where, args
}

func (r *AuthAttemptRepository) GetFiltered(f *AuthAttemptFilter, maxResults, offset int) ([]*AuthAttempt, error) {
	where, args := r.buildFilterQuery(f)
	args = append(args, maxResults, offset)
	limitParam := strconv.Itoa(len(args) - 1)
	offsetParam := strconv.Itoa(len(args))
	rows, err := GetDatabase().DB().Query("SELECT a.id, a.organization_id, a.user_id, a.email, a.timestamp, a.successful, "+
		"a.method, a.auth_provider_id, COALESCE(p.name, ''), a.error_code, a.error_detail, a.device "+
		"FROM auth_attempts a "+
		"LEFT JOIN auth_providers p ON p.id = a.auth_provider_id "+
		where+" "+
		"ORDER BY a.timestamp DESC "+
		"LIMIT $"+limitParam+" OFFSET $"+offsetParam, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []*AuthAttempt{}
	for rows.Next() {
		e := &AuthAttempt{}
		var organizationID, userID, authProviderID NullUUID
		err = rows.Scan(&e.ID, &organizationID, &userID, &e.Email, &e.Timestamp, &e.Successful,
			&e.Method, &authProviderID, &e.AuthProviderName, &e.ErrorCode, &e.ErrorDetail, &e.Device)
		if err != nil {
			return nil, err
		}
		e.OrganizationID = string(organizationID)
		e.UserID = string(userID)
		e.AuthProviderID = string(authProviderID)
		result = append(result, e)
	}
	return result, nil
}

func (r *AuthAttemptRepository) CountFiltered(f *AuthAttemptFilter) (int, error) {
	where, args := r.buildFilterQuery(f)
	var count int
	if err := GetDatabase().DB().QueryRow("SELECT COUNT(a.id) FROM auth_attempts a "+where, args...).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *AuthAttemptRepository) DeleteAll(organizationID string) error {
	_, err := GetDatabase().DB().Exec("DELETE FROM auth_attempts WHERE organization_id = $1", organizationID)
	return err
}

func (r *AuthAttemptRepository) PurgeOld(maxAge time.Duration, batchSize int) (int, error) {
	limit := time.Now().Add(-maxAge)
	result, err := GetDatabase().DB().Exec("DELETE FROM auth_attempts WHERE id IN ("+
		"SELECT id FROM auth_attempts WHERE timestamp < $1 ORDER BY timestamp ASC LIMIT $2)",
		limit, batchSize)
	if err != nil {
		return 0, err
	}
	num, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	return int(num), nil
}

// A reservation is released as soon as its check is done. Older ones have been
// left behind by an aborted process and no longer count.
const authReservationTimeout = time.Minute

// failedAttemptsSQL counts the failed attempts of user $1 which are relevant for
// a ban. Its parameters are those returned by failedAttemptsArgs. Only methods
// that can actually trigger a ban (password, TOTP, passkey) are counted, plus
// legacy rows recorded before the method column existed. OAuth failures are
// persisted for the audit log but must not contribute to banning a user out of
// password login. Admission refusals (too many parallel attempts) are also
// excluded since no credentials were evaluated for them.
const failedAttemptsSQL = "SELECT COUNT(id) FROM auth_attempts " +
	"WHERE user_id = $1 AND successful = FALSE " +
	"AND (method = '' OR method IN ($2, $3, $4, $5)) " +
	"AND error_code != '" + AuthErrorTooManyAttempts + "' " +
	"AND timestamp > $6 AND timestamp > $7"

func (r *AuthAttemptRepository) failedAttemptsArgs(userID string) []interface{} {
	var lastSuccessfulLogin time.Time
	if err := GetDatabase().DB().QueryRow("SELECT timestamp FROM auth_attempts WHERE user_id = $1 AND successful = TRUE ORDER BY timestamp DESC LIMIT 1",
		userID).Scan(&lastSuccessfulLogin); err != nil {
		lastSuccessfulLogin = time.Unix(0, 0)
	}
	limit := time.Now().Add(time.Second * time.Duration(GetConfig().LoginProtectionSlidingWindowSeconds*-1))
	return []interface{}{userID, AuthMethodPassword, AuthMethodTOTP, AuthMethodPasskey, AuthMethodPasskey2FA, limit, lastSuccessfulLogin}
}

// ReserveCheck must be called before a password or one-time code of a user is
// evaluated. It limits the number of checks running at the same time to the
// number of failures left until the user gets banned, so parallel requests
// can't get more guesses evaluated than sequential ones. At least one check is
// always possible for an enabled user, e.g. after a ban has expired.
//
// An empty ID without an error means the check must not take place. The
// reservation has to be released with ReleaseCheck after the result of the
// check has been recorded.
func (r *AuthAttemptRepository) ReserveCheck(userID string) (string, error) {
	// Read before the transaction so it doesn't need a second connection while
	// holding the row lock. A login succeeding in between only makes the limit
	// stricter.
	now := time.Now()
	args := append(r.failedAttemptsArgs(userID), GetConfig().LoginProtectionMaxFails, now)

	tx, err := GetDatabase().DB().Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// The row lock serializes concurrent reservations of the same user.
	var disabled bool
	if err := tx.QueryRow("SELECT disabled FROM users WHERE id = $1 FOR NO KEY UPDATE", userID).Scan(&disabled); err != nil {
		return "", err
	}
	if disabled {
		return "", nil
	}
	if _, err := tx.Exec("DELETE FROM auth_reservations WHERE user_id = $1 AND created < $2", userID, now.Add(-authReservationTimeout)); err != nil {
		return "", err
	}
	// Pending and failed checks are counted in one statement: a check which is
	// recorded and released in between must not be missed by both counts.
	var id string
	err = tx.QueryRow("INSERT INTO auth_reservations (user_id, created) "+
		"SELECT $1, $9 WHERE (SELECT COUNT(id) FROM auth_reservations WHERE user_id = $1) < "+
		"GREATEST(1, $8 - ("+failedAttemptsSQL+")) "+
		"RETURNING id", args...).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return id, nil
}

func (r *AuthAttemptRepository) ReleaseCheck(reservationID string) error {
	_, err := GetDatabase().DB().Exec("DELETE FROM auth_reservations WHERE id = $1", reservationID)
	return err
}

func (r *AuthAttemptRepository) checkBanUser(user *User) error {
	banExpiry := time.Now().Add(time.Minute * time.Duration(GetConfig().LoginProtectionBanMinutes))
	// Evaluate the failed-attempt count and apply the ban in a single statement
	// so concurrent logins for the same user can't each read a stale count and
	// either miss the threshold or independently (and redundantly) disable the
	// user. Postgres locks the target row per-statement, so concurrent calls
	// for the same user serialize and each re-evaluates the subquery against
	// the latest committed data. "disabled = FALSE" makes this idempotent.
	args := append(r.failedAttemptsArgs(user.ID), banExpiry, GetConfig().LoginProtectionMaxFails)
	res, err := GetDatabase().DB().Exec("UPDATE users SET disabled = TRUE, ban_expiry = $8 "+
		"WHERE id = $1 AND disabled = FALSE AND ("+failedAttemptsSQL+") >= $9",
		args...)
	if err != nil {
		return err
	}
	if numAffected, err := res.RowsAffected(); err == nil && numAffected > 0 {
		user.Disabled = true
		user.BanExpiry = &banExpiry
	}
	return nil
}
