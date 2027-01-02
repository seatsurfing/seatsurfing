package service

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rustyoz/svg"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

// LocationService holds the location business logic shared by the REST API
// (package router) and the plugin host API.
type LocationService struct{}

var locationService *LocationService
var locationServiceOnce sync.Once

func GetLocationService() *LocationService {
	locationServiceOnce.Do(func() {
		locationService = &LocationService{}
	})
	return locationService
}

const (
	MaxLocationMapSize      = 5 * 1024 * 1024
	MaxLocationMapDimension = 10000
)

var locationMapLimits = ImageLimits{
	MaxBytes:     MaxLocationMapSize,
	MaxDimension: MaxLocationMapDimension,
	Formats:      []string{"png", "jpeg", "gif"},
}

var (
	ErrLocationMapTooLarge = errors.New("location map too large")
	ErrLocationMapInvalid  = errors.New("invalid location map")
)

// ParseLocationMap validates an uploaded floor plan (PNG, JPEG, GIF or SVG)
// and returns it with its format and pixel dimensions.
func (s *LocationService) ParseLocationMap(data []byte) (*LocationMap, error) {
	info, err := DecodeImageConfig(data, locationMapLimits)
	if errors.Is(err, ErrImageTooLarge) {
		return nil, ErrLocationMapTooLarge
	}
	if err != nil {
		if !s.hasSvgRootElement(data) {
			return nil, ErrLocationMapInvalid
		}
		if info, err = s.decodeSvgConfig(data); err != nil {
			return nil, ErrLocationMapInvalid
		}
	}
	return &LocationMap{
		Width:    info.Width,
		Height:   info.Height,
		MimeType: info.Format,
		Scale:    1.0,
		Data:     data,
	}, nil
}

func (s *LocationService) decodeSvgConfig(data []byte) (*ImageInfo, error) {
	parsedSvg, err := svg.ParseSvg(string(data), "", 1.0)
	if err != nil {
		return nil, err
	}
	width, err := CSSDimensionsToPixels(parsedSvg.Width)
	if err != nil {
		return nil, err
	}
	height, err := CSSDimensionsToPixels(parsedSvg.Height)
	if err != nil {
		return nil, err
	}
	if width < 1 || height < 1 || width > MaxLocationMapDimension || height > MaxLocationMapDimension {
		return nil, errors.New("invalid svg dimensions")
	}
	return &ImageInfo{Width: uint(width), Height: uint(height), Format: "svg+xml"}, nil
}

func (s *LocationService) hasSvgRootElement(data []byte) bool {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		if el, ok := token.(xml.StartElement); ok {
			return el.Name.Local == "svg"
		}
	}
}

// UserLocation is a location as seen by a specific user.
type UserLocation struct {
	Location *Location
	// AllowedBookers are the location's allowed booker groups; none means
	// everyone may book.
	AllowedBookers []*LocationGroup
	// Attributes are the location's attribute values (without the synthetic
	// search attributes).
	Attributes []*SpaceAttributeValue
	// AllowedForUser reports whether the user is in AllowedBookers (or there
	// are none).
	AllowedForUser bool
}

// SearchLocationsForUser returns the locations of user's organization that
// match attributes (all of them if there are none), including the synthetic
// numSpaces, numFreeSpaces and buddyOnSite attributes evaluated for the time
// between enter and leave.
func (s *LocationService) SearchLocationsForUser(user *User, enter, leave time.Time, attributes []SearchAttribute) ([]*UserLocation, error) {
	list, err := GetLocationRepository().GetAll(user.OrganizationID)
	if err != nil {
		return nil, err
	}
	attributeValues, err := GetSpaceAttributeValueRepository().GetAll(user.OrganizationID, SpaceAttributeValueEntityTypeLocation)
	if err != nil {
		return nil, err
	}
	locationAttributeValues := attributeValues
	if searchInputContains(attributes, SearchAttributeNumSpaces) {
		attributeValues, err = s.attachNumSpaces(attributeValues, user.OrganizationID)
		if err != nil {
			return nil, err
		}
	}
	if searchInputContains(attributes, SearchAttributeNumFreeSpaces) {
		attributeValues, err = s.attachNumFreeSpaces(attributeValues, user.OrganizationID, enter, leave)
		if err != nil {
			return nil, err
		}
	}
	if searchInputContains(attributes, SearchAttributeBuddyOnSite) {
		attributeValues, err = s.attachBuddiesOnSite(attributeValues, user, enter, leave)
		if err != nil {
			return nil, err
		}
	}

	locationIDs := []string{}
	for _, e := range list {
		locationIDs = append(locationIDs, e.ID)
	}
	allowedBookers, err := GetLocationRepository().GetAllAllowedBookersForLocationList(locationIDs)
	if err != nil {
		return nil, err
	}
	userGroups, err := GetGroupRepository().GetAllWhereUserIsMember(user.ID)
	if err != nil {
		return nil, err
	}

	// Searching is always done from the booking perspective, so locations
	// hidden from non-allowed bookers are hidden for admins, too.
	hideDisallowed, err := s.IsHideDisallowedLocationsEnabled(user.OrganizationID)
	if err != nil {
		return nil, err
	}

	res := []*UserLocation{}
	for _, e := range list {
		if !MatchesSearchAttributes(e.ID, &attributes, attributeValues) {
			continue
		}
		item := &UserLocation{Location: e, AllowedBookers: []*LocationGroup{}, Attributes: []*SpaceAttributeValue{}}
		for _, ab := range allowedBookers {
			if ab.LocationID == e.ID {
				item.AllowedBookers = append(item.AllowedBookers, ab)
			}
		}
		for _, v := range locationAttributeValues {
			if v.EntityID == e.ID {
				item.Attributes = append(item.Attributes, v)
			}
		}
		item.AllowedForUser = s.IsUserAllowedToBookLocation(item.AllowedBookers, userGroups)
		if hideDisallowed && !item.AllowedForUser {
			continue
		}
		res = append(res, item)
	}
	return res, nil
}

// IsUserAllowedToBookLocation reports whether a member of userGroups may book
// at a location with allowedBookers (no allowed bookers: everyone may).
func (s *LocationService) IsUserAllowedToBookLocation(allowedBookers []*LocationGroup, userGroups []*Group) bool {
	restricted := false
	for _, allowedBooker := range allowedBookers {
		restricted = true
		for _, userGroup := range userGroups {
			if allowedBooker.GroupID == userGroup.ID {
				return true
			}
		}
	}
	return !restricted
}

// IsHideDisallowedLocationsEnabled reports whether the organization hides
// locations from users who are not allowed to book them. A missing setting
// means disabled; any other error is returned so that callers fail closed
// instead of exposing hidden locations.
func (s *LocationService) IsHideDisallowedLocationsEnabled(organizationID string) (bool, error) {
	enabled, err := GetSettingsRepository().GetBool(organizationID, SettingHideDisallowedLocations.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return enabled, nil
}

// CanSeeHiddenLocations reports whether the user may see locations which are
// hidden for users not listed as allowed bookers. This applies to everyone
// managing areas or working with bookings and reports in the administration,
// but not when acting from the booking perspective (bookingContext).
func (s *LocationService) CanSeeHiddenLocations(user *User, organizationID string, bookingContext bool) bool {
	if bookingContext {
		return false
	}
	perms := GetEffectivePermissions(user, organizationID)
	return perms[PermissionAreas] >= PermissionLevelRead ||
		perms[PermissionBookings] >= PermissionLevelRead ||
		perms[PermissionAnalytics] >= PermissionLevelRead ||
		perms[PermissionPresenceReport] >= PermissionLevelRead
}

// isLocationVisible reports whether a location is visible to a user who is a
// member of userGroups. A location is only hidden if it restricts its allowed
// bookers to groups the user is not a member of.
func isLocationVisible(location *Location, allowedBookers []*LocationGroup, userGroups []*Group) bool {
	restricted := false
	for _, allowedBooker := range allowedBookers {
		if allowedBooker.LocationID != location.ID {
			continue
		}
		restricted = true
		for _, userGroup := range userGroups {
			if allowedBooker.GroupID == userGroup.ID {
				return true
			}
		}
	}
	return !restricted
}

// IsLocationVisibleForUser reports whether the location is visible to the
// user, considering the organization's settings, the location's allowed
// bookers and the user's permissions.
func (s *LocationService) IsLocationVisibleForUser(user *User, location *Location, bookingContext bool) (bool, error) {
	hideDisallowed, err := s.IsHideDisallowedLocationsEnabled(location.OrganizationID)
	if err != nil {
		return false, err
	}
	if !hideDisallowed {
		return true, nil
	}
	if s.CanSeeHiddenLocations(user, location.OrganizationID, bookingContext) {
		return true, nil
	}
	allowedBookers, err := GetLocationRepository().GetAllAllowedBookersForLocation(location.ID)
	if err != nil {
		return false, err
	}
	if len(allowedBookers) == 0 {
		return true, nil
	}
	userGroups, err := GetGroupRepository().GetAllWhereUserIsMember(user.ID)
	if err != nil {
		return false, err
	}
	return isLocationVisible(location, allowedBookers, userGroups), nil
}

// FilterVisibleLocations removes the locations from list which are hidden
// from user. allowedBookers must contain the allowed bookers of all
// locations in list.
func (s *LocationService) FilterVisibleLocations(user *User, list []*Location, allowedBookers []*LocationGroup, bookingContext bool) ([]*Location, error) {
	if len(allowedBookers) == 0 ||
		s.CanSeeHiddenLocations(user, user.OrganizationID, bookingContext) {
		return list, nil
	}
	hideDisallowed, err := s.IsHideDisallowedLocationsEnabled(user.OrganizationID)
	if err != nil {
		return nil, err
	}
	if !hideDisallowed {
		return list, nil
	}
	userGroups, err := GetGroupRepository().GetAllWhereUserIsMember(user.ID)
	if err != nil {
		return nil, err
	}
	res := []*Location{}
	for _, e := range list {
		if isLocationVisible(e, allowedBookers, userGroups) {
			res = append(res, e)
		}
	}
	return res, nil
}

// IsLocationWeekdayBookable checks whether every calendar day in [enter, leave)
// falls on one of the location's bookable weekdays, honoring the org's
// no-admin-restrictions setting for those who manage other people's bookings.
func (s *LocationService) IsLocationWeekdayBookable(location *Location, user *User, enter, leave time.Time) bool {
	if location.BookableDays == "" {
		return true
	}
	if hasNoAdminRestrictions(user, location.OrganizationID) {
		return true
	}
	allowedDays := map[time.Weekday]bool{}
	for _, s := range strings.Split(location.BookableDays, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			continue
		}
		allowedDays[time.Weekday(n)] = true
	}
	day := time.Date(enter.Year(), enter.Month(), enter.Day(), 0, 0, 0, 0, enter.Location())
	// leave is exclusive: the last day to check is the calendar day just before leave,
	// so a leave of exactly midnight does not pull in the following day.
	lastInstant := leave.Add(-time.Nanosecond)
	lastDay := time.Date(lastInstant.Year(), lastInstant.Month(), lastInstant.Day(), 0, 0, 0, 0, lastInstant.Location())
	for !day.After(lastDay) {
		if !allowedDays[day.Weekday()] {
			return false
		}
		day = day.AddDate(0, 0, 1)
	}
	return true
}

// IsLocationBlocked checks whether [enter, leave) touches a calendar day
// within the location's blocked period. A missing start or end leaves that
// side of the period open. Honors the org's no-admin-restrictions setting
// like IsLocationWeekdayBookable.
func (s *LocationService) IsLocationBlocked(location *Location, user *User, enter, leave time.Time) bool {
	if location.BlockedFrom == nil && location.BlockedUntil == nil {
		return false
	}
	if hasNoAdminRestrictions(user, location.OrganizationID) {
		return false
	}
	return touchesPeriod(location.BlockedFrom, location.BlockedUntil, enter, leave)
}

// touchesPeriod reports whether [enter, leave) touches a calendar day within
// [from, until]. A nil bound leaves that side open; both nil never matches.
func touchesPeriod(from, until *time.Time, enter, leave time.Time) bool {
	if from == nil && until == nil {
		return false
	}
	firstDay := dateOnly(enter)
	lastDay := dateOnly(leave.Add(-time.Nanosecond))
	if until != nil && firstDay.After(dateOnly(*until)) {
		return false
	}
	if from != nil && lastDay.Before(dateOnly(*from)) {
		return false
	}
	return true
}

// IsValidBlockedPeriod reports whether from is not after until (if both set).
func (s *LocationService) IsValidBlockedPeriod(from, until *time.Time) bool {
	return from == nil || until == nil || !dateOnly(*from).After(dateOnly(*until))
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// WeekdaysFromString parses a location's comma-separated bookable weekdays.
func WeekdaysFromString(csv string) []int {
	days := []int{}
	if csv == "" {
		return days
	}
	for _, part := range strings.Split(csv, ",") {
		d, err := strconv.Atoi(part)
		if err == nil {
			days = append(days, d)
		}
	}
	return days
}

func searchInputContains(m []SearchAttribute, attributeID string) bool {
	for _, e := range m {
		if e.AttributeID == attributeID {
			return true
		}
	}
	return false
}

func (s *LocationService) attachNumSpaces(attributeValues []*SpaceAttributeValue, organizationID string) ([]*SpaceAttributeValue, error) {
	totalSpaces, err := GetSpaceRepository().GetTotalCountMap(organizationID)
	if err != nil {
		return nil, err
	}
	for k, v := range totalSpaces {
		attributeValues = append(attributeValues, &SpaceAttributeValue{
			AttributeID: SearchAttributeNumSpaces,
			EntityID:    k,
			EntityType:  SpaceAttributeValueEntityTypeLocation,
			Value:       strconv.Itoa(v),
		})
	}
	return attributeValues, nil
}

func (s *LocationService) attachNumFreeSpaces(attributeValues []*SpaceAttributeValue, organizationID string, enter, leave time.Time) ([]*SpaceAttributeValue, error) {
	freeSpaces, err := GetSpaceRepository().GetFreeCountMap(organizationID, enter, leave)
	if err != nil {
		return nil, err
	}
	for k, v := range freeSpaces {
		attributeValues = append(attributeValues, &SpaceAttributeValue{
			AttributeID: SearchAttributeNumFreeSpaces,
			EntityID:    k,
			EntityType:  SpaceAttributeValueEntityTypeLocation,
			Value:       strconv.Itoa(v),
		})
	}
	return attributeValues, nil
}

func (s *LocationService) attachBuddiesOnSite(attributeValues []*SpaceAttributeValue, user *User, enter, leave time.Time) ([]*SpaceAttributeValue, error) {
	// Empty if the buddies feature is disabled for the organization.
	buddies, err := GetBuddyService().GetBuddies(user)
	if err != nil {
		return nil, err
	}
	// Users without read access to bookings only ever see the current day
	// onward, in each location's time zone. Older bookings remain available
	// through the presence report, which is permission-gated.
	fromToday := !HasPermission(user, user.OrganizationID, PermissionBookings, PermissionLevelRead)
	usersOnSite, err := GetSpaceRepository().GetBookingUserIDMap(user.OrganizationID, enter, leave, fromToday)
	if err != nil {
		return nil, err
	}
	buddiesOnSite := make(map[string][]string)
	for locationID, userIDs := range usersOnSite {
		buddiesOnSite[locationID] = []string{}
		for _, buddy := range buddies {
			if slices.Contains(userIDs, buddy.BuddyID) {
				buddiesOnSite[locationID] = append(buddiesOnSite[locationID], buddy.ID)
			}
		}
	}
	for k, v := range buddiesOnSite {
		json, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		attributeValues = append(attributeValues, &SpaceAttributeValue{
			AttributeID: SearchAttributeBuddyOnSite,
			EntityID:    k,
			EntityType:  SpaceAttributeValueEntityTypeLocation,
			Value:       string(json),
		})
	}
	return attributeValues, nil
}
