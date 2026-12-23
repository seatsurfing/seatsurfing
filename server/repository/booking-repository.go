package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/lib/pq"

	. "github.com/seatsurfing/seatsurfing/server/api"
)

type BookingStore struct {
}

type BookingPresenceItem struct {
	User     *User
	Presence map[string]int
}

// DateRange is an inclusive [Enter, Leave] window used by the stats queries.
type DateRange struct {
	Enter time.Time
	Leave time.Time
}

// BookingCounts holds the booking counts shown on the stats summary page.
type BookingCounts struct {
	Total     int
	Current   int
	Today     int
	Yesterday int
	ThisWeek  int
}

var bookingRepository *BookingStore
var bookingRepositoryOnce sync.Once

func GetBookingRepository() *BookingStore {
	bookingRepositoryOnce.Do(func() {
		bookingRepository = &BookingStore{}
		_, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS bookings (" +
			"id uuid DEFAULT uuid_generate_v4(), " +
			"user_id uuid NOT NULL, " +
			"space_id uuid NOT NULL, " +
			"enter_time TIMESTAMP NOT NULL, " +
			"leave_time TIMESTAMP NOT NULL, " +
			"PRIMARY KEY (id))")
		if err != nil {
			panic(err)
		}
		_, err = GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_bookings_user_id ON bookings(user_id)")
		if err != nil {
			panic(err)
		}
	})
	return bookingRepository
}

func (r *BookingStore) RunSchemaUpgrade(curVersion, targetVersion int) {
	if curVersion < 18 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE bookings " +
			"ADD COLUMN IF NOT EXISTS caldav_id VARCHAR NOT NULL DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 22 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE bookings " +
			"ADD COLUMN IF NOT EXISTS approved BOOLEAN DEFAULT TRUE"); err != nil {
			panic(err)
		}
	}
	if curVersion < 23 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE bookings " +
			"ADD COLUMN IF NOT EXISTS subject VARCHAR NOT NULL DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 24 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE bookings " +
			"ADD COLUMN IF NOT EXISTS recurring_id uuid"); err != nil {
			panic(err)
		}
	}
	if curVersion < 27 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE bookings " +
			"ADD COLUMN IF NOT EXISTS created_at_utc TIMESTAMP NULL DEFAULT NULL"); err != nil {
			panic(err)
		}
	}
	if curVersion < 45 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE bookings " +
			"ADD COLUMN IF NOT EXISTS last_info_mail_sent_at_utc TIMESTAMP NULL DEFAULT NULL"); err != nil {
			panic(err)
		}
	}
	if curVersion < 46 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE bookings " +
			"ADD COLUMN IF NOT EXISTS reminder_sent_at_utc TIMESTAMP NULL DEFAULT NULL"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_bookings_reminder_due ON bookings(enter_time) WHERE reminder_sent_at_utc IS NULL AND approved = true"); err != nil {
			panic(err)
		}
	}
	if curVersion < 51 {
		if _, err := GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_bookings_space_time ON bookings(space_id, enter_time, leave_time)"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_bookings_pending ON bookings(space_id, leave_time) WHERE approved = false"); err != nil {
			panic(err)
		}
	}
	if curVersion < 57 {
		// Denormalized from spaces/locations so organization- and
		// location-scoped time-range queries (booking.filter, booking.current,
		// space.availability, stats.summary) can filter on an indexed bookings
		// column instead of joining through spaces and locations just to test
		// organization_id/location_id, which forced a near-full scan of
		// bookings at scale. Safe to denormalize because a space's location_id
		// and a location's organization_id are both immutable once set (the
		// routers never let either change), so these columns never go stale
		// after being populated at booking creation time. Moving a booking
		// to another space refreshes them (see Update).
		if _, err := GetDatabase().DB().Exec("ALTER TABLE bookings ADD COLUMN IF NOT EXISTS location_id uuid"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("ALTER TABLE bookings ADD COLUMN IF NOT EXISTS organization_id uuid"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("UPDATE bookings SET location_id = spaces.location_id, organization_id = locations.organization_id " +
			"FROM spaces INNER JOIN locations ON locations.id = spaces.location_id " +
			"WHERE spaces.id = bookings.space_id AND bookings.location_id IS NULL"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_bookings_org_time ON bookings(organization_id, enter_time, leave_time)"); err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_bookings_location_time ON bookings(location_id, enter_time, leave_time)"); err != nil {
			panic(err)
		}
	}
	if curVersion < 59 {
		// Public bookings (see public_bookings table) have no user account.
		if _, err := GetDatabase().DB().Exec("ALTER TABLE bookings ALTER COLUMN user_id DROP NOT NULL"); err != nil {
			panic(err)
		}
		// bookings points at its public_bookings row via public_id,
		// analogous to recurring_id.
		if _, err := GetDatabase().DB().Exec("ALTER TABLE bookings " +
			"ADD COLUMN IF NOT EXISTS public_id uuid"); err != nil {
			panic(err)
		}
	}
}

func (r *BookingStore) PurgeOldBookings(batchSize int) (int, error) {

	// delete old bookings (limit number of deletion by batch size and delete oldest first)
	result, err := GetDatabase().DB().Exec(`
		DELETE FROM bookings 
		WHERE id IN (
			SELECT b.id
			FROM bookings b
			INNER JOIN spaces s ON b.space_id = s.id
			INNER JOIN locations l ON s.location_id = l.id
			INNER JOIN organizations o ON l.organization_id = o.id
			INNER JOIN settings settings_enabled ON o.id = settings_enabled.organization_id
			INNER JOIN settings settings_days ON o.id = settings_days.organization_id
			WHERE settings_enabled.name = $1
			  AND settings_enabled.value = '1'
			  AND settings_days.name = $2
			  AND b.leave_time < CURRENT_DATE - INTERVAL '1 day' * settings_days.value::INTEGER
			  AND b.leave_time < CURRENT_DATE - INTERVAL '1 day' * $3
			ORDER BY b.leave_time ASC
			LIMIT $4
		)`,
		SettingBookingRetentionEnabled.Name,
		SettingBookingRetentionDays.Name,
		30, // *never* delete bookings that are not older than 30 days
		batchSize,
	)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	if rowsAffected == 0 {
		return 0, nil
	}

	// delete orphaned recurring bookings
	_, err = GetDatabase().DB().Exec(`
		DELETE FROM recurring_bookings
		WHERE id NOT IN (
			SELECT DISTINCT recurring_id
			FROM bookings
			WHERE recurring_id IS NOT NULL
		)
	`)
	if err != nil {
		return int(rowsAffected), err
	}

	// delete orphaned public bookings
	_, err = GetDatabase().DB().Exec(`
		DELETE FROM public_bookings
		WHERE id NOT IN (
			SELECT DISTINCT public_id
			FROM bookings
			WHERE public_id IS NOT NULL
		)
	`)
	if err != nil {
		return int(rowsAffected), err
	}

	return int(rowsAffected), nil
}

func (r *BookingStore) Create(e *Booking) error {
	var id string
	// location_id/organization_id are looked up from the space being booked
	// rather than taken as input, so the denormalized columns always reflect
	// the space's actual (immutable) location and organization.
	err := GetDatabase().DB().QueryRow("INSERT INTO bookings "+
		"(user_id, space_id, location_id, organization_id, enter_time, leave_time, caldav_id, approved, subject, recurring_id, public_id, created_at_utc) "+
		"SELECT $1, $2, spaces.location_id, locations.organization_id, $3, $4, $5, $6, $7, $8, $9, $10 "+
		"FROM spaces INNER JOIN locations ON locations.id = spaces.location_id "+
		"WHERE spaces.id = $2 "+
		"RETURNING id",
		NullUUID(e.UserID), e.SpaceID, e.Enter, e.Leave, e.CalDavID, e.Approved, e.Subject, CheckNullUUID(e.RecurringID), CheckNullUUID(e.PublicID), time.Now().UTC()).Scan(&id)
	if err != nil {
		return err
	}
	e.ID = id
	return nil
}

// AcquireBookingCreateLock serializes booking create/update requests that
// share a user or a location. Without it, two concurrent requests can each
// read the current booking counts/conflicts before either has committed its
// insert, so both pass the "max bookings per user", "max concurrent bookings
// per user/location" and space-conflict checks and jointly end up exceeding
// the limit they were each individually checked against.
//
// The lock is a pair of Postgres transaction-scoped advisory locks (user,
// then location) held on a dedicated transaction that does not touch any
// table; it is released by committing that transaction, which the caller
// must do exactly once (typically via defer) after its check-then-write
// critical section completes. Every caller acquires the two locks in the
// same order (user before location), so they can never deadlock on
// each other.
func AcquireBookingCreateLock(userID, locationID string) (func(), error) {
	tx, err := GetDatabase().DB().Begin()
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", userID); err != nil {
		tx.Rollback()
		return nil, err
	}
	if _, err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", locationID); err != nil {
		tx.Rollback()
		return nil, err
	}
	return func() {
		if err := tx.Commit(); err != nil {
			log.Println(err)
		}
	}, nil
}

func (r *BookingStore) GetOne(id string) (*BookingDetails, error) {
	e := &BookingDetails{}
	err := GetDatabase().DB().QueryRow("SELECT bookings.id, COALESCE(bookings.user_id::text, ''), bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.public_id, COALESCE(public_bookings.external_id::text, ''), bookings.created_at_utc, bookings.reminder_sent_at_utc, "+
		"spaces.id, spaces.location_id, spaces.name, "+
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, "+
		"COALESCE(users.email, ''), COALESCE(users.firstname, ''), COALESCE(users.lastname, ''), "+
		"COALESCE(public_bookings.name, ''), COALESCE(public_bookings.email, ''), COALESCE(public_bookings.language, '') "+
		"FROM bookings "+
		"INNER JOIN spaces ON bookings.space_id = spaces.id "+
		"INNER JOIN locations ON spaces.location_id = locations.id "+
		"LEFT JOIN users ON bookings.user_id = users.id "+
		"LEFT JOIN public_bookings ON public_bookings.id = bookings.public_id "+
		"WHERE bookings.id = $1",
		id).Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.PublicID, &e.PublicExternalID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname, &e.PublicName, &e.PublicEmail, &e.PublicLanguage)
	if err != nil {
		return nil, err
	}
	return e, nil
}

// GetOneByExternalID looks up a public booking by its public_bookings
// external_id (used by the public booking details/cancel page), as opposed
// to GetOne's internal id which is never exposed to unauthenticated callers.
func (r *BookingStore) GetOneByExternalID(externalID string) (*BookingDetails, error) {
	e := &BookingDetails{}
	err := GetDatabase().DB().QueryRow("SELECT bookings.id, COALESCE(bookings.user_id::text, ''), bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.public_id, COALESCE(public_bookings.external_id::text, ''), bookings.created_at_utc, bookings.reminder_sent_at_utc, "+
		"spaces.id, spaces.location_id, spaces.name, "+
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, "+
		"COALESCE(users.email, ''), COALESCE(users.firstname, ''), COALESCE(users.lastname, ''), "+
		"COALESCE(public_bookings.name, ''), COALESCE(public_bookings.email, ''), COALESCE(public_bookings.language, '') "+
		"FROM bookings "+
		"INNER JOIN spaces ON bookings.space_id = spaces.id "+
		"INNER JOIN locations ON spaces.location_id = locations.id "+
		"LEFT JOIN users ON bookings.user_id = users.id "+
		"INNER JOIN public_bookings ON public_bookings.id = bookings.public_id "+
		"WHERE public_bookings.external_id = $1",
		externalID).Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.PublicID, &e.PublicExternalID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname, &e.PublicName, &e.PublicEmail, &e.PublicLanguage)
	if err != nil {
		return nil, err
	}
	return e, nil
}

// KioskBookingEntry holds the minimal booking data needed for the kiosk display.
type KioskBookingEntry struct {
	ID            string
	UserID        string
	UserEmail     string
	UserFirstname string
	UserLastname  string
	PublicName    string
	PublicEmail   string
	Enter         time.Time
	Leave         time.Time
	Subject       string
}

// GetCurrentAndNextBySpaceID returns the currently-active booking and the next upcoming
// booking for a space, both evaluated relative to now.
func (r *BookingStore) GetCurrentAndNextBySpaceID(spaceID string, now time.Time) (*KioskBookingEntry, *KioskBookingEntry, error) {
	var current *KioskBookingEntry
	c := &KioskBookingEntry{}
	err := GetDatabase().DB().QueryRow(
		"SELECT bookings.id, COALESCE(bookings.user_id::text, ''), COALESCE(users.email, ''), COALESCE(users.firstname, ''), COALESCE(users.lastname, ''), COALESCE(public_bookings.name, ''), COALESCE(public_bookings.email, ''), bookings.enter_time, bookings.leave_time, bookings.subject "+
			"FROM bookings "+
			"LEFT JOIN users ON users.id = bookings.user_id "+
			"LEFT JOIN public_bookings ON public_bookings.id = bookings.public_id "+
			"WHERE bookings.space_id = $1 "+
			"AND bookings.enter_time <= $2 AND bookings.leave_time >= $2 "+
			"AND bookings.approved = true "+
			"ORDER BY bookings.enter_time ASC LIMIT 1",
		spaceID, now).Scan(&c.ID, &c.UserID, &c.UserEmail, &c.UserFirstname, &c.UserLastname, &c.PublicName, &c.PublicEmail, &c.Enter, &c.Leave, &c.Subject)
	if err == nil {
		current = c
	}

	var next *KioskBookingEntry
	n := &KioskBookingEntry{}
	err2 := GetDatabase().DB().QueryRow(
		"SELECT bookings.id, COALESCE(bookings.user_id::text, ''), COALESCE(users.email, ''), COALESCE(users.firstname, ''), COALESCE(users.lastname, ''), COALESCE(public_bookings.name, ''), COALESCE(public_bookings.email, ''), bookings.enter_time, bookings.leave_time, bookings.subject "+
			"FROM bookings "+
			"LEFT JOIN users ON users.id = bookings.user_id "+
			"LEFT JOIN public_bookings ON public_bookings.id = bookings.public_id "+
			"WHERE bookings.space_id = $1 "+
			"AND bookings.enter_time > $2 "+
			"AND bookings.approved = true "+
			"ORDER BY bookings.enter_time ASC LIMIT 1",
		spaceID, now).Scan(&n.ID, &n.UserID, &n.UserEmail, &n.UserFirstname, &n.UserLastname, &n.PublicName, &n.PublicEmail, &n.Enter, &n.Leave, &n.Subject)
	if err2 == nil {
		next = n
	}

	return current, next, nil
}

// Get first current or upcoming booking by user
func (r *BookingStore) GetFirstUpcomingOrCurrentBookingByUserID(userID string) (*BookingDetails, error) {
	e := &BookingDetails{}
	err := GetDatabase().DB().QueryRow("SELECT bookings.id, bookings.user_id, bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.created_at_utc, bookings.reminder_sent_at_utc, "+
		"spaces.id, spaces.location_id, spaces.name, "+
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, "+
		"users.email, users.firstname, users.lastname "+
		"FROM bookings "+
		"INNER JOIN spaces ON bookings.space_id = spaces.id "+
		"INNER JOIN locations ON spaces.location_id = locations.id "+
		"INNER JOIN users ON bookings.user_id = users.id "+
		"WHERE bookings.user_id = $1 AND bookings.leave_time > $2 "+
		"ORDER BY bookings.enter_time ASC LIMIT 1",
		userID, time.Now()).Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *BookingStore) GetAllByOrg(organizationID string, startTime, endTime time.Time, userEmails []string, locationId string, subject string) ([]*BookingDetails, error) {
	var result []*BookingDetails
	query := "SELECT bookings.id, COALESCE(bookings.user_id::text, ''), bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.created_at_utc, bookings.reminder_sent_at_utc, " +
		"spaces.id, spaces.location_id, spaces.name, " +
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, " +
		"COALESCE(users.email, ''), COALESCE(users.firstname, ''), COALESCE(users.lastname, ''), " +
		"COALESCE(public_bookings.name, ''), COALESCE(public_bookings.email, '') " +
		"FROM bookings " +
		"INNER JOIN spaces ON bookings.space_id = spaces.id " +
		"INNER JOIN locations ON spaces.location_id = locations.id " +
		"LEFT JOIN users ON bookings.user_id = users.id " +
		"LEFT JOIN public_bookings ON public_bookings.id = bookings.public_id " +
		"WHERE bookings.organization_id = $1 AND enter_time < $3 AND leave_time > $2"
	args := []any{organizationID, startTime, endTime}
	if len(userEmails) > 0 {
		query += fmt.Sprintf(" AND LOWER(users.email) = ANY($%d)", len(args)+1)
		args = append(args, pq.Array(userEmails))
	}
	if locationId != "" {
		query += fmt.Sprintf(" AND locations.id = $%d", len(args)+1)
		args = append(args, locationId)
	}
	if subject != "" {
		query += fmt.Sprintf(" AND STRPOS(LOWER(bookings.subject), LOWER($%d)) > 0", len(args)+1)
		args = append(args, subject)
	}
	query += " ORDER BY enter_time"
	rows, err := GetDatabase().DB().Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &BookingDetails{}
		err = rows.Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname, &e.PublicName, &e.PublicEmail)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *BookingStore) GetAllCurrentByOrg(organizationID string, userEmails []string, locationId string, subject string) ([]*BookingDetails, error) {
	var result []*BookingDetails
	query := "SELECT bookings.id, COALESCE(bookings.user_id::text, ''), bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.created_at_utc, bookings.reminder_sent_at_utc, " +
		"spaces.id, spaces.location_id, spaces.name, " +
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, " +
		"COALESCE(users.email, ''), COALESCE(users.firstname, ''), COALESCE(users.lastname, ''), " +
		"COALESCE(public_bookings.name, ''), COALESCE(public_bookings.email, '') " +
		"FROM bookings " +
		"INNER JOIN spaces ON bookings.space_id = spaces.id " +
		"INNER JOIN locations ON spaces.location_id = locations.id " +
		"LEFT JOIN users ON bookings.user_id = users.id " +
		"LEFT JOIN public_bookings ON public_bookings.id = bookings.public_id " +
		"CROSS JOIN LATERAL (SELECT COALESCE(NULLIF(locations.tz, ''), NULLIF((SELECT value FROM settings WHERE organization_id = $1 AND name = 'default_timezone'), ''), 'UTC') AS tz) AS effective_tz " +
		"WHERE bookings.organization_id = $1 " +
		"AND enter_time <= (NOW() AT TIME ZONE effective_tz.tz) " +
		"AND leave_time >= (NOW() AT TIME ZONE effective_tz.tz)"
	args := []interface{}{organizationID}
	if len(userEmails) > 0 {
		query += fmt.Sprintf(" AND LOWER(users.email) = ANY($%d)", len(args)+1)
		args = append(args, pq.Array(userEmails))
	}
	if locationId != "" {
		query += fmt.Sprintf(" AND locations.id = $%d", len(args)+1)
		args = append(args, locationId)
	}
	if subject != "" {
		query += fmt.Sprintf(" AND STRPOS(LOWER(bookings.subject), LOWER($%d)) > 0", len(args)+1)
		args = append(args, subject)
	}
	query += " ORDER BY enter_time"

	rows, err := GetDatabase().DB().Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &BookingDetails{}
		err = rows.Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname, &e.PublicName, &e.PublicEmail)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *BookingStore) GetAllByUser(userID string, startTime time.Time) ([]*BookingDetails, error) {
	var result []*BookingDetails
	rows, err := GetDatabase().DB().Query("SELECT bookings.id, bookings.user_id, bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.created_at_utc, bookings.reminder_sent_at_utc, "+
		"spaces.id, spaces.location_id, spaces.name, "+
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, "+
		"users.email, users.firstname, users.lastname "+
		"FROM bookings "+
		"INNER JOIN spaces ON bookings.space_id = spaces.id "+
		"INNER JOIN locations ON spaces.location_id = locations.id "+
		"INNER JOIN users ON bookings.user_id = users.id "+
		"WHERE user_id = $1 AND leave_time >= $2 "+
		"ORDER BY enter_time", userID, startTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &BookingDetails{}
		err = rows.Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

// GetAllByUserVisibleTo returns the bookings of buddyID from startTime on
// whose location is visible to userID from the booking perspective (see
// locationVisibleToUserSQL), ordered by enter_time. Locations hidden from
// userID by the hide_disallowed_locations setting are excluded in the
// query, so callers never materialize them.
func (r *BookingStore) GetAllByUserVisibleTo(userID, buddyID string, startTime time.Time) ([]*BookingDetails, error) {
	var result []*BookingDetails
	rows, err := GetDatabase().DB().Query("SELECT bookings.id, bookings.user_id, bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.created_at_utc, bookings.reminder_sent_at_utc, "+
		"spaces.id, spaces.location_id, spaces.name, "+
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, "+
		"users.email, users.firstname, users.lastname "+
		"FROM bookings "+
		"INNER JOIN spaces ON bookings.space_id = spaces.id "+
		"INNER JOIN locations ON spaces.location_id = locations.id "+
		"INNER JOIN users ON bookings.user_id = users.id "+
		"WHERE bookings.user_id = $1 AND bookings.leave_time >= $2 "+
		locationVisibleToUserSQL("$3")+
		"ORDER BY bookings.enter_time", buddyID, startTime, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &BookingDetails{}
		err = rows.Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

// GetFirstUpcomingOrCurrentBookingByUserIDVisibleTo returns the first
// current or upcoming booking of buddyID whose location is visible to
// userID from the booking perspective (see locationVisibleToUserSQL), or
// nil if there is none.
func (r *BookingStore) GetFirstUpcomingOrCurrentBookingByUserIDVisibleTo(userID, buddyID string) (*BookingDetails, error) {
	e := &BookingDetails{}
	err := GetDatabase().DB().QueryRow("SELECT bookings.id, bookings.user_id, bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.created_at_utc, bookings.reminder_sent_at_utc, "+
		"spaces.id, spaces.location_id, spaces.name, "+
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, "+
		"users.email, users.firstname, users.lastname "+
		"FROM bookings "+
		"INNER JOIN spaces ON bookings.space_id = spaces.id "+
		"INNER JOIN locations ON spaces.location_id = locations.id "+
		"INNER JOIN users ON bookings.user_id = users.id "+
		"WHERE bookings.user_id = $1 AND bookings.leave_time > $2 "+
		locationVisibleToUserSQL("$3")+
		"ORDER BY bookings.enter_time ASC LIMIT 1",
		buddyID, time.Now(), userID).Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return e, nil
}

// GetAllByUserInRange returns the user's bookings in the organization overlapping [startTime, endTime), most recent first.
func (r *BookingStore) GetAllByUserInRange(organizationID, userID string, startTime, endTime time.Time) ([]*BookingDetails, error) {
	var result []*BookingDetails
	rows, err := GetDatabase().DB().Query("SELECT bookings.id, bookings.user_id, bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.created_at_utc, bookings.reminder_sent_at_utc, "+
		"spaces.id, spaces.location_id, spaces.name, "+
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, "+
		"users.email, users.firstname, users.lastname "+
		"FROM bookings "+
		"INNER JOIN spaces ON bookings.space_id = spaces.id "+
		"INNER JOIN locations ON spaces.location_id = locations.id "+
		"INNER JOIN users ON bookings.user_id = users.id "+
		"WHERE bookings.organization_id = $1 AND bookings.user_id = $2 AND enter_time < $4 AND leave_time > $3 "+
		"ORDER BY enter_time DESC", organizationID, userID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &BookingDetails{}
		err = rows.Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

// GetPastByUser returns a page of the user's bookings that have ended at their location's wall-clock time, most recent first.
func (r *BookingStore) GetPastByUser(organizationID, userID string, offset, limit int) ([]*BookingDetails, error) {
	var result []*BookingDetails
	rows, err := GetDatabase().DB().Query("SELECT bookings.id, bookings.user_id, bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.created_at_utc, bookings.reminder_sent_at_utc, "+
		"spaces.id, spaces.location_id, spaces.name, "+
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, "+
		"users.email, users.firstname, users.lastname "+
		"FROM bookings "+
		"INNER JOIN spaces ON bookings.space_id = spaces.id "+
		"INNER JOIN locations ON spaces.location_id = locations.id "+
		"INNER JOIN users ON bookings.user_id = users.id "+
		"CROSS JOIN LATERAL (SELECT COALESCE(NULLIF(locations.tz, ''), NULLIF((SELECT value FROM settings WHERE organization_id = $1 AND name = 'default_timezone'), ''), 'UTC') AS tz) AS effective_tz "+
		"WHERE bookings.organization_id = $1 AND bookings.user_id = $2 "+
		"AND leave_time <= (NOW() AT TIME ZONE effective_tz.tz) "+
		"ORDER BY enter_time DESC, bookings.id DESC "+
		"OFFSET $3 LIMIT $4", organizationID, userID, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &BookingDetails{}
		err = rows.Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *BookingStore) GetAllByRecurringID(recurringID string) ([]*BookingDetails, error) {
	var result []*BookingDetails
	rows, err := GetDatabase().DB().Query("SELECT bookings.id, bookings.user_id, bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.created_at_utc, bookings.reminder_sent_at_utc, "+
		"spaces.id, spaces.location_id, spaces.name, "+
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, "+
		"users.email, users.firstname, users.lastname "+
		"FROM bookings "+
		"INNER JOIN spaces ON bookings.space_id = spaces.id "+
		"INNER JOIN locations ON spaces.location_id = locations.id "+
		"INNER JOIN users ON bookings.user_id = users.id "+
		"WHERE recurring_id = $1 "+
		"ORDER BY enter_time", recurringID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &BookingDetails{}
		err = rows.Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

// Update persists a booking's editable fields. It deliberately leaves
// caldav_id untouched: that column is written only by UpdateCalDavID, so a
// stale snapshot cannot erase an ID saved by an asynchronous side effect.
func (r *BookingStore) Update(e *Booking) error {
	_, err := GetDatabase().DB().Exec("UPDATE bookings SET "+
		"user_id = $1, "+
		"space_id = $2, "+
		"enter_time = $3, "+
		"leave_time = $4, "+
		"approved = $5, "+
		"subject = $6, "+
		"recurring_id = $7, "+
		"public_id = $8, "+
		"reminder_sent_at_utc = NULL, "+
		// A booking may move to a space in another location, so refresh the
		// denormalized columns from the (possibly new) space.
		"location_id = (SELECT spaces.location_id FROM spaces WHERE spaces.id = $2), "+
		"organization_id = (SELECT locations.organization_id FROM spaces INNER JOIN locations ON locations.id = spaces.location_id WHERE spaces.id = $2) "+
		"WHERE id = $9",
		NullUUID(e.UserID), e.SpaceID, e.Enter, e.Leave, e.Approved, e.Subject, CheckNullUUID(e.RecurringID), CheckNullUUID(e.PublicID), e.ID)
	return err
}

// UpdateCalDavID sets only the CalDAV event ID, so a delayed side effect
// cannot overwrite changes persisted after its booking snapshot was taken.
func (r *BookingStore) UpdateCalDavID(id string, calDavID string) error {
	_, err := GetDatabase().DB().Exec("UPDATE bookings SET caldav_id = $1 WHERE id = $2", calDavID, id)
	return err
}

func (r *BookingStore) UpdateLastInfoMailSentAt(id string, t *time.Time) error {
	_, err := GetDatabase().DB().Exec("UPDATE bookings SET last_info_mail_sent_at_utc = $1 WHERE id = $2", t, id)
	return err
}

func (r *BookingStore) SetReminderSent(id string, t *time.Time) error {
	_, err := GetDatabase().DB().Exec("UPDATE bookings SET reminder_sent_at_utc = $1 WHERE id = $2", t, id)
	return err
}

func (r *BookingStore) GetBookingsDueForReminder(batchSize int) ([]*BookingDetails, error) {
	var result []*BookingDetails
	rows, err := GetDatabase().DB().Query("SELECT bookings.id, bookings.user_id, bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, bookings.created_at_utc, bookings.reminder_sent_at_utc, "+
		"spaces.id, spaces.location_id, spaces.name, "+
		"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, "+
		"users.email, users.firstname, users.lastname "+
		"FROM bookings "+
		"INNER JOIN spaces ON bookings.space_id = spaces.id "+
		"INNER JOIN locations ON spaces.location_id = locations.id "+
		"INNER JOIN users ON bookings.user_id = users.id "+
		"WHERE bookings.reminder_sent_at_utc IS NULL "+
		"AND bookings.approved = true "+
		"AND bookings.enter_time > (NOW() AT TIME ZONE 'UTC') + INTERVAL '20 hours' "+
		"AND bookings.enter_time <= (NOW() AT TIME ZONE 'UTC') + INTERVAL '25 hours' "+
		"AND (bookings.last_info_mail_sent_at_utc IS NULL OR bookings.last_info_mail_sent_at_utc < (NOW() AT TIME ZONE 'UTC') - INTERVAL '24 hours') "+
		"AND EXISTS (SELECT 1 FROM users_preferences "+
		"WHERE users_preferences.user_id = bookings.user_id "+
		"AND users_preferences.name = $2 AND users_preferences.value = '1') "+
		"ORDER BY bookings.enter_time ASC "+
		"LIMIT $1",
		batchSize, PreferenceMailReminder.Name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &BookingDetails{}
		err = rows.Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.CreatedAtUTC, &e.ReminderSentAtUTC, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *BookingStore) Delete(e *BookingDetails) error {
	_, err := GetDatabase().DB().Exec("DELETE FROM bookings WHERE id = $1", e.ID)
	if err != nil {
		return err
	}

	// also delete the recurring booking if the last booking (of the series) was deleted
	if e.RecurringID != "" {
		_, err := GetDatabase().DB().Exec("DELETE FROM recurring_bookings "+
			"WHERE id = $1 "+
			"AND (SELECT COUNT(*) FROM bookings WHERE recurring_id = $1) = 0", e.RecurringID)
		if err != nil {
			return err
		}
	}
	// a public booking's public_bookings row is 1:1 and now orphaned
	if e.PublicID != "" {
		if _, err := GetDatabase().DB().Exec("DELETE FROM public_bookings WHERE id = $1", e.PublicID); err != nil {
			return err
		}
	}
	return nil
}

func (r *BookingStore) GetCountAll() (int, error) {
	var res int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(id) " +
		"FROM bookings").Scan(&res)
	return res, err
}

// GetCountsSummary returns the booking counts needed by the stats summary in a
// single pass over the organization's bookings, instead of one query each.
func (r *BookingStore) GetCountsSummary(organizationID string, today, yesterday, thisWeek DateRange) (BookingCounts, error) {
	var res BookingCounts
	err := GetDatabase().DB().QueryRow("SELECT COUNT(bookings.id), "+
		"COUNT(bookings.id) FILTER (WHERE enter_time <= (NOW() AT TIME ZONE effective_tz.tz) AND leave_time >= (NOW() AT TIME ZONE effective_tz.tz)), "+
		"COUNT(bookings.id) FILTER (WHERE enter_time <= $3 AND leave_time >= $2), "+
		"COUNT(bookings.id) FILTER (WHERE enter_time <= $5 AND leave_time >= $4), "+
		"COUNT(bookings.id) FILTER (WHERE enter_time <= $7 AND leave_time >= $6) "+
		"FROM bookings "+
		"INNER JOIN spaces ON spaces.id = bookings.space_id "+
		"INNER JOIN locations ON locations.id = spaces.location_id "+
		"CROSS JOIN LATERAL (SELECT COALESCE(NULLIF(locations.tz, ''), NULLIF((SELECT value FROM settings WHERE organization_id = $1 AND name = 'default_timezone'), ''), 'UTC') AS tz) AS effective_tz "+
		"WHERE bookings.organization_id = $1",
		organizationID,
		today.Enter, today.Leave,
		yesterday.Enter, yesterday.Leave,
		thisWeek.Enter, thisWeek.Leave).
		Scan(&res.Total, &res.Current, &res.Today, &res.Yesterday, &res.ThisWeek)
	return res, err
}

func (r *BookingStore) GetCountByWeekday(organizationID string, location *Location, enter *time.Time, leave *time.Time) ([7]int, error) {
	var res [7]int
	// Filters on the denormalized bookings.organization_id/location_id
	// columns, so this can use idx_bookings_org_time/idx_bookings_location_time
	// instead of joining through spaces/locations just to test those columns.
	query := "SELECT EXTRACT(DOW FROM enter_time)::int AS dow, COUNT(*) " +
		"FROM bookings " +
		"WHERE organization_id = $1"
	args := []any{organizationID}
	if enter != nil && leave != nil {
		query += fmt.Sprintf(" AND enter_time >= $%d AND enter_time <= $%d", len(args)+1, len(args)+2)
		args = append(args, *enter, *leave)
	}
	if location != nil {
		query += fmt.Sprintf(" AND location_id = $%d", len(args)+1)
		args = append(args, location.ID)
	}
	query += " GROUP BY dow"
	rows, err := GetDatabase().DB().Query(query, args...)
	if err != nil {
		return res, err
	}
	defer rows.Close()
	for rows.Next() {
		var dow, count int
		if err := rows.Scan(&dow, &count); err != nil {
			return res, err
		}
		if dow >= 0 && dow <= 6 {
			res[dow] = count
		}
	}
	return res, rows.Err()
}

// UserBookingCount is the number of bookings a single user made in a stats window.
type UserBookingCount struct {
	UserID     string
	Count      int
	FirstEnter time.Time
	LastEnter  time.Time
}

// GetCountPerUser returns the number of bookings per user (only users with at
// least one booking), optionally restricted to a location and an enter_time window.
// Public bookings (user_id IS NULL) are not attributed to any user and are excluded.
func (r *BookingStore) GetCountPerUser(organizationID string, location *Location, enter *time.Time, leave *time.Time) ([]*UserBookingCount, error) {
	query := "SELECT user_id, COUNT(*), MIN(enter_time), MAX(enter_time) " +
		"FROM bookings " +
		"WHERE organization_id = $1 AND user_id IS NOT NULL"
	args := []any{organizationID}
	if enter != nil && leave != nil {
		query += fmt.Sprintf(" AND enter_time >= $%d AND enter_time <= $%d", len(args)+1, len(args)+2)
		args = append(args, *enter, *leave)
	}
	if location != nil {
		query += fmt.Sprintf(" AND location_id = $%d", len(args)+1)
		args = append(args, location.ID)
	}
	query += " GROUP BY user_id"
	rows, err := GetDatabase().DB().Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []*UserBookingCount
	for rows.Next() {
		e := &UserBookingCount{}
		if err := rows.Scan(&e.UserID, &e.Count, &e.FirstEnter, &e.LastEnter); err != nil {
			return nil, err
		}
		res = append(res, e)
	}
	return res, rows.Err()
}

// GetCountByDuration counts bookings grouped by their duration, optionally
// restricted to a location and an enter_time window. boundsSeconds are the
// ascending, exclusive upper bounds of all but the last bucket, so the result
// has len(boundsSeconds)+1 entries: [0,b0), [b0,b1), ..., [bn, ∞).
func (r *BookingStore) GetCountByDuration(organizationID string, location *Location, enter *time.Time, leave *time.Time, boundsSeconds []int) ([]int, error) {
	args := []any{organizationID}
	aggregates := make([]string, 0, len(boundsSeconds)+1)
	for i := 0; i <= len(boundsSeconds); i++ {
		conds := []string{}
		if i > 0 {
			args = append(args, boundsSeconds[i-1])
			conds = append(conds, fmt.Sprintf("d >= $%d", len(args)))
		}
		if i < len(boundsSeconds) {
			args = append(args, boundsSeconds[i])
			conds = append(conds, fmt.Sprintf("d < $%d", len(args)))
		}
		aggregates = append(aggregates, "COUNT(*) FILTER (WHERE "+strings.Join(conds, " AND ")+")")
	}
	// Filters on the denormalized bookings.organization_id/location_id
	// columns, so this can use idx_bookings_org_time/idx_bookings_location_time.
	inner := "SELECT EXTRACT(EPOCH FROM (leave_time - enter_time)) AS d " +
		"FROM bookings " +
		"WHERE organization_id = $1"
	if enter != nil && leave != nil {
		inner += fmt.Sprintf(" AND enter_time >= $%d AND enter_time <= $%d", len(args)+1, len(args)+2)
		args = append(args, *enter, *leave)
	}
	if location != nil {
		inner += fmt.Sprintf(" AND location_id = $%d", len(args)+1)
		args = append(args, location.ID)
	}
	query := "SELECT " + strings.Join(aggregates, ", ") + " FROM (" + inner + ") AS durations"
	res := make([]int, len(aggregates))
	dest := make([]any, len(res))
	for i := range res {
		dest[i] = &res[i]
	}
	if err := GetDatabase().DB().QueryRow(query, args...).Scan(dest...); err != nil {
		return nil, err
	}
	return res, nil
}

// GetTotalBookedMinutesMulti computes the booked minutes for several windows in
// a single query, using one aggregate per window.
func (r *BookingStore) GetTotalBookedMinutesMulti(organizationID string, ranges []DateRange, location *Location) ([]int, error) {
	if len(ranges) == 0 {
		return nil, nil
	}
	args := []any{organizationID}
	aggregates := make([]string, 0, len(ranges))
	for _, rng := range ranges {
		enterPos, leavePos := len(args)+1, len(args)+2
		args = append(args, rng.Enter, rng.Leave)
		aggregates = append(aggregates, fmt.Sprintf(
			"COALESCE(SUM(EXTRACT(EPOCH FROM (LEAST(leave_time, $%d) - GREATEST(enter_time, $%d)))/60) "+
				"FILTER (WHERE enter_time <= $%d AND leave_time >= $%d), 0)",
			leavePos, enterPos, leavePos, enterPos))
	}
	// Filters on the denormalized bookings.organization_id/location_id
	// columns, so this can use idx_bookings_org_time/idx_bookings_location_time
	// instead of joining through spaces/locations just to test those columns.
	query := "SELECT " + strings.Join(aggregates, ", ") + " " +
		"FROM bookings " +
		"WHERE organization_id = $1"
	if location != nil {
		query += fmt.Sprintf(" AND location_id = $%d", len(args)+1)
		args = append(args, location.ID)
	}
	values := make([]float64, len(ranges))
	targets := make([]any, len(ranges))
	for i := range values {
		targets[i] = &values[i]
	}
	if err := GetDatabase().DB().QueryRow(query, args...).Scan(targets...); err != nil {
		return nil, err
	}
	res := make([]int, len(ranges))
	for i, v := range values {
		res[i] = int(math.RoundToEven(v))
	}
	return res, nil
}

// GetLoadMulti computes the space utilization for several windows, querying the
// booked minutes and the space count exactly once for all of them.
func (r *BookingStore) GetLoadMulti(organizationID string, ranges []DateRange, location *Location) ([]int, error) {
	res := make([]int, len(ranges))
	if len(ranges) == 0 {
		return res, nil
	}
	bookedMinutes, err := r.GetTotalBookedMinutesMulti(organizationID, ranges, location)
	if err != nil {
		return nil, err
	}
	var numSpaces int
	if location != nil {
		numSpaces, err = GetSpaceRepository().GetCountByLocation(organizationID, *location)
	} else {
		numSpaces, err = GetSpaceRepository().GetCount(organizationID)
	}
	if err != nil {
		return nil, err
	}
	if numSpaces == 0 {
		return res, nil
	}
	targetUtilizationHoursPerWeek, _ := GetSettingsRepository().GetInt(organizationID, SettingTargetUtilizationHoursPerWeek.Name)
	for i, rng := range ranges {
		res[i] = calcLoad(rng, bookedMinutes[i], numSpaces, targetUtilizationHoursPerWeek)
	}
	return res, nil
}

func calcLoad(rng DateRange, totalBookedMinutes, numSpaces, targetUtilizationHoursPerWeek int) int {
	if numSpaces == 0 || totalBookedMinutes == 0 {
		return 0
	}
	var totalTimeMinutes float64
	if targetUtilizationHoursPerWeek != 0 {
		totalTimeMinutes = math.Floor(rng.Leave.Sub(rng.Enter).Hours()/24*(float64(targetUtilizationHoursPerWeek)/7)*float64(numSpaces)) * 60
	} else {
		totalTimeMinutes = rng.Leave.Sub(rng.Enter).Minutes() * float64(numSpaces)
	}
	res := float64(totalBookedMinutes) / totalTimeMinutes * float64(100)
	return int(math.RoundToEven(res))
}

// GetTimeRangeByUser returns all bookings by a specific user which overlap
// with the provided time range. Time ranges are half-open, so a booking may
// start at the exact time another one ends.
func (r *BookingStore) GetTimeRangeByUser(userID string, enter time.Time, leave time.Time, excludeBookingID string) ([]*Booking, error) {
	var result []*Booking
	rows, err := GetDatabase().DB().Query("SELECT id, COALESCE(user_id::text, ''), space_id, enter_time, leave_time, caldav_id, approved, subject, recurring_id "+
		"FROM bookings "+
		"WHERE id::text != $4 AND user_id = $1 AND "+
		"enter_time < $3 AND leave_time > $2 "+
		"ORDER BY enter_time", userID, enter, leave, excludeBookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &Booking{}
		err = rows.Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

// GetConflicts returns bookings for a specific space which overlap
// with the specified enter and leave times. Time ranges are half-open, so
// back-to-back bookings (one ending when the next starts) do not conflict.
func (r *BookingStore) GetConflicts(spaceID string, enter time.Time, leave time.Time, excludeBookingID string) ([]*Booking, error) {
	var result []*Booking
	rows, err := GetDatabase().DB().Query("SELECT id, COALESCE(user_id::text, ''), space_id, enter_time, leave_time, caldav_id, approved, subject, recurring_id "+
		"FROM bookings "+
		"WHERE id::text != $1 AND space_id = $2 AND "+
		"enter_time < $4 AND leave_time > $3 "+
		"ORDER BY enter_time", excludeBookingID, spaceID, enter, leave)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &Booking{}
		err = rows.Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

// GetBookedSpaceIDs returns the IDs of all spaces in the location which have
// at least one booking overlapping [enter, leave), including public bookings
// which have no user.
func (r *BookingStore) GetBookedSpaceIDs(organizationID, locationID string, enter, leave time.Time) ([]string, error) {
	var result []string
	rows, err := GetDatabase().DB().Query("SELECT DISTINCT space_id "+
		"FROM bookings "+
		"WHERE organization_id = $1 AND location_id = $2 AND "+
		"enter_time < $4 AND leave_time > $3",
		organizationID, locationID, enter, leave)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var spaceID string
		if err := rows.Scan(&spaceID); err != nil {
			return nil, err
		}
		result = append(result, spaceID)
	}
	return result, rows.Err()
}

// GetConcurrent returns the maximum number of bookings in the location which
// are active at the same time within [enter, leave). Bookings are treated as
// half-open intervals [Enter, Leave), so back-to-back bookings don't overlap.
func (r *BookingStore) GetConcurrent(location *Location, enter time.Time, leave time.Time, excludeBookingID string) (int, error) {
	tz := GetLocationRepository().GetTimezone(location)
	targetTz, err := time.LoadLocation(tz)
	if err != nil {
		return 0, err
	}
	rows, err := GetDatabase().DB().Query("SELECT enter_time, leave_time "+
		"FROM bookings "+
		"WHERE id::text != $1 AND space_id IN (SELECT id FROM spaces WHERE location_id = $2) AND "+
		"enter_time < $4 AND leave_time > $3", excludeBookingID, location.ID, enter, leave)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	type event struct {
		at    time.Time
		delta int
	}
	var events []event
	for rows.Next() {
		var bookingEnter, bookingLeave time.Time
		if err := rows.Scan(&bookingEnter, &bookingLeave); err != nil {
			return 0, err
		}
		bookingEnter = ReattachTimezone(bookingEnter, targetTz)
		bookingLeave = ReattachTimezone(bookingLeave, targetTz)
		// Clip the booking to the requested interval
		if bookingEnter.Before(enter) {
			bookingEnter = enter
		}
		if bookingLeave.After(leave) {
			bookingLeave = leave
		}
		if !bookingEnter.Before(bookingLeave) {
			continue
		}
		events = append(events, event{at: bookingEnter, delta: 1}, event{at: bookingLeave, delta: -1})
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	// Process ends before starts at the same instant (half-open intervals)
	sort.Slice(events, func(i, j int) bool {
		if events[i].at.Equal(events[j].at) {
			return events[i].delta < events[j].delta
		}
		return events[i].at.Before(events[j].at)
	})
	max, cur := 0, 0
	for _, e := range events {
		cur += e.delta
		if cur > max {
			max = cur
		}
	}
	return max, nil
}

func (r *BookingStore) GetPresenceReport(organizationID string, location *Location, start time.Time, end time.Time, maxResults, offset int) ([]*BookingPresenceItem, error) {
	// Build list of users to include in report
	users, err := GetUserRepository().GetAll(organizationID, maxResults, offset)
	if err != nil {
		return nil, err
	}
	userIds := make([]string, len(users))
	for i, user := range users {
		userIds[i] = user.ID
	}

	// Prepare array of days to report
	var times []time.Time
	curTime := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
	var cols strings.Builder
	const DateFormat string = "2006-01-02"

	locationConditions := ""
	if location != nil {
		locationConditions = " AND b2.space_id IN (SELECT id FROM spaces WHERE location_id = $2) "
	}
	for curTime.Before(end) {
		times = append(times, curTime)
		cols.WriteString(", ")
		cols.WriteString("(SELECT COUNT(*) FROM bookings b2 WHERE b2.user_id = b.user_id AND '" + curTime.Format(DateFormat) + "'::DATE BETWEEN DATE(b2.enter_time) AND DATE(b2.leave_time)" + locationConditions + ")")
		curTime = curTime.AddDate(0, 0, 1)
	}

	// Prepare result
	res := make([]*BookingPresenceItem, len(users))
	for i, user := range users {
		presence := make(map[string]int)
		for _, time := range times {
			presence[time.Format(DateFormat)] = 0
		}
		item := &BookingPresenceItem{
			User:     user,
			Presence: presence,
		}
		res[i] = item
	}

	// Build query
	conditions := ""
	if location != nil {
		conditions = "AND b.space_id IN (SELECT id FROM spaces WHERE location_id = $2) "
	}
	stm := "SELECT b.user_id" + cols.String() + " " +
		"FROM bookings b " +
		"WHERE b.user_id = ANY($1) " + conditions +
		"GROUP BY b.user_id"
	var rows *sql.Rows
	if location != nil {
		rows, err = GetDatabase().DB().Query(stm, pq.Array(userIds), location.ID)
	} else {
		rows, err = GetDatabase().DB().Query(stm, pq.Array(userIds))
	}
	if err == sql.ErrNoRows {
		return res, nil
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		// Scan row
		dest := make([]interface{}, len(times)+1)
		dest[0] = new(string)
		for i := 1; i < len(times)+1; i++ {
			dest[i] = new(int)
		}
		if err := rows.Scan(dest...); err != nil {
			continue
		}

		// Get
		var item *BookingPresenceItem = nil
		for _, i := range res {
			if i.User.ID == *(dest[0].(*string)) {
				item = i
			}
		}
		if item == nil {
			continue
		}
		for i, time := range times {
			item.Presence[time.Format(DateFormat)] = *(dest[i+1].(*int))
		}
	}
	return res, nil
}

const bookingsPendingApprovalSelect = "SELECT bookings.id, COALESCE(bookings.user_id::text, ''), bookings.space_id, bookings.enter_time, bookings.leave_time, bookings.caldav_id, bookings.approved, bookings.subject, bookings.recurring_id, " +
	"spaces.id, spaces.location_id, spaces.name, " +
	"locations.id, locations.organization_id, locations.name, locations.description, locations.tz, " +
	"COALESCE(users.email, ''), COALESCE(users.firstname, ''), COALESCE(users.lastname, ''), " +
	"COALESCE(public_bookings.name, ''), COALESCE(public_bookings.email, '') " +
	"FROM bookings " +
	"INNER JOIN spaces ON bookings.space_id = spaces.id " +
	"INNER JOIN locations ON spaces.location_id = locations.id " +
	"LEFT JOIN users ON bookings.user_id = users.id " +
	"LEFT JOIN public_bookings ON public_bookings.id = bookings.public_id " +
	"WHERE bookings.approved = false AND " +
	"bookings.leave_time >= NOW() - INTERVAL '24 hours' AND "

func (r *BookingStore) GetBookingsRequiringApproval(approverUserID string) ([]*BookingDetails, error) {
	return r.queryBookingsRequiringApproval(bookingsPendingApprovalSelect+
		"bookings.space_id IN (SELECT space_id FROM spaces_approvers WHERE group_id IN ("+
		"SELECT group_id FROM users_groups WHERE user_id = $1"+
		")) "+
		"ORDER BY bookings.enter_time ASC", approverUserID)
}

// GetBookingsRequiringApprovalInOrg returns every pending booking of the
// organization, regardless of the approver groups of its space.
func (r *BookingStore) GetBookingsRequiringApprovalInOrg(organizationID string) ([]*BookingDetails, error) {
	return r.queryBookingsRequiringApproval(bookingsPendingApprovalSelect+
		"bookings.organization_id = $1 "+
		"ORDER BY bookings.enter_time ASC", organizationID)
}

func (r *BookingStore) queryBookingsRequiringApproval(query string, args ...any) ([]*BookingDetails, error) {
	rows, err := GetDatabase().DB().Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*BookingDetails
	for rows.Next() {
		e := &BookingDetails{}
		err = rows.Scan(&e.ID, &e.UserID, &e.SpaceID, &e.Enter, &e.Leave, &e.CalDavID, &e.Approved, &e.Subject, &e.RecurringID, &e.Space.ID, &e.Space.LocationID, &e.Space.Name, &e.Space.Location.ID, &e.Space.Location.OrganizationID, &e.Space.Location.Name, &e.Space.Location.Description, &e.Space.Location.Timezone, &e.UserEmail, &e.UserFirstname, &e.UserLastname, &e.PublicName, &e.PublicEmail)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *BookingStore) GetBookingsCountRequiringApproval(approverUserID string) (int, error) {
	var count int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(1) "+
		"FROM bookings "+
		"WHERE approved = false AND "+
		"leave_time >= NOW() - INTERVAL '24 hours' AND "+
		"space_id IN (SELECT space_id FROM spaces_approvers WHERE group_id IN ("+
		"SELECT group_id FROM users_groups WHERE user_id = $1"+
		"))", approverUserID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *BookingStore) GetBookingsCountRequiringApprovalInOrg(organizationID string) (int, error) {
	var count int
	err := GetDatabase().DB().QueryRow("SELECT COUNT(1) "+
		"FROM bookings "+
		"WHERE approved = false AND "+
		"leave_time >= NOW() - INTERVAL '24 hours' AND "+
		"organization_id = $1", organizationID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
