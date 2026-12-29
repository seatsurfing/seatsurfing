package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/lib/pq"

	. "github.com/seatsurfing/seatsurfing/server/api"
)

type SpaceStore struct {
}

type SpaceAvailabilityBookingEntry struct {
	BookingID     string
	RecurringID   string
	UserID        string
	UserEmail     string
	UserFirstname string
	UserLastname  string
	Enter         time.Time
	Leave         time.Time
	Subject       string
	Approved      bool
}

type SpaceAvailability struct {
	Space
	Available bool
	Bookings  []*SpaceAvailabilityBookingEntry
}

type SpaceGroup struct {
	SpaceID string
	GroupID string
}

var spaceRepository *SpaceStore
var spaceRepositoryOnce sync.Once

func GetSpaceRepository() *SpaceStore {
	spaceRepositoryOnce.Do(func() {
		spaceRepository = &SpaceStore{}
		_, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS spaces (" +
			"id uuid DEFAULT uuid_generate_v4(), " +
			"location_id uuid NOT NULL, " +
			"name VARCHAR NOT NULL, " +
			"x INTEGER, " +
			"y INTEGER, " +
			"width INTEGER, " +
			"height INTEGER, " +
			"rotation INTEGER, " +
			"PRIMARY KEY (id))")
		if err != nil {
			panic(err)
		}
		_, err = GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_spaces_location_id ON spaces(location_id)")
		if err != nil {
			panic(err)
		}
	})
	return spaceRepository
}

func (r *SpaceStore) RunSchemaUpgrade(curVersion, targetVersion int) {
	if curVersion < 22 {
		if _, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS spaces_approvers (" +
			"space_id uuid NOT NULL, " +
			"group_id uuid NOT NULL, " +
			"PRIMARY KEY (space_id, group_id))"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS spaces_allowed_bookers (" +
			"space_id uuid NOT NULL, " +
			"group_id uuid NOT NULL, " +
			"PRIMARY KEY (space_id, group_id))"); err != nil {
			panic(err)
		}
	}
	if curVersion < 23 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE spaces " +
			"ADD COLUMN IF NOT EXISTS require_subject BOOLEAN DEFAULT TRUE"); err != nil {
			panic(err)
		}
	}
	if curVersion < 38 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE spaces " +
			"ADD COLUMN IF NOT EXISTS enabled boolean NOT NULL DEFAULT TRUE"); err != nil {
			panic(err)
		}
	}
	if curVersion < 41 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE spaces " +
			"ADD COLUMN IF NOT EXISTS kiosk_enabled boolean NOT NULL DEFAULT FALSE"); err != nil {
			panic(err)
		}
	}
	if curVersion < 44 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE spaces " +
			"ADD COLUMN IF NOT EXISTS shape VARCHAR(32) NOT NULL DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 47 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE spaces " +
			"ADD COLUMN IF NOT EXISTS font_size VARCHAR(16) NOT NULL DEFAULT 'normal'"); err != nil {
			panic(err)
		}
	}
	if curVersion < 58 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE spaces " +
			"ADD COLUMN IF NOT EXISTS public_bookings_enabled boolean NOT NULL DEFAULT FALSE"); err != nil {
			panic(err)
		}
	}
	if curVersion < 61 {
		// Groups used to be deleted without removing their group assignments,
		// leaving rows that reference no group. Remove those, then let the
		// database cascade deletes so they cannot reappear.
		for _, table := range []string{"spaces_approvers", "spaces_allowed_bookers", "locations_allowed_bookers"} {
			if _, err := GetDatabase().DB().Exec("DELETE FROM " + table +
				" WHERE group_id NOT IN (SELECT id FROM groups)"); err != nil {
				panic(err)
			}
			if _, err := GetDatabase().DB().Exec("ALTER TABLE " + table +
				" DROP CONSTRAINT IF EXISTS fk_" + table + "_group"); err != nil {
				panic(err)
			}
			if _, err := GetDatabase().DB().Exec("ALTER TABLE " + table +
				" ADD CONSTRAINT fk_" + table + "_group FOREIGN KEY (group_id) " +
				"REFERENCES groups(id) ON DELETE CASCADE"); err != nil {
				panic(err)
			}
		}
	}
	if curVersion < 68 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE spaces " +
			"ADD COLUMN IF NOT EXISTS blocked_from DATE NULL, " +
			"ADD COLUMN IF NOT EXISTS blocked_until DATE NULL"); err != nil {
			panic(err)
		}
	}
	if curVersion < 74 {
		if _, err := GetDatabase().DB().Exec(`CREATE TABLE IF NOT EXISTS spaces_user_approvers (
   space_id uuid NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
   user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
   PRIMARY KEY (space_id, user_id));
   CREATE INDEX IF NOT EXISTS idx_spaces_user_approvers_user_id ON spaces_user_approvers(user_id)`); err != nil {
			panic(err)
		}
	}
}

func (r *SpaceStore) Create(e *Space) error {
	return runInTransaction(func(tx *sql.Tx) error { return r.create(tx, e) })
}

func (r *SpaceStore) create(tx *sql.Tx, e *Space) error {
	var id string
	err := tx.QueryRow("INSERT INTO spaces "+
		"(name, location_id, x, y, width, height, rotation, require_subject, enabled, kiosk_enabled, shape, font_size, public_bookings_enabled, blocked_from, blocked_until) "+
		"VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15) "+
		"RETURNING id",
		e.Name, e.LocationID, e.X, e.Y, e.Width, e.Height, e.Rotation, e.RequireSubject, e.Enabled, e.KioskEnabled, e.Shape, e.FontSize, e.PublicBookingEnabled, e.BlockedFrom, e.BlockedUntil).Scan(&id)
	if err != nil {
		return err
	}
	e.ID = id
	return nil
}

func (r *SpaceStore) GetOne(id string) (*Space, error) {
	e := &Space{}
	err := GetDatabase().DB().QueryRow("SELECT id, location_id, name, x, y, width, height, rotation, require_subject, enabled, kiosk_enabled, shape, font_size, public_bookings_enabled, blocked_from, blocked_until "+
		"FROM spaces "+
		"WHERE id = $1",
		id).Scan(&e.ID, &e.LocationID, &e.Name, &e.X, &e.Y, &e.Width, &e.Height, &e.Rotation, &e.RequireSubject, &e.Enabled, &e.KioskEnabled, &e.Shape, &e.FontSize, &e.PublicBookingEnabled, &e.BlockedFrom, &e.BlockedUntil)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *SpaceStore) GetAllInTime(locationID string, enter, leave time.Time) ([]*SpaceAvailability, error) {
	var result []*SpaceAvailability
	bySpaceID := make(map[string]*SpaceAvailability)
	rows, err := GetDatabase().DB().Query("SELECT id, location_id, name, x, y, width, height, rotation, require_subject, enabled, kiosk_enabled, shape, font_size, blocked_from, blocked_until "+
		"FROM spaces "+
		"WHERE location_id = $1 "+
		"ORDER BY name", locationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &SpaceAvailability{Available: true}
		if err := rows.Scan(&e.ID, &e.LocationID, &e.Name, &e.X, &e.Y, &e.Width, &e.Height, &e.Rotation, &e.RequireSubject, &e.Enabled, &e.KioskEnabled, &e.Shape, &e.FontSize, &e.BlockedFrom, &e.BlockedUntil); err != nil {
			return nil, err
		}
		bySpaceID[e.ID] = e
		result = append(result, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return result, nil
	}

	// Fetch all bookings overlapping the requested window for this location in
	// one go and attach them to their space, rather than running a correlated
	// subquery per space. Filters on bookings.location_id (denormalized from
	// spaces at booking creation time) so this can use the
	// idx_bookings_location_time index directly instead of joining through
	// spaces just to test location_id, which forced a much costlier plan at
	// scale.
	bookingRows, err := GetDatabase().DB().Query("SELECT bookings.space_id, bookings.id, COALESCE(bookings.recurring_id::text, ''), bookings.enter_time, bookings.leave_time, bookings.subject, bookings.approved, "+
		"users.id, users.email, COALESCE(users.firstname, ''), COALESCE(users.lastname, '') "+
		"FROM bookings "+
		"INNER JOIN users ON users.id = bookings.user_id "+
		"WHERE bookings.location_id = $1 "+
		"AND bookings.enter_time < $3 AND bookings.leave_time > $2 "+
		"ORDER BY bookings.enter_time ASC", locationID, enter, leave)
	if err != nil {
		return nil, err
	}
	defer bookingRows.Close()
	for bookingRows.Next() {
		var spaceID string
		entry := &SpaceAvailabilityBookingEntry{}
		if err := bookingRows.Scan(&spaceID, &entry.BookingID, &entry.RecurringID, &entry.Enter, &entry.Leave, &entry.Subject, &entry.Approved, &entry.UserID, &entry.UserEmail, &entry.UserFirstname, &entry.UserLastname); err != nil {
			return nil, err
		}
		if space, ok := bySpaceID[spaceID]; ok {
			space.Available = false
			space.Bookings = append(space.Bookings, entry)
		}
	}
	if err := bookingRows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *SpaceStore) GetByKeyword(organizationID string, keyword string) ([]*Space, error) {
	var result []*Space
	rows, err := GetDatabase().DB().Query("SELECT spaces.id, spaces.location_id, spaces.name, spaces.x, spaces.y, spaces.width, spaces.height, spaces.rotation, spaces.require_subject, spaces.enabled, spaces.kiosk_enabled, spaces.shape, spaces.font_size, spaces.public_bookings_enabled, spaces.blocked_from, spaces.blocked_until "+
		"FROM spaces "+
		"INNER JOIN locations ON locations.id = spaces.location_id "+
		"WHERE locations.organization_id = $1 AND LOWER(spaces.name) LIKE '%' || $2 || '%'"+
		"ORDER BY spaces.name", organizationID, strings.ToLower(keyword))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &Space{}
		err = rows.Scan(&e.ID, &e.LocationID, &e.Name, &e.X, &e.Y, &e.Width, &e.Height, &e.Rotation, &e.RequireSubject, &e.Enabled, &e.KioskEnabled, &e.Shape, &e.FontSize, &e.PublicBookingEnabled, &e.BlockedFrom, &e.BlockedUntil)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *SpaceStore) GetAll(locationID string) ([]*Space, error) {
	var result []*Space
	rows, err := GetDatabase().DB().Query("SELECT id, location_id, name, x, y, width, height, rotation, require_subject, enabled, kiosk_enabled, shape, font_size, public_bookings_enabled, blocked_from, blocked_until "+
		"FROM spaces "+
		"WHERE location_id = $1 "+
		"ORDER BY name", locationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &Space{}
		err = rows.Scan(&e.ID, &e.LocationID, &e.Name, &e.X, &e.Y, &e.Width, &e.Height, &e.Rotation, &e.RequireSubject, &e.Enabled, &e.KioskEnabled, &e.Shape, &e.FontSize, &e.PublicBookingEnabled, &e.BlockedFrom, &e.BlockedUntil)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

// GetAllPublicBookable returns all enabled spaces (in enabled locations) that
// are open for public, unauthenticated bookings within the given organization.
func (r *SpaceStore) GetAllPublicBookable(organizationID string) ([]*Space, error) {
	var result []*Space
	rows, err := GetDatabase().DB().Query("SELECT spaces.id, spaces.location_id, spaces.name, spaces.x, spaces.y, spaces.width, spaces.height, spaces.rotation, spaces.require_subject, spaces.enabled, spaces.kiosk_enabled, spaces.shape, spaces.font_size, spaces.public_bookings_enabled, spaces.blocked_from, spaces.blocked_until "+
		"FROM spaces "+
		"INNER JOIN locations ON locations.id = spaces.location_id "+
		"WHERE locations.organization_id = $1 AND spaces.public_bookings_enabled = TRUE AND spaces.enabled = TRUE AND locations.enabled = TRUE "+
		"ORDER BY spaces.name", organizationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &Space{}
		err = rows.Scan(&e.ID, &e.LocationID, &e.Name, &e.X, &e.Y, &e.Width, &e.Height, &e.Rotation, &e.RequireSubject, &e.Enabled, &e.KioskEnabled, &e.Shape, &e.FontSize, &e.PublicBookingEnabled, &e.BlockedFrom, &e.BlockedUntil)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *SpaceStore) Update(e *Space) error {
	return runInTransaction(func(tx *sql.Tx) error { return r.update(tx, e) })
}

func (r *SpaceStore) update(tx *sql.Tx, e *Space) error {
	_, err := tx.Exec("UPDATE spaces SET "+
		"location_id = $1, "+
		"name = $2, "+
		"x = $3, "+
		"y = $4, "+
		"width = $5, "+
		"height = $6, "+
		"rotation = $7, "+
		"require_subject = $8, "+
		"enabled = $9, "+
		"kiosk_enabled = $10, "+
		"shape = $11, "+
		"font_size = $12, "+
		"public_bookings_enabled = $13, "+
		"blocked_from = $14, "+
		"blocked_until = $15 "+
		"WHERE id = $16",
		e.LocationID, e.Name, e.X, e.Y, e.Width, e.Height, e.Rotation, e.RequireSubject, e.Enabled, e.KioskEnabled, e.Shape, e.FontSize, e.PublicBookingEnabled, e.BlockedFrom, e.BlockedUntil, e.ID)
	return err
}

func (r *SpaceStore) Delete(e *Space) error {
	if _, err := GetDatabase().DB().Exec("DELETE FROM bookings WHERE space_id = $1", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM recurring_bookings WHERE space_id = $1", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM public_bookings WHERE id NOT IN " +
		"(SELECT public_id FROM bookings WHERE public_id IS NOT NULL)"); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM space_attribute_values WHERE entity_id = $1 AND entity_type = $2", e.ID, SpaceAttributeValueEntityTypeSpace); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM spaces_approvers WHERE space_id = $1", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM spaces_allowed_bookers WHERE space_id = $1", e.ID); err != nil {
		return err
	}
	_, err := GetDatabase().DB().Exec("DELETE FROM spaces WHERE id = $1", e.ID)
	return err
}

func (r *SpaceStore) GetCountAll() (int, error) {
	var res int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(id) " +
		"FROM spaces").Scan(&res)
	return res, err
}

func (r *SpaceStore) GetCount(organizationID string) (int, error) {
	var res int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(spaces.id) "+
		"FROM spaces "+
		"INNER JOIN locations ON locations.id = spaces.location_id "+
		"WHERE locations.organization_id = $1",
		organizationID).Scan(&res)
	return res, err
}

func (r *SpaceStore) GetCountByLocation(organizationID string, location Location) (int, error) {
	var res int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(spaces.id) "+
		"FROM spaces "+
		"INNER JOIN locations ON locations.id = spaces.location_id "+
		"WHERE locations.organization_id = $1 AND spaces.location_id = $2 ",
		organizationID, location.ID).Scan(&res)
	return res, err
}

func (r *SpaceStore) GetTotalCountMap(organizationID string) (map[string]int, error) {
	res := make(map[string]int)
	rows, err := GetDatabase().DB().Query("SELECT spaces.location_id, COUNT(spaces.id) "+
		"FROM spaces "+
		"INNER JOIN locations ON locations.id = spaces.location_id "+
		"WHERE locations.organization_id = $1 "+
		"GROUP BY spaces.location_id",
		organizationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var locationId string
		var count int
		err = rows.Scan(&locationId, &count)
		if err != nil {
			return nil, err
		}
		res[locationId] = count
	}
	return res, nil
}

func (r *SpaceStore) GetFreeCountMap(organizationID string, enter, leave time.Time) (map[string]int, error) {
	res := make(map[string]int)
	locations, _ := GetLocationRepository().GetAll(organizationID)
	for _, location := range locations {
		enterNew, err := GetLocationRepository().AttachTimezoneInformation(enter, location)
		if err != nil {
			return nil, err
		}
		leaveNew, err := GetLocationRepository().AttachTimezoneInformation(leave, location)
		if err != nil {
			return nil, err
		}
		spaces, _ := r.GetAllInTime(location.ID, enterNew, leaveNew)
		res[location.ID] = 0
		for _, space := range spaces {
			if space.Available {
				res[location.ID]++
			}
		}
	}
	return res, nil
}

// GetBookingUserIDMap returns, per location ID, the IDs of the users with an
// approved booking between enter and leave.
func (r *SpaceStore) GetBookingUserIDMap(organizationID string, enter, leave time.Time) (map[string][]string, error) {
	res := make(map[string][]string)
	locations, _ := GetLocationRepository().GetAll(organizationID)
	for _, location := range locations {
		enterNew, err := GetLocationRepository().AttachTimezoneInformation(enter, location)
		if err != nil {
			return nil, err
		}
		leaveNew, err := GetLocationRepository().AttachTimezoneInformation(leave, location)
		if err != nil {
			return nil, err
		}
		spaces, _ := r.GetAllInTime(location.ID, enterNew, leaveNew)
		res[location.ID] = make([]string, 0)
		for _, space := range spaces {
			for _, booking := range space.Bookings {
				if booking.Approved {
					res[location.ID] = append(res[location.ID], booking.UserID)
				}
			}
		}
	}
	return res, nil
}

func (r *SpaceStore) GetApproverGroupIDs(spaceID string) ([]string, error) {
	var result []string
	rows, err := GetDatabase().DB().Query("SELECT group_id "+
		"FROM spaces_approvers "+
		"WHERE space_id = $1 "+
		"ORDER BY group_id",
		spaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		err = rows.Scan(&id)
		if err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, nil
}

func (r *SpaceStore) AddApprovers(e *Space, groupIDs []string) error {
	if len(groupIDs) == 0 {
		return nil
	}
	sqlStr := "INSERT INTO spaces_approvers (space_id, group_id) VALUES "
	vals := []interface{}{}
	i := 1
	for _, groupID := range groupIDs {
		sqlStr += fmt.Sprintf("($%d, $%d),", i, i+1)
		i += 2
		vals = append(vals, e.ID, groupID)
	}
	sqlStr = strings.TrimSuffix(sqlStr, ",")
	_, err := GetDatabase().DB().Exec(sqlStr, vals...)
	return err
}

func (r *SpaceStore) RemoveApprovers(e *Space, groupIDs []string) error {
	if len(groupIDs) == 0 {
		return nil
	}
	_, err := GetDatabase().DB().Exec("DELETE FROM spaces_approvers WHERE space_id = $1 AND group_id = ANY($2)", e.ID, pq.Array(groupIDs))
	return err
}

func (r *SpaceStore) GetAllApproversForSpaceList(spaceIDs []string) ([]*SpaceGroup, error) {
	var result []*SpaceGroup
	rows, err := GetDatabase().DB().Query("SELECT space_id, group_id "+
		"FROM spaces_approvers "+
		"WHERE space_id = ANY($1::uuid[])",
		pq.StringArray(spaceIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &SpaceGroup{}
		err = rows.Scan(&e.SpaceID, &e.GroupID)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *SpaceStore) GetAllowedBookersGroupIDs(e *Space) ([]string, error) {
	var result []string
	rows, err := GetDatabase().DB().Query("SELECT group_id "+
		"FROM spaces_allowed_bookers "+
		"WHERE space_id = $1 "+
		"ORDER BY group_id",
		e.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		err = rows.Scan(&id)
		if err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, nil
}

func (r *SpaceStore) AddAllowedBookers(e *Space, groupIDs []string) error {
	if len(groupIDs) == 0 {
		return nil
	}
	sqlStr := "INSERT INTO spaces_allowed_bookers (space_id, group_id) VALUES "
	vals := []interface{}{}
	i := 1
	for _, groupID := range groupIDs {
		sqlStr += fmt.Sprintf("($%d, $%d),", i, i+1)
		i += 2
		vals = append(vals, e.ID, groupID)
	}
	sqlStr = strings.TrimSuffix(sqlStr, ",")
	_, err := GetDatabase().DB().Exec(sqlStr, vals...)
	return err
}

func (r *SpaceStore) RemoveAllowedBookers(e *Space, groupIDs []string) error {
	if len(groupIDs) == 0 {
		return nil
	}
	_, err := GetDatabase().DB().Exec("DELETE FROM spaces_allowed_bookers WHERE space_id = $1 AND group_id = ANY($2)", e.ID, pq.Array(groupIDs))
	return err
}

func (r *SpaceStore) GetAllAllowedBookersForSpaceList(spaceIDs []string) ([]*SpaceGroup, error) {
	var result []*SpaceGroup
	rows, err := GetDatabase().DB().Query("SELECT space_id, group_id "+
		"FROM spaces_allowed_bookers "+
		"WHERE space_id = ANY($1::uuid[])",
		pq.StringArray(spaceIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &SpaceGroup{}
		err = rows.Scan(&e.SpaceID, &e.GroupID)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *SpaceStore) GetNowInSpaceTimezone(spaceID string) (*time.Time, error) {
	space, err := GetSpaceRepository().GetOne(spaceID)
	if space == nil || err != nil {
		return nil, errors.New("space not found")
	}
	location, err := GetLocationRepository().GetOne(space.LocationID)
	if location == nil || err != nil {
		return nil, errors.New("location not found")
	}
	tz := GetLocationRepository().GetTimezone(location)
	tzLocation, err := time.LoadLocation(tz)
	if err != nil || tzLocation == nil {
		return nil, errors.New("invalid timezone")
	}
	now := time.Now().In(tzLocation)
	return &now, nil
}

// spaceApproverUsers is the designated-user relationship shared by membership,
// pending-approval and notification queries. It does not confer permissions.
const spaceApproverUsers = `SELECT sa.space_id, ug.user_id
 FROM spaces_approvers sa JOIN users_groups ug ON ug.group_id = sa.group_id
 UNION ALL SELECT space_id, user_id FROM spaces_user_approvers`

// GetSpacesWithApprovers returns configured spaces, including empty groups.
func (r *SpaceStore) GetSpacesWithApprovers(organizationID string, spaceIDs []string) (map[string]bool, error) {
	rows, err := GetDatabase().DB().Query(`SELECT s.id FROM spaces s
 JOIN locations l ON l.id = s.location_id
 WHERE l.organization_id = $1 AND s.id = ANY($2)
 AND (EXISTS (SELECT 1 FROM spaces_approvers a WHERE a.space_id = s.id)
 OR EXISTS (SELECT 1 FROM spaces_user_approvers a WHERE a.space_id = s.id))`, organizationID, pq.Array(spaceIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result[id] = true
	}
	return result, rows.Err()
}

func (r *SpaceStore) IsDesignatedApprover(organizationID, spaceID, userID string) (bool, error) {
	var result bool
	err := GetDatabase().DB().QueryRow(`SELECT EXISTS (SELECT 1 FROM (`+spaceApproverUsers+`) a
 JOIN spaces s ON s.id = a.space_id JOIN locations l ON l.id = s.location_id
 WHERE l.organization_id = $1 AND a.space_id = $2 AND a.user_id = $3)`, organizationID, spaceID, userID).Scan(&result)
	return result, err
}

// GetDesignatedApproversWithPreference resolves recipients in one query;
// DISTINCT handles overlapping group memberships and direct assignments.
func (r *SpaceStore) GetDesignatedApproversWithPreference(organizationID, spaceID, preference string) ([]*User, error) {
	rows, err := GetDatabase().DB().Query(`SELECT DISTINCT u.id, u.organization_id, u.email, u.firstname, u.lastname FROM (`+spaceApproverUsers+`) a
 JOIN spaces s ON s.id = a.space_id JOIN locations l ON l.id = s.location_id
 JOIN users u ON u.id = a.user_id
 JOIN users_preferences p ON p.user_id = a.user_id
 WHERE u.organization_id = $1 AND l.organization_id = $1 AND a.space_id = $2 AND p.name = $3 AND p.value = '1'`, organizationID, spaceID, preference)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []*User{}
	for rows.Next() {
		user := &User{}
		if err := rows.Scan(&user.ID, &user.OrganizationID, &user.Email, &user.Firstname, &user.Lastname); err != nil {
			return nil, err
		}
		result = append(result, user)
	}
	return result, rows.Err()
}

// SpaceUserApprover is the minimal identity needed to display an assignment.
type SpaceUserApprover struct {
	SpaceID   string
	UserID    string
	Email     string
	Firstname string
	Lastname  string
}

func (r *SpaceStore) GetUserApproversForSpaces(organizationID string, spaceIDs []string) ([]*SpaceUserApprover, error) {
	rows, err := GetDatabase().DB().Query(`SELECT a.space_id, u.id, u.email, u.firstname, u.lastname
 FROM spaces_user_approvers a JOIN users u ON u.id = a.user_id
 JOIN spaces s ON s.id = a.space_id JOIN locations l ON l.id = s.location_id
 WHERE l.organization_id = $1 AND u.organization_id = $1 AND a.space_id = ANY($2)
 ORDER BY u.email`, organizationID, pq.Array(spaceIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []*SpaceUserApprover{}
	for rows.Next() {
		e := &SpaceUserApprover{}
		if err := rows.Scan(&e.SpaceID, &e.UserID, &e.Email, &e.Firstname, &e.Lastname); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

// ReplaceApprovers replaces both supplied relationships atomically. A nil slice
// preserves that relationship. Locking the space serializes simultaneous edits.
func (r *SpaceStore) ReplaceApprovers(organizationID, spaceID string, groupIDs, userIDs []string) error {
	return runInTransaction(func(tx *sql.Tx) error {
		return r.replaceApprovers(tx, organizationID, spaceID, groupIDs, userIDs)
	})
}

func (r *SpaceStore) replaceApprovers(tx *sql.Tx, organizationID, spaceID string, groupIDs, userIDs []string) error {
	var id string
	if err := tx.QueryRow(`SELECT s.id FROM spaces s JOIN locations l ON l.id = s.location_id
 WHERE s.id = $1 AND l.organization_id = $2 FOR UPDATE OF s`, spaceID, organizationID).Scan(&id); err != nil {
		return err
	}
	// Recheck references under the transaction and lock them against deletion.
	// The service validates first; these checks protect against concurrent deletion.
	for _, refs := range []struct {
		table string
		ids   []string
	}{
		{"groups", groupIDs}, {"users", userIDs},
	} {
		if refs.ids == nil {
			continue
		}
		rows, err := tx.Query("SELECT id FROM "+refs.table+" WHERE organization_id = $1 AND id = ANY($2) FOR KEY SHARE", organizationID, pq.Array(refs.ids))
		if err != nil {
			return err
		}
		count := 0
		for rows.Next() {
			count++
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		if count != len(refs.ids) {
			return sql.ErrNoRows
		}
	}
	for _, refs := range []struct {
		column, relation string
		ids              []string
	}{
		{"group_id", "spaces_approvers", groupIDs},
		{"user_id", "spaces_user_approvers", userIDs},
	} {
		if refs.ids == nil {
			continue
		}
		if _, err := tx.Exec("DELETE FROM "+refs.relation+" WHERE space_id = $1", spaceID); err != nil {
			return err
		}
		if _, err := tx.Exec("INSERT INTO "+refs.relation+" (space_id, "+refs.column+") SELECT $1, unnest($2::uuid[])", spaceID, pq.Array(refs.ids)); err != nil {
			return err
		}
	}
	return nil
}

// SaveWithApprovers commits the space and both assignment sets together.
// Failed creates leave no space behind; failed updates preserve its old settings.
func (r *SpaceStore) SaveWithApprovers(organizationID string, e *Space, groupIDs, userIDs []string) error {
	return runInTransaction(func(tx *sql.Tx) error {
		var id string
		if err := tx.QueryRow("SELECT id FROM locations WHERE id = $1 AND organization_id = $2 FOR KEY SHARE", e.LocationID, organizationID).Scan(&id); err != nil {
			return err
		}
		if e.ID == "" {
			if err := r.create(tx, e); err != nil {
				return err
			}
		} else {
			if err := tx.QueryRow("SELECT id FROM spaces WHERE id = $1 AND location_id = $2 FOR UPDATE", e.ID, e.LocationID).Scan(&id); err != nil {
				return err
			}
			if err := r.update(tx, e); err != nil {
				return err
			}
		}
		return r.replaceApprovers(tx, organizationID, e.ID, groupIDs, userIDs)
	})
}
