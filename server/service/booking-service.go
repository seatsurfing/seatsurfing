package service

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

// BookingService holds the booking business and validation logic shared by
// the REST API (package router) and the plugin host API.
type BookingService struct {
	hooksMu   sync.RWMutex
	onCreated func(e *Booking)
	onDeleted func(e *Booking)
	// lifecycleQueue serializes the side effects (CalDAV, plugin hooks, mails) of
	// each booking, so they run in the order of the persisted transitions.
	lifecycleQueue KeyedQueue
}

var bookingService *BookingService
var bookingServiceOnce sync.Once

func GetBookingService() *BookingService {
	bookingServiceOnce.Do(func() {
		bookingService = &BookingService{}
	})
	return bookingService
}

// Booking error codes, sent by the REST API as X-Error-Code.
const (
	BookingCodeSlotConflict              = 1001
	BookingCodeLocationMaxConcurrent     = 1002
	BookingCodeTooManyUpcomingBookings   = 1003
	BookingCodeTooManyDaysInAdvance      = 1004
	BookingCodeInvalidBookingDuration    = 1005
	BookingCodeMaxConcurrentForUser      = 1006
	BookingCodeInvalidMinBookingDuration = 1007
	BookingCodeMaxHoursBeforeDelete      = 1008
	BookingCodeNotAllowedBooker          = 1009
	BookingCodeSubjectRequired           = 1010
	BookingCodeInPast                    = 1011
	BookingCodeInvalidSubject            = 1012
	BookingCodeInvalidWeekday            = 1013
	BookingCodeLocationBlocked           = 1016
	BookingCodeSpaceBlocked              = 1017
	BookingCodeRejectedByPlugin          = 1018
)

// BookingErrorKind classifies why a booking operation failed.
type BookingErrorKind int

const (
	BookingErrorInvalid   BookingErrorKind = iota + 1 // the request violates a booking rule or is malformed
	BookingErrorForbidden                             // the user may not perform the operation
	BookingErrorConflict                              // the space is already booked in the time slot
	BookingErrorInternal                              // unexpected failure
	BookingErrorNotFound                              // the booking does not exist
)

// BookingError describes why a booking operation failed. Code is one of
// the BookingCode* values, or 0.
type BookingError struct {
	Kind BookingErrorKind
	Code int
}

func (e *BookingError) Error() string {
	return fmt.Sprintf("booking failed: kind %d, code %d", e.Kind, e.Code)
}

// BookingInput is a booking to validate or create.
type BookingInput struct {
	SpaceID string
	Subject string
	// Enter and Leave are wall-clock times; their time zone is replaced by
	// the location's.
	Enter time.Time
	Leave time.Time
}

// PreparedBooking is a validated booking not yet stored, see PrepareCreate.
type PreparedBooking struct {
	// Booking is to be created. Its UserID defaults to the requesting user
	// and may be changed before CommitCreate.
	Booking  *Booking
	Space    *Space
	Location *Location
}

// EnqueueLifecycleEffect schedules f to run asynchronously after all side
// effects previously enqueued for the booking have finished. Call it right
// after persisting a booking transition, so effects run in the same order as
// the transitions (e.g. removing the CalDAV event of a booking whose approval
// was reset completes before a later approval recreates it).
func (s *BookingService) EnqueueLifecycleEffect(bookingID string, f func()) {
	s.lifecycleQueue.Enqueue(bookingID, f)
}

// SetOnCreated registers the function called (asynchronously) after a
// booking was created, e.g. to send notifications. The router registers it.
func (s *BookingService) SetOnCreated(f func(e *Booking)) {
	s.hooksMu.Lock()
	defer s.hooksMu.Unlock()
	s.onCreated = f
}

// SetOnDeleted registers the function called (asynchronously) when a
// booking is deleted by DeleteBooking, e.g. to send notifications. The
// router registers it.
func (s *BookingService) SetOnDeleted(f func(e *Booking)) {
	s.hooksMu.Lock()
	defer s.hooksMu.Unlock()
	s.onDeleted = f
}

func (s *BookingService) notifyCreated(e *Booking) {
	s.hooksMu.RLock()
	f := s.onCreated
	s.hooksMu.RUnlock()
	if f != nil {
		s.EnqueueLifecycleEffect(e.ID, func() { f(e) })
	}
}

func (s *BookingService) notifyDeleted(e *Booking) {
	s.hooksMu.RLock()
	f := s.onDeleted
	s.hooksMu.RUnlock()
	if f != nil {
		s.EnqueueLifecycleEffect(e.ID, func() { f(e) })
	}
}

// ValidateBookingDeletion checks the time-based deletion rules for the
// stored booking e on behalf of requestUser: the booking must not have
// ended, and the organization's minimum time between deletion and start
// applies. The past-booking rule has no admin bypass — past bookings are
// immutable records. The cancellation deadline can be lifted for booking
// admins via the organization's "no admin restrictions" setting.
//
// It is used by DeleteBooking, by the booking update route (so a past
// booking cannot be moved into the future to make it deletable, and the
// cancellation deadline cannot be bypassed by moving), and by the
// recurring-booking delete route (so deleting a series cannot bypass the
// rules that apply to single bookings).
func (s *BookingService) ValidateBookingDeletion(requestUser *User, e *BookingDetails, organizationID string) *BookingError {
	now := time.Now().UTC()
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if e.Booking.Leave.Before(now) {
		return &BookingError{Kind: BookingErrorInvalid, Code: BookingCodeInPast}
	}
	if !s.IsValidBookingHoursBeforeDelete(e, requestUser, organizationID) {
		return &BookingError{Kind: BookingErrorForbidden, Code: BookingCodeMaxHoursBeforeDelete}
	}
	return nil
}

// DeleteBooking deletes a booking on behalf of requestUser: their own
// booking, or any booking of their organization with bookings admin
// permission. Bookings that have already ended cannot be deleted, and the
// organization's minimum time between deletion and start applies.
func (s *BookingService) DeleteBooking(requestUser *User, bookingID string) *BookingError {
	e, err := GetBookingRepository().GetOne(bookingID)
	if err != nil {
		return &BookingError{Kind: BookingErrorNotFound}
	}
	space, err := GetSpaceRepository().GetOne(e.SpaceID)
	if err != nil {
		return &BookingError{Kind: BookingErrorInvalid}
	}
	location, err := GetLocationRepository().GetOne(space.LocationID)
	if err != nil {
		return &BookingError{Kind: BookingErrorInvalid}
	}
	if !CanAccessOrg(requestUser, location.OrganizationID) {
		return &BookingError{Kind: BookingErrorForbidden}
	}
	if e.UserID != requestUser.ID && !HasPermission(requestUser, location.OrganizationID, PermissionBookings, PermissionLevelAdmin) {
		return &BookingError{Kind: BookingErrorForbidden}
	}

	if bErr := s.ValidateBookingDeletion(requestUser, e, location.OrganizationID); bErr != nil {
		return bErr
	}
	s.notifyDeleted(&e.Booking)
	if err := GetBookingRepository().Delete(e); err != nil {
		return &BookingError{Kind: BookingErrorInternal}
	}
	return nil
}

// CreateBooking creates a booking for requestUser themselves, applying all
// booking rules.
func (s *BookingService) CreateBooking(requestUser *User, in *BookingInput) (*Booking, *BookingError) {
	p, bErr := s.PrepareCreate(requestUser, in)
	if bErr != nil {
		return nil, bErr
	}
	if bErr := s.CommitCreate(requestUser, p); bErr != nil {
		return nil, bErr
	}
	return p.Booking, nil
}

// PrepareCreate performs the checks that don't depend on who the booking is
// for and converts in into a booking for requestUser. Callers booking for
// someone else set PreparedBooking.Booking.UserID before CommitCreate.
func (s *BookingService) PrepareCreate(requestUser *User, in *BookingInput) (*PreparedBooking, *BookingError) {
	if requestUser == nil {
		return nil, &BookingError{Kind: BookingErrorForbidden}
	}
	if in.SpaceID == "" || len(in.Subject) > 256 {
		return nil, &BookingError{Kind: BookingErrorInvalid}
	}
	space, err := GetSpaceRepository().GetOne(in.SpaceID)
	if err != nil {
		return nil, &BookingError{Kind: BookingErrorInvalid}
	}
	location, err := GetLocationRepository().GetOne(space.LocationID)
	if err != nil {
		return nil, &BookingError{Kind: BookingErrorInvalid}
	}
	// Check organization access before any space-specific rule, so nothing
	// about another organization's spaces is revealed.
	if !CanAccessOrg(requestUser, location.OrganizationID) {
		return nil, &BookingError{Kind: BookingErrorForbidden}
	}
	if bErr := s.CheckSpaceRules(requestUser, space, location, in.Subject); bErr != nil {
		return nil, bErr
	}
	enter, err := GetLocationRepository().AttachTimezoneInformation(in.Enter, location)
	if err != nil {
		return nil, &BookingError{Kind: BookingErrorInternal}
	}
	leave, err := GetLocationRepository().AttachTimezoneInformation(in.Leave, location)
	if err != nil {
		return nil, &BookingError{Kind: BookingErrorInternal}
	}
	e := &Booking{
		UserID:  requestUser.ID,
		SpaceID: in.SpaceID,
		Subject: in.Subject,
		Enter:   enter,
		Leave:   leave,
	}
	return &PreparedBooking{Booking: e, Space: space, Location: location}, nil
}

// CheckSpaceRules enforces the space-level rules that apply whenever a
// booking is created or moved/edited: required subject and disabled
// locations/spaces (bookable by area admins only).
func (s *BookingService) CheckSpaceRules(requestUser *User, space *Space, location *Location, subject string) *BookingError {
	globalRequireSubjectSetting, _ := GetSettingsRepository().GetInt(location.OrganizationID, SettingSubjectDefault.Name)
	if globalRequireSubjectSetting != SettingSubjectDefaultDisabled {
		if space.RequireSubject && len(strings.TrimSpace(subject)) < 3 {
			return &BookingError{Kind: BookingErrorInvalid, Code: BookingCodeSubjectRequired}
		}
	}
	// Disabled locations and spaces can only be booked by space admins.
	if (!location.Enabled || !space.Enabled) && !HasPermission(requestUser, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		return &BookingError{Kind: BookingErrorInvalid}
	}
	return nil
}

// CommitCreate validates a prepared booking against the booking rules and
// stores it.
func (s *BookingService) CommitCreate(requestUser *User, p *PreparedBooking) *BookingError {
	e := p.Booking
	// Hold the create lock for the rest of this function: it serializes this
	// request against any other concurrent create/update for the same user
	// or location, so the checks below and the insert they guard can't race
	// with another request's checks and insert.
	releaseLock, err := AcquireBookingCreateLock(e.UserID, p.Location.ID)
	if err != nil {
		log.Println(err)
		return &BookingError{Kind: BookingErrorInternal}
	}
	defer releaseLock()

	in := &BookingInput{SpaceID: e.SpaceID, Subject: e.Subject, Enter: e.Enter, Leave: e.Leave}
	if bErr := s.CheckBooking(in, p.Location, requestUser, "", 0); bErr != nil {
		return bErr
	}
	conflicts, err := GetBookingRepository().GetConflicts(e.SpaceID, e.Enter, e.Leave, "")
	if err != nil {
		log.Println(err)
		return &BookingError{Kind: BookingErrorInternal}
	}
	if len(conflicts) > 0 {
		return &BookingError{Kind: BookingErrorConflict, Code: BookingCodeSlotConflict}
	}
	if !ValidateBookingWithPlugins(BookingValidation{
		OrganizationID: p.Location.OrganizationID,
		SpaceID:        e.SpaceID,
		UserID:         e.UserID,
		Enter:          e.Enter,
		Leave:          e.Leave,
	}) {
		return &BookingError{Kind: BookingErrorConflict, Code: BookingCodeRejectedByPlugin}
	}
	e.Approved = !GetSpaceService().RequiresApproval(p.Location.OrganizationID, p.Space)
	if err := GetBookingRepository().Create(e); err != nil {
		log.Println(err)
		return &BookingError{Kind: BookingErrorInternal}
	}
	s.notifyCreated(e)
	return nil
}

// ApprovedAfterUpdate returns the approval state of booking old after moving
// it to space, enter and leave: kept if unchanged, otherwise re-evaluated.
func (s *BookingService) ApprovedAfterUpdate(orgID string, old *Booking, space *Space, enter, leave time.Time) bool {
	if old.SpaceID == space.ID && SameWallClock(old.Enter, enter) && SameWallClock(old.Leave, leave) {
		return old.Approved
	}
	return !GetSpaceService().RequiresApproval(orgID, space)
}

// MaxPastBookingsRange limits the time span of one GetPastBookingsForUser call.
const MaxPastBookingsRange = 366 * 24 * time.Hour

// MaxPastBookingsPageSize limits the page size of GetPastBookingsPageForUser.
const MaxPastBookingsPageSize = 100

// GetUpcomingBookingsForUser returns the user's own bookings that have not
// ended yet, judged by the wall-clock time at each booking's location.
func (s *BookingService) GetUpcomingBookingsForUser(user *User) ([]*BookingDetails, error) {
	startTime := time.Now().UTC().Add(time.Hour * -12)
	list, err := GetBookingRepository().GetAllByUser(user.ID, startTime)
	if err != nil {
		return nil, err
	}
	nowAt := s.nowAtLocationFunc(user.OrganizationID)
	res := []*BookingDetails{}
	for _, e := range list {
		if e.Leave.After(nowAt(e)) {
			res = append(res, e)
		}
	}
	return res, nil
}

// GetPastBookingsForUser returns the user's own bookings in [start, end) that
// have already ended at their location's wall-clock time, most recent first.
func (s *BookingService) GetPastBookingsForUser(user *User, start, end time.Time) ([]*BookingDetails, *BookingError) {
	if !end.After(start) || end.Sub(start) > MaxPastBookingsRange {
		return nil, &BookingError{Kind: BookingErrorInvalid}
	}
	list, err := GetBookingRepository().GetAllByUserInRange(user.OrganizationID, user.ID, start, end)
	if err != nil {
		log.Println(err)
		return nil, &BookingError{Kind: BookingErrorInternal}
	}
	nowAt := s.nowAtLocationFunc(user.OrganizationID)
	res := []*BookingDetails{}
	for _, e := range list {
		if !e.Leave.After(nowAt(e)) {
			res = append(res, e)
		}
	}
	return res, nil
}

// GetPastBookingsPageForUser returns up to limit of the user's own ended
// bookings, most recent first, skipping the first offset.
func (s *BookingService) GetPastBookingsPageForUser(user *User, offset, limit int) ([]*BookingDetails, *BookingError) {
	if offset < 0 || limit < 1 || limit > MaxPastBookingsPageSize {
		return nil, &BookingError{Kind: BookingErrorInvalid}
	}
	list, err := GetBookingRepository().GetPastByUser(user.OrganizationID, user.ID, offset, limit)
	if err != nil {
		log.Println(err)
		return nil, &BookingError{Kind: BookingErrorInternal}
	}
	return list, nil
}

func (s *BookingService) nowAtLocationFunc(organizationID string) func(e *BookingDetails) time.Time {
	defaultTz, err := GetSettingsRepository().Get(organizationID, SettingDefaultTimezone.Name)
	if err != nil {
		defaultTz = "UTC"
	}
	nowAtOrg, _ := GetUTCNowInTimezone(defaultTz)
	return func(e *BookingDetails) time.Time {
		if e.Space.Location.Timezone == "" {
			return nowAtOrg
		}
		nowAtLocation, _ := GetUTCNowInTimezone(e.Space.Location.Timezone)
		return nowAtLocation
	}
}

// ─── Approvals ───────────────────────────────────────────────────────────────

// CanApproveBookingsInSpace reports whether user may approve or decline
// pending bookings of the space. Approvals at write level are limited to
// spaces whose approver groups include the user, so spaces without approver
// groups are left to admin level, which covers every space of the organization.
func (s *BookingService) CanApproveBookingsInSpace(user *User, organizationID, spaceID string) bool {
	if !HasPermission(user, organizationID, PermissionApprovals, PermissionLevelWrite) {
		return false
	}
	if HasPermission(user, organizationID, PermissionApprovals, PermissionLevelAdmin) {
		return true
	}
	approverGroups, err := GetSpaceRepository().GetApproverGroupIDs(spaceID)
	if err != nil {
		log.Println(err)
		return false
	}
	userGroups, err := GetGroupRepository().GetAllWhereUserIsMember(user.ID)
	if err != nil {
		log.Println(err)
		return false
	}
	for _, group := range userGroups {
		for _, approverGroup := range approverGroups {
			if group.ID == approverGroup {
				return true
			}
		}
	}
	return false
}

// GetApprovalNotificationRecipients returns the users to notify about a pending
// booking of the space: members of its approver groups and all approval admins
// of the organization, unless they turned notifications off or are permanently
// disabled. Temporarily locked users are still notified.
func (s *BookingService) GetApprovalNotificationRecipients(organizationID, spaceID string) ([]*User, error) {
	candidates, err := GetUserRoleRepository().GetUserIDsWithPermission(organizationID, PermissionApprovals, PermissionLevelAdmin)
	if err != nil {
		return nil, err
	}
	approverGroupIDs, err := GetSpaceRepository().GetApproverGroupIDs(spaceID)
	if err != nil {
		return nil, err
	}
	for _, groupID := range approverGroupIDs {
		group, err := GetGroupRepository().GetOne(groupID)
		if err != nil {
			log.Println("Error getting group:", err)
			continue
		}
		memberIDs, err := GetGroupRepository().GetMemberUserIDs(group)
		if err != nil {
			log.Println("Error getting group members:", err)
			continue
		}
		candidates = append(candidates, memberIDs...)
	}
	seen := make(map[string]bool)
	recipients := []*User{}
	for _, userID := range candidates {
		if seen[userID] {
			continue
		}
		seen[userID] = true
		enabled, err := GetUserPreferencesRepository().GetBool(userID, PreferenceApprovalNotifications.Name)
		if err != nil || !enabled {
			continue
		}
		user, err := GetUserRepository().GetOne(userID)
		if err != nil {
			log.Println("Error getting approver user:", err)
			continue
		}
		if user.Disabled && user.BanExpiry == nil {
			continue
		}
		recipients = append(recipients, user)
	}
	return recipients, nil
}

// GetPendingApprovals returns the pending bookings the user may decide on.
func (s *BookingService) GetPendingApprovals(user *User) ([]*BookingDetails, *BookingError) {
	if !HasPermission(user, user.OrganizationID, PermissionApprovals, PermissionLevelWrite) {
		return nil, &BookingError{Kind: BookingErrorForbidden}
	}
	var list []*BookingDetails
	var err error
	if HasPermission(user, user.OrganizationID, PermissionApprovals, PermissionLevelAdmin) {
		list, err = GetBookingRepository().GetBookingsRequiringApprovalInOrg(user.OrganizationID)
	} else {
		list, err = GetBookingRepository().GetBookingsRequiringApproval(user.ID)
	}
	if err != nil {
		log.Println(err)
		return nil, &BookingError{Kind: BookingErrorInternal}
	}
	return list, nil
}

// GetPendingApprovalsCount returns the number of pending bookings the user
// may decide on.
func (s *BookingService) GetPendingApprovalsCount(user *User) (int, *BookingError) {
	if !HasPermission(user, user.OrganizationID, PermissionApprovals, PermissionLevelWrite) {
		return 0, &BookingError{Kind: BookingErrorForbidden}
	}
	var count int
	var err error
	if HasPermission(user, user.OrganizationID, PermissionApprovals, PermissionLevelAdmin) {
		count, err = GetBookingRepository().GetBookingsCountRequiringApprovalInOrg(user.OrganizationID)
	} else {
		count, err = GetBookingRepository().GetBookingsCountRequiringApproval(user.ID)
	}
	if err != nil {
		log.Println(err)
		return 0, &BookingError{Kind: BookingErrorInternal}
	}
	return count, nil
}

// BookingFilter restricts an organization's booking list to the given
// users (by email), location and subject (case-insensitive substring);
// empty values don't filter.
type BookingFilter struct {
	UserEmails []string
	LocationID string
	Subject    string
}

// GetFiltered returns the bookings of the user's organization between start
// and end matching filter.
func (s *BookingService) GetFiltered(user *User, start, end time.Time, filter *BookingFilter) ([]*BookingDetails, *BookingError) {
	emails, bErr := s.validateBookingFilter(user, filter)
	if bErr != nil {
		return nil, bErr
	}
	list, err := GetBookingRepository().GetAllByOrg(user.OrganizationID, start, end, emails, filter.LocationID, filter.Subject)
	if err != nil {
		log.Println(err)
		return nil, &BookingError{Kind: BookingErrorInternal}
	}
	return list, nil
}

// GetCurrent returns the current bookings of the user's organization
// matching filter.
func (s *BookingService) GetCurrent(user *User, filter *BookingFilter) ([]*BookingDetails, *BookingError) {
	emails, bErr := s.validateBookingFilter(user, filter)
	if bErr != nil {
		return nil, bErr
	}
	list, err := GetBookingRepository().GetAllCurrentByOrg(user.OrganizationID, emails, filter.LocationID, filter.Subject)
	if err != nil {
		log.Println(err)
		return nil, &BookingError{Kind: BookingErrorInternal}
	}
	return list, nil
}

// validateBookingFilter returns the filter's distinct, lowercased emails.
func (s *BookingService) validateBookingFilter(user *User, filter *BookingFilter) ([]string, *BookingError) {
	if !HasPermission(user, user.OrganizationID, PermissionBookings, PermissionLevelRead) {
		return nil, &BookingError{Kind: BookingErrorForbidden}
	}
	emails := []string{}
	for _, email := range filter.UserEmails {
		email = strings.ToLower(email)
		if email != "" && !slices.Contains(emails, email) {
			emails = append(emails, email)
		}
	}
	if len(emails) > 0 {
		ok, err := GetUserRepository().EmailsExistInOrg(user.OrganizationID, emails)
		if err != nil {
			log.Println(err)
			return nil, &BookingError{Kind: BookingErrorInternal}
		}
		if !ok {
			return nil, &BookingError{Kind: BookingErrorInvalid}
		}
	}
	if filter.LocationID != "" {
		if !ValidateGUID(filter.LocationID) {
			return nil, &BookingError{Kind: BookingErrorInvalid}
		}
		location, _ := GetLocationRepository().GetOne(filter.LocationID)
		if location == nil || location.OrganizationID != user.OrganizationID {
			return nil, &BookingError{Kind: BookingErrorInvalid}
		}
	}
	return emails, nil
}

// ─── Validation ──────────────────────────────────────────────────────────────

// CheckBooking validates a booking to be created (bookingID empty) or
// updated against all booking rules. in.Enter and in.Leave must already
// carry the location's time zone; an empty in.SpaceID skips the space-level
// checks. upcomingBookingsMarkup counts bookings about to be created in the
// same request (recurring bookings). It returns nil if the booking is valid,
// a BookingErrorInvalid with a BookingCode* on violation, or a
// BookingErrorInternal if a check could not be evaluated.
func (s *BookingService) CheckBooking(in *BookingInput, location *Location, requestUser *User, bookingID string, upcomingBookingsMarkup int) *BookingError {
	invalid := func(code int) *BookingError { return &BookingError{Kind: BookingErrorInvalid, Code: code} }
	if valid, code := s.isValidBookingRequest(in, location, requestUser, location.OrganizationID, bookingID, upcomingBookingsMarkup); !valid {
		return invalid(code)
	}
	if !s.isValidConcurrent(in, location, bookingID) {
		return invalid(BookingCodeLocationMaxConcurrent)
	}
	if !GetLocationService().IsLocationWeekdayBookable(location, requestUser, in.Enter, in.Leave) {
		return invalid(BookingCodeInvalidWeekday)
	}
	if GetLocationService().IsLocationBlocked(location, requestUser, in.Enter, in.Leave) {
		return invalid(BookingCodeLocationBlocked)
	}
	if in.SpaceID != "" {
		space, err := GetSpaceRepository().GetOne(in.SpaceID)
		if err != nil || space == nil {
			log.Println("space lookup failed:", in.SpaceID, err)
			return &BookingError{Kind: BookingErrorInternal}
		}
		if GetSpaceService().IsSpaceBlocked(space, location, requestUser, in.Enter, in.Leave) {
			return invalid(BookingCodeSpaceBlocked)
		}
	}
	return nil
}

func (s *BookingService) isValidBookingRequest(in *BookingInput, location *Location, user *User, orgID string, bookingID string, upcomingBookingsMarkup int) (bool, int) {
	if !IsValidBookingSubject(in.Subject) {
		return false, BookingCodeInvalidSubject
	}
	isUpdate := bookingID != ""
	if !s.IsValidBookingDuration(in.Enter, in.Leave, orgID, user) {
		return false, BookingCodeInvalidBookingDuration
	}
	valid, errorCode := s.IsValidBookingAdvance(in.Enter, in.Leave, orgID, user)
	if !valid {
		return false, errorCode
	}
	if !s.isValidMaxConcurrentBookingsForUser(orgID, user, in, bookingID) {
		return false, BookingCodeMaxConcurrentForUser
	}
	if !s.IsValidMinHoursBooking(in.Enter, in.Leave, orgID, user) {
		return false, BookingCodeInvalidMinBookingDuration
	}
	if !isUpdate {
		if !s.IsValidMaxUpcomingBookings(orgID, user, upcomingBookingsMarkup) {
			return false, BookingCodeTooManyUpcomingBookings
		}
	}
	if in.SpaceID == "" {
		return true, 0
	}

	// check allowed space and location bookers
	groupMemberships, _ := GetGroupRepository().GetAllWhereUserIsMember(user.ID)
	allowedSpaceBookers, _ := GetSpaceRepository().GetAllAllowedBookersForSpaceList([]string{in.SpaceID})
	if len(allowedSpaceBookers) > 0 {
		allowed := false
		for _, allowedBooker := range allowedSpaceBookers {
			for _, group := range groupMemberships {
				if group.ID == allowedBooker.GroupID {
					allowed = true
					break
				}
			}
		}
		if !allowed {
			return false, BookingCodeNotAllowedBooker
		}
	}
	allowedLocationBookers, _ := GetLocationRepository().GetAllAllowedBookersForLocation(location.ID)
	if len(allowedLocationBookers) > 0 {
		allowed := false
		for _, allowedBooker := range allowedLocationBookers {
			for _, group := range groupMemberships {
				if group.ID == allowedBooker.GroupID {
					allowed = true
					break
				}
			}
		}
		if !allowed {
			return false, BookingCodeNotAllowedBooker
		}
	}
	return true, 0
}

// maxDailyBasisCorrectionHours bounds the daylight saving correction used
// for daily-basis bookings: the sum of (hours per day - 24) over a period
// cannot exceed the maximum difference between two UTC offsets (offsets
// range from -12 to +14 hours), plus rounding effects.
const maxDailyBasisCorrectionHours = 48

// IsValidBookingDuration checks the organization's maximum booking duration
// (and full-day granularity for daily-basis bookings). user may be nil.
func (s *BookingService) IsValidBookingDuration(enter, leave time.Time, orgID string, user *User) bool {
	if hasNoAdminRestrictions(user, orgID) {
		return true
	}
	dailyBasisBooking, _ := GetSettingsRepository().GetBool(orgID, SettingDailyBasisBooking.Name)
	maxDurationHours, _ := GetSettingsRepository().GetInt(orgID, SettingMaxBookingDurationHours.Name)
	if dailyBasisBooking && (maxDurationHours%24 != 0) {
		maxDurationHours += (24 - (maxDurationHours % 24))
	}

	// Due to daylight saving time, days can have more or less than 24 hours
	if dailyBasisBooking {
		durationNotRounded := int(math.Round(leave.Sub(enter).Minutes()) / 60)
		// Reject periods that exceed the duration limit even with the
		// largest possible correction before walking day by day, so the
		// effort stays bounded by the configured limit.
		if durationNotRounded > maxDurationHours+maxDailyBasisCorrectionHours {
			return false
		}
		correction := 0
		now := enter
		for now.Before(leave) {
			hoursOnDate := getHoursOnDate(&now)
			next := now.AddDate(0, 0, 1)
			if !next.After(now) {
				// The next calendar day does not exist in this time zone
				// (e.g. a skipped date); advance by absolute time instead
				// so the walk always makes progress.
				next = now.Add(24 * time.Hour)
			}
			now = next
			correction += (hoursOnDate - 24)
		}
		return ((durationNotRounded-correction)%24 == 0) && (durationNotRounded <= (maxDurationHours + correction))
	}

	// For non-daily-basis bookings, check exact duration
	duration := math.Floor(leave.Sub(enter).Minutes()) / 60
	if duration < 0 || duration > float64(maxDurationHours) {
		return false
	}
	return true
}

func getHoursOnDate(t *time.Time) int {
	start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	end := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, t.Location())
	durationNotRounded := int(math.Round(end.Sub(start).Minutes()) / 60)
	return durationNotRounded
}

// IsValidBookingAdvance checks that a booking is not in the past and not
// further ahead than the organization allows. user may be nil.
func (s *BookingService) IsValidBookingAdvance(enter, leave time.Time, orgID string, user *User) (bool, int) {
	noAdminRestrictions, _ := GetSettingsRepository().GetBool(orgID, SettingNoAdminRestrictions.Name)
	maxAdvanceDays, _ := GetSettingsRepository().GetInt(orgID, SettingMaxDaysInAdvance.Name)
	dailyBasisBooking, _ := GetSettingsRepository().GetBool(orgID, SettingDailyBasisBooking.Name)

	nowExact := time.Now().UTC()
	// booking already started today and hasn't ended yet -> always valid
	if enter.Before(nowExact) && enter.Year() == nowExact.Year() && enter.YearDay() == nowExact.YearDay() && leave.After(nowExact) {
		return true, 0
	}

	// allow Enter-Date in past if at least this morning
	now := time.Date(nowExact.Year(), nowExact.Month(), nowExact.Day(), 0, 0, 0, 0, nowExact.Location())
	if dailyBasisBooking {
		now = now.Add(-12 * time.Hour)
	}
	if leave.Before(now) { // Leave must not be in past
		return false, BookingCodeInPast
	}
	advanceDays := math.Floor(enter.Sub(now).Hours() / 24)
	if advanceDays >= 0 && noAdminRestrictions && HasPermission(user, orgID, PermissionBookings, PermissionLevelAdmin) {
		return true, 0
	}

	if advanceDays < 0 {
		return false, BookingCodeInPast
	}
	if advanceDays > float64(maxAdvanceDays) {
		return false, BookingCodeTooManyDaysInAdvance
	}
	return true, 0
}

// IsValidMaxUpcomingBookings checks the organization's maximum number of
// upcoming bookings per user, counting upcomingBookingsMarkup more.
func (s *BookingService) IsValidMaxUpcomingBookings(orgID string, user *User, upcomingBookingsMarkup int) bool {
	if hasNoAdminRestrictions(user, orgID) {
		return true
	}
	maxUpcoming, _ := GetSettingsRepository().GetInt(orgID, SettingMaxBookingsPerUser.Name)
	curUpcoming, _ := GetBookingRepository().GetAllByUser(user.ID, time.Now().UTC())
	return len(curUpcoming)+upcomingBookingsMarkup < maxUpcoming
}

func (s *BookingService) isValidMaxConcurrentBookingsForUser(orgID string, user *User, in *BookingInput, bookingID string) bool {
	if hasNoAdminRestrictions(user, orgID) {
		return true
	}
	maxConcurrent, _ := GetSettingsRepository().GetInt(orgID, SettingMaxConcurrentBookingsPerUser.Name)
	// 0 = no limit
	if maxConcurrent == 0 {
		return true
	}
	curAtTime, _ := GetBookingRepository().GetTimeRangeByUser(user.ID, in.Enter, in.Leave, bookingID)
	return len(curAtTime) < maxConcurrent
}

func (s *BookingService) isValidConcurrent(in *BookingInput, location *Location, bookingID string) bool {
	if location.MaxConcurrentBookings == 0 {
		return true
	}
	bookings, err := GetBookingRepository().GetConcurrent(location, in.Enter, in.Leave, bookingID)
	if err != nil {
		log.Println(err)
		return false
	}
	if bookings >= int(location.MaxConcurrentBookings) {
		return false
	}
	return true
}

// IsValidMinHoursBooking checks the organization's minimum booking duration.
// user may be nil.
func (s *BookingService) IsValidMinHoursBooking(enter, leave time.Time, organizationID string, user *User) bool {
	if hasNoAdminRestrictions(user, organizationID) {
		return true
	}
	min_hours, err := GetSettingsRepository().GetInt(organizationID, SettingMinBookingDurationHours.Name)
	if err != nil {
		log.Println(err)
		return false
	}
	if min_hours == 0 {
		return true
	}

	difference_in_hours := int64(leave.Sub(enter).Hours())
	return difference_in_hours >= int64(min_hours)
}

// GetPublicBookingDurationLimits returns the effective minimum and maximum
// duration in hours for public bookings, combining the public booking limits
// with the organization-wide limits. A limit of 0 means no restriction.
func (s *BookingService) GetPublicBookingDurationLimits(orgID string) (int, int) {
	publicMinHours, _ := GetSettingsRepository().GetInt(orgID, SettingPublicBookingMinDurationHours.Name)
	publicMaxHours, _ := GetSettingsRepository().GetInt(orgID, SettingPublicBookingMaxDurationHours.Name)
	orgMinHours, _ := GetSettingsRepository().GetInt(orgID, SettingMinBookingDurationHours.Name)
	orgMaxHours, _ := GetSettingsRepository().GetInt(orgID, SettingMaxBookingDurationHours.Name)
	dailyBasisBooking, _ := GetSettingsRepository().GetBool(orgID, SettingDailyBasisBooking.Name)
	return s.getPublicBookingDurationLimits(publicMinHours, publicMaxHours, orgMinHours, orgMaxHours, dailyBasisBooking)
}

// IsValidPublicBookingDurationSettings reports whether the given public
// booking duration limits are satisfiable in combination with the given
// organization-wide limits.
func (s *BookingService) IsValidPublicBookingDurationSettings(publicMinHours, publicMaxHours, orgMinHours, orgMaxHours int, dailyBasisBooking bool) bool {
	if publicMinHours <= 0 && publicMaxHours <= 0 {
		return true
	}
	minHours, maxHours := s.getPublicBookingDurationLimits(publicMinHours, publicMaxHours, orgMinHours, orgMaxHours, dailyBasisBooking)
	return minHours == 0 || maxHours == 0 || minHours <= maxHours
}

func (s *BookingService) getPublicBookingDurationLimits(publicMinHours, publicMaxHours, orgMinHours, orgMaxHours int, dailyBasisBooking bool) (int, int) {
	if dailyBasisBooking && orgMaxHours%24 != 0 {
		orgMaxHours += 24 - (orgMaxHours % 24)
	}
	minHours := max(publicMinHours, orgMinHours)
	maxHours := publicMaxHours
	if orgMaxHours > 0 && (maxHours == 0 || orgMaxHours < maxHours) {
		maxHours = orgMaxHours
	}
	return minHours, maxHours
}

// IsValidPublicBookingDuration checks the effective minimum and maximum
// duration for public bookings (see GetPublicBookingDurationLimits).
func (s *BookingService) IsValidPublicBookingDuration(enter, leave time.Time, orgID string) bool {
	minHours, maxHours := s.GetPublicBookingDurationLimits(orgID)
	duration := leave.Sub(enter).Round(time.Minute)
	if minHours > 0 && duration < time.Duration(minHours)*time.Hour {
		return false
	}
	if maxHours > 0 && duration > time.Duration(maxHours)*time.Hour {
		return false
	}
	return true
}

// IsValidBookingHoursBeforeDelete checks the organization's minimum time
// between deleting a booking and its start.
func (s *BookingService) IsValidBookingHoursBeforeDelete(e *BookingDetails, user *User, organizationID string) bool {

	// test if user is admin and "no admin" restrictions is enabled
	noAdminRestrictions, err := GetSettingsRepository().GetBool(organizationID, SettingNoAdminRestrictions.Name)
	if err != nil {
		log.Println(err)
		return false
	}
	if noAdminRestrictions && HasPermission(user, organizationID, PermissionBookings, PermissionLevelAdmin) {
		return true
	}

	// test "max hour before delete" settings
	enable_check, err := GetSettingsRepository().GetBool(organizationID, SettingEnableMaxHourBeforeDelete.Name)
	if err != nil {
		log.Println(err)
		return false
	}
	if !enable_check {
		return true
	}
	max_hours, err := GetSettingsRepository().GetInt(organizationID, SettingMaxHoursBeforeDelete.Name)
	if err != nil {
		log.Println(err)
		return false
	}
	if max_hours == 0 {
		return true
	}

	// get the enter time in the location's time zone
	location, err := GetLocationRepository().GetOne(e.Space.Location.ID)
	if err != nil {
		log.Println(err)
		return false
	}
	enterTime, err := GetLocationRepository().AttachTimezoneInformation(e.Enter, location)
	if err != nil {
		log.Println(err)
		return false
	}

	now := time.Now()
	difference_in_hours := int64(enterTime.Sub(now).Hours()) // int64 rounds down
	return difference_in_hours >= int64(max_hours)
}
