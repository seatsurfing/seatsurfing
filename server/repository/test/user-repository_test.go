package test

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestUsersCRUD(t *testing.T) {
	ClearTestDB()

	// Create
	user := &User{
		Email:          uuid.New().String() + "@test.com",
		OrganizationID: "73980078-f4d7-40ff-9211-a7bcbf8d1981",
	}
	GetUserRepository().Create(user)
	CheckStringNotEmpty(t, user.ID)

	// Read
	user2, err := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestString(t, user.ID, user2.ID)
	CheckTestString(t, "73980078-f4d7-40ff-9211-a7bcbf8d1981", user.OrganizationID)

	// Update
	user2 = &User{
		ID:             user.ID,
		OrganizationID: "61bf23af-0310-4d2b-b401-21c31d60c2c4",
	}
	GetUserRepository().Update(user2)

	// Read
	user3, err := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestString(t, user.ID, user3.ID)
	CheckTestString(t, "61bf23af-0310-4d2b-b401-21c31d60c2c4", user3.OrganizationID)

	// Delete
	err = GetUserRepository().Delete(user)
	CheckTestBool(t, true, err == nil)

	_, err = GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, err != nil)
}

func TestUsersCount(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	CreateTestUserInOrg(org)
	CreateTestUserInOrg(org)

	res, err := GetUserRepository().GetCount(org.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 2, res)
}

func TestUsersCountHuman(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	CreateTestUserInOrg(org)
	CreateTestUserInOrg(org)

	roUser := CreateTestUserInOrg(org)
	roUser.AccountType = AccountTypeServiceAccountRO
	GetUserRepository().Update(roUser)

	rwUser := CreateTestUserInOrg(org)
	rwUser.AccountType = AccountTypeServiceAccountRW
	GetUserRepository().Update(rwUser)

	res, err := GetUserRepository().GetCountHuman(org.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 2, res)

	res, err = GetUserRepository().GetCount(org.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 4, res)
}

func TestUsersGetByKeywordServiceAccounts(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	person := &User{Email: "max.person@test.com", OrganizationID: org.ID}
	GetUserRepository().Create(person)
	ro := &User{Email: "max.ro@test.com", OrganizationID: org.ID, AccountType: AccountTypeServiceAccountRO}
	GetUserRepository().Create(ro)
	rw := &User{Email: "max.rw@test.com", OrganizationID: org.ID, AccountType: AccountTypeServiceAccountRW}
	GetUserRepository().Create(rw)

	list, err := GetUserRepository().GetByKeyword(org.ID, "max", false)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(list))
	CheckTestString(t, person.ID, list[0].ID)

	list, err = GetUserRepository().GetByKeyword(org.ID, "max.rw", false)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 0, len(list))

	// Service accounts are found if explicitly requested
	list, err = GetUserRepository().GetByKeyword(org.ID, "max", true)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 3, len(list))
	CheckTestString(t, person.ID, list[0].ID)
	CheckTestString(t, ro.ID, list[1].ID)
	CheckTestString(t, rw.ID, list[2].ID)
}

func TestUsersCountHumanScopedByOrg(t *testing.T) {
	ClearTestDB()
	org1 := CreateTestOrg("test1.com")
	org2 := CreateTestOrg("test2.com")
	CreateTestUserInOrg(org1)
	CreateTestUserInOrg(org1)
	CreateTestUserInOrg(org2)

	res, err := GetUserRepository().GetCountHuman(org1.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 2, res)

	res, err = GetUserRepository().GetCountHuman(org2.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, res)
}

func TestUsersEmailsExistInOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	org2 := CreateTestOrg("test2.com")
	user1 := CreateTestUserInOrg(org)
	user2 := CreateTestUserInOrg(org)
	foreignUser := CreateTestUserInOrg(org2)

	ok, err := GetUserRepository().EmailsExistInOrg(org.ID, []string{user1.Email, user2.Email})
	CheckTestIsNil(t, err)
	CheckTestBool(t, true, ok)

	ok, err = GetUserRepository().EmailsExistInOrg(org.ID, []string{user1.Email, foreignUser.Email})
	CheckTestIsNil(t, err)
	CheckTestBool(t, false, ok)

	ok, err = GetUserRepository().EmailsExistInOrg(org.ID, []string{user1.Email, "unknown@test.com"})
	CheckTestIsNil(t, err)
	CheckTestBool(t, false, ok)
}

func TestUsersLastActivity(t *testing.T) {
	ClearTestDB()

	// Create
	user := &User{
		Email:             uuid.New().String() + "@test.com",
		OrganizationID:    "73980078-f4d7-40ff-9211-a7bcbf8d1981",
		LastActivityAtUTC: nil,
	}
	GetUserRepository().Create(user)
	CheckStringNotEmpty(t, user.ID)

	// Read
	user2, err := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, user2.LastActivityAtUTC == nil)

	// Update
	t1 := time.Now().Add(-10 * time.Minute).UTC().Truncate(time.Second)
	user2.LastActivityAtUTC = &t1
	err = GetUserRepository().Update(user2)
	CheckTestBool(t, true, err == nil)

	// Read
	user3, err := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, user3.LastActivityAtUTC != nil)
	if user3.LastActivityAtUTC != nil {
		CheckTestBool(t, true, user3.LastActivityAtUTC.Equal(t1))
	}
}

func TestUsersCreatedAt(t *testing.T) {
	ClearTestDB()

	before := time.Now().UTC().Add(-time.Second)
	user := &User{
		Email:          uuid.New().String() + "@test.com",
		OrganizationID: "73980078-f4d7-40ff-9211-a7bcbf8d1981",
	}
	err := GetUserRepository().Create(user)
	CheckTestBool(t, true, err == nil)
	after := time.Now().UTC().Add(time.Second)
	CheckTestBool(t, true, user.CreatedAtUTC != nil)

	user2, err := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, user2.CreatedAtUTC != nil)
	if user2.CreatedAtUTC == nil {
		return
	}
	CheckTestBool(t, true, user2.CreatedAtUTC.Equal(*user.CreatedAtUTC))
	CheckTestBool(t, true, user2.CreatedAtUTC.After(before))
	CheckTestBool(t, true, user2.CreatedAtUTC.Before(after))

	// An update must not change the creation date, even if the entity
	// passed in carries a different (or no) value.
	user2.CreatedAtUTC = nil
	user2.Firstname = "Changed"
	err = GetUserRepository().Update(user2)
	CheckTestBool(t, true, err == nil)
	user3, err := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, user3.CreatedAtUTC != nil)
	if user3.CreatedAtUTC != nil {
		CheckTestBool(t, true, user3.CreatedAtUTC.Equal(*user.CreatedAtUTC))
	}
}

func TestUsersCreatedAtNullForLegacyUsers(t *testing.T) {
	ClearTestDB()

	user := &User{
		Email:          uuid.New().String() + "@test.com",
		OrganizationID: "73980078-f4d7-40ff-9211-a7bcbf8d1981",
	}
	GetUserRepository().Create(user)
	// Simulate a user that existed before the column was introduced.
	_, err := GetDatabase().DB().Exec("UPDATE users SET created_at_utc = NULL WHERE id = $1", user.ID)
	CheckTestBool(t, true, err == nil)

	user2, err := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, user2.CreatedAtUTC == nil)
}

func TestUsersGetSafeRecipientName(t *testing.T) {
	u1 := &User{
		Email:     "foo@bar.com",
		Firstname: "",
		Lastname:  "",
	}
	u2 := &User{
		Email:     "fb@bar.com",
		Firstname: "",
		Lastname:  "",
	}
	u3 := &User{
		Email:     "f.bar@bar.com",
		Firstname: "",
		Lastname:  "",
	}
	u4 := &User{
		Email:     "f.bar@bar.com",
		Firstname: "Mr. Foo",
		Lastname:  "Bar",
	}
	u5 := &User{
		Email:     "nodomain",
		Firstname: "",
		Lastname:  "",
	}
	u6 := &User{
		Email:     "\"a@b\"@example.com",
		Firstname: "",
		Lastname:  "",
	}
	CheckTestString(t, "Foo", u1.GetSafeRecipientName())
	CheckTestString(t, "Fb", u2.GetSafeRecipientName())
	CheckTestString(t, "F.Bar", u3.GetSafeRecipientName())
	CheckTestString(t, "Mr. Foo", u4.GetSafeRecipientName())
	CheckTestString(t, "Nodomain", u5.GetSafeRecipientName())
	CheckTestString(t, "\"A@B\"", u6.GetSafeRecipientName())
}

func TestBookingDetailsGetSafeRecipientName(t *testing.T) {
	b1 := &BookingDetails{
		UserEmail:     "foo@bar.com",
		UserFirstname: "",
	}
	b2 := &BookingDetails{
		UserEmail:     "foo@bar.com",
		UserFirstname: "Mr. Foo",
	}
	CheckTestString(t, "Foo", b1.GetSafeRecipientName())
	CheckTestString(t, "Mr. Foo", b2.GetSafeRecipientName())
}

func TestSetUserPreferenceMailNotification(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	// test mail notification is enabled by default
	mailNotification, _ := GetUserPreferencesRepository().GetBool(user.ID, PreferenceMailNotifications.Name)
	CheckTestBool(t, true, mailNotification)

	// test mail notification is *not* by default if org setting was changed
	GetSettingsRepository().Set(org.ID, SettingNewUserDefaultMailNotification.Name, "0")
	user = CreateTestUserInOrg(org)
	mailNotification, _ = GetUserPreferencesRepository().GetBool(user.ID, PreferenceMailNotifications.Name)
	CheckTestBool(t, false, mailNotification)
}

func TestSetUserPreference24HourTime(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	use24HourTime, err := GetUserPreferencesRepository().GetBool(user.ID, Preference24HourTime.Name)
	CheckTestIsNil(t, err)
	CheckTestBool(t, true, use24HourTime)

	GetSettingsRepository().Set(org.ID, SettingDefault24HourTime.Name, "0")
	user = CreateTestUserInOrg(org)
	use24HourTime, err = GetUserPreferencesRepository().GetBool(user.ID, Preference24HourTime.Name)
	CheckTestIsNil(t, err)
	CheckTestBool(t, false, use24HourTime)

	GetSettingsRepository().Delete(org.ID, SettingDefault24HourTime.Name)
	user = CreateTestUserInOrg(org)
	use24HourTime, err = GetUserPreferencesRepository().GetBool(user.ID, Preference24HourTime.Name)
	CheckTestIsNil(t, err)
	CheckTestBool(t, true, use24HourTime)
}

func TestSetUserPreferenceDateFormatFromOrgDefault(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	dateFormat, err := GetUserPreferencesRepository().Get(user.ID, PreferenceDateFormat.Name)
	CheckTestIsNil(t, err)
	CheckTestString(t, "Y-m-d", dateFormat)

	GetSettingsRepository().Set(org.ID, SettingDefaultDateFormat.Name, "m/d/Y")
	user = CreateTestUserInOrg(org)
	dateFormat, err = GetUserPreferencesRepository().Get(user.ID, PreferenceDateFormat.Name)
	CheckTestIsNil(t, err)
	CheckTestString(t, "m/d/Y", dateFormat)

	org2 := CreateTestOrg("test2.com")
	user2 := CreateTestUserInOrg(org2)
	dateFormat, err = GetUserPreferencesRepository().Get(user2.ID, PreferenceDateFormat.Name)
	CheckTestIsNil(t, err)
	CheckTestString(t, "Y-m-d", dateFormat)

	GetSettingsRepository().Delete(org.ID, SettingDefaultDateFormat.Name)
	user = CreateTestUserInOrg(org)
	dateFormat, err = GetUserPreferencesRepository().Get(user.ID, PreferenceDateFormat.Name)
	CheckTestIsNil(t, err)
	CheckTestString(t, "Y-m-d", dateFormat)
}

func TestUsersBindAuthSubjectConcurrent(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	provider := &AuthProvider{OrganizationID: org.ID, Name: "idp", ProviderType: int(OAuth2), ClientID: "client"}
	GetAuthProviderRepository().Create(provider)
	user := &User{OrganizationID: org.ID, Email: "user@test.com", AuthProviderID: NullUUID(provider.ID)}
	GetUserRepository().Create(user)

	bind := func(email string, p AuthProvider, subject string) bool {
		linked, err := GetUserRepository().BindAuthSubject(user.ID, email, &p, subject)
		CheckTestBool(t, true, err == nil)
		return linked
	}
	// nothing is linked for another provider, or if the e-mail address or the
	// provider's configuration differ from what the login started with
	other := *provider
	other.ID = uuid.New().String()
	CheckTestBool(t, false, bind(user.Email, other, "a"))
	CheckTestBool(t, false, bind("old@test.com", *provider, "a"))
	stale := *provider
	stale.ClientID = "old-client"
	CheckTestBool(t, false, bind(user.Email, stale, "a"))
	subject, _ := GetUserRepository().GetAuthSubject(user.ID)
	CheckTestString(t, "", subject)

	var wg sync.WaitGroup
	var winners atomic.Int32
	for i := range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _ := GetUserRepository().BindAuthSubject(user.ID, user.Email, provider, strconv.Itoa(i)); ok {
				winners.Add(1)
			}
		}()
	}
	wg.Wait()
	CheckTestInt(t, 1, int(winners.Load()))
}

// A plugin updates providers through the repository, without any router.
func TestUsersAuthSubjectResetByProviderUpdate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	provider := &AuthProvider{OrganizationID: org.ID, Name: "idp", ProviderType: int(OAuth2), ClientID: "client"}
	GetAuthProviderRepository().Create(provider)
	user := &User{OrganizationID: org.ID, Email: "user@test.com", AuthProviderID: NullUUID(provider.ID)}
	GetUserRepository().Create(user)
	linked := func() string {
		subject, err := GetUserRepository().GetAuthSubject(user.ID)
		CheckTestBool(t, true, err == nil)
		return subject
	}
	GetUserRepository().BindAuthSubject(user.ID, user.Email, provider, "a")

	provider.Name = "renamed"
	CheckTestBool(t, true, GetAuthProviderRepository().Update(provider) == nil)
	CheckTestString(t, "a", linked())

	provider.TokenURL = "https://idp.test/token"
	CheckTestBool(t, true, GetAuthProviderRepository().Update(provider) == nil)
	CheckTestString(t, "", linked())

	// a failed update must not reset anything
	GetUserRepository().BindAuthSubject(user.ID, user.Email, provider, "a")
	provider.ClientID = "other-client"
	provider.Name = "invalid\x00name"
	CheckTestBool(t, true, GetAuthProviderRepository().Update(provider) != nil)
	CheckTestString(t, "a", linked())
}

func TestUsersSchemaUpgradeKeepsUnverifiedEmailForExistingProviders(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	provider := &AuthProvider{OrganizationID: org.ID, Name: "existing", ProviderType: int(OAuth2)}
	GetAuthProviderRepository().Create(provider)

	GetAuthProviderRepository().RunSchemaUpgrade(72, 73)
	upgraded, err := GetAuthProviderRepository().GetOne(provider.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestBool(t, true, upgraded.AllowUnverifiedEmail)

	// later starts must not touch what an administrator configured since
	upgraded.AllowUnverifiedEmail = false
	GetAuthProviderRepository().Update(upgraded)
	GetAuthProviderRepository().RunSchemaUpgrade(73, 73)
	again, _ := GetAuthProviderRepository().GetOne(provider.ID)
	CheckTestBool(t, false, again.AllowUnverifiedEmail)
}
