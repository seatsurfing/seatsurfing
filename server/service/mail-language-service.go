package service

import (
	"sync"

	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

// MailLanguageService resolves the language e-mails are sent in for a
// given recipient.
type MailLanguageService struct {
}

var mailLanguageService *MailLanguageService
var mailLanguageServiceOnce sync.Once

func GetMailLanguageService() *MailLanguageService {
	mailLanguageServiceOnce.Do(func() {
		mailLanguageService = &MailLanguageService{}
	})
	return mailLanguageService
}

// Resolve returns the e-mail language for the given user. An explicit
// mail_language preference (manual override) wins, then the UI language
// last synced by the user's browser (ui_language preference), then the
// organization's language. The result is always mapped to a supported mail
// language code, falling back to the default language (English) if nothing
// maps. userID may be empty for recipients without an account (e.g. public
// bookers), in which case only the organization language applies.
func (s *MailLanguageService) Resolve(userID, orgLanguage string) string {
	language := orgLanguage
	if userID != "" {
		if v, err := GetUserPreferencesRepository().Get(userID, PreferenceMailLanguage.Name); err == nil && v != "" {
			language = v
		} else if v, err := GetUserPreferencesRepository().Get(userID, PreferenceUILanguage.Name); err == nil && v != "" {
			language = v
		}
	}
	if mapped := MapToMailLanguage(language); mapped != "" {
		return mapped
	}
	return EmailTemplateDefaultLanguage
}
