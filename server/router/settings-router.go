package router

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	"github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

type SettingsRouter struct {
}

type SetSettingsRequest struct {
	Value string `json:"value" validate:"max=256"`
}

type GetSettingsResponse struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type SettingsRouterAdminMenuItem struct {
	ID                     string   `json:"id"`
	Title                  string   `json:"title"`
	Source                 string   `json:"src"`
	Visibility             string   `json:"visibility"`
	Icon                   string   `json:"icon"`
	TagName                string   `json:"tagName"`
	RequiredPermission     string   `json:"requiredPermission,omitempty"`
	RequiredLevel          int      `json:"requiredLevel,omitempty"`
	RequiredPermissionsAny []string `json:"requiredPermissionsAny,omitempty"`
}

type SettingsRouterWelcomeScreen struct {
	Source  string `json:"src"`
	TagName string `json:"tagName"`
}

type SettingsRouterBookingUIIntegration struct {
	ID                     string            `json:"id"`
	Title                  string            `json:"title"`
	Source                 string            `json:"src"`
	Icon                   string            `json:"icon"`
	TagName                string            `json:"tagName"`
	Width                  int               `json:"width"`
	RequiredPermission     string            `json:"requiredPermission,omitempty"`
	RequiredLevel          int               `json:"requiredLevel,omitempty"`
	RequiredPermissionsAny []string          `json:"requiredPermissionsAny,omitempty"`
	Titles                 map[string]string `json:"titles,omitempty"`
}

// BookingUIIntegrationDefaultWidth is the panel width (in pixels) used when a
// plugin does not specify one.
const BookingUIIntegrationDefaultWidth = 200

// BookingUIIntegrationMinWidth/MaxWidth clamp a plugin-supplied width so a
// misbehaving plugin can't request an absurd panel size.
const (
	BookingUIIntegrationMinWidth = 100
	BookingUIIntegrationMaxWidth = 600
)

var (
	ErrAlreadyExists                = errors.New("resource already exists")
	SysSettingOrgSignupDelete       = "_sys_org_signup_delete"
	SysSettingVersion               = "_sys_version"
	SysSettingAdminMenuItems        = "_sys_admin_menu_items"
	SysSettingBookingUIIntegrations = "_sys_booking_ui_integrations"
	SysSettingAdminWelcomeScreens   = "_sys_admin_welcome_screens"
	SysSettingOrgPrimaryDomain      = "_sys_org_primary_domain"
	SysSettingDisablePasswordLogin  = "_sys_disable_password_login"
	SysSettingOrgLanguage           = "_sys_org_language"
	SysSettingMailLanguages         = "_sys_mail_languages"
	SysSettingInstallID             = "_sys_install_id"
)

func (router *SettingsRouter) SetupRoutes(s *mux.Router) {
	s.HandleFunc("/timezones", router.getTimezones).Methods("GET")
	s.HandleFunc("/{name}", router.getSetting).Methods("GET")
	s.HandleFunc("/{name}", router.setSetting).Methods("PUT")
	s.HandleFunc("/", router.getAll).Methods("GET")
	s.HandleFunc("/", router.setAll).Methods("PUT")
}

func (router *SettingsRouter) getTimezones(w http.ResponseWriter, r *http.Request) {
	SendJSON(w, TimeZones)
}

func (router *SettingsRouter) getSetting(w http.ResponseWriter, r *http.Request) {
	user := GetRequestUser(r)
	vars := mux.Vars(r)
	orgAdmin := HasPermission(user, user.OrganizationID, PermissionOrgSettings, PermissionLevelAdmin)
	if vars["name"] == SettingOrgAnnouncementText.Name {
		router.getOrgAnnouncementText(w, user)
		return
	}
	if !((orgAdmin && router.isValidSettingNameReadAdmin(vars["name"])) || (router.isValidSettingNameReadPublic(vars["name"]))) {
		SendForbidden(w)
		return
	}
	if (vars["name"] == SysSettingOrgSignupDelete) && orgAdmin {
		SendJSON(w, router.getSysSettingOrgSignupDelete())
		return
	}
	if vars["name"] == SysSettingVersion {
		SendJSON(w, router.getSysSettingVersion())
		return
	}
	if vars["name"] == SysSettingAdminMenuItems {
		SendJSON(w, router.getAdminMenuItems(user))
		return
	}
	if vars["name"] == SysSettingAdminWelcomeScreens {
		list, _ := GetSettingsRepository().GetAll(user.OrganizationID)
		SendJSON(w, router.getAdminWelcomeScreens(user, list))
		return
	}
	if vars["name"] == SysSettingBookingUIIntegrations {
		SendJSON(w, router.getBookingUIIntegrations(user))
		return
	}
	if vars["name"] == SysSettingOrgPrimaryDomain {
		org, _ := GetOrganizationRepository().GetOne(user.OrganizationID)
		sysSettingOrgPrimaryDomain := router.getSysSettingOrgPrimaryDomain(org)
		SendJSON(w, sysSettingOrgPrimaryDomain.Value)
		return
	}
	if vars["name"] == SysSettingDisablePasswordLogin {
		sysSettingDisablePasswordLogin := router.getSysSettingDisablePasswordLogin()
		SendJSON(w, sysSettingDisablePasswordLogin.Value)
		return
	}
	if vars["name"] == SysSettingOrgLanguage {
		org, _ := GetOrganizationRepository().GetOne(user.OrganizationID)
		SendJSON(w, router.getSysSettingOrgLanguage(org).Value)
		return
	}
	if vars["name"] == SysSettingMailLanguages {
		SendJSON(w, router.getSysSettingMailLanguages().Value)
		return
	}
	if vars["name"] == SysSettingInstallID {
		if GetConfig().DisableInstallIDExposure {
			SendJSON(w, "")
			return
		}
		SendJSON(w, router.getSysSettingInstallID().Value)
		return
	}
	// Kiosk secret: return "1" if configured, "" if not – never expose the stored hash.
	if vars["name"] == SettingKioskSecret.Name {
		v, err := GetSettingsRepository().Get(user.OrganizationID, SettingKioskSecret.Name)
		if err != nil || v == "" {
			SendJSON(w, "")
		} else {
			SendJSON(w, "1")
		}
		return
	}
	value, err := GetSettingsRepository().Get(user.OrganizationID, vars["name"])
	if errors.Is(err, sql.ErrNoRows) && router.isFeatureSetting(vars["name"]) {
		SendJSON(w, "0")
		return
	}
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	SendJSON(w, value)
}

func (router *SettingsRouter) getOrgAnnouncementText(w http.ResponseWriter, user *User) {
	if !service.GetOrgAnnouncementService().CanView(user) {
		SendForbidden(w)
		return
	}
	value, _ := GetSettingsRepository().Get(user.OrganizationID, SettingOrgAnnouncementText.Name)
	SendJSON(w, value)
}

func (router *SettingsRouter) isFeatureSetting(name string) bool {
	return name == SettingFeatureNoUserLimit.Name ||
		name == SettingFeatureCustomDomains.Name ||
		name == SettingFeatureGroups.Name ||
		name == SettingFeatureSpaceImages.Name ||
		name == SettingFeatureAuthProviders.Name ||
		name == SettingFeatureRecurringBookings.Name ||
		name == SettingFeatureKioskMode.Name ||
		name == SettingFeaturePublicBooking.Name
}

func (router *SettingsRouter) setSetting(w http.ResponseWriter, r *http.Request) {
	user := GetRequestUser(r)
	if !HasPermission(user, user.OrganizationID, PermissionOrgSettings, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	var value SetSettingsRequest
	if UnmarshalValidateBody(r, &value) != nil {
		SendBadRequest(w)
		return
	}
	vars := mux.Vars(r)
	if !router.isValidSettingNameWrite(vars["name"]) {
		SendNotFound(w)
		return
	}
	if !router.isValidSettingType(vars["name"], value.Value) {
		SendBadRequest(w)
		return
	}
	if !router.isValidSettingValue(vars["name"], value.Value) {
		SendBadRequest(w)
		return
	}
	if !router.isValidPublicBookingDurationSettings(user.OrganizationID, map[string]string{vars["name"]: value.Value}) {
		SendBadRequest(w)
		return
	}
	if !router.checkOrgReferences(w, user.OrganizationID, map[string]string{vars["name"]: value.Value}) {
		return
	}
	err := router.doSetOne(user.OrganizationID, vars["name"], value.Value)
	if err != nil {
		log.Println(err)
		if errors.Is(err, ErrAlreadyExists) {
			SendAlreadyExists(w)
		} else {
			SendInternalServerError(w)
		}
		return
	}
	SendUpdated(w)
}

func (router *SettingsRouter) getAll(w http.ResponseWriter, r *http.Request) {
	user := GetRequestUser(r)
	if !CanAccessOrg(user, user.OrganizationID) {
		SendForbidden(w)
		return
	}
	orgAdmin := HasPermission(user, user.OrganizationID, PermissionOrgSettings, PermissionLevelAdmin)
	list, err := GetSettingsRepository().GetAll(user.OrganizationID)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	res := []*GetSettingsResponse{}
	canViewAnnouncement := service.GetOrgAnnouncementService().CanView(user)
	for _, e := range list {
		if (orgAdmin && router.isValidSettingNameReadAdmin(e.Name)) || (router.isValidSettingNameReadPublic(e.Name)) ||
			(e.Name == SettingOrgAnnouncementText.Name && canViewAnnouncement) {
			m := router.copyToRestModel(e)
			res = append(res, m)
		}
	}
	if orgAdmin {
		res = append(res, router.getSysSettingOrgSignupDelete())
	}
	if HasAnyPermission(user, user.OrganizationID) {
		res = append(res, router.getAdminWelcomeScreens(user, list))
	}
	if HasAnyPermission(user, user.OrganizationID) {
		res = append(res, router.getAdminMenuItems(user))
	}
	// Booking UI integrations have no admin gate of their own - every
	// authenticated user sees the booking UI, so this is appended
	// unconditionally rather than behind HasAnyPermission like the admin-only
	// menu items/welcome screens above.
	res = append(res, router.getBookingUIIntegrations(user))
	org, _ := GetOrganizationRepository().GetOne(user.OrganizationID)
	res = append(res, router.getSysSettingVersion())
	res = append(res, router.getSysSettingOrgPrimaryDomain(org))
	res = append(res, router.getSysSettingOrgLanguage(org))
	res = append(res, router.getSysSettingDisablePasswordLogin())
	for _, plg := range GetPlugins() {
		plgSettings := plg.GetPublicSettings(user.OrganizationID)
		for _, setting := range plgSettings {
			res = append(res, &GetSettingsResponse{
				Name:  setting.Name,
				Value: setting.Value,
			})
		}
	}
	if orgAdmin {
		// Appended last, not grouped with the other orgAdmin-only sys
		// settings above, so it doesn't shift the fixed indices existing
		// callers/tests already rely on for those.
		if !GetConfig().DisableInstallIDExposure {
			res = append(res, router.getSysSettingInstallID())
		}
	}
	// Appended last so it doesn't shift the fixed indices existing
	// callers/tests already rely on for the settings above.
	res = append(res, router.getSysSettingMailLanguages())
	SendJSON(w, res)
}

// isValidPublicBookingDurationSettings applies the pending setting values (by
// name) on top of the stored ones and validates the resulting public booking
// duration limits.
func (router *SettingsRouter) isValidPublicBookingDurationSettings(orgID string, pending map[string]string) bool {
	getValue := func(name string) string {
		if value, ok := pending[name]; ok {
			return value
		}
		value, _ := GetSettingsRepository().Get(orgID, name)
		return value
	}
	getInt := func(name string) int {
		i, _ := strconv.Atoi(getValue(name))
		return i
	}
	return service.GetBookingService().IsValidPublicBookingDurationSettings(
		getInt(SettingPublicBookingMinDurationHours.Name),
		getInt(SettingPublicBookingMaxDurationHours.Name),
		getInt(SettingMinBookingDurationHours.Name),
		getInt(SettingMaxBookingDurationHours.Name),
		getValue(SettingDailyBasisBooking.Name) == "1",
	)
}

func (router *SettingsRouter) setAll(w http.ResponseWriter, r *http.Request) {
	user := GetRequestUser(r)
	if !HasPermission(user, user.OrganizationID, PermissionOrgSettings, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	var list []GetSettingsResponse
	if err := UnmarshalBody(r, &list); err != nil {
		log.Println(err)
		SendBadRequest(w)
		return
	}
	pending := map[string]string{}
	for _, e := range list {
		// Reject duplicate names: the cross-setting checks below only see the
		// last value per name, but every entry in list would be written.
		if _, exists := pending[e.Name]; exists {
			SendBadRequest(w)
			return
		}
		if !router.isValidSettingNameWrite(e.Name) {
			SendNotFound(w)
			return
		}
		if !router.isValidSettingType(e.Name, e.Value) {
			SendBadRequest(w)
			return
		}
		if !router.isValidSettingValue(e.Name, e.Value) {
			SendBadRequest(w)
			return
		}
		pending[e.Name] = e.Value
	}
	if !router.isValidPublicBookingDurationSettings(user.OrganizationID, pending) {
		SendBadRequest(w)
		return
	}
	if !router.checkOrgReferences(w, user.OrganizationID, pending) {
		return
	}
	for _, e := range list {
		err := router.doSetOne(user.OrganizationID, e.Name, e.Value)
		if err != nil {
			log.Println(err)
			if errors.Is(err, ErrAlreadyExists) {
				SendAlreadyExists(w)
			} else {
				SendInternalServerError(w)
			}
			return
		}
	}
	SendUpdated(w)
}

// checkOrgReferences writes 400 (or 500) and returns false if a setting
// references an entity outside the organization.
func (router *SettingsRouter) checkOrgReferences(w http.ResponseWriter, organizationID string, settings map[string]string) bool {
	value, ok := settings[SettingDefaultLocationID.Name]
	if !ok {
		return true
	}
	if value == "" {
		return true
	}
	if !ValidateGUID(value) {
		SendBadRequest(w)
		return false
	}
	location, err := GetLocationRepository().GetOne(value)
	if errors.Is(err, sql.ErrNoRows) {
		SendBadRequest(w)
		return false
	}
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return false
	}
	if location.OrganizationID != organizationID {
		SendBadRequest(w)
		return false
	}
	return true
}

func (router *SettingsRouter) doSetOne(organizationID, name, value string) error {
	// Kiosk secret: hash the plaintext before storing; empty value clears it.
	if name == SettingKioskSecret.Name {
		if value == "" {
			return GetSettingsRepository().Delete(organizationID, name)
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(value), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		return GetSettingsRepository().Set(organizationID, name, string(hash))
	}
	return GetSettingsRepository().Set(organizationID, name, value)
}

func (router *SettingsRouter) copyToRestModel(e *OrgSetting) *GetSettingsResponse {
	m := &GetSettingsResponse{}
	m.Name = e.Name
	// Never expose the kiosk secret hash; return "1" to indicate a secret is configured.
	if e.Name == SettingKioskSecret.Name {
		if e.Value != "" {
			m.Value = "1"
		}
	} else {
		m.Value = e.Value
	}
	return m
}

func (router *SettingsRouter) isValidSettingNameReadPublic(name string) bool {
	if name == SettingMaxBookingsPerUser.Name ||
		name == SettingMaxConcurrentBookingsPerUser.Name ||
		name == SettingMaxDaysInAdvance.Name ||
		name == SettingMaxBookingDurationHours.Name ||
		name == SettingShowNames.Name ||
		name == SettingAllowBookingsNonExistingUsers.Name ||
		name == SettingDailyBasisBooking.Name ||
		name == SettingNoAdminRestrictions.Name ||
		name == SettingCustomLogoUrl.Name ||
		name == SettingDefaultTimezone.Name ||
		name == SettingDisableBuddies.Name ||
		name == SettingFeatureRecurringBookings.Name ||
		name == SettingMaxHoursBeforeDelete.Name ||
		name == SettingEnableMaxHourBeforeDelete.Name ||
		name == SettingMinBookingDurationHours.Name ||
		name == SettingMaxHoursPartiallyBooked.Name ||
		name == SettingMaxHoursPartiallyBookedEnabled.Name ||
		name == SettingFeatureNoUserLimit.Name ||
		name == SettingFeatureCustomDomains.Name ||
		name == SettingFeatureGroups.Name ||
		name == SettingFeatureSpaceImages.Name ||
		name == SettingFeatureAuthProviders.Name ||
		name == SettingFeatureKioskMode.Name ||
		name == SettingSubjectDefault.Name ||
		name == SysSettingOrgPrimaryDomain ||
		name == SysSettingVersion ||
		name == SysSettingDisablePasswordLogin ||
		name == SysSettingOrgLanguage ||
		name == SysSettingMailLanguages ||
		name == SysSettingBookingUIIntegrations ||
		name == SettingEnforceTOTP.Name ||
		name == SettingHideReports.Name ||
		name == SettingHideStats.Name ||
		name == SettingAllowRecurringBookings.Name ||
		name == SettingPublicBookingEnabled.Name ||
		name == SettingFeaturePublicBooking.Name ||
		name == SettingDefaultBookingView.Name ||
		name == SettingDefaultLocationID.Name {
		return true
	}
	return false
}

func (router *SettingsRouter) isValidSettingNameReadAdmin(name string) bool {
	if router.isValidSettingNameReadPublic(name) ||
		name == SettingAllowAnyUser.Name ||
		name == SysSettingOrgSignupDelete ||
		name == SysSettingAdminMenuItems ||
		name == SysSettingAdminWelcomeScreens ||
		name == SysSettingInstallID ||
		name == SettingBookingRetentionEnabled.Name ||
		name == SettingSubjectDefault.Name ||
		name == SettingBookingRetentionDays.Name ||
		name == SettingEnforceTOTP.Name ||
		name == SettingNewUserDefaultMailNotification.Name ||
		name == SettingDefault24HourTime.Name ||
		name == SettingDefaultDateFormat.Name ||
		name == SettingTargetUtilizationHoursPerWeek.Name ||
		name == SettingKioskSecret.Name ||
		name == SettingKioskModeEnabled.Name ||
		name == SettingPublicBookingShowMap.Name ||
		name == SettingPublicBookingShowAvailability.Name ||
		name == SettingPublicBookingMinDurationHours.Name ||
		name == SettingPublicBookingMaxDurationHours.Name ||
		name == SettingHideDisallowedLocations.Name ||
		name == SettingOrgAnnouncementPermission.Name {
		return true
	}
	return false
}

func (router *SettingsRouter) isValidSettingNameWrite(name string) bool {
	if name == SettingAllowAnyUser.Name ||
		name == SettingEnableMaxHourBeforeDelete.Name ||
		name == SettingMaxBookingsPerUser.Name ||
		name == SettingMaxConcurrentBookingsPerUser.Name ||
		name == SettingMaxDaysInAdvance.Name ||
		name == SettingMaxHoursBeforeDelete.Name ||
		name == SettingMinBookingDurationHours.Name ||
		name == SettingDailyBasisBooking.Name ||
		name == SettingNoAdminRestrictions.Name ||
		name == SettingCustomLogoUrl.Name ||
		name == SettingShowNames.Name ||
		name == SettingMaxHoursPartiallyBooked.Name ||
		name == SettingMaxHoursPartiallyBookedEnabled.Name ||
		name == SettingAllowBookingsNonExistingUsers.Name ||
		name == SettingMaxBookingDurationHours.Name ||
		name == SettingDisableBuddies.Name ||
		name == SettingDefaultTimezone.Name ||
		name == SettingDefault24HourTime.Name ||
		name == SettingDefaultDateFormat.Name ||
		name == SettingBookingRetentionDays.Name ||
		name == SettingBookingRetentionEnabled.Name ||
		name == SettingAllowRecurringBookings.Name ||
		name == SettingNewUserDefaultMailNotification.Name ||
		name == SettingEnforceTOTP.Name ||
		name == SettingHideReports.Name ||
		name == SettingHideStats.Name ||
		name == SettingSubjectDefault.Name ||
		name == SettingTargetUtilizationHoursPerWeek.Name ||
		name == SettingKioskSecret.Name ||
		name == SettingKioskModeEnabled.Name ||
		name == SettingPublicBookingEnabled.Name ||
		name == SettingPublicBookingShowMap.Name ||
		name == SettingPublicBookingShowAvailability.Name ||
		name == SettingPublicBookingMinDurationHours.Name ||
		name == SettingPublicBookingMaxDurationHours.Name ||
		name == SettingHideDisallowedLocations.Name ||
		name == SettingDefaultBookingView.Name ||
		name == SettingDefaultLocationID.Name {
		return true
	}
	return false
}

func (router *SettingsRouter) getSettingType(name string) SettingType {
	if name == SettingAllowAnyUser.Name {
		return SettingAllowAnyUser.Type
	}
	if name == SettingMaxBookingsPerUser.Name {
		return SettingMaxBookingsPerUser.Type
	}
	if name == SettingMaxConcurrentBookingsPerUser.Name {
		return SettingMaxConcurrentBookingsPerUser.Type
	}
	if name == SettingMaxDaysInAdvance.Name {
		return SettingMaxDaysInAdvance.Type
	}
	if name == SettingMaxBookingDurationHours.Name {
		return SettingMaxBookingDurationHours.Type
	}
	if name == SettingDailyBasisBooking.Name {
		return SettingDailyBasisBooking.Type
	}
	if name == SettingNoAdminRestrictions.Name {
		return SettingNoAdminRestrictions.Type
	}
	if name == SettingShowNames.Name {
		return SettingShowNames.Type
	}
	if name == SettingAllowBookingsNonExistingUsers.Name {
		return SettingAllowBookingsNonExistingUsers.Type
	}
	if name == SettingDefaultTimezone.Name {
		return SettingDefaultTimezone.Type
	}
	if name == SettingDefault24HourTime.Name {
		return SettingDefault24HourTime.Type
	}
	if name == SettingDefaultDateFormat.Name {
		return SettingDefaultDateFormat.Type
	}
	if name == SettingMaxHoursBeforeDelete.Name {
		return SettingMaxHoursBeforeDelete.Type
	}
	if name == SettingEnableMaxHourBeforeDelete.Name {
		return SettingEnableMaxHourBeforeDelete.Type
	}
	if name == SettingDisableBuddies.Name {
		return SettingDisableBuddies.Type
	}
	if name == SettingCustomLogoUrl.Name {
		return SettingCustomLogoUrl.Type
	}
	if name == SettingMaxHoursPartiallyBooked.Name {
		return SettingMaxHoursPartiallyBooked.Type
	}
	if name == SettingMaxHoursPartiallyBookedEnabled.Name {
		return SettingMaxHoursPartiallyBookedEnabled.Type
	}
	if name == SettingMinBookingDurationHours.Name {
		return SettingMinBookingDurationHours.Type
	}
	if name == SettingTargetUtilizationHoursPerWeek.Name {
		return SettingTargetUtilizationHoursPerWeek.Type
	}
	if name == SettingBookingRetentionDays.Name {
		return SettingBookingRetentionDays.Type
	}
	if name == SettingBookingRetentionEnabled.Name {
		return SettingBookingRetentionEnabled.Type
	}
	if name == SettingAllowRecurringBookings.Name {
		return SettingAllowRecurringBookings.Type
	}
	if name == SettingNewUserDefaultMailNotification.Name {
		return SettingNewUserDefaultMailNotification.Type
	}
	if name == SettingEnforceTOTP.Name {
		return SettingEnforceTOTP.Type
	}
	if name == SettingHideReports.Name {
		return SettingHideReports.Type
	}
	if name == SettingHideStats.Name {
		return SettingHideStats.Type
	}
	if name == SettingHideDisallowedLocations.Name {
		return SettingHideDisallowedLocations.Type
	}
	if name == SettingSubjectDefault.Name {
		return SettingSubjectDefault.Type
	}
	if name == SettingKioskSecret.Name {
		return SettingKioskSecret.Type
	}
	if name == SettingKioskModeEnabled.Name {
		return SettingKioskModeEnabled.Type
	}
	if name == SettingPublicBookingEnabled.Name {
		return SettingPublicBookingEnabled.Type
	}
	if name == SettingPublicBookingShowMap.Name {
		return SettingPublicBookingShowMap.Type
	}
	if name == SettingPublicBookingShowAvailability.Name {
		return SettingPublicBookingShowAvailability.Type
	}
	if name == SettingPublicBookingMinDurationHours.Name {
		return SettingPublicBookingMinDurationHours.Type
	}
	if name == SettingPublicBookingMaxDurationHours.Name {
		return SettingPublicBookingMaxDurationHours.Type
	}
	if name == SettingDefaultBookingView.Name {
		return SettingDefaultBookingView.Type
	}
	if name == SettingDefaultLocationID.Name {
		return SettingDefaultLocationID.Type
	}
	return 0
}

func (router *SettingsRouter) isValidSettingType(name string, value string) bool {
	settingType := router.getSettingType(name)
	if settingType == 0 {
		return false
	}
	if settingType == SettingTypeString && len(value) <= 256 {
		return true
	}
	if settingType == SettingTypeBool && (value == "1" || value == "0") {
		return true
	}
	if settingType == SettingTypeInt {
		if _, err := strconv.Atoi(value); err == nil {
			return true
		}
	}
	return false
}

func (router *SettingsRouter) isValidSettingValue(name string, value string) bool {
	if value == "" {
		return true
	}
	if name == SettingKioskSecret.Name {
		return len(value) == 32
	}
	if name == SettingCustomLogoUrl.Name {
		if !ValidateURL(value) {
			return false
		}
		return true
	}
	if name == SettingMaxBookingsPerUser.Name {
		if !ValidateNumber(value, 1, 9999) {
			return false
		}
		return true
	}
	if name == SettingMaxConcurrentBookingsPerUser.Name || name == SettingMaxDaysInAdvance.Name || name == SettingMaxHoursBeforeDelete.Name ||
		name == SettingMaxHoursPartiallyBooked.Name || name == SettingMaxBookingDurationHours.Name || name == SettingMinBookingDurationHours.Name {
		if !ValidateNumber(value, 0, 9999) {
			return false
		}
		return true
	}
	if name == SettingBookingRetentionDays.Name {
		if !ValidateNumber(value, 30, 999) {
			return false
		}
		return true
	}
	if name == SettingPublicBookingMinDurationHours.Name || name == SettingPublicBookingMaxDurationHours.Name {
		if !ValidateNumber(value, 0, 24) {
			return false
		}
		return true
	}
	if name == SettingTargetUtilizationHoursPerWeek.Name {
		if !ValidateNumber(value, 0, 168) {
			return false
		}
		return true
	}
	if name == SettingDefaultTimezone.Name && !IsValidTimeZone(value) {
		return false
	}
	if name == SettingDefaultDateFormat.Name && !IsValidDateFormat(value) {
		return false
	}
	if name == SettingSubjectDefault.Name {
		intVal, _ := strconv.Atoi(value)
		if intVal != SettingSubjectDefaultDisabled &&
			intVal != SettingSubjectDefaultOptional &&
			intVal != SettingSubjectDefaultRequired {
			return false
		}
	}
	if name == SettingDefaultBookingView.Name &&
		value != SettingDefaultBookingViewMap &&
		value != SettingDefaultBookingViewList {
		return false
	}
	if name == SettingEnforceTOTP.Name {
		intVal, _ := strconv.Atoi(value)
		if intVal != SettingEnforceTOTPDisabled &&
			intVal != SettingEnforceTOTPAllUsers &&
			intVal != SettingEnforceTOTPAdminsOnly {
			return false
		}
	}
	return true
}

func (router *SettingsRouter) getAdminWelcomeScreens(user *User, settings []*OrgSetting) *GetSettingsResponse {
	res := []SettingsRouterWelcomeScreen{}
	for _, plg := range GetPlugins() {
		ws := plg.GetAdminWelcomeScreen()
		if ws != nil && router.canSeeAdminWelcomeScreen(user, ws) {
			skip := false
			for _, setting := range settings {
				if setting.Name == ws.SkipOnSettingTrue && setting.Value == "1" {
					skip = true
					break
				}
			}
			if !skip {
				resItem := SettingsRouterWelcomeScreen{
					Source:  ws.Source,
					TagName: ws.TagName,
				}
				res = append(res, resItem)
			}
		}
	}
	jsonBytes, err := json.Marshal(res)
	if err != nil {
		log.Println("Error marshalling welcome screens:", err)
		return nil
	}
	return &GetSettingsResponse{
		Name:  SysSettingAdminWelcomeScreens,
		Value: string(jsonBytes),
	}
}

// getAdminMenuItems returns the plugin menu items the given user may see.
// Items are filtered here rather than in the frontend so that a plugin's
// screens are not advertised to someone the plugin would refuse anyway.
func (router *SettingsRouter) getAdminMenuItems(user *User) *GetSettingsResponse {
	res := []SettingsRouterAdminMenuItem{}
	for _, plg := range GetPlugins() {
		for _, item := range plg.GetAdminUIMenuItems() {
			if !router.canSeeAdminMenuItem(user, item) {
				continue
			}
			anyPerms := make([]string, 0, len(item.RequiredPermissionsAny))
			for _, p := range item.RequiredPermissionsAny {
				anyPerms = append(anyPerms, string(p))
			}
			resItem := SettingsRouterAdminMenuItem{
				ID:                     item.ID,
				Title:                  item.Title,
				Source:                 item.Source,
				Visibility:             item.Visibility,
				Icon:                   item.Icon,
				TagName:                item.TagName,
				RequiredPermission:     string(item.RequiredPermission),
				RequiredLevel:          int(item.RequiredLevel),
				RequiredPermissionsAny: anyPerms,
			}
			res = append(res, resItem)
		}
	}
	jsonBytes, err := json.Marshal(res)
	if err != nil {
		log.Println("Error marshalling admin menu items:", err)
		return nil
	}
	return &GetSettingsResponse{
		Name:  SysSettingAdminMenuItems,
		Value: string(jsonBytes),
	}
}

// getBookingUIIntegrations returns the booking UI integrations the given
// user may see. Items are filtered here rather than in the frontend so that
// a plugin's panel is not advertised to someone the plugin would refuse
// anyway.
func (router *SettingsRouter) getBookingUIIntegrations(user *User) *GetSettingsResponse {
	res := []SettingsRouterBookingUIIntegration{}
	for _, plg := range GetPlugins() {
		for _, item := range plg.GetBookingUIIntegrations(user.OrganizationID) {
			if !router.canSeeBookingUIIntegration(user, item) {
				continue
			}
			anyPerms := make([]string, 0, len(item.RequiredPermissionsAny))
			for _, p := range item.RequiredPermissionsAny {
				anyPerms = append(anyPerms, string(p))
			}
			width := item.Width
			if width <= 0 {
				width = BookingUIIntegrationDefaultWidth
			} else if width < BookingUIIntegrationMinWidth {
				width = BookingUIIntegrationMinWidth
			} else if width > BookingUIIntegrationMaxWidth {
				width = BookingUIIntegrationMaxWidth
			}
			resItem := SettingsRouterBookingUIIntegration{
				ID:                     item.ID,
				Title:                  item.Title,
				Source:                 item.Source,
				Icon:                   item.Icon,
				TagName:                item.TagName,
				Width:                  width,
				RequiredPermission:     string(item.RequiredPermission),
				RequiredLevel:          int(item.RequiredLevel),
				RequiredPermissionsAny: anyPerms,
				Titles:                 item.Titles,
			}
			res = append(res, resItem)
		}
	}
	jsonBytes, err := json.Marshal(res)
	if err != nil {
		log.Println("Error marshalling booking UI integrations:", err)
		return nil
	}
	return &GetSettingsResponse{
		Name:  SysSettingBookingUIIntegrations,
		Value: string(jsonBytes),
	}
}

// canSeeBookingUIIntegration applies the permission a plugin declares for a
// booking UI integration. Unlike admin menu items, no RequiredPermission at
// all means visible to every authenticated user - the booking UI has no
// coarse "admin"/"spaceadmin" gate to fall back to.
func (router *SettingsRouter) canSeeBookingUIIntegration(user *User, item BookingUIIntegration) bool {
	if len(item.RequiredPermissionsAny) > 0 {
		level := item.RequiredLevel
		if level <= PermissionLevelNone {
			level = PermissionLevelAdmin
		}
		for _, p := range item.RequiredPermissionsAny {
			if HasPermission(user, user.OrganizationID, p, level) {
				return true
			}
		}
		return false
	}
	if item.RequiredPermission != "" {
		level := item.RequiredLevel
		if level <= PermissionLevelNone {
			level = PermissionLevelAdmin
		}
		return HasPermission(user, user.OrganizationID, item.RequiredPermission, level)
	}
	return true
}

// canSeeAdminMenuItem applies the permission a plugin declares for a menu
// item. A plugin built against the older contract declares none, so its items
// fall back to the coarse visibility they used before permissions existed.
func (router *SettingsRouter) canSeeAdminMenuItem(user *User, item AdminUIMenuItem) bool {
	if len(item.RequiredPermissionsAny) > 0 {
		level := item.RequiredLevel
		if level <= PermissionLevelNone {
			level = PermissionLevelAdmin
		}
		for _, p := range item.RequiredPermissionsAny {
			if HasPermission(user, user.OrganizationID, p, level) {
				return true
			}
		}
		return false
	}
	if item.RequiredPermission != "" {
		level := item.RequiredLevel
		if level <= PermissionLevelNone {
			level = PermissionLevelAdmin
		}
		return HasPermission(user, user.OrganizationID, item.RequiredPermission, level)
	}
	if item.Visibility == "admin" {
		return HasPermission(user, user.OrganizationID, PermissionOrgSettings, PermissionLevelAdmin)
	}
	return HasAnyPermission(user, user.OrganizationID)
}

// canSeeAdminWelcomeScreen applies the permission a plugin declares for its
// welcome screen. A plugin built against the older contract declares none, so
// its screen falls back to requiring org_settings at admin level, which is
// also the caller's own gate before getAdminWelcomeScreens is ever invoked.
func (router *SettingsRouter) canSeeAdminWelcomeScreen(user *User, screen *AdminWelcomeScreen) bool {
	if screen.RequiredPermission != "" {
		level := screen.RequiredLevel
		if level <= PermissionLevelNone {
			level = PermissionLevelAdmin
		}
		return HasPermission(user, user.OrganizationID, screen.RequiredPermission, level)
	}
	return HasPermission(user, user.OrganizationID, PermissionOrgSettings, PermissionLevelAdmin)
}

func (router *SettingsRouter) getSysSettingOrgSignupDelete() *GetSettingsResponse {
	boolVal := "0"
	if GetConfig().AllowOrgDelete {
		boolVal = "1"
	}
	return &GetSettingsResponse{
		Name:  SysSettingOrgSignupDelete,
		Value: boolVal,
	}
}

func (router *SettingsRouter) getSysSettingVersion() *GetSettingsResponse {
	return &GetSettingsResponse{
		Name:  SysSettingVersion,
		Value: GetProductVersion(),
	}
}

func (router *SettingsRouter) getSysSettingDisablePasswordLogin() *GetSettingsResponse {
	boolVal := "0"
	if GetConfig().DisablePasswordLogin {
		boolVal = "1"
	}
	return &GetSettingsResponse{
		Name:  SysSettingDisablePasswordLogin,
		Value: boolVal,
	}
}

func (router *SettingsRouter) getSysSettingOrgPrimaryDomain(org *Organization) *GetSettingsResponse {
	primaryDomain, _ := GetOrganizationRepository().GetPrimaryDomain(org)

	primaryDomainValue := ""
	if primaryDomain != nil {
		primaryDomainValue = primaryDomain.DomainName
	}

	return &GetSettingsResponse{
		Name:  SysSettingOrgPrimaryDomain,
		Value: primaryDomainValue,
	}
}

func (router *SettingsRouter) getSysSettingInstallID() *GetSettingsResponse {
	installID, _ := GetSettingsRepository().GetGlobalString(SettingInstallID.Name)
	if GetConfig().DisableInstallIDExposure {
		installID = ""
	}
	return &GetSettingsResponse{
		Name:  SysSettingInstallID,
		Value: installID,
	}
}

func (router *SettingsRouter) getSysSettingOrgLanguage(org *Organization) *GetSettingsResponse {
	language := ""
	if org != nil {
		language = org.Language
	}
	return &GetSettingsResponse{
		Name:  SysSettingOrgLanguage,
		Value: language,
	}
}

// getSysSettingMailLanguages returns the comma-separated list of supported
// e-mail template languages so the UI can build language pickers without
// hardcoding them.
func (router *SettingsRouter) getSysSettingMailLanguages() *GetSettingsResponse {
	return &GetSettingsResponse{
		Name:  SysSettingMailLanguages,
		Value: strings.Join(SupportedMailLanguages, ","),
	}
}
