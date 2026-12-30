package repository

import (
	"database/sql"
	"strconv"
	"strings"
	"sync"

	"github.com/lib/pq"

	. "github.com/seatsurfing/seatsurfing/server/api"
)

type UserRoleStore struct {
}

var userRoleRepository *UserRoleStore
var userRoleRepositoryOnce sync.Once

func GetUserRoleRepository() *UserRoleStore {
	userRoleRepositoryOnce.Do(func() {
		userRoleRepository = &UserRoleStore{}
		if _, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS user_roles (" +
			"user_id uuid NOT NULL, " +
			"role_id uuid NOT NULL, " +
			// scope_type and scope_id are reserved for a later scoped
			// assignment feature and are always empty for now. Empty strings
			// rather than NULL keep them usable in the primary key.
			"scope_type VARCHAR NOT NULL DEFAULT '', " +
			"scope_id VARCHAR NOT NULL DEFAULT '', " +
			"source VARCHAR NOT NULL DEFAULT 'manual', " +
			"PRIMARY KEY (user_id, role_id, scope_type, scope_id))"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON user_roles (user_id)"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles (role_id)"); err != nil {
			panic(err)
		}
	})
	return userRoleRepository
}

func (r *UserRoleStore) RunSchemaUpgrade(curVersion, targetVersion int) {
}

// GetEffectivePermissions resolves the highest level granted to the user by
// any of their assigned roles. Permissions granted at PermissionLevelNone are
// omitted, as are keys the catalogue does not know: a role may reference a
// permission belonging to a plugin that is currently offline, and an unknown
// key must never grant access.
func (r *UserRoleStore) GetEffectivePermissions(userID string) (map[Permission]PermissionLevel, error) {
	result := make(map[Permission]PermissionLevel)

	// A system role grants everything, resolved against the catalogue as it
	// stands right now rather than against what was stored when the role was
	// seeded. Plugins register their permissions when they connect, which can
	// be long after that, and a plugin may be installed later still - a
	// snapshot would leave the organization's administrator unable to reach
	// the plugin's own screens.
	holdsSystemRole, err := r.HoldsSystemRole(userID)
	if err != nil {
		return nil, err
	}
	if holdsSystemRole {
		for _, d := range GetPermissionDefinitions() {
			result[d.Key] = d.MaxLevel()
		}
	}

	rows, err := GetDatabase().DB().Query("SELECT rp.permission, MAX(rp.level) "+
		"FROM user_roles ur "+
		"INNER JOIN role_permissions rp ON rp.role_id = ur.role_id "+
		"WHERE ur.user_id = $1 "+
		"GROUP BY rp.permission",
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var permission string
		var level int
		if err := rows.Scan(&permission, &level); err != nil {
			return nil, err
		}
		if level <= int(PermissionLevelNone) {
			continue
		}
		if _, known := GetPermissionDefinition(Permission(permission)); !known {
			continue
		}
		if PermissionLevel(level) > result[Permission(permission)] {
			result[Permission(permission)] = PermissionLevel(level)
		}
	}
	return result, nil
}

// HoldsSystemRole reports whether any of the user's roles is a system role.
func (r *UserRoleStore) HoldsSystemRole(userID string) (bool, error) {
	var count int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(*) "+
		"FROM user_roles ur "+
		"INNER JOIN roles r ON r.id = ur.role_id "+
		"WHERE ur.user_id = $1 AND r.system IS TRUE",
		userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *UserRoleStore) GetRoleIDsForUser(userID string) ([]string, error) {
	var result []string
	rows, err := GetDatabase().DB().Query("SELECT role_id "+
		"FROM user_roles "+
		"WHERE user_id = $1",
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, nil
}

// GetRoleIDsForUsers returns the role IDs assigned to each of the given
// users in a single query, keyed by user ID. Users without any assignment
// are absent from the result. It backs the user list endpoints, where one
// query per user would not scale with the size of an organization.
func (r *UserRoleStore) GetRoleIDsForUsers(userIDs []string) (map[string][]string, error) {
	result := make(map[string][]string)
	if len(userIDs) == 0 {
		return result, nil
	}
	rows, err := GetDatabase().DB().Query("SELECT user_id, role_id "+
		"FROM user_roles "+
		"WHERE user_id = ANY($1)",
		pq.Array(userIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID, roleID string
		if err := rows.Scan(&userID, &roleID); err != nil {
			return nil, err
		}
		result[userID] = append(result[userID], roleID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAssignmentsForSource returns the role IDs assigned to a user by the given
// source. It supports judging a replacement of one source's assignments in
// isolation, without the other sources' roles muddying the comparison.
func (r *UserRoleStore) GetAssignmentsForSource(userID, source string) ([]string, error) {
	var result []string
	rows, err := GetDatabase().DB().Query("SELECT role_id "+
		"FROM user_roles "+
		"WHERE user_id = $1 AND source = $2",
		userID, source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAssignmentsExcludingSource returns the role IDs assigned to a user by
// any source other than the given one. It supports judging a replacement of
// one source's assignments without losing sight of the others.
func (r *UserRoleStore) GetAssignmentsExcludingSource(userID, source string) ([]string, error) {
	var result []string
	rows, err := GetDatabase().DB().Query("SELECT role_id "+
		"FROM user_roles "+
		"WHERE user_id = $1 AND source <> $2",
		userID, source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, nil
}

func (r *UserRoleStore) GetRolesForUser(userID string) ([]*Role, error) {
	var result []*Role
	rows, err := GetDatabase().DB().Query("SELECT r.id, r.organization_id, r.name, r.description, r.system "+
		"FROM user_roles ur "+
		"INNER JOIN roles r ON r.id = ur.role_id "+
		"WHERE ur.user_id = $1 "+
		"ORDER BY r.name",
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &Role{}
		if err := rows.Scan(&e.ID, &e.OrganizationID, &e.Name, &e.Description, &e.System); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *UserRoleStore) GetUserIDsForRole(roleID string) ([]string, error) {
	var result []string
	rows, err := GetDatabase().DB().Query("SELECT user_id "+
		"FROM user_roles "+
		"WHERE role_id = $1",
		roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, nil
}

// GetUserIDsWithPermission returns the organization's non-service-account users
// holding at least the given level, including disabled ones. System roles grant
// every permission.
func (r *UserRoleStore) GetUserIDsWithPermission(organizationID string, p Permission, min PermissionLevel) ([]string, error) {
	var result []string
	rows, err := GetDatabase().DB().Query("SELECT u.id FROM users u "+
		"WHERE u.organization_id = $1 "+
		"AND u.account_type = $2 "+
		"AND EXISTS (SELECT 1 FROM user_roles ur "+
		"INNER JOIN roles r ON r.id = ur.role_id "+
		"LEFT JOIN role_permissions rp ON rp.role_id = r.id AND rp.permission = $3 "+
		"WHERE ur.user_id = u.id AND r.organization_id = u.organization_id "+
		"AND (r.system IS TRUE OR rp.level >= $4))",
		organizationID, int(AccountTypePerson), string(p), int(min))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *UserRoleStore) GetUserCountForRole(roleID string) (int, error) {
	var count int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(*) FROM user_roles WHERE role_id = $1", roleID).Scan(&count)
	return count, err
}

// Add assigns a role to a user. Assigning a role the user already holds is a
// no-op.
func (r *UserRoleStore) Add(userID, roleID, source string) error {
	if source == "" {
		source = RoleAssignmentSourceManual
	}
	_, err := GetDatabase().DB().Exec("INSERT INTO user_roles (user_id, role_id, scope_type, scope_id, source) "+
		"VALUES ($1, $2, '', '', $3) "+
		"ON CONFLICT DO NOTHING",
		userID, roleID, source)
	return err
}

func (r *UserRoleStore) Remove(userID, roleID string) error {
	_, err := GetDatabase().DB().Exec("DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2", userID, roleID)
	return err
}

// SetRolesForUser replaces the user's assignments for the given source,
// leaving assignments from other sources untouched. This lets identity
// provider reconciliation revoke only what it granted, without disturbing
// roles an administrator assigned by hand.
//
// The replacement is atomic: permission checks running at the same time see
// either the old or the new assignments, never none.
func (r *UserRoleStore) SetRolesForUser(userID string, roleIDs []string, source string) error {
	if source == "" {
		source = RoleAssignmentSourceManual
	}
	return runInTransaction(func(tx *sql.Tx) error {
		if err := lockUser(tx, userID); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM user_roles WHERE user_id = $1 AND source = $2", userID, source); err != nil {
			return err
		}
		if len(roleIDs) == 0 {
			return nil
		}
		sqlStr := "INSERT INTO user_roles (user_id, role_id, scope_type, scope_id, source) VALUES "
		vals := []interface{}{}
		i := 1
		for _, roleID := range roleIDs {
			sqlStr += "($" + strconv.Itoa(i) + ", $" + strconv.Itoa(i+1) + ", '', '', $" + strconv.Itoa(i+2) + "),"
			i += 3
			vals = append(vals, userID, roleID, source)
		}
		sqlStr = strings.TrimSuffix(sqlStr, ",")
		sqlStr += " ON CONFLICT DO NOTHING"
		_, err := tx.Exec(sqlStr, vals...)
		return err
	})
}

func (r *UserRoleStore) DeleteAllForUser(userID string) error {
	_, err := GetDatabase().DB().Exec("DELETE FROM user_roles WHERE user_id = $1", userID)
	return err
}

// HasAdminUser reports whether the organization has at least one enabled,
// non-service-account user holding a system role, ignoring the given users.
// The built-in organization administrator role is the only system role, so
// this backs the invariant that an organization is never left without an
// administrator.
func (r *UserRoleStore) HasAdminUser(organizationID string, excludeUserIDs []string) (bool, error) {
	return r.hasAdminUser(GetDatabase().DB(), organizationID, excludeUserIDs)
}

func (r *UserRoleStore) hasAdminUser(db sqlExecutor, organizationID string, excludeUserIDs []string) (bool, error) {
	// A nil slice would bind as NULL, and "NOT (id = ANY(NULL))" is NULL
	// rather than true, which would exclude every row.
	if excludeUserIDs == nil {
		excludeUserIDs = []string{}
	}
	var exists bool
	err := db.QueryRow("SELECT EXISTS (SELECT 1 FROM users u "+
		"WHERE u.organization_id = $1 "+
		"AND u.disabled IS NOT TRUE "+
		"AND u.account_type = "+strconv.Itoa(int(AccountTypePerson))+" "+
		"AND NOT (u.id = ANY($2)) "+
		"AND EXISTS (SELECT 1 FROM user_roles ur "+
		"INNER JOIN roles r ON r.id = ur.role_id "+
		"WHERE ur.user_id = u.id AND r.organization_id = u.organization_id AND r.system IS TRUE))",
		organizationID, pq.Array(excludeUserIDs)).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}
