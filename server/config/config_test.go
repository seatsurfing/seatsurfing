package config_test

import (
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestIsValidLanguageCodeLowercase(t *testing.T) {
	c := &Config{}
	CheckTestBool(t, true, c.IsValidLanguageCode("en"))
}

func TestIsValidLanguageCodeUppercase(t *testing.T) {
	c := &Config{}
	CheckTestBool(t, false, c.IsValidLanguageCode("EN"))
}

func TestIsValidLanguageCodeCatalogue(t *testing.T) {
	c := &Config{}
	for _, code := range SupportedMailLanguages {
		CheckTestBool(t, true, c.IsValidLanguageCode(code))
	}
	CheckTestBool(t, false, c.IsValidLanguageCode("xx"))
	CheckTestBool(t, false, c.IsValidLanguageCode("en-GB"))
}

func TestMapToMailLanguage(t *testing.T) {
	cases := map[string]string{
		"en":      "en",
		"en-GB":   "en",
		"en-US":   "en",
		"de":      "de",
		"de-CH":   "de",
		"DE":      "de",
		"fr":      "fr",
		"fr-CA":   "fr-CA",
		"fr-ca":   "fr-CA",
		"fr_CA":   "fr-CA",
		" FR-CA ": "fr-CA",
		"fr-FR":   "fr",
		"zh-TW":   "zh-TW",
		"zh-tw":   "zh-TW",
		"zh_TW":   "zh-TW",
		"he":      "he",
		"he-IL":   "he",
		"es-419":  "es",
		"":        "",
		"xx":      "",
		"zh-CN":   "",
		"en-GB-x": "en",
	}
	for input, expected := range cases {
		CheckTestString(t, expected, MapToMailLanguage(input))
	}
}

func TestIsRTLMailLanguage(t *testing.T) {
	CheckTestBool(t, true, IsRTLMailLanguage("he"))
	CheckTestBool(t, false, IsRTLMailLanguage("en"))
	CheckTestBool(t, false, IsRTLMailLanguage("de"))
}
