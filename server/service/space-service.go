package service

import (
	"database/sql"
	"errors"
	"sync"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

// SpaceService holds the space business logic shared by the REST API
// (package router) and the plugin host API.
type SpaceService struct{}

var spaceService *SpaceService
var spaceServiceOnce sync.Once

func GetSpaceService() *SpaceService {
	spaceServiceOnce.Do(func() {
		spaceService = &SpaceService{}
	})
	return spaceService
}

// UserSpaceAvailability is a space's availability as seen by a specific user.
type UserSpaceAvailability struct {
	Space     Space
	Available bool
	// Allowed reports whether the user may book the space: they are an
	// allowed booker of the space and its location, and the time slot falls
	// on the location's bookable weekdays.
	Allowed          bool
	ApprovalRequired bool
	HasImage         bool
	Attributes       []*SpaceAttributeValue
	// Bookings overlapping the time slot. The booker is only included for
	// the user's own bookings, or if the user may see other bookers' names.
	Bookings []*UserSpaceAvailabilityBooking
}

type UserSpaceAvailabilityBooking struct {
	BookingID     string
	RecurringID   string
	UserID        string
	UserEmail     string
	UserFirstname string
	UserLastname  string
	// Enter and Leave carry the location's time zone.
	Enter    time.Time
	Leave    time.Time
	Subject  string
	Approved bool
}

// GetAvailabilityForUser returns the spaces of location (or only spaceID, if
// non-empty) matching attributes, with their availability between enter and
// leave and whether user may book them. enter and leave must already carry
// the location's time zone. The caller must have verified that user may
// access the location's organization.
func (s *SpaceService) GetAvailabilityForUser(user *User, location *Location, spaceID string, enter, leave time.Time, attributes []SearchAttribute) ([]*UserSpaceAvailability, error) {
	showNames := false
	if HasPermission(user, location.OrganizationID, PermissionBookings, PermissionLevelRead) {
		showNames = true
	} else {
		showNames, _ = GetSettingsRepository().GetBool(location.OrganizationID, SettingShowNames.Name)
	}
	list, err := GetSpaceRepository().GetAllInTime(location.ID, enter, leave)
	if err != nil {
		return nil, err
	}
	spaceIds := []string{}
	for _, e := range list {
		spaceIds = append(spaceIds, e.Space.ID)
	}
	attributeValues, err := GetSpaceAttributeValueRepository().GetAllForEntityList(spaceIds, SpaceAttributeValueEntityTypeSpace)
	if err != nil {
		return nil, err
	}
	userGroups, err := GetGroupRepository().GetAllWhereUserIsMember(user.ID)
	if err != nil {
		return nil, err
	}
	spaceAllowedBookers, err := GetSpaceRepository().GetAllAllowedBookersForSpaceList(spaceIds)
	if err != nil {
		return nil, err
	}
	locationAllowedBookers, err := GetLocationRepository().GetAllAllowedBookersForLocation(location.ID)
	if err != nil {
		return nil, err
	}
	approvalRequired, err := s.GetApprovalRequirements(location.OrganizationID, spaceIds)
	if err != nil {
		return nil, err
	}
	spacesWithImage, err := GetSpaceImageRepository().GetSpaceIDsWithImage(spaceIds, location.OrganizationID)
	if err != nil {
		return nil, err
	}
	locations := GetLocationService()
	isAllowedToBookLocation := locations.IsUserAllowedToBookLocation(locationAllowedBookers, userGroups)
	isValidWeekday := locations.IsLocationWeekdayBookable(location, user, enter, leave) &&
		!locations.IsLocationBlocked(location, user, enter, leave)
	blockExempt := false
	for _, e := range list {
		if spaceHasBlockedPeriod(&e.Space) {
			blockExempt = hasNoAdminRestrictions(user, location.OrganizationID)
			break
		}
	}
	// Convert the booking times against the location's time zone once per
	// request instead of reloading the zone for every booking.
	tzLocation, tzErr := time.LoadLocation(GetLocationRepository().GetTimezone(location))
	res := []*UserSpaceAvailability{}
	for _, e := range list {
		if spaceID != "" && e.ID != spaceID {
			continue
		}
		if !MatchesSearchAttributes(e.ID, &attributes, attributeValues) {
			continue
		}
		item := &UserSpaceAvailability{
			Space:            e.Space,
			Available:        e.Available,
			Allowed:          isAllowedToBookLocation && isValidWeekday && s.IsUserAllowedToBookSpace(&e.Space, spaceAllowedBookers, userGroups) && (blockExempt || !isSpaceBlockedInPeriod(&e.Space, enter, leave)),
			ApprovalRequired: approvalRequired[e.ID],
			HasImage:         spacesWithImage[e.ID],
			Attributes:       []*SpaceAttributeValue{},
			Bookings:         []*UserSpaceAvailabilityBooking{},
		}
		for _, v := range attributeValues {
			if v.EntityType == SpaceAttributeValueEntityTypeSpace && v.EntityID == e.ID {
				item.Attributes = append(item.Attributes, v)
			}
		}
		for _, booking := range e.Bookings {
			bookingEnter := booking.Enter
			bookingLeave := booking.Leave
			if tzErr == nil {
				bookingEnter = AttachTimezoneInformationTzLoaded(booking.Enter, tzLocation)
				bookingLeave = AttachTimezoneInformationTzLoaded(booking.Leave, tzLocation)
			}
			entry := &UserSpaceAvailabilityBooking{
				BookingID:   booking.BookingID,
				RecurringID: booking.RecurringID,
				Enter:       bookingEnter,
				Leave:       bookingLeave,
				Subject:     booking.Subject,
				Approved:    booking.Approved,
			}
			if showNames || user.Email == booking.UserEmail {
				entry.UserID = booking.UserID
				entry.UserEmail = booking.UserEmail
				entry.UserFirstname = booking.UserFirstname
				entry.UserLastname = booking.UserLastname
			}
			item.Bookings = append(item.Bookings, entry)
		}
		res = append(res, item)
	}
	return res, nil
}

// GetPublicAvailability reports for each public-bookable space of the
// organization whether it can still be booked between enter and leave. enter
// and leave are wall-clock times which are interpreted in the time zone of
// each space's location. A space is unavailable if it is already booked, it
// or its location is blocked, its location is not bookable on that weekday,
// or the location's concurrent booking limit is reached.
func (s *SpaceService) GetPublicAvailability(organizationID string, enter, leave time.Time) (map[string]bool, error) {
	spaces, err := GetSpaceRepository().GetAllPublicBookable(organizationID)
	if err != nil {
		return nil, err
	}
	spacesByLocation := map[string][]*Space{}
	for _, space := range spaces {
		spacesByLocation[space.LocationID] = append(spacesByLocation[space.LocationID], space)
	}
	res := map[string]bool{}
	for locationID, locationSpaces := range spacesByLocation {
		location, err := GetLocationRepository().GetOne(locationID)
		if err != nil {
			return nil, err
		}
		available, booked, err := s.getPublicLocationAvailability(location, enter, leave)
		if err != nil {
			return nil, err
		}
		for _, space := range locationSpaces {
			res[space.ID] = available && !booked[space.ID] && !s.IsSpaceBlocked(space, location, nil, enter, leave)
		}
	}
	return res, nil
}

// IsPublicSlotAvailable reports whether space in location can still be booked
// publicly between enter and leave, which must already carry the location's
// time zone. The slot is unavailable if the location is not bookable on that
// weekday, the location or space is blocked, the location's concurrent
// booking limit is reached, or the space already has an overlapping booking.
func (s *SpaceService) IsPublicSlotAvailable(space *Space, location *Location, enter, leave time.Time) (bool, error) {
	if s.IsSpaceBlocked(space, location, nil, enter, leave) {
		return false, nil
	}
	available, err := s.isPublicLocationSlotAvailable(location, enter, leave)
	if err != nil || !available {
		return false, err
	}
	conflicts, err := GetBookingRepository().GetConflicts(space.ID, enter, leave, "")
	if err != nil {
		return false, err
	}
	return len(conflicts) == 0, nil
}

func (s *SpaceService) getPublicLocationAvailability(location *Location, enter, leave time.Time) (bool, map[string]bool, error) {
	booked := map[string]bool{}
	enter, err := GetLocationRepository().AttachTimezoneInformation(enter, location)
	if err != nil {
		return false, booked, err
	}
	leave, err = GetLocationRepository().AttachTimezoneInformation(leave, location)
	if err != nil {
		return false, booked, err
	}
	available, err := s.isPublicLocationSlotAvailable(location, enter, leave)
	if err != nil || !available {
		return false, booked, err
	}
	spaceIDs, err := GetBookingRepository().GetBookedSpaceIDs(location.OrganizationID, location.ID, enter, leave)
	if err != nil {
		return false, booked, err
	}
	for _, id := range spaceIDs {
		booked[id] = true
	}
	return true, booked, nil
}

// isPublicLocationSlotAvailable checks the location-wide conditions of a
// public booking slot: bookable weekday, blocked period and concurrent
// booking limit.
func (s *SpaceService) isPublicLocationSlotAvailable(location *Location, enter, leave time.Time) (bool, error) {
	if !GetLocationService().IsLocationWeekdayBookable(location, nil, enter, leave) {
		return false, nil
	}
	if GetLocationService().IsLocationBlocked(location, nil, enter, leave) {
		return false, nil
	}
	if location.MaxConcurrentBookings > 0 {
		concurrent, err := GetBookingRepository().GetConcurrent(location, enter, leave, "")
		if err != nil {
			return false, err
		}
		if concurrent >= int(location.MaxConcurrentBookings) {
			return false, nil
		}
	}
	return true, nil
}

// IsSpaceBlocked checks whether [enter, leave) touches a calendar day within
// the space's own blocked period (see IsLocationBlocked). location is the
// space's location, whose organization settings apply.
func (s *SpaceService) IsSpaceBlocked(space *Space, location *Location, user *User, enter, leave time.Time) bool {
	if !spaceHasBlockedPeriod(space) || hasNoAdminRestrictions(user, location.OrganizationID) {
		return false
	}
	return isSpaceBlockedInPeriod(space, enter, leave)
}

func spaceHasBlockedPeriod(space *Space) bool {
	return space.BlockedFrom != nil || space.BlockedUntil != nil
}

func isSpaceBlockedInPeriod(space *Space, enter, leave time.Time) bool {
	return spaceHasBlockedPeriod(space) && touchesPeriod(space.BlockedFrom, space.BlockedUntil, enter, leave)
}

// GetApprovalRequirements resolves internal-booking requirements in bulk.
// An empty configured group still requires approval. Designation, authority and
// notification preferences are separate from this feature-gated requirement.
func (s *SpaceService) GetApprovalRequirements(orgID string, spaceIDs []string) (map[string]bool, error) {
	groupsEnabled, _ := GetSettingsRepository().GetBool(orgID, SettingFeatureGroups.Name)
	if !groupsEnabled {
		return map[string]bool{}, nil
	}
	return GetSpaceRepository().GetSpacesWithApprovers(orgID, spaceIDs)
}

// RequiresApproval reports whether new internal bookings of space e need approval.
func (s *SpaceService) RequiresApproval(orgID string, e *Space) bool {
	requirements, _ := s.GetApprovalRequirements(orgID, []string{e.ID})
	return requirements[e.ID]
}

func (s *SpaceService) IsDesignatedApprover(orgID, spaceID, userID string) (bool, error) {
	return GetSpaceRepository().IsDesignatedApprover(orgID, spaceID, userID)
}

// GetApprovalNotificationRecipients preserves the independent opt-in notification
// policy: designation and preference, without granting or requiring permission.
func (s *SpaceService) GetApprovalNotificationRecipients(orgID, spaceID string) ([]*User, error) {
	return GetSpaceRepository().GetDesignatedApproversWithPreference(orgID, spaceID, PreferenceApprovalNotifications.Name)
}

// IsUserAllowedToBookSpace reports whether a member of userGroups may book
// space e with allowedBookers (no allowed bookers for e: everyone may).
func (s *SpaceService) IsUserAllowedToBookSpace(e *Space, allowedBookers []*SpaceGroup, userGroups []*Group) bool {
	restricted := false
	for _, allowedBooker := range allowedBookers {
		if allowedBooker.SpaceID == e.ID {
			restricted = true
			for _, userGroup := range userGroups {
				if allowedBooker.GroupID == userGroup.ID {
					return true
				}
			}
		}
	}
	return !restricted
}

const (
	SpaceCodeImageTooLarge      = 8001
	SpaceCodeImageInvalidFormat = 8002
)

const (
	SpaceImageMaxBytes     = 5 * 1024 * 1024
	SpaceImageMaxDimension = 10000
	SpaceImageMaxPixels    = 25_000_000
)

var spaceImageLimits = ImageLimits{
	MaxBytes:     SpaceImageMaxBytes,
	MaxDimension: SpaceImageMaxDimension,
	MaxPixels:    SpaceImageMaxPixels,
	Formats:      []string{"png", "jpeg"},
}

var (
	ErrSpaceImageForbidden     = errors.New("not allowed to access space image")
	ErrSpaceImageNotFound      = errors.New("space image not found")
	ErrSpaceImageTooLarge      = errors.New("space image too large")
	ErrSpaceImageInvalidFormat = errors.New("space image must be a PNG or JPEG")
	ErrSpaceImageNotEnabled    = errors.New("space images feature not enabled")
)

func (s *SpaceService) isImageFeatureEnabled(organizationID string) bool {
	enabled, _ := GetSettingsRepository().GetBool(organizationID, SettingFeatureSpaceImages.Name)
	return enabled
}

// GetImage returns the image of space, which must belong to location.
func (s *SpaceService) GetImage(user *User, location *Location, space *Space, bookingContext bool) (*SpaceImage, error) {
	if space.LocationID != location.ID {
		return nil, ErrSpaceImageNotFound
	}
	if !CanAccessOrg(user, location.OrganizationID) {
		return nil, ErrSpaceImageForbidden
	}
	visible, err := GetLocationService().IsLocationVisibleForUser(user, location, bookingContext)
	if err != nil {
		return nil, err
	}
	if !visible || !s.isImageFeatureEnabled(location.OrganizationID) {
		return nil, ErrSpaceImageNotFound
	}
	e, err := GetSpaceImageRepository().Get(space.ID, location.OrganizationID)
	if err == sql.ErrNoRows {
		return nil, ErrSpaceImageNotFound
	}
	return e, err
}

// SetImage validates data as a PNG or JPEG image and stores it as the
// image of space, replacing any existing one.
func (s *SpaceService) SetImage(user *User, location *Location, space *Space, data []byte) error {
	if space.LocationID != location.ID {
		return ErrSpaceImageNotFound
	}
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		return ErrSpaceImageForbidden
	}
	if !s.isImageFeatureEnabled(location.OrganizationID) {
		return ErrSpaceImageNotEnabled
	}
	info, err := ValidateImage(data, spaceImageLimits)
	if errors.Is(err, ErrImageTooLarge) {
		return ErrSpaceImageTooLarge
	}
	if err != nil {
		return ErrSpaceImageInvalidFormat
	}
	return GetSpaceImageRepository().Set(&SpaceImage{
		SpaceID:  space.ID,
		MimeType: "image/" + info.Format,
		Width:    info.Width,
		Height:   info.Height,
		Data:     data,
	})
}

func (s *SpaceService) DeleteImage(user *User, location *Location, space *Space) error {
	if space.LocationID != location.ID {
		return ErrSpaceImageNotFound
	}
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		return ErrSpaceImageForbidden
	}
	return GetSpaceImageRepository().Delete(space.ID, location.OrganizationID)
}

var (
	ErrSpaceApproversForbidden = errors.New("not allowed to configure space approvers")
	ErrSpaceApproversInvalid   = errors.New("approvers must be unique users or groups in the space organization")
)

// ValidateApprovers checks configuration permissions and organization boundaries.
// Assignment deliberately does not grant the assignee any approval permission.
func (s *SpaceService) ValidateApprovers(actor *User, orgID string, groupIDs, userIDs []string) error {
	if !HasPermission(actor, orgID, PermissionAreas, PermissionLevelAdmin) {
		return ErrSpaceApproversForbidden
	}
	for _, ids := range [][]string{groupIDs, userIDs} {
		for _, id := range ids {
			if !ValidateGUID(id) {
				return ErrSpaceApproversInvalid
			}
		}
	}
	ok, err := GetGroupRepository().GroupsExistAndBelongToOrg(orgID, groupIDs)
	if err != nil {
		return err
	}
	if !ok {
		return ErrSpaceApproversInvalid
	}
	ok, err = GetUserRepository().UsersExistAndBelongToOrg(orgID, userIDs)
	if err != nil {
		return err
	}
	if !ok {
		return ErrSpaceApproversInvalid
	}
	return nil
}

func (s *SpaceService) SetApprovers(actor *User, orgID, spaceID string, groupIDs, userIDs []string) error {
	if err := s.ValidateApprovers(actor, orgID, groupIDs, userIDs); err != nil {
		return err
	}
	return GetSpaceRepository().ReplaceApprovers(orgID, spaceID, groupIDs, userIDs)
}

// GetUserApproversForSpaces returns editor identities only to area readers.
func (s *SpaceService) GetUserApproversForSpaces(actor *User, orgID string, spaceIDs []string) ([]*SpaceUserApprover, error) {
	if !HasPermission(actor, orgID, PermissionAreas, PermissionLevelRead) {
		return nil, nil
	}
	return GetSpaceRepository().GetUserApproversForSpaces(orgID, spaceIDs)
}

// SaveWithApprovers validates and persists space configuration atomically.
func (s *SpaceService) SaveWithApprovers(actor *User, orgID string, space *Space, groupIDs, userIDs []string) error {
	if err := s.ValidateApprovers(actor, orgID, groupIDs, userIDs); err != nil {
		return err
	}
	return GetSpaceRepository().SaveWithApprovers(orgID, space, groupIDs, userIDs)
}
