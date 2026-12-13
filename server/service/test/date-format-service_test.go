package test

import (
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

var dateFormatTestEnter = time.Date(2026, 3, 7, 14, 5, 0, 0, time.UTC)
var dateFormatTestLeave = time.Date(2026, 3, 7, 17, 30, 0, 0, time.UTC)

func TestDateFormatServiceUsesUserPreferences(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	GetSettingsRepository().Set(org.ID, SettingDefaultDateFormat.Name, "d.m.Y")
	GetSettingsRepository().Set(org.ID, SettingDefault24HourTime.Name, "1")
	GetUserPreferencesRepository().Set(user.ID, PreferenceDateFormat.Name, "m/d/Y")
	GetUserPreferencesRepository().Set(user.ID, Preference24HourTime.Name, "0")

	res := GetDateFormatService().FormatPeriod(user.ID, org.ID, dateFormatTestEnter, dateFormatTestLeave)
	CheckTestString(t, "03/07/2026 2:05 PM - 03/07/2026 5:30 PM", res)
}

func TestDateFormatServiceFallsBackToOrgDefaults(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	GetSettingsRepository().Set(org.ID, SettingDefaultDateFormat.Name, "d.m.Y")
	GetSettingsRepository().Set(org.ID, SettingDefault24HourTime.Name, "0")
	GetUserPreferencesRepository().DeleteAll(user.ID)

	res := GetDateFormatService().FormatPeriod(user.ID, org.ID, dateFormatTestEnter, dateFormatTestLeave)
	CheckTestString(t, "07.03.2026 2:05 PM - 07.03.2026 5:30 PM", res)
}

func TestDateFormatServiceInvalidUserDateFormatFallsBackToOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	GetSettingsRepository().Set(org.ID, SettingDefaultDateFormat.Name, "d/m/Y")
	GetUserPreferencesRepository().Set(user.ID, PreferenceDateFormat.Name, "invalid")
	GetUserPreferencesRepository().Set(user.ID, Preference24HourTime.Name, "1")

	dateFormat, use24HourTime := GetDateFormatService().GetFormat(user.ID, org.ID)
	CheckTestString(t, "d/m/Y", dateFormat)
	CheckTestBool(t, true, use24HourTime)
}

func TestDateFormatServiceNoUserUsesOrgDefaults(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingDefaultDateFormat.Name, "m/d/Y")
	GetSettingsRepository().Set(org.ID, SettingDefault24HourTime.Name, "0")

	res := GetDateFormatService().FormatPeriod("", org.ID, dateFormatTestEnter, dateFormatTestLeave)
	CheckTestString(t, "03/07/2026 2:05 PM - 03/07/2026 5:30 PM", res)
}

func TestDateFormatServiceBuiltInDefaults(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Delete(org.ID, SettingDefaultDateFormat.Name)
	GetSettingsRepository().Delete(org.ID, SettingDefault24HourTime.Name)

	res := GetDateFormatService().FormatPeriod("", org.ID, dateFormatTestEnter, dateFormatTestLeave)
	CheckTestString(t, "2026-03-07 14:05 - 2026-03-07 17:30", res)

	res = GetDateFormatService().FormatPeriod("", "", dateFormatTestEnter, dateFormatTestLeave)
	CheckTestString(t, "2026-03-07 14:05 - 2026-03-07 17:30", res)
}
