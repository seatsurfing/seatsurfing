package config_test

import (
	"bytes"
	"log"
	"strings"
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
		"fr-CA":   "fr",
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

func TestPrivateOutboundFeatureFlags(t *testing.T) {
	const defaultChange = "will be blocked by default in a future version"
	const conflict = "BLOCK_PRIVATE_OUTBOUND takes precedence"
	cases := []struct {
		flags             string
		block             bool
		warnDefaultChange bool
		warnConflict      bool
	}{
		{"", false, true, false},
		{"DOMAIN_VERIFICATION", false, true, false},
		{"ALLOW_PRIVATE_OUTBOUND", false, false, false},
		{"BLOCK_PRIVATE_OUTBOUND", true, false, false},
		{"ALLOW_PRIVATE_OUTBOUND,BLOCK_PRIVATE_OUTBOUND", true, false, true},
	}
	t.Setenv("CRYPT_KEY", strings.Repeat("x", 32))
	for _, tc := range cases {
		t.Run(tc.flags, func(t *testing.T) {
			t.Setenv("FEATURE_FLAGS", tc.flags)
			var buf bytes.Buffer
			previous := log.Writer()
			log.SetOutput(&buf)
			defer log.SetOutput(previous)

			c := &Config{}
			c.ReadConfig()

			CheckTestBool(t, tc.block, c.BlockPrivateOutbound)
			CheckTestBool(t, tc.warnDefaultChange, strings.Contains(buf.String(), defaultChange))
			CheckTestBool(t, tc.warnConflict, strings.Contains(buf.String(), conflict))
			CheckTestBool(t, false, strings.Contains(buf.String(), "Unknown feature flag"))
		})
	}
}
