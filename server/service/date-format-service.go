package service

import (
	"sync"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

// DateFormatService resolves how dates and times are presented to a user
// outside of the UI, e.g. in e-mails.
type DateFormatService struct {
}

var dateFormatService *DateFormatService
var dateFormatServiceOnce sync.Once

func GetDateFormatService() *DateFormatService {
	dateFormatServiceOnce.Do(func() {
		dateFormatService = &DateFormatService{}
	})
	return dateFormatService
}

// GetFormat returns the date format and clock style for the given user. Each
// value is taken from the user's preferences if set and valid, otherwise from
// the organization's defaults, otherwise from the built-in defaults ("Y-m-d",
// 24-hour clock). userID may be empty for recipients without an account (e.g.
// public bookers); organizationID may be empty if unknown.
func (s *DateFormatService) GetFormat(userID, organizationID string) (dateFormat string, use24HourTime bool) {
	dateFormat = ""
	if userID != "" {
		if v, err := GetUserPreferencesRepository().Get(userID, PreferenceDateFormat.Name); err == nil && IsValidDateFormat(v) {
			dateFormat = v
		}
	}
	if dateFormat == "" && organizationID != "" {
		if v, err := GetSettingsRepository().Get(organizationID, SettingDefaultDateFormat.Name); err == nil && IsValidDateFormat(v) {
			dateFormat = v
		}
	}
	if dateFormat == "" {
		dateFormat = DefaultDateFormat
	}

	use24HourTime = true
	resolved := false
	if userID != "" {
		if v, err := GetUserPreferencesRepository().GetBool(userID, Preference24HourTime.Name); err == nil {
			use24HourTime = v
			resolved = true
		}
	}
	if !resolved && organizationID != "" {
		if v, err := GetSettingsRepository().GetBool(organizationID, SettingDefault24HourTime.Name); err == nil {
			use24HourTime = v
		}
	}
	return dateFormat, use24HourTime
}

// FormatPeriod formats a time span (e.g. a booking's enter and leave time) in
// the given user's format, see GetFormat.
func (s *DateFormatService) FormatPeriod(userID, organizationID string, enter, leave time.Time) string {
	dateFormat, use24HourTime := s.GetFormat(userID, organizationID)
	return FormatDateTime(enter, dateFormat, use24HourTime) + " - " + FormatDateTime(leave, dateFormat, use24HourTime)
}
