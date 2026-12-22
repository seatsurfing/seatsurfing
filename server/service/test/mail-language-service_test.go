package test

import (
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestMailLanguageServiceFallsBackToOrgLanguage(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	GetUserPreferencesRepository().DeleteAll(user.ID)

	CheckTestString(t, "de", GetMailLanguageService().Resolve(user.ID, "de"))
	CheckTestString(t, "en", GetMailLanguageService().Resolve(user.ID, "en"))
}

func TestMailLanguageServiceUsesUILanguage(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	GetUserPreferencesRepository().DeleteAll(user.ID)
	GetUserPreferencesRepository().Set(user.ID, PreferenceUILanguage.Name, "fr-CA")

	CheckTestString(t, "fr", GetMailLanguageService().Resolve(user.ID, "de"))
}

func TestMailLanguageServicePrefersManualOverride(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	GetUserPreferencesRepository().DeleteAll(user.ID)
	GetUserPreferencesRepository().Set(user.ID, PreferenceUILanguage.Name, "fr")
	GetUserPreferencesRepository().Set(user.ID, PreferenceMailLanguage.Name, "es")

	CheckTestString(t, "es", GetMailLanguageService().Resolve(user.ID, "de"))
}

func TestMailLanguageServiceEmptyOverrideFallsBackToUILanguage(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	GetUserPreferencesRepository().DeleteAll(user.ID)
	GetUserPreferencesRepository().Set(user.ID, PreferenceUILanguage.Name, "it")
	GetUserPreferencesRepository().Set(user.ID, PreferenceMailLanguage.Name, "")

	CheckTestString(t, "it", GetMailLanguageService().Resolve(user.ID, "de"))
}

func TestMailLanguageServiceUnknownLanguageFallsBackToEnglish(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	GetUserPreferencesRepository().DeleteAll(user.ID)
	GetUserPreferencesRepository().Set(user.ID, PreferenceUILanguage.Name, "xx")

	CheckTestString(t, "en", GetMailLanguageService().Resolve(user.ID, "xx"))
}

func TestMailLanguageServiceNoUserUsesOrgLanguage(t *testing.T) {
	ClearTestDB()
	CheckTestString(t, "nl", GetMailLanguageService().Resolve("", "nl"))
	CheckTestString(t, "en", GetMailLanguageService().Resolve("", "xx"))
	CheckTestString(t, "en", GetMailLanguageService().Resolve("", ""))
}
