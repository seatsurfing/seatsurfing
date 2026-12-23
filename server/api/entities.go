package api

import (
	"strings"
	"time"
)

// ─── User ────────────────────────────────────────────────────────────────────

type UserRole int

const DefaultUserLimit int = 10

// Legacy role values. The ordered role ladder has been replaced by the role
// and permission model in permissions.go; these constants remain solely so
// that the schema upgrade can read the users.role column before dropping it.
// Nothing at runtime consults them.
const (
	UserRoleUser             UserRole = 0
	UserRoleSpaceAdmin       UserRole = 10
	UserRoleOrgAdmin         UserRole = 20
	UserRoleServiceAccountRO UserRole = 21
	UserRoleServiceAccountRW UserRole = 22
	UserRoleSuperAdmin       UserRole = 90
)

type User struct {
	ID                     string
	OrganizationID         string
	Email                  string
	Firstname              string
	Lastname               string
	HashedPassword         NullString
	AuthProviderID         NullUUID
	PasswordPending        bool
	PasswordUpdateRequired bool
	AccountType            AccountType
	Disabled               bool
	BanExpiry              *time.Time
	LastActivityAtUTC      *time.Time
	CreatedAtUTC           *time.Time
	TotpSecret             NullString
	ApiToken               NullString
}

func (u *User) GetDisplayName() string {
	if u.Firstname != "" || u.Lastname != "" {
		return strings.TrimSpace(u.Firstname + " " + u.Lastname)
	}
	return u.Email
}

func (u *User) GetSafeRecipientName() string {
	return SafeRecipientName(u.Firstname, u.Email)
}

// SafeRecipientName returns a name suitable for addressing a person in an email:
// the firstname if set, otherwise the title-cased local part of the email address.
func SafeRecipientName(firstname, email string) string {
	if firstname != "" {
		return firstname
	}
	idx := strings.LastIndex(email, "@")
	if idx == -1 {
		return strings.Title(email) //nolint:staticcheck
	}
	return strings.Title(email[:idx]) //nolint:staticcheck
}

// ─── Organization ────────────────────────────────────────────────────────────

type Organization struct {
	ID               string
	Name             string
	ContactFirstname string
	ContactLastname  string
	ContactEmail     string
	Language         string
	SignupDate       time.Time
}

type Domain struct {
	DomainName     string
	OrganizationID string
	Active         bool
	VerifyToken    string
	Primary        bool
	Accessible     bool
	AccessCheck    *time.Time
}

// ─── Group ───────────────────────────────────────────────────────────────────

type Group struct {
	ID             string
	OrganizationID string
	Name           string
}

// ─── Location ────────────────────────────────────────────────────────────────

type Location struct {
	ID                    string
	OrganizationID        string
	Name                  string
	MapWidth              uint
	MapHeight             uint
	MapScale              float64
	MapMimeType           string
	MapType               string
	Description           string
	MaxConcurrentBookings uint
	Timezone              string
	Enabled               bool
	BookableDays          string
	BlockedFrom           *time.Time
	BlockedUntil          *time.Time
	Announcement          string
	MapNoDarkInvert       bool
}

// ─── Space ───────────────────────────────────────────────────────────────────

type Space struct {
	ID                   string
	LocationID           string
	Name                 string
	X                    uint
	Y                    uint
	Width                uint
	Height               uint
	Rotation             uint
	RequireSubject       bool
	Enabled              bool
	KioskEnabled         bool
	Shape                string
	FontSize             string
	PublicBookingEnabled bool
	BlockedFrom          *time.Time
	BlockedUntil         *time.Time
}

type SpaceDetails struct {
	Location Location
	Space
}

// ─── Booking ─────────────────────────────────────────────────────────────────

type Booking struct {
	ID                    string
	UserID                string
	SpaceID               string
	Enter                 time.Time
	Leave                 time.Time
	CalDavID              string
	Approved              bool
	Subject               string
	RecurringID           NullUUID
	PublicID              NullUUID
	PublicExternalID      string
	PublicName            string
	PublicEmail           string
	PublicLanguage        string
	CreatedAtUTC          *time.Time
	LastInfoMailSentAtUTC *time.Time
	ReminderSentAtUTC     *time.Time
}

type BookingDetails struct {
	Space         SpaceDetails
	UserEmail     string
	UserFirstname string
	UserLastname  string
	Booking
}

func (b *BookingDetails) GetSafeRecipientName() string {
	if b.UserID == "" && b.UserEmail == "" {
		return SafeRecipientName(b.PublicName, b.PublicEmail)
	}
	return SafeRecipientName(b.UserFirstname, b.UserEmail)
}

// ─── PublicBooking ──────────────────────────────────────────────────────────

type PublicBooking struct {
	ID           string
	ExternalID   string
	Name         string
	Email        string
	Language     string
	CreatedAtUTC *time.Time
}

// PublicBookingRequestPayload is used for JSON marshaling into AuthState.Payload
// for the public-booking double-opt-in confirmation flow.
type PublicBookingRequestPayload struct {
	SpaceID  string    `json:"spaceId"`
	Enter    time.Time `json:"enter"`
	Leave    time.Time `json:"leave"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Subject  string    `json:"subject"`
	Language string    `json:"language"`
	// Attributes maps booking attribute IDs to their values.
	Attributes map[string]string `json:"attributes,omitempty"`
}

// ─── AuthProvider ─────────────────────────────────────────────────────────────

type AuthProviderType int

const OAuth2 AuthProviderType = 1

type AuthProvider struct {
	ID                     string
	OrganizationID         string
	Name                   string
	ProviderType           int
	AuthURL                string
	TokenURL               string
	AuthStyle              int
	Scopes                 string
	UserInfoURL            string
	UserInfoEmailField     string
	UserInfoFirstnameField string
	UserInfoLastnameField  string
	// UserInfoGroupsField names the claim carrying the user's groups, used to
	// assign roles and group memberships automatically. Empty disables it.
	UserInfoGroupsField string
	ClientID            string
	ClientSecret        string
	LogoutURL           string
	ProfilePageURL      string
	ReadOnly            bool
	// AllowUnverifiedEmail lets an identity whose e-mail address the provider
	// reports as unverified be linked to, or create, an account.
	AllowUnverifiedEmail bool
}

// ─── AuthState ────────────────────────────────────────────────────────────────

type AuthStateType int

const (
	AuthRequestState         AuthStateType = 1
	AuthResponseCache        AuthStateType = 2
	AuthResetPasswordRequest AuthStateType = 5
	AuthChangeOrgEmail       AuthStateType = 6
	AuthDeleteOrg            AuthStateType = 7
	AuthTotpSetup            AuthStateType = 8
	AuthInviteUser           AuthStateType = 9
	AuthPasskeyRegistration  AuthStateType = 10
	AuthPasskeyLogin         AuthStateType = 11
	AuthPasskey2FA           AuthStateType = 12
	AuthPublicBooking        AuthStateType = 13
)

type AuthState struct {
	ID            string
	Expiry        time.Time
	AuthStateType AuthStateType
	Payload       string
	// Key is an indexable lookup value (e.g. an OAuth provider ID, user ID
	// or email) used to look up or rate-limit states by something other
	// than the state's own ID, without decoding the JSON Payload.
	Key string
}

// AuthStateLoginPayload is used for JSON marshaling into AuthState.Payload.
type AuthStateLoginPayload struct {
	UserID    string `json:"userId"`
	LoginType string `json:"type"`
	Redirect  string `json:"redirect,omitempty"`
	// PKCEVerifier is encrypted at rest and only used for the code exchange.
	PKCEVerifier string `json:"pkceVerifier,omitempty"`
}

// ─── Settings ────────────────────────────────────────────────────────────────

type SettingName struct {
	Name string
	Type SettingType
}

const (
	SettingSubjectDefaultDisabled = 1
	SettingSubjectDefaultOptional = 2
	SettingSubjectDefaultRequired = 3
)

const (
	SettingEnforceTOTPDisabled   = 0
	SettingEnforceTOTPAllUsers   = 1
	SettingEnforceTOTPAdminsOnly = 2
)

const (
	SettingDefaultBookingViewMap  = "map"
	SettingDefaultBookingViewList = "list"
)

var (
	SettingInstallID                      SettingName = SettingName{Name: "install_id", Type: SettingTypeString}
	SettingDatabaseVersion                SettingName = SettingName{Name: "db_version", Type: SettingTypeInt}
	SettingEmailFooterPrefix              SettingName = SettingName{Name: "email_footer_", Type: SettingTypeString}
	SettingAllowAnyUser                   SettingName = SettingName{Name: "allow_any_user", Type: SettingTypeBool}
	SettingMaxBookingsPerUser             SettingName = SettingName{Name: "max_bookings_per_user", Type: SettingTypeInt}
	SettingMaxConcurrentBookingsPerUser   SettingName = SettingName{Name: "max_concurrent_bookings_per_user", Type: SettingTypeInt}
	SettingMaxDaysInAdvance               SettingName = SettingName{Name: "max_days_in_advance", Type: SettingTypeInt}
	SettingBookingRetentionEnabled        SettingName = SettingName{Name: "booking_retention_enabled", Type: SettingTypeBool}
	SettingBookingRetentionDays           SettingName = SettingName{Name: "booking_retention_days", Type: SettingTypeInt}
	SettingEnableMaxHourBeforeDelete      SettingName = SettingName{Name: "enable_max_hours_before_delete", Type: SettingTypeBool}
	SettingMaxHoursBeforeDelete           SettingName = SettingName{Name: "max_hours_before_delete", Type: SettingTypeInt}
	SettingMinBookingDurationHours        SettingName = SettingName{Name: "min_booking_duration_hours", Type: SettingTypeInt}
	SettingMaxBookingDurationHours        SettingName = SettingName{Name: "max_booking_duration_hours", Type: SettingTypeInt}
	SettingTargetUtilizationHoursPerWeek  SettingName = SettingName{Name: "target_utilization_hours_per_week", Type: SettingTypeInt}
	SettingMaxHoursPartiallyBooked        SettingName = SettingName{Name: "max_hours_partially_booked", Type: SettingTypeInt}
	SettingMaxHoursPartiallyBookedEnabled SettingName = SettingName{Name: "max_hours_partially_booked_enabled", Type: SettingTypeBool}
	SettingDailyBasisBooking              SettingName = SettingName{Name: "daily_basis_booking", Type: SettingTypeBool}
	SettingNoAdminRestrictions            SettingName = SettingName{Name: "no_admin_restrictions", Type: SettingTypeBool}
	SettingCustomLogoUrl                  SettingName = SettingName{Name: "custom_logo_url", Type: SettingTypeString}
	SettingShowNames                      SettingName = SettingName{Name: "show_names", Type: SettingTypeBool}
	SettingAllowBookingsNonExistingUsers  SettingName = SettingName{Name: "allow_booking_nonexist_users", Type: SettingTypeBool}
	SettingDisableBuddies                 SettingName = SettingName{Name: "disable_buddies", Type: SettingTypeBool}
	SettingDefaultTimezone                SettingName = SettingName{Name: "default_timezone", Type: SettingTypeString}
	SettingDefault24HourTime              SettingName = SettingName{Name: "default_24_hour_time", Type: SettingTypeBool}
	SettingDefaultDateFormat              SettingName = SettingName{Name: "default_date_format", Type: SettingTypeString}
	SettingAllowRecurringBookings         SettingName = SettingName{Name: "allow_recurring_bookings", Type: SettingTypeBool}
	SettingNewUserDefaultMailNotification SettingName = SettingName{Name: "new_user_default_mail_notification", Type: SettingTypeBool}
	SettingSubjectDefault                 SettingName = SettingName{Name: "subject_default", Type: SettingTypeInt}
	SettingFeatureNoUserLimit             SettingName = SettingName{Name: "feature_no_user_limit", Type: SettingTypeBool}
	SettingFeatureCustomDomains           SettingName = SettingName{Name: "feature_custom_domains", Type: SettingTypeBool}
	SettingFeatureGroups                  SettingName = SettingName{Name: "feature_groups", Type: SettingTypeBool}
	SettingFeatureAuthProviders           SettingName = SettingName{Name: "feature_auth_providers", Type: SettingTypeBool}
	SettingFeatureSpaceImages             SettingName = SettingName{Name: "feature_space_images", Type: SettingTypeBool}
	SettingFeatureRecurringBookings       SettingName = SettingName{Name: "feature_recurring_bookings", Type: SettingTypeBool}
	SettingEnforceTOTP                    SettingName = SettingName{Name: "enforce_totp", Type: SettingTypeInt}
	SettingKioskSecret                    SettingName = SettingName{Name: "kiosk_access_secret", Type: SettingTypeString}
	SettingKioskModeEnabled               SettingName = SettingName{Name: "kiosk_mode_enabled", Type: SettingTypeBool}
	SettingFeatureKioskMode               SettingName = SettingName{Name: "feature_kiosk_mode", Type: SettingTypeBool}
	SettingHideReports                    SettingName = SettingName{Name: "hide_reports", Type: SettingTypeBool}
	SettingHideStats                      SettingName = SettingName{Name: "hide_stats", Type: SettingTypeBool}
	SettingPublicBookingEnabled           SettingName = SettingName{Name: "public_booking_enabled", Type: SettingTypeBool}
	SettingFeaturePublicBooking           SettingName = SettingName{Name: "feature_public_booking", Type: SettingTypeBool}
	SettingPublicBookingShowMap           SettingName = SettingName{Name: "public_booking_show_map", Type: SettingTypeBool}
	SettingPublicBookingShowAvailability  SettingName = SettingName{Name: "public_booking_show_availability", Type: SettingTypeBool}
	SettingPublicBookingMinDurationHours  SettingName = SettingName{Name: "public_booking_min_duration_hours", Type: SettingTypeInt}
	SettingPublicBookingMaxDurationHours  SettingName = SettingName{Name: "public_booking_max_duration_hours", Type: SettingTypeInt}
	SettingHideDisallowedLocations        SettingName = SettingName{Name: "hide_disallowed_locations", Type: SettingTypeBool}
	SettingOrgAnnouncementText            SettingName = SettingName{Name: "org_announcement_text", Type: SettingTypeString}
	SettingOrgAnnouncementPermission      SettingName = SettingName{Name: "org_announcement_permission", Type: SettingTypeString}
	SettingDefaultBookingView             SettingName = SettingName{Name: "default_booking_view", Type: SettingTypeString}
	SettingDefaultLocationID              SettingName = SettingName{Name: "default_location_id", Type: SettingTypeString}
)

// ─── AccountType ─────────────────────────────────────────────────────────────

type AccountType int

const (
	AccountTypePerson           AccountType = 0
	AccountTypeServiceAccountRO AccountType = 1
	AccountTypeServiceAccountRW AccountType = 2
)

// IsServiceAccount reports whether the account authenticates via Basic auth or
// an API token rather than an interactive login.
func (t AccountType) IsServiceAccount() bool {
	return t == AccountTypeServiceAccountRO || t == AccountTypeServiceAccountRW
}

// ─── Role ────────────────────────────────────────────────────────────────────

// Names of the roles seeded for every organization by the schema upgrade.
// Only RoleNameOrgAdmin is created as a system role; the others are ordinary
// roles that administrators may edit or delete.
const (
	RoleNameOrgAdmin       = "Organization Administrator"
	RoleNameFloorPlanAdmin = "Floor Plan Administrator"
	RoleNameApiAccess      = "API access"
)

type Role struct {
	ID             string
	OrganizationID string
	Name           string
	Description    string
	// System roles can not be edited or deleted. Every organization has
	// exactly one: RoleNameOrgAdmin.
	System bool
	// AutoGrantPluginPermissions marks a seeded role that should pick up
	// permissions contributed by plugins as they register, so that a service
	// account migrated from the old model keeps reaching plugin endpoints such
	// as SCIM. Cleared as soon as an administrator edits the role: from then
	// on its permission set is theirs, not ours.
	AutoGrantPluginPermissions bool
	// Permissions holds only the entries granted above PermissionLevelNone.
	Permissions map[Permission]PermissionLevel
}

// Sources of a role assignment. Assignments reconciled from an identity
// provider are marked so that reconciliation revokes only what it granted.
const (
	RoleAssignmentSourceManual = "manual"
	RoleAssignmentSourceOIDC   = "oidc"
)

// RoleAssignment links a user to a role. ScopeType and ScopeID are reserved
// for a later scoped-assignment feature and are always empty for now.
type RoleAssignment struct {
	UserID    string
	RoleID    string
	ScopeType string
	ScopeID   string
	Source    string
}

// ─── AuthProviderMapping ─────────────────────────────────────────────────────

// Targets an auth provider mapping can point at.
const (
	AuthProviderMappingTargetRole  = "role"
	AuthProviderMappingTargetGroup = "group"
)

// AuthProviderMapping assigns a role or a group membership to users whose
// identity provider reports a given claim value. Assignments it makes are
// marked with the OIDC source so that reconciliation on the next login revokes
// only what it granted, leaving manual assignments alone.
type AuthProviderMapping struct {
	ID             string
	AuthProviderID string
	ClaimValue     string
	TargetType     string
	TargetID       string
}
