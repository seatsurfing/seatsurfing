package router

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/gorilla/mux"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

type UserPreferencesRouter struct {
}

type ListCaldavCalendarsRequest struct {
	URL      string `json:"url" validate:"required,url,max=256"`
	Username string `json:"username" validate:"required,max=256"`
	Password string `json:"password" validate:"required,max=256"`
}

type ListCaldavCalendarsResponse struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

func (router *UserPreferencesRouter) SetupRoutes(s *mux.Router) {
	s.HandleFunc("/caldav/listCalendars", router.caldavListCalendars).Methods("POST")
	s.HandleFunc("/{name}", router.getPreference).Methods("GET")
	s.HandleFunc("/{name}", router.setPreference).Methods("PUT")
	s.HandleFunc("/", router.getAll).Methods("GET")
	s.HandleFunc("/", router.setAll).Methods("PUT")
}

func (router *UserPreferencesRouter) caldavListCalendars(w http.ResponseWriter, r *http.Request) {
	var m ListCaldavCalendarsRequest
	if UnmarshalValidateBody(r, &m) != nil {
		SendBadRequest(w)
		return
	}
	if !ValidateURL(m.URL) {
		SendBadRequest(w)
		return
	}
	caldavClient := &CalDAVClient{}
	if err := caldavClient.Connect(m.URL, m.Username, m.Password); err != nil {
		SendNotFound(w)
		return
	}
	calendars, err := caldavClient.ListCalendars()
	if err != nil {
		SendNotFound(w)
		return
	}
	res := make([]*ListCaldavCalendarsResponse, 0)
	for _, calendar := range calendars {
		res = append(res, &ListCaldavCalendarsResponse{Path: calendar.Path, Name: calendar.Name})
	}
	SendJSON(w, res)
}

func (router *UserPreferencesRouter) getPreference(w http.ResponseWriter, r *http.Request) {
	user := GetRequestUser(r)
	vars := mux.Vars(r)
	if !router.isValidPreferenceName(vars["name"]) || router.isWriteOnly(vars["name"]) {
		SendNotFound(w)
		return
	}
	value, err := GetUserPreferencesRepository().Get(user.ID, vars["name"])
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	SendJSON(w, value)
}

func (router *UserPreferencesRouter) setPreference(w http.ResponseWriter, r *http.Request) {
	user := GetRequestUser(r)
	var value SetSettingsRequest
	if UnmarshalValidateBody(r, &value) != nil {
		SendBadRequest(w)
		return
	}
	vars := mux.Vars(r)
	if !router.isValidPreferenceName(vars["name"]) {
		SendNotFound(w)
		return
	}
	if !router.isValidPreferenceType(vars["name"], value.Value) {
		SendBadRequest(w)
		return
	}
	if !router.isValidPreferenceValue(vars["name"], value.Value, user) {
		SendBadRequest(w)
		return
	}
	err := router.doSetOne(user.ID, vars["name"], value.Value)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	SendUpdated(w)
}

func (router *UserPreferencesRouter) getAll(w http.ResponseWriter, r *http.Request) {
	user := GetRequestUser(r)
	list, err := GetUserPreferencesRepository().GetAll(user.ID)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	res := []*GetSettingsResponse{}
	for _, e := range list {
		if router.isWriteOnly(e.Name) {
			continue
		}
		res = append(res, router.copyToRestModel(e))
	}
	SendJSON(w, res)
}

func (router *UserPreferencesRouter) setAll(w http.ResponseWriter, r *http.Request) {
	user := GetRequestUser(r)
	var list []GetSettingsResponse
	if err := UnmarshalBody(r, &list); err != nil {
		log.Println(err)
		SendBadRequest(w)
		return
	}
	slices.SortStableFunc(list, func(a, b GetSettingsResponse) int {
		if a.Name == b.Name {
			return 0
		}
		if a.Name == PreferenceCalDAVURL.Name {
			return -1
		}
		if b.Name == PreferenceCalDAVURL.Name {
			return 1
		}
		return 0
	})
	for _, e := range list {
		if !router.isValidPreferenceName(e.Name) {
			SendNotFound(w)
			return
		}
		if !router.isValidPreferenceType(e.Name, e.Value) {
			SendBadRequest(w)
			return
		}
		if !router.isValidPreferenceValue(e.Name, e.Value, user) {
			SendBadRequest(w)
			return
		}
		err := router.doSetOne(user.ID, e.Name, e.Value)
		if err != nil {
			log.Println(err)
			SendInternalServerError(w)
			return
		}
	}
	SendUpdated(w)
}

func (router *UserPreferencesRouter) doSetOne(userID, name, value string) error {
	if name == PreferenceCalDAVURL.Name {
		current, err := GetUserPreferencesRepository().Get(userID, name)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if current != value {
			if err := GetUserPreferencesRepository().Set(userID, PreferenceCalDAVPass.Name, ""); err != nil {
				return err
			}
		}
	}
	if router.getPreferenceType(name) == SettingTypeEncryptedString {
		var err error
		value, err = EncryptString(value)
		if err != nil {
			return err
		}
	}
	err := GetUserPreferencesRepository().Set(userID, name, value)
	return err
}

func (router *UserPreferencesRouter) isValidPreferenceName(name string) bool {
	if len(name) > 50 {
		return false
	}
	if name == PreferenceEnterTime.Name ||
		name == PreferenceWorkdayStart.Name ||
		name == PreferenceWorkdayEnd.Name ||
		name == PreferenceWorkdays.Name ||
		name == PreferenceBookedColor.Name ||
		name == PreferenceBuddyBookedColor.Name ||
		name == PreferenceDisallowedColor.Name ||
		name == PreferenceSelfBookedColor.Name ||
		name == PreferencePartiallyBookedColor.Name ||
		name == PreferenceNotBookedColor.Name ||
		name == PreferenceLocation.Name ||
		name == PreferenceCalDAVURL.Name ||
		name == PreferenceCalDAVUser.Name ||
		name == PreferenceCalDAVPass.Name ||
		name == PreferenceCalDAVPath.Name ||
		name == PreferenceMailNotifications.Name ||
		name == PreferenceMailReminder.Name ||
		name == PreferenceMailLanguage.Name ||
		name == PreferenceUILanguage.Name ||
		name == PreferenceApprovalNotifications.Name ||
		name == Preference24HourTime.Name ||
		name == PreferenceDateFormat.Name ||
		name == PreferenceWeekStartDay.Name {
		return true
	}
	return false
}

func (router *UserPreferencesRouter) getPreferenceType(name string) SettingType {
	if name == PreferenceEnterTime.Name {
		return PreferenceEnterTime.Type
	}
	if name == PreferenceWorkdayStart.Name {
		return PreferenceWorkdayStart.Type
	}
	if name == PreferenceWorkdayEnd.Name {
		return PreferenceWorkdayEnd.Type
	}
	if name == PreferenceBookedColor.Name {
		return PreferenceBookedColor.Type
	}
	if name == PreferenceBuddyBookedColor.Name {
		return PreferenceBuddyBookedColor.Type
	}
	if name == PreferenceDisallowedColor.Name {
		return PreferenceDisallowedColor.Type
	}
	if name == PreferenceSelfBookedColor.Name {
		return PreferenceSelfBookedColor.Type
	}
	if name == PreferencePartiallyBookedColor.Name {
		return PreferencePartiallyBookedColor.Type
	}
	if name == PreferenceNotBookedColor.Name {
		return PreferenceNotBookedColor.Type
	}
	if name == PreferenceWorkdays.Name {
		return PreferenceWorkdays.Type
	}
	if name == PreferenceLocation.Name {
		return PreferenceLocation.Type
	}
	if name == PreferenceCalDAVURL.Name {
		return PreferenceCalDAVURL.Type
	}
	if name == PreferenceCalDAVUser.Name {
		return PreferenceCalDAVUser.Type
	}
	if name == PreferenceCalDAVPass.Name {
		return PreferenceCalDAVPass.Type
	}
	if name == PreferenceCalDAVPath.Name {
		return PreferenceCalDAVPath.Type
	}
	if name == PreferenceMailNotifications.Name {
		return PreferenceMailNotifications.Type
	}
	if name == PreferenceMailReminder.Name {
		return PreferenceMailReminder.Type
	}
	if name == PreferenceMailLanguage.Name {
		return PreferenceMailLanguage.Type
	}
	if name == PreferenceUILanguage.Name {
		return PreferenceUILanguage.Type
	}
	if name == PreferenceApprovalNotifications.Name {
		return PreferenceApprovalNotifications.Type
	}
	if name == Preference24HourTime.Name {
		return Preference24HourTime.Type
	}
	if name == PreferenceDateFormat.Name {
		return PreferenceDateFormat.Type
	}
	if name == PreferenceWeekStartDay.Name {
		return PreferenceWeekStartDay.Type
	}
	return 0
}

func (router *UserPreferencesRouter) isValidPreferenceType(name string, value string) bool {
	settingType := router.getPreferenceType(name)
	if settingType == 0 {
		return false
	}
	if settingType == SettingTypeString || settingType == SettingTypeEncryptedString {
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
	if settingType == SettingTypeIntArray {
		tokens := strings.Split(value, ",")
		ok := true
		for _, token := range tokens {
			if _, err := strconv.Atoi(token); err != nil {
				ok = false
			}
		}
		return ok
	}

	return false
}

func (router *UserPreferencesRouter) isValidPreferenceValue(name string, value string, user *User) bool {
	if name == PreferenceEnterTime.Name {
		i, _ := strconv.Atoi(value)
		if !(i == PreferenceEnterTimeNow || i == PreferenceEnterTimeNextDay || i == PreferenceEnterTimeNextWorkday) {
			return false
		}
	}
	if name == PreferenceWorkdayStart.Name || name == PreferenceWorkdayEnd.Name {
		if !ValidateTimeString(value) {
			return false
		}
	}
	if name == PreferenceWorkdays.Name {
		return IsValidWeekdaysList(value)
	}
	if name == PreferenceDateFormat.Name {
		return IsValidDateFormat(value)
	}
	if name == PreferenceMailLanguage.Name {
		if value == "" {
			return true
		}
		return GetConfig().IsValidLanguageCode(value)
	}
	if name == PreferenceUILanguage.Name {
		// The UI syncs its full locale (e.g. "en-GB", "fr-CA"); accept
		// anything that maps to a supported mail language.
		if value == "" {
			return true
		}
		return MapToMailLanguage(value) != ""
	}
	if name == PreferenceWeekStartDay.Name {
		i, _ := strconv.Atoi(value)
		if i != 0 && i != 1 && i != 6 {
			return false
		}
	}
	if name == PreferenceBookedColor.Name ||
		name == PreferenceNotBookedColor.Name ||
		name == PreferenceSelfBookedColor.Name ||
		name == PreferencePartiallyBookedColor.Name ||
		name == PreferenceBuddyBookedColor.Name ||
		name == PreferenceDisallowedColor.Name {
		return ValidateColorHex(value)
	}
	if name == PreferenceCalDAVURL.Name {
		return value == "" || ValidateURL(value)
	}
	if name == PreferenceLocation.Name {
		if value == "" {
			return true
		}
		if !ValidateGUID(value) {
			return false
		}
		location, err := GetLocationRepository().GetOne(value)
		if err != nil || location == nil {
			return false
		}
		return location.OrganizationID == user.OrganizationID
	}

	return len(value) <= 512
}

// Encrypted preferences are secrets: clients may set them, but never read them back.
func (router *UserPreferencesRouter) isWriteOnly(name string) bool {
	return router.getPreferenceType(name) == SettingTypeEncryptedString
}

func (router *UserPreferencesRouter) copyToRestModel(e *UserPreference) *GetSettingsResponse {
	return &GetSettingsResponse{
		Name:  e.Name,
		Value: e.Value,
	}
}
