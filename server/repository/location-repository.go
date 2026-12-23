package repository

import (
	"strings"
	"sync"
	"time"

	"github.com/lib/pq"

	. "github.com/seatsurfing/seatsurfing/server/api"
	"github.com/seatsurfing/seatsurfing/server/util"
)

type LocationStore struct {
}

type LocationMap struct {
	MimeType string
	Width    uint
	Height   uint
	Scale    float64
	Data     []byte
}

type LocationGroup struct {
	LocationID string
	GroupID    string
}

var locationRepository *LocationStore
var locationRepositoryOnce sync.Once

func GetLocationRepository() *LocationStore {
	locationRepositoryOnce.Do(func() {
		locationRepository = &LocationStore{}
		_, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS locations (" +
			"id uuid DEFAULT uuid_generate_v4(), " +
			"organization_id uuid NOT NULL, " +
			"name VARCHAR NOT NULL, " +
			"map_mimetype VARCHAR DEFAULT ''," +
			"map_data BYTEA," +
			"map_width INTEGER DEFAULT 0," +
			"map_height INTEGER DEFAULT 0," +
			"PRIMARY KEY (id))")
		if err != nil {
			panic(err)
		}
	})
	return locationRepository
}

func (r *LocationStore) RunSchemaUpgrade(curVersion, targetVersion int) {
	if curVersion < 9 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE locations " +
			"ADD COLUMN IF NOT EXISTS description VARCHAR DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 10 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE locations " +
			"ADD COLUMN IF NOT EXISTS max_concurrent_bookings INTEGER DEFAULT 0"); err != nil {
			panic(err)
		}
	}
	if curVersion < 11 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE locations " +
			"ADD COLUMN IF NOT EXISTS tz VARCHAR DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 16 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE locations " +
			"ADD COLUMN IF NOT EXISTS enabled boolean NOT NULL DEFAULT TRUE"); err != nil {
			panic(err)
		}
	}
	if curVersion < 30 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE locations " +
			"ADD COLUMN IF NOT EXISTS map_scale real NOT NULL DEFAULT 1.0"); err != nil {
			panic(err)
		}
	}
	if curVersion < 39 {
		if _, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS locations_allowed_bookers (" +
			"location_id uuid NOT NULL, " +
			"group_id uuid NOT NULL, " +
			"PRIMARY KEY (location_id, group_id))"); err != nil {
			panic(err)
		}
	}
	if curVersion < 44 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE locations ADD COLUMN IF NOT EXISTS map_type VARCHAR NOT NULL DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 49 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE locations " +
			"ADD COLUMN IF NOT EXISTS bookable_days VARCHAR NOT NULL DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 51 {
		if _, err := GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_locations_organization_id ON locations(organization_id)"); err != nil {
			panic(err)
		}
	}
	if curVersion < 64 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE locations " +
			"ADD COLUMN IF NOT EXISTS blocked_from DATE NULL, " +
			"ADD COLUMN IF NOT EXISTS blocked_until DATE NULL"); err != nil {
			panic(err)
		}
	}
	if curVersion < 65 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE locations " +
			"ADD COLUMN IF NOT EXISTS announcement VARCHAR NOT NULL DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 69 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE locations " +
			"ADD COLUMN IF NOT EXISTS map_no_dark_invert boolean NOT NULL DEFAULT FALSE"); err != nil {
			panic(err)
		}
	}
}

func (r *LocationStore) Create(e *Location) error {
	var id string
	err := GetDatabase().DB().QueryRow("INSERT INTO locations "+
		"(organization_id, name, description, max_concurrent_bookings, tz, enabled, map_type, bookable_days, blocked_from, blocked_until, announcement, map_no_dark_invert) "+
		"VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) "+
		"RETURNING id",
		e.OrganizationID, e.Name, e.Description, e.MaxConcurrentBookings, e.Timezone, e.Enabled, e.MapType, e.BookableDays, e.BlockedFrom, e.BlockedUntil, e.Announcement, e.MapNoDarkInvert).Scan(&id)
	if err != nil {
		return err
	}
	e.ID = id
	return nil
}

func (r *LocationStore) GetOne(id string) (*Location, error) {
	e := &Location{}
	err := GetDatabase().DB().QueryRow("SELECT id, organization_id, name, map_mimetype, map_width, map_height, map_scale, map_type, description, max_concurrent_bookings, tz, enabled, bookable_days, blocked_from, blocked_until, announcement, map_no_dark_invert "+
		"FROM locations "+
		"WHERE id = $1",
		id).Scan(&e.ID, &e.OrganizationID, &e.Name, &e.MapMimeType, &e.MapWidth, &e.MapHeight, &e.MapScale, &e.MapType, &e.Description, &e.MaxConcurrentBookings, &e.Timezone, &e.Enabled, &e.BookableDays, &e.BlockedFrom, &e.BlockedUntil, &e.Announcement, &e.MapNoDarkInvert)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *LocationStore) GetByKeyword(organizationID string, keyword string) ([]*Location, error) {
	var result []*Location
	rows, err := GetDatabase().DB().Query("SELECT id, organization_id, name, map_mimetype, map_width, map_height, map_scale, map_type, description, max_concurrent_bookings, tz, enabled, bookable_days, blocked_from, blocked_until, announcement, map_no_dark_invert "+
		"FROM locations "+
		"WHERE organization_id = $1 AND LOWER(name) LIKE '%' || $2 || '%' "+
		"ORDER BY name", organizationID, strings.ToLower(keyword))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &Location{}
		err = rows.Scan(&e.ID, &e.OrganizationID, &e.Name, &e.MapMimeType, &e.MapWidth, &e.MapHeight, &e.MapScale, &e.MapType, &e.Description, &e.MaxConcurrentBookings, &e.Timezone, &e.Enabled, &e.BookableDays, &e.BlockedFrom, &e.BlockedUntil, &e.Announcement, &e.MapNoDarkInvert)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *LocationStore) GetAll(organizationID string) ([]*Location, error) {
	var result []*Location
	rows, err := GetDatabase().DB().Query("SELECT id, organization_id, name, map_mimetype, map_width, map_height, map_scale, map_type, description, max_concurrent_bookings, tz, enabled, bookable_days, blocked_from, blocked_until, announcement, map_no_dark_invert "+
		"FROM locations "+
		"WHERE organization_id = $1 "+
		"ORDER BY name", organizationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &Location{}
		err = rows.Scan(&e.ID, &e.OrganizationID, &e.Name, &e.MapMimeType, &e.MapWidth, &e.MapHeight, &e.MapScale, &e.MapType, &e.Description, &e.MaxConcurrentBookings, &e.Timezone, &e.Enabled, &e.BookableDays, &e.BlockedFrom, &e.BlockedUntil, &e.Announcement, &e.MapNoDarkInvert)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *LocationStore) Update(e *Location) error {
	_, err := GetDatabase().DB().Exec("UPDATE locations SET "+
		"organization_id = $1, "+
		"name = $2, "+
		"description = $3, "+
		"max_concurrent_bookings = $4, "+
		"map_scale = $5, "+
		"tz = $6, "+
		"enabled = $7, "+
		"map_type = $8, "+
		"bookable_days = $9, "+
		"blocked_from = $10, "+
		"blocked_until = $11, "+
		"announcement = $12, "+
		"map_no_dark_invert = $13 "+
		"WHERE id = $14",
		e.OrganizationID, e.Name, e.Description, e.MaxConcurrentBookings, e.MapScale, e.Timezone, e.Enabled, e.MapType, e.BookableDays, e.BlockedFrom, e.BlockedUntil, e.Announcement, e.MapNoDarkInvert, e.ID)
	return err
}

func (r *LocationStore) Delete(e *Location) error {
	if _, err := GetDatabase().DB().Exec("DELETE FROM bookings WHERE bookings.space_id IN (SELECT spaces.id FROM spaces WHERE spaces.location_id = $1)", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM recurring_bookings WHERE recurring_bookings.space_id IN (SELECT spaces.id FROM spaces WHERE spaces.location_id = $1)", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM public_bookings WHERE id NOT IN " +
		"(SELECT public_id FROM bookings WHERE public_id IS NOT NULL)"); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM spaces_allowed_bookers WHERE spaces_allowed_bookers.space_id IN (SELECT spaces.id FROM spaces WHERE spaces.location_id = $1)", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM spaces_approvers WHERE spaces_approvers.space_id IN (SELECT spaces.id FROM spaces WHERE spaces.location_id = $1)", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM spaces WHERE location_id = $1", e.ID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM space_attribute_values WHERE entity_id = $1 AND entity_type = $2", e.ID, SpaceAttributeValueEntityTypeLocation); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM locations_allowed_bookers WHERE location_id = $1", e.ID); err != nil {
		return err
	}
	if err := GetSettingsRepository().DeleteIfValue(e.OrganizationID, SettingDefaultLocationID.Name, e.ID); err != nil {
		return err
	}

	_, err := GetDatabase().DB().Exec("DELETE FROM locations WHERE id = $1", e.ID)
	return err
}

func (r *LocationStore) DeleteAll(organizationID string) error {
	if _, err := GetDatabase().DB().Exec("DELETE FROM bookings WHERE "+
		"bookings.space_id IN (SELECT spaces.id FROM spaces WHERE "+
		"spaces.location_id IN (SELECT locations.id FROM locations WHERE locations.organization_id = $1)"+
		")", organizationID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM recurring_bookings WHERE "+
		"recurring_bookings.space_id IN (SELECT spaces.id FROM spaces WHERE "+
		"spaces.location_id IN (SELECT locations.id FROM locations WHERE locations.organization_id = $1)"+
		")", organizationID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM public_bookings WHERE id NOT IN " +
		"(SELECT public_id FROM bookings WHERE public_id IS NOT NULL)"); err != nil {
		return err
	}
	// Delete space attribute values for locations to be deleted
	if _, err := GetDatabase().DB().Exec("DELETE FROM space_attribute_values WHERE attribute_id IN (SELECT id FROM space_attributes WHERE organization_id = $1)", organizationID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM space_attributes WHERE organization_id = $1", organizationID); err != nil {
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM spaces WHERE spaces.location_id IN (SELECT locations.id FROM locations WHERE locations.organization_id = $1)", organizationID); err != nil {
		return err
	}
	if err := GetSettingsRepository().Delete(organizationID, SettingDefaultLocationID.Name); err != nil {
		return err
	}
	_, err := GetDatabase().DB().Exec("DELETE FROM locations WHERE organization_id = $1", organizationID)
	return err
}

func (r *LocationStore) GetCountAll() (int, error) {
	var res int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(id) " +
		"FROM locations").Scan(&res)
	return res, err
}

func (r *LocationStore) GetCount(organizationID string) (int, error) {
	var res int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(id) "+
		"FROM locations "+
		"WHERE organization_id = $1",
		organizationID).Scan(&res)
	return res, err
}

func (r *LocationStore) ClearMapData(e *Location) error {
	_, err := GetDatabase().DB().Exec("UPDATE locations SET "+
		"map_mimetype = '', "+
		"map_data = NULL, "+
		"map_width = 0, "+
		"map_height = 0 "+
		"WHERE id = $1",
		e.ID)
	return err
}

func (r *LocationStore) SetMap(e *Location, locationMap *LocationMap) error {
	_, err := GetDatabase().DB().Exec("UPDATE locations SET "+
		"map_mimetype = $1, "+
		"map_data = $2, "+
		"map_width = $3, "+
		"map_height = $4, "+
		"map_scale = $5 "+
		"WHERE id = $6",
		locationMap.MimeType, locationMap.Data, locationMap.Width, locationMap.Height, locationMap.Scale, e.ID)
	return err
}

func (r *LocationStore) SetMapMeta(e *Location) error {
	_, err := GetDatabase().DB().Exec("UPDATE locations SET "+
		"map_mimetype = $1, "+
		"map_width = $2, "+
		"map_height = $3, "+
		"map_scale = $4 "+
		"WHERE id = $5",
		e.MapMimeType, e.MapWidth, e.MapHeight, e.MapScale, e.ID)
	return err
}

func (r *LocationStore) GetMap(location *Location) (*LocationMap, error) {
	e := &LocationMap{}
	err := GetDatabase().DB().QueryRow("SELECT map_mimetype, map_data, map_width, map_height, map_scale "+
		"FROM locations "+
		"WHERE id = $1",
		location.ID).Scan(&e.MimeType, &e.Data, &e.Width, &e.Height, &e.Scale)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *LocationStore) GetTimezone(location *Location) string {
	tz := location.Timezone
	if tz == "" {
		defaultTz, _ := GetSettingsRepository().Get(location.OrganizationID, SettingDefaultTimezone.Name)
		tz = defaultTz
	}
	return tz
}

func (r *LocationStore) AttachTimezoneInformation(timestamp time.Time, location *Location) (time.Time, error) {
	tz := GetLocationRepository().GetTimezone(location)
	return util.AttachTimezoneInformationTz(timestamp, tz)
}

func (r *LocationStore) ReplaceAllowedBookers(location *Location, allowedBookersGroupIDs []string) error {
	if len(allowedBookersGroupIDs) == 0 {
		_, err := GetDatabase().DB().Exec("DELETE FROM locations_allowed_bookers WHERE location_id = $1", location.ID)
		return err
	}
	if _, err := GetDatabase().DB().Exec("DELETE FROM locations_allowed_bookers WHERE location_id = $1 AND group_id != ALL($2::uuid[])",
		location.ID, pq.StringArray(allowedBookersGroupIDs)); err != nil {
		return err
	}
	for _, groupID := range allowedBookersGroupIDs {
		if _, err := GetDatabase().DB().Exec("INSERT INTO locations_allowed_bookers (location_id, group_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", location.ID, groupID); err != nil {
			return err
		}
	}
	return nil
}

func (r *LocationStore) GetAllAllowedBookersForLocationList(locationIDs []string) ([]*LocationGroup, error) {
	var result []*LocationGroup
	rows, err := GetDatabase().DB().Query("SELECT location_id, group_id "+
		"FROM locations_allowed_bookers "+
		"WHERE location_id = ANY($1::uuid[])",
		pq.StringArray(locationIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &LocationGroup{}
		err = rows.Scan(&e.LocationID, &e.GroupID)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *LocationStore) GetAllAllowedBookersForLocation(locationID string) ([]*LocationGroup, error) {
	return r.GetAllAllowedBookersForLocationList([]string{locationID})
}

// locationVisibleToUserSQL returns a SQL AND-condition that is true when
// the location joined as "locations" is visible to a user from the booking
// perspective, mirroring LocationService.IsLocationVisibleForUser with
// bookingContext=true: a location is hidden when the organization enables
// hide_disallowed_locations (settings value "1", missing setting means
// off), restricts its allowed bookers to groups, and the user is not a
// member of any of those groups. userIDParam is the placeholder of the
// query parameter holding the user's ID (e.g. "$3").
//
// This duplicates the visibility rule in SQL so booking lists can be
// filtered in the database; keep it in sync with
// LocationService.IsLocationVisibleForUser.
func locationVisibleToUserSQL(userIDParam string) string {
	return "AND (" +
		"NOT EXISTS (SELECT 1 FROM settings s " +
		"WHERE s.organization_id = locations.organization_id " +
		"AND s.name = 'hide_disallowed_locations' AND s.value = '1') " +
		"OR NOT EXISTS (SELECT 1 FROM locations_allowed_bookers lab " +
		"WHERE lab.location_id = locations.id) " +
		"OR EXISTS (SELECT 1 FROM locations_allowed_bookers lab " +
		"JOIN users_groups ug ON ug.group_id = lab.group_id " +
		"WHERE lab.location_id = locations.id AND ug.user_id = " + userIDParam + ")" +
		") "
}
