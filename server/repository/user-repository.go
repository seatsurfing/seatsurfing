package repository

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"

	. "github.com/seatsurfing/seatsurfing/server/api"
)

// ErrNoActiveAdmin is returned if a change would leave an organization without
// an active administrator.
var ErrNoActiveAdmin = errors.New("organization would be left without an active administrator")

// sqlExecutor is implemented by both the database and a transaction.
type sqlExecutor interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

type UserStore struct {
}

var userRepository *UserStore
var userRepositoryOnce sync.Once

func GetUserRepository() *UserStore {
	userRepositoryOnce.Do(func() {
		userRepository = &UserStore{}
		_, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS users (" +
			"id uuid DEFAULT uuid_generate_v4(), " +
			"organization_id uuid NOT NULL, " +
			"email VARCHAR NOT NULL, " +
			"org_admin boolean NOT NULL DEFAULT FALSE, " +
			"super_admin boolean NOT NULL DEFAULT FALSE, " +
			"PRIMARY KEY (id))")
		if err != nil {
			panic(err)
		}
		_, err = GetDatabase().DB().Exec("CREATE UNIQUE INDEX IF NOT EXISTS users_email ON users(email)")
		if err != nil {
			panic(err)
		}
	})
	return userRepository
}

func (r *UserStore) RunSchemaUpgrade(curVersion, targetVersion int) {
	if curVersion < 1 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS password VARCHAR, " +
			"ADD COLUMN IF NOT EXISTS auth_provider_id uuid"); err != nil {
			panic(err)
		}
	}
	if curVersion < 2 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ALTER COLUMN id SET DEFAULT uuid_generate_v4()"); err != nil {
			panic(err)
		}
	}
	if curVersion < 7 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS atlassian_id VARCHAR"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS users_atlassian_id ON users(atlassian_id)"); err != nil {
			panic(err)
		}
	}
	if curVersion < 13 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS role INT"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("UPDATE users SET role = " + strconv.Itoa(int(UserRoleUser))); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("UPDATE users SET role = " + strconv.Itoa(int(UserRoleOrgAdmin)) + " WHERE org_admin IS TRUE"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("UPDATE users SET role = " + strconv.Itoa(int(UserRoleSuperAdmin)) + " WHERE super_admin IS TRUE"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"DROP COLUMN IF EXISTS org_admin, " +
			"DROP COLUMN IF EXISTS super_admin"); err != nil {
			panic(err)
		}
	}
	if curVersion < 14 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS disabled boolean NOT NULL DEFAULT FALSE, " +
			"ADD COLUMN IF NOT EXISTS ban_expiry TIMESTAMP NULL DEFAULT NULL"); err != nil {
			panic(err)
		}
	}
	if curVersion < 19 {
		if _, err := GetDatabase().DB().Exec("DROP INDEX IF EXISTS users_email"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE UNIQUE INDEX IF NOT EXISTS users_email ON users(email, organization_id)"); err != nil {
			panic(err)
		}
	}
	if curVersion < 26 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS firstname VARCHAR NOT NULL DEFAULT '', " +
			"ADD COLUMN IF NOT EXISTS lastname VARCHAR NOT NULL DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 28 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS last_activity_at_utc TIMESTAMP NULL DEFAULT NULL"); err != nil {
			panic(err)
		}
	}
	if curVersion < 35 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS totp_secret VARCHAR NULL"); err != nil {
			panic(err)
		}
	}
	if curVersion < 36 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS password_pending boolean NOT NULL DEFAULT FALSE"); err != nil {
			panic(err)
		}
	}
	if curVersion < 40 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS password_update_required boolean NOT NULL DEFAULT FALSE"); err != nil {
			panic(err)
		}
	}
	if curVersion < 43 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS api_token VARCHAR NULL"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE UNIQUE INDEX IF NOT EXISTS users_api_token ON users(api_token) WHERE api_token IS NOT NULL"); err != nil {
			panic(err)
		}
	}
	if curVersion < 53 {
		// The ordered role ladder is replaced by roles and permissions. What
		// remains on the user is the account type, which selects the
		// authentication mechanism rather than granting access. The role
		// repository converts the rest into role assignments, after which
		// db-updates.go drops the legacy column.
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS account_type INT NOT NULL DEFAULT 0"); err != nil {
			panic(err)
		}
		// Guarded so that an upgrade interrupted between the drop and the
		// version bump still completes on its next run.
		if legacyRoleColumnExists() {
			if _, err := GetDatabase().DB().Exec("UPDATE users SET account_type = " + strconv.Itoa(int(AccountTypeServiceAccountRO)) +
				" WHERE role = " + strconv.Itoa(int(UserRoleServiceAccountRO))); err != nil {
				panic(err)
			}
			if _, err := GetDatabase().DB().Exec("UPDATE users SET account_type = " + strconv.Itoa(int(AccountTypeServiceAccountRW)) +
				" WHERE role = " + strconv.Itoa(int(UserRoleServiceAccountRW))); err != nil {
				panic(err)
			}
		}
	}
	if curVersion < 60 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users DROP COLUMN IF EXISTS atlassian_id"); err != nil {
			panic(err)
		}
	}
	if curVersion < 71 {
		if _, err := GetDatabase().DB().Exec("UPDATE users SET firstname = '', lastname = '' WHERE account_type IN ($1, $2)",
			AccountTypeServiceAccountRO, AccountTypeServiceAccountRW); err != nil {
			panic(err)
		}
	}
	if curVersion < 72 {
		// Existing users keep NULL: their creation date is unknown.
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS created_at_utc TIMESTAMP NULL DEFAULT NULL"); err != nil {
			panic(err)
		}
	}
	if curVersion < 73 {
		// The identity provider's subject identifier. Empty until the user's
		// next SSO login links it.
		if _, err := GetDatabase().DB().Exec("ALTER TABLE users " +
			"ADD COLUMN IF NOT EXISTS auth_provider_subject VARCHAR NOT NULL DEFAULT ''"); err != nil {
			panic(err)
		}
	}
}

func (r *UserStore) Create(e *User) error {
	var id string
	createdAt := time.Now().UTC().Truncate(time.Microsecond)
	err := GetDatabase().DB().QueryRow("INSERT INTO users "+
		"(organization_id, email, account_type, password, auth_provider_id, disabled, ban_expiry, firstname, lastname, totp_secret, password_pending, password_update_required, created_at_utc) "+
		"VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) "+
		"RETURNING id",
		e.OrganizationID, strings.ToLower(e.Email), e.AccountType, CheckNullString(e.HashedPassword), CheckNullUUID(e.AuthProviderID), e.Disabled, e.BanExpiry, e.Firstname, e.Lastname, CheckNullString(e.TotpSecret), e.PasswordPending, e.PasswordUpdateRequired, createdAt).Scan(&id)
	if err != nil {
		return err
	}
	e.ID = id
	e.CreatedAtUTC = &createdAt
	GetUserPreferencesRepository().InitDefaultSettingsForUser(e.ID)

	mailNotification, _ := GetSettingsRepository().GetBool(e.OrganizationID, SettingNewUserDefaultMailNotification.Name)
	if mailNotification {
		GetUserPreferencesRepository().Set(e.ID, PreferenceMailNotifications.Name, "1")
		GetUserPreferencesRepository().Set(e.ID, PreferenceMailReminder.Name, "1")
	}
	if use24HourTime, err := GetSettingsRepository().GetBool(e.OrganizationID, SettingDefault24HourTime.Name); err == nil && !use24HourTime {
		GetUserPreferencesRepository().Set(e.ID, Preference24HourTime.Name, "0")
	}
	if dateFormat, err := GetSettingsRepository().Get(e.OrganizationID, SettingDefaultDateFormat.Name); err == nil && dateFormat != "" {
		GetUserPreferencesRepository().Set(e.ID, PreferenceDateFormat.Name, dateFormat)
	}

	for _, plg := range GetPlugins() {
		plg.OnUserCreated(e.ID)
	}
	return nil
}

func (r *UserStore) GetOne(id string) (*User, error) {
	e := &User{}
	err := GetDatabase().DB().QueryRow("SELECT id, organization_id, email, account_type, password, auth_provider_id, disabled, ban_expiry, firstname, lastname, last_activity_at_utc, totp_secret, password_pending, password_update_required, api_token, created_at_utc "+
		"FROM users "+
		"WHERE id = $1",
		id).Scan(&e.ID, &e.OrganizationID, &e.Email, &e.AccountType, &e.HashedPassword, &e.AuthProviderID, &e.Disabled, &e.BanExpiry, &e.Firstname, &e.Lastname, &e.LastActivityAtUTC, &e.TotpSecret, &e.PasswordPending, &e.PasswordUpdateRequired, &e.ApiToken, &e.CreatedAtUTC)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *UserStore) GetByEmail(organizationID string, email string) (*User, error) {
	e := &User{}
	err := GetDatabase().DB().QueryRow("SELECT id, organization_id, email, account_type, password, auth_provider_id, disabled, ban_expiry, firstname, lastname, last_activity_at_utc, totp_secret, password_pending, password_update_required, api_token, created_at_utc "+
		"FROM users "+
		"WHERE LOWER(email) = $1 AND organization_id = $2",
		strings.ToLower(email), organizationID).Scan(&e.ID, &e.OrganizationID, &e.Email, &e.AccountType, &e.HashedPassword, &e.AuthProviderID, &e.Disabled, &e.BanExpiry, &e.Firstname, &e.Lastname, &e.LastActivityAtUTC, &e.TotpSecret, &e.PasswordPending, &e.PasswordUpdateRequired, &e.ApiToken, &e.CreatedAtUTC)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *UserStore) EmailsExistInOrg(organizationID string, emails []string) (bool, error) {
	var count int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(DISTINCT LOWER(email)) "+
		"FROM users "+
		"WHERE LOWER(email) = ANY($1) AND organization_id = $2",
		pq.Array(emails), organizationID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count == len(emails), nil
}

func (r *UserStore) GetUsersWithEmail(email string) ([]*User, error) {
	var result []*User
	rows, err := GetDatabase().DB().Query("SELECT id, organization_id, email, account_type, password, auth_provider_id, disabled, ban_expiry, firstname, lastname, last_activity_at_utc, totp_secret, password_pending, password_update_required, api_token, created_at_utc "+
		"FROM users "+
		"WHERE LOWER(email) = $1",
		strings.ToLower(email))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &User{}
		err = rows.Scan(&e.ID, &e.OrganizationID, &e.Email, &e.AccountType, &e.HashedPassword, &e.AuthProviderID, &e.Disabled, &e.BanExpiry, &e.Firstname, &e.Lastname, &e.LastActivityAtUTC, &e.TotpSecret, &e.PasswordPending, &e.PasswordUpdateRequired, &e.ApiToken, &e.CreatedAtUTC)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

// GetByKeyword searches the organization's users by email, first and last name.
// Service accounts are only included if includeServiceAccounts is true.
func (r *UserStore) GetByKeyword(organizationID string, keyword string, includeServiceAccounts bool) ([]*User, error) {
	var result []*User
	rows, err := GetDatabase().DB().Query("SELECT id, organization_id, email, account_type, password, auth_provider_id, disabled, ban_expiry, firstname, lastname, last_activity_at_utc, totp_secret, password_pending, password_update_required, api_token, created_at_utc "+
		"FROM users "+
		"WHERE organization_id = $1 AND ($3 OR account_type NOT IN ($4, $5)) AND (LOWER(email) LIKE '%' || $2 || '%' OR LOWER(firstname) LIKE '%' || $2 || '%' OR LOWER(lastname) LIKE '%' || $2 || '%') "+
		"ORDER BY email", organizationID, strings.ToLower(keyword), includeServiceAccounts, AccountTypeServiceAccountRO, AccountTypeServiceAccountRW)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &User{}
		err = rows.Scan(&e.ID, &e.OrganizationID, &e.Email, &e.AccountType, &e.HashedPassword, &e.AuthProviderID, &e.Disabled, &e.BanExpiry, &e.Firstname, &e.Lastname, &e.LastActivityAtUTC, &e.TotpSecret, &e.PasswordPending, &e.PasswordUpdateRequired, &e.ApiToken, &e.CreatedAtUTC)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *UserStore) GetAll(organizationID string, maxResults int, offset int) ([]*User, error) {
	var result []*User
	rows, err := GetDatabase().DB().Query("SELECT id, organization_id, email, account_type, password, auth_provider_id, disabled, ban_expiry, firstname, lastname, last_activity_at_utc, totp_secret, password_pending, password_update_required, api_token, created_at_utc "+
		"FROM users "+
		"WHERE organization_id = $1 "+
		"ORDER BY email "+
		"LIMIT $2 OFFSET $3", organizationID, maxResults, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &User{}
		err = rows.Scan(&e.ID, &e.OrganizationID, &e.Email, &e.AccountType, &e.HashedPassword, &e.AuthProviderID, &e.Disabled, &e.BanExpiry, &e.Firstname, &e.Lastname, &e.LastActivityAtUTC, &e.TotpSecret, &e.PasswordPending, &e.PasswordUpdateRequired, &e.ApiToken, &e.CreatedAtUTC)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *UserStore) GetAllByIDs(userIDs []string) ([]*User, error) {
	var result []*User
	rows, err := GetDatabase().DB().Query("SELECT id, organization_id, email, account_type, password, auth_provider_id, disabled, ban_expiry, firstname, lastname, last_activity_at_utc, totp_secret, password_pending, password_update_required, api_token, created_at_utc "+
		"FROM users "+
		"WHERE id = ANY($1) "+
		"ORDER BY email",
		pq.Array(userIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &User{}
		err = rows.Scan(&e.ID, &e.OrganizationID, &e.Email, &e.AccountType, &e.HashedPassword, &e.AuthProviderID, &e.Disabled, &e.BanExpiry, &e.Firstname, &e.Lastname, &e.LastActivityAtUTC, &e.TotpSecret, &e.PasswordPending, &e.PasswordUpdateRequired, &e.ApiToken, &e.CreatedAtUTC)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *UserStore) UsersExistAndBelongToOrg(organizationID string, userIDs []string) (bool, error) {
	var count int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(id) "+
		"FROM users "+
		"WHERE id = ANY($1) AND organization_id = $2",
		pq.Array(userIDs), organizationID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count == len(userIDs), nil
}

func (r *UserStore) GetAllIDs() ([]string, error) {
	var result []string
	rows, err := GetDatabase().DB().Query("SELECT id " +
		"FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ID string
		err = rows.Scan(&ID)
		if err != nil {
			return nil, err
		}
		result = append(result, ID)
	}
	return result, nil
}

func (r *UserStore) GetByApiToken(tokenHash string) (*User, error) {
	e := &User{}
	err := GetDatabase().DB().QueryRow("SELECT id, organization_id, email, account_type, password, auth_provider_id, disabled, ban_expiry, firstname, lastname, last_activity_at_utc, totp_secret, password_pending, password_update_required, api_token, created_at_utc "+
		"FROM users "+
		"WHERE api_token = $1 AND account_type IN ($2, $3)",
		tokenHash, AccountTypeServiceAccountRO, AccountTypeServiceAccountRW).Scan(&e.ID, &e.OrganizationID, &e.Email, &e.AccountType, &e.HashedPassword, &e.AuthProviderID, &e.Disabled, &e.BanExpiry, &e.Firstname, &e.Lastname, &e.LastActivityAtUTC, &e.TotpSecret, &e.PasswordPending, &e.PasswordUpdateRequired, &e.ApiToken, &e.CreatedAtUTC)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *UserStore) SetApiToken(userID string, tokenHash NullString) error {
	_, err := GetDatabase().DB().Exec("UPDATE users SET api_token = $1 WHERE id = $2",
		CheckNullString(tokenHash), userID)
	return err
}

// GetAuthSubject returns the identity provider subject linked to the user, or
// "" if none is linked yet.
func (r *UserStore) GetAuthSubject(userID string) (string, error) {
	var subject string
	err := GetDatabase().DB().QueryRow("SELECT auth_provider_subject FROM users WHERE id = $1", userID).Scan(&subject)
	return subject, err
}

// BindAuthSubject links the subject to the user unless a different one is linked
// already. It reports whether the user is linked to the subject afterwards.
//
// The caller passes the e-mail address and auth provider the subject was
// reported for. Nothing is linked if either has changed in the meantime, so a
// login which is still in flight can't undo a reset. Checking and writing in one
// statement keeps two concurrent first logins from both succeeding.
func (r *UserStore) BindAuthSubject(userID, email string, provider *AuthProvider, subject string) (bool, error) {
	tx, err := GetDatabase().DB().Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	// Waits for a concurrent provider update and then sees its result
	var id string
	err = tx.QueryRow("SELECT id FROM auth_providers "+
		"WHERE id = $1 AND client_id = $2 AND auth_url = $3 AND token_url = $4 AND userinfo_url = $5 FOR SHARE",
		provider.ID, provider.ClientID, provider.AuthURL, provider.TokenURL, provider.UserInfoURL).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	res, err := tx.Exec("UPDATE users SET auth_provider_subject = $4 "+
		"WHERE id = $1 AND auth_provider_id = $2 AND LOWER(email) = $3 AND auth_provider_subject IN ('', $4)",
		userID, provider.ID, strings.ToLower(email), subject)
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows == 1, tx.Commit()
}

// UpdateLastActivity touches only last_activity_at_utc, so a login's
// housekeeping write can't blindly overwrite other fields (e.g. disabled/
// ban_expiry) that a concurrent request set on the same user row.
func (r *UserStore) UpdateLastActivity(userID string, at time.Time) error {
	_, err := GetDatabase().DB().Exec("UPDATE users SET last_activity_at_utc = $2 WHERE id = $1", userID, at)
	return err
}

// Unlock lifts a temporary lock. A permanently disabled account has no ban
// expiry and stays disabled.
func (r *UserStore) Unlock(userID string) error {
	_, err := GetDatabase().DB().Exec("UPDATE users SET disabled = FALSE, ban_expiry = NULL "+
		"WHERE id = $1 AND ban_expiry IS NOT NULL", userID)
	return err
}

// Update writes all fields of the user. Sessions of an account which is, or
// was, permanently disabled are deleted in the same transaction, so they can't
// become usable again once it is re-enabled. A temporary lock (ban expiry set)
// keeps them.
func (r *UserStore) Update(e *User) error {
	tx, err := GetDatabase().DB().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var wasDisabled bool
	err = tx.QueryRow("SELECT disabled AND ban_expiry IS NULL FROM users WHERE id = $1 FOR UPDATE", e.ID).Scan(&wasDisabled)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err := r.update(tx, e, true); err != nil {
		return err
	}
	if wasDisabled || (e.Disabled && e.BanExpiry == nil) {
		if err := GetSessionRepository().deleteOfUser(tx, e.ID); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	r.notifyUpdated(e.ID)
	return nil
}

// UpdateKeepingStatus is like Update, but leaves the disabled state, the ban
// expiry and the last activity as stored. Use it for changes to other fields,
// so that a user read earlier can't undo a concurrent disable or lock.
func (r *UserStore) UpdateKeepingStatus(e *User) error {
	if err := r.update(GetDatabase().DB(), e, false); err != nil {
		return err
	}
	r.notifyUpdated(e.ID)
	return nil
}

// SetDisabled permanently disables or re-enables a user, lifting any temporary
// lock and deleting all sessions. Disabling returns ErrNoActiveAdmin if it
// would leave the organization without an active administrator.
func (r *UserStore) SetDisabled(e *User, disabled bool) error {
	tx, err := GetDatabase().DB().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if disabled {
		// Serializes disables per organization, so two administrators can't
		// disable each other at the same time.
		if _, err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "org-admin-status:"+e.OrganizationID); err != nil {
			return err
		}
		found, err := GetUserRoleRepository().hasAdminUser(tx, e.OrganizationID, []string{e.ID})
		if err != nil {
			return err
		}
		if !found {
			return ErrNoActiveAdmin
		}
	}
	if _, err := tx.Exec("UPDATE users SET disabled = $2, ban_expiry = NULL WHERE id = $1", e.ID, disabled); err != nil {
		return err
	}
	if err := GetSessionRepository().deleteOfUser(tx, e.ID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	r.notifyUpdated(e.ID)
	return nil
}

func (r *UserStore) notifyUpdated(userID string) {
	for _, plg := range GetPlugins() {
		plg.OnUserUpdated(userID)
	}
}

func (r *UserStore) update(db sqlExecutor, e *User, writeStatus bool) error {
	_, err := db.Exec("UPDATE users SET "+
		"organization_id = $1, "+
		"email = $2, "+
		"account_type = $3, "+
		"password = $4, "+
		"auth_provider_id = $5, "+
		"disabled = CASE WHEN $16 THEN $6 ELSE disabled END, "+
		"ban_expiry = CASE WHEN $16 THEN $7::timestamp ELSE ban_expiry END, "+
		"firstname = $8, "+
		"lastname = $9, "+
		"last_activity_at_utc = CASE WHEN $16 THEN $10::timestamp ELSE last_activity_at_utc END, "+
		"totp_secret = $11, "+
		"password_pending = $12, "+
		"password_update_required = $13, "+
		// A link to an IdP identity only holds for the e-mail address and auth
		// provider it was established with.
		"auth_provider_subject = CASE WHEN auth_provider_id IS DISTINCT FROM $5 OR LOWER(email) <> $15 "+
		"THEN '' ELSE auth_provider_subject END "+
		"WHERE id = $14",
		e.OrganizationID, strings.ToLower(e.Email), e.AccountType, CheckNullString(e.HashedPassword), CheckNullUUID(e.AuthProviderID), e.Disabled, e.BanExpiry, e.Firstname, e.Lastname, e.LastActivityAtUTC, CheckNullString(e.TotpSecret), e.PasswordPending, e.PasswordUpdateRequired, e.ID, strings.ToLower(e.Email), writeStatus)
	return err
}

func (r *UserStore) Delete(e *User) error {
	for _, plg := range GetPlugins() {
		plg.OnBeforeUserDelete(e.ID)
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM bookings WHERE "+
		"bookings.user_id = $1", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM recurring_bookings WHERE "+
		"recurring_bookings.user_id = $1", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM users_groups WHERE "+
		"user_id = $1", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM users_preferences WHERE "+
		"user_id = $1", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM buddies WHERE "+
		"owner_id = $1 OR buddy_id = $1", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM user_roles WHERE "+
		"user_id = $1", e.ID); err != nil {
		return err
	}
	_, err := GetDatabase().DB().Exec("DELETE FROM users WHERE id = $1", e.ID)
	return err
}

func (r *UserStore) DeleteAll(organizationID string) error {
	if _, err := GetDatabase().DB().Exec("DELETE FROM buddies "+
		"WHERE owner_id IN (SELECT id FROM users WHERE organization_id = $1) OR "+
		"buddy_id IN (SELECT id FROM users WHERE organization_id = $1)", organizationID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM users_preferences WHERE "+
		"user_id IN (SELECT id FROM users WHERE organization_id = $1)", organizationID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM users_groups WHERE "+
		"user_id IN (SELECT id FROM users WHERE organization_id = $1)", organizationID); err != nil {
		return err
	}
	// Also delete refresh tokens
	if _, err := GetDatabase().DB().Exec("DELETE FROM refresh_tokens WHERE "+
		"user_id IN (SELECT id FROM users WHERE organization_id = $1)", organizationID); err != nil {
		return err
	}
	_, err := GetDatabase().DB().Exec("DELETE FROM users WHERE organization_id = $1", organizationID)
	return err
}

func (r *UserStore) GetCountAll() (int, error) {
	var res int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(id) " +
		"FROM users").Scan(&res)
	return res, err
}

func (r *UserStore) GetCount(organizationID string) (int, error) {
	var res int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(id) "+
		"FROM users "+
		"WHERE organization_id = $1",
		organizationID).Scan(&res)
	return res, err
}

func (r *UserStore) GetCountHuman(organizationID string) (int, error) {
	var res int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(id) "+
		"FROM users "+
		"WHERE organization_id = $1 AND account_type NOT IN ($2, $3)",
		organizationID, AccountTypeServiceAccountRO, AccountTypeServiceAccountRW).Scan(&res)
	return res, err
}

func (r *UserStore) GetHashedPassword(password string) string {
	pwHash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(pwHash)
}

func (r *UserStore) CheckPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

func (r *UserStore) EnableUsersWithExpiredBan() error {
	_, err := GetDatabase().DB().Exec("UPDATE users "+
		"SET disabled = FALSE, ban_expiry = NULL "+
		"WHERE disabled = TRUE AND ban_expiry <= $1", time.Now())
	return err
}

func (r *UserStore) CanCreateUser(org *Organization) bool {
	noUserLimit, _ := GetSettingsRepository().GetBool(org.ID, SettingFeatureNoUserLimit.Name)
	if noUserLimit {
		return true
	}
	curUsers, _ := GetUserRepository().GetCount(org.ID)
	return curUsers < DefaultUserLimit
}

func (r *UserStore) HasAnyUserInOrgPasswordSet(organizationID string) (bool, error) {
	var result int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(*) FROM users WHERE "+
		"organization_id = $1 AND password IS NOT NULL AND password != ''", organizationID).Scan(&result)
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

func (r *UserStore) HasAnyUserWithAuthProvider(authProviderID string) (bool, error) {
	var result int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(*) FROM users WHERE "+
		"auth_provider_id = $1", authProviderID).Scan(&result)
	if err != nil {
		return false, err
	}
	return result > 0, nil
}
