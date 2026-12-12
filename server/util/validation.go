package util

import (
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var colorHexRegex = regexp.MustCompile(`^#([0-9A-Fa-f]{6}|[0-9A-Fa-f]{3})$`)
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Only lowercase GUIDs are accepted: IDs are stored and compared in their canonical
// (lowercase) form, e.g. when a GUID is persisted as a text setting value.
var guidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var domainRegex = regexp.MustCompile(`^[a-z0-9]([a-z0-9\-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9\-]{0,61}[a-z0-9])?)+$`)
var timeStringRegex = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
var humanNameRegex = regexp.MustCompile(`^[\p{L}\p{N} \-'.]+$`)
var orgNameRegex = regexp.MustCompile(`^[\p{L}\p{N} \-'.&,+()/#@!_<>]+$`)
var roleNameRegex = regexp.MustCompile(`^[\p{L}\p{N} _-]+$`)
var validOrgLanguages = map[string]bool{"de": true, "en": true}

func ValidateEmail(s string) bool {
	if len([]rune(s)) > 254 {
		return false
	}
	return emailRegex.MatchString(s)
}

func ValidatePassword(s string) bool {
	l := len([]rune(s))
	if l < 8 || l > 64 {
		return false
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, r := range s {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			hasSpecial = true
		}
	}
	return hasUpper && hasLower && hasDigit && hasSpecial
}

// ValidateURL accepts only absolute https URLs with a host. Other schemes are
// rejected because URLs validated here may be navigated to, rendered as links or
// iframes, or fetched server-side (e.g. "javascript://host/%0a...", "data://" or
// plaintext "http://").
func ValidateURL(s string) bool {
	if len([]rune(s)) > 256 {
		return false
	}
	u, err := url.ParseRequestURI(s)
	return err == nil && u.Host != "" && strings.EqualFold(u.Scheme, "https")
}

func ValidateColorHex(s string) bool {
	return colorHexRegex.MatchString(s)
}

func ValidateGUID(s string) bool {
	return guidRegex.MatchString(s)
}

func ValidateTimeString(s string) bool {
	return timeStringRegex.MatchString(s)
}

func ValidateDomain(s string) bool {
	if len(s) > 253 {
		return false
	}
	if net.ParseIP(s) != nil {
		return false
	}
	return domainRegex.MatchString(s)
}

func IsValidOrgLanguage(s string) bool {
	return validOrgLanguages[s]
}

func IsValidHumanName(s string) bool {
	l := len([]rune(s))
	if l < 2 || l > 64 {
		return false
	}
	if s != strings.TrimSpace(s) {
		return false
	}
	if strings.Contains(s, "@@@") {
		return false
	}
	return humanNameRegex.MatchString(s)
}

func IsValidOrgName(s string) bool {
	l := len([]rune(s))
	if l < 2 || l > 64 {
		return false
	}
	return orgNameRegex.MatchString(s)
}

func IsValidLocationName(s string) bool {
	if len([]rune(s)) > 128 {
		return false
	}
	return strings.TrimSpace(s) != ""
}

func ValidateRoleName(s string) bool {
	l := len([]rune(s))
	if l < 1 || l > 128 {
		return false
	}
	if s != strings.TrimSpace(s) {
		return false
	}
	return roleNameRegex.MatchString(s)
}

func ValidateServiceAccountUsername(s string) bool {
	return s != "" && s == strings.TrimSpace(s)
}

func ValidateNumber(s string, min, max int) bool {
	n, err := strconv.Atoi(s)
	if err != nil {
		return false
	}
	if strconv.Itoa(n) != s {
		return false
	}
	return n >= min && n <= max
}

func IsValidBookingSubject(s string) bool {
	if len(s) > 0 && len(s) < 3 {
		return false
	}
	return !strings.Contains(s, "@@@")
}

func IsValidDateFormat(s string) bool {
	switch s {
	case "Y-m-d", "d.m.Y", "m/d/Y", "d/m/Y":
		return true
	default:
		return false
	}
}

func IsValidWeekdaysList(s string) bool {
	if len(s) > 13 {
		return false
	}
	tokens := strings.Split(s, ",")
	prev := -1
	for _, token := range tokens {
		weekday, err := strconv.Atoi(token)
		if err != nil || weekday < 0 || weekday > 6 || weekday <= prev {
			return false
		}
		prev = weekday
	}
	return true
}
