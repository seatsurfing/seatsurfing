package repository

import (
	"strconv"
	"sync"

	. "github.com/seatsurfing/seatsurfing/server/api"
)

type SettingsStore struct {
}

type OrgSetting struct {
	OrganizationID string
	Name           string
	Value          string
}

var settingsRepository *SettingsStore
var settingsRepositoryOnce sync.Once

func GetSettingsRepository() *SettingsStore {
	settingsRepositoryOnce.Do(func() {
		settingsRepository = &SettingsStore{}
		_, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS settings (" +
			"organization_id uuid NOT NULL, " +
			"name VARCHAR NOT NULL, " +
			"value VARCHAR NOT NULL DEFAULT '', " +
			"PRIMARY KEY (organization_id, name))")
		if err != nil {
			panic(err)
		}
	})
	return settingsRepository
}

func (r *SettingsStore) RunSchemaUpgrade(curVersion, targetVersion int) {
	// upgrade old settings
	rows, err := GetDatabase().DB().Query("SELECT organization_id FROM settings " +
		"WHERE name = 'subscription_max_users' AND NULLIF(value, '')::int > " + strconv.Itoa(DefaultUserLimit))
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		rows.Scan(&id)
		if err := r.Set(id, SettingFeatureNoUserLimit.Name, "1"); err != nil {
			panic(err)
		}
		if err := r.Set(id, SettingFeatureCustomDomains.Name, "1"); err != nil {
			panic(err)
		}
		if err := r.Delete(id, "subscription_max_users"); err != nil {
			panic(err)
		}
	}
	if curVersion < 60 {
		if _, err := GetDatabase().DB().Exec("DELETE FROM settings WHERE name IN ('confluence_server_shared_secret', 'confluence_anonymous')"); err != nil {
			panic(err)
		}
	}
}

func (r *SettingsStore) Set(organizationID string, name string, value string) error {
	if _, err := GetDatabase().DB().Exec("INSERT INTO settings (organization_id, name, value) "+
		"VALUES ($1, $2, $3) "+
		"ON CONFLICT (organization_id, name) DO UPDATE SET value = $3",
		organizationID, name, value); err != nil {
		return err
	}
	GetCache().Set(organizationID+"_"+name, []byte(value), 60*5) // cache for 5 minutes
	return nil
}

func (r *SettingsStore) Delete(organizationID string, name string) error {
	if _, err := GetDatabase().DB().Exec("DELETE FROM settings WHERE organization_id = $1 AND name = $2",
		organizationID, name); err != nil {
		return err
	}
	GetCache().Delete(organizationID + "_" + name) // remove from cache
	return nil
}

func (r *SettingsStore) DeleteIfValue(organizationID, name, value string) error {
	if _, err := GetDatabase().DB().Exec("DELETE FROM settings WHERE organization_id = $1 AND name = $2 AND value = $3",
		organizationID, name, value); err != nil {
		return err
	}
	GetCache().Delete(organizationID + "_" + name)
	return nil
}

func (r *SettingsStore) Get(organizationID string, name string) (string, error) {
	// Check cache first
	cachRes, err := GetCache().Get(organizationID + "_" + name)
	if err == nil {
		// cache hit
		return string(cachRes), nil
	}
	// cache miss, query the database
	var res string
	err = GetDatabase().DB().QueryRow("SELECT value FROM settings "+
		"WHERE organization_id = $1 AND name = $2",
		organizationID, name).Scan(&res)
	if err != nil {
		return "", err
	}
	GetCache().Set(organizationID+"_"+name, []byte(res), 60*5) // cache for 5 minutes
	return res, nil
}

func (r *SettingsStore) GetOrganizationIDsByValue(name, value string) ([]string, error) {
	var res []string
	rows, err := GetDatabase().DB().Query("SELECT organization_id FROM settings "+
		"WHERE name = $1 AND value = $2",
		name, value)
	if err != nil {
		return []string{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		err = rows.Scan(&id)
		if err != nil {
			return []string{}, err
		}
		res = append(res, id)
	}
	return res, nil
}

func (r *SettingsStore) SetGlobal(name string, value string) error {
	return r.Set(r.GetNullUUID(), name, value)
}

func (r *SettingsStore) GetInt(organizationID string, name string) (int, error) {
	res, err := r.Get(organizationID, name)
	if err != nil {
		return 0, err
	}
	i, err := strconv.Atoi(res)
	return i, err
}

func (r *SettingsStore) GetBool(organizationID string, name string) (bool, error) {
	res, err := r.Get(organizationID, name)
	if err != nil {
		return false, err
	}
	b := (res == "1")
	return b, err
}

func (r *SettingsStore) GetGlobalString(name string) (string, error) {
	res, err := r.Get(r.GetNullUUID(), name)
	if err != nil {
		return "", err
	}
	return res, nil
}

func (r *SettingsStore) GetGlobalStringLocalized(prefix SettingName, language string) (string, error) {
	return r.GetGlobalString(prefix.Name + language)
}

func (r *SettingsStore) GetGlobalInt(name string) (int, error) {
	res, err := r.Get(r.GetNullUUID(), name)
	if err != nil {
		return 0, err
	}
	i, err := strconv.Atoi(res)
	return i, err
}

func (r *SettingsStore) GetGlobalBool(name string) (bool, error) {
	res, err := r.Get(r.GetNullUUID(), name)
	if err != nil {
		return false, err
	}
	b := (res == "1")
	return b, err
}

func (r *SettingsStore) GetAll(organizationID string) ([]*OrgSetting, error) {
	var result []*OrgSetting
	rows, err := GetDatabase().DB().Query("SELECT organization_id, name, value FROM settings "+
		"WHERE organization_id = $1 "+
		"ORDER BY name", organizationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &OrgSetting{}
		err = rows.Scan(&e.OrganizationID, &e.Name, &e.Value)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
		GetCache().Set(organizationID+"_"+e.Name, []byte(e.Value), 60*5) // cache for 5 minutes
	}
	return result, nil
}

func (r *SettingsStore) GetOrgIDsByValue(name string, value string) ([]string, error) {
	var result []string
	rows, err := GetDatabase().DB().Query("SELECT organization_id FROM settings "+
		"WHERE name = $1 AND value = $2 "+
		"ORDER BY organization_id", name, value)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var orgID string
		err = rows.Scan(&orgID)
		if err != nil {
			return nil, err
		}
		result = append(result, orgID)
	}
	return result, nil
}

func (r *SettingsStore) InitDefaultSettingsForOrg(organizationID string) error {
	_, err := GetDatabase().DB().Exec("INSERT INTO settings (organization_id, name, value) "+
		"VALUES "+
		"($1, '"+SettingFeatureNoUserLimit.Name+"', '0'), "+
		"($1, '"+SettingFeatureCustomDomains.Name+"', '0'), "+
		"($1, '"+SettingFeatureGroups.Name+"', '0'), "+
		"($1, '"+SettingFeatureSpaceImages.Name+"', '0'), "+
		"($1, '"+SettingFeatureKioskMode.Name+"', '0'), "+
		"($1, '"+SettingKioskModeEnabled.Name+"', '0'), "+
		"($1, '"+SettingFeaturePublicBooking.Name+"', '0'), "+
		"($1, '"+SettingAllowAnyUser.Name+"', '1'), "+
		"($1, '"+SettingDailyBasisBooking.Name+"', '0'), "+
		"($1, '"+SettingNoAdminRestrictions.Name+"', '0'), "+
		"($1, '"+SettingCustomLogoUrl.Name+"', ''), "+
		"($1, '"+SettingShowNames.Name+"', '0'), "+
		"($1, '"+SettingAllowBookingsNonExistingUsers.Name+"', '0'), "+
		"($1, '"+SettingDisableBuddies.Name+"', '0'), "+
		"($1, '"+SettingMaxBookingsPerUser.Name+"', '10'), "+
		"($1, '"+SettingMaxConcurrentBookingsPerUser.Name+"', '0'), "+
		"($1, '"+SettingEnableMaxHourBeforeDelete.Name+"', '0'), "+
		"($1, '"+SettingMaxHoursBeforeDelete.Name+"', '0'), "+
		"($1, '"+SettingMaxHoursPartiallyBookedEnabled.Name+"', '0'), "+
		"($1, '"+SettingMaxHoursPartiallyBooked.Name+"', '8'), "+
		"($1, '"+SettingMinBookingDurationHours.Name+"', '0'), "+
		"($1, '"+SettingTargetUtilizationHoursPerWeek.Name+"', '40'), "+
		"($1, '"+SettingMaxDaysInAdvance.Name+"', '14'), "+
		"($1, '"+SettingMaxBookingDurationHours.Name+"', '12'), "+
		"($1, '"+SettingDefaultTimezone.Name+"', 'Europe/Berlin'), "+
		"($1, '"+SettingDefault24HourTime.Name+"', '1'), "+
		"($1, '"+SettingDefaultDateFormat.Name+"', 'Y-m-d'), "+
		"($1, '"+SettingAllowRecurringBookings.Name+"', '1'), "+
		"($1, '"+SettingNewUserDefaultMailNotification.Name+"', '1'), "+
		"($1, '"+SettingBookingRetentionEnabled.Name+"', '0'), "+
		"($1, '"+SettingBookingRetentionDays.Name+"', '365'), "+
		"($1, '"+SettingSubjectDefault.Name+"', '"+strconv.Itoa(SettingSubjectDefaultOptional)+"'), "+
		"($1, '"+SettingEnforceTOTP.Name+"', '0'), "+
		"($1, '"+SettingKioskModeEnabled.Name+"', '0'), "+
		"($1, '"+SettingHideReports.Name+"', '0'), "+
		"($1, '"+SettingHideStats.Name+"', '0'), "+
		"($1, '"+SettingHideDisallowedLocations.Name+"', '0'), "+
		"($1, '"+SettingDefaultBookingView.Name+"', '"+SettingDefaultBookingViewMap+"'), "+
		"($1, '"+SettingPublicBookingEnabled.Name+"', '0'), "+
		"($1, '"+SettingPublicBookingShowMap.Name+"', '0'), "+
		"($1, '"+SettingPublicBookingShowAvailability.Name+"', '0'), "+
		"($1, '"+SettingPublicBookingMinDurationHours.Name+"', '0'), "+
		"($1, '"+SettingPublicBookingMaxDurationHours.Name+"', '0') "+
		"ON CONFLICT (organization_id, name) DO NOTHING",
		organizationID)
	return err
}

func (r *SettingsStore) InitDefaultSettings(orgIDs []string) error {
	for _, orgID := range orgIDs {
		if err := r.InitDefaultSettingsForOrg(orgID); err != nil {
			return err
		}
	}
	return nil
}

func (r *SettingsStore) DeleteAll(organizationID string) error {
	_, err := GetDatabase().DB().Exec("DELETE FROM settings WHERE organization_id = $1", organizationID)
	return err
}

func (r *SettingsStore) GetNullUUID() string {
	return "00000000-0000-0000-0000-000000000000"
}
