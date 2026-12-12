package util

import (
	"errors"
	"html"
	"math/rand/v2"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const JsDateTimeFormat string = "2006-01-02T15:04:05"
const JsDateTimeFormatWithTimezone string = "2006-01-02T15:04:05-07:00"

func ParseJSDate(s string) (time.Time, error) {
	return time.Parse(JsDateTimeFormat, s)
}

func ToJSDate(date time.Time) string {
	return date.Format(JsDateTimeFormat)
}

// DefaultDateFormat is the date format used when neither the user nor the
// organization has configured a valid one.
const DefaultDateFormat string = "Y-m-d"

// dateFormatLayouts maps the date formats accepted by IsValidDateFormat to Go
// time layouts.
var dateFormatLayouts = map[string]string{
	"Y-m-d": "2006-01-02",
	"d.m.Y": "02.01.2006",
	"m/d/Y": "01/02/2006",
	"d/m/Y": "02/01/2006",
}

// FormatDateTime formats t using a date format as accepted by
// IsValidDateFormat (e.g. "d.m.Y") and either a 24-hour ("15:04") or a 12-hour
// ("3:04 PM") clock. Unknown date formats fall back to DefaultDateFormat.
func FormatDateTime(t time.Time, dateFormat string, use24HourTime bool) string {
	layout, ok := dateFormatLayouts[dateFormat]
	if !ok {
		layout = dateFormatLayouts[DefaultDateFormat]
	}
	if use24HourTime {
		return t.Format(layout + " 15:04")
	}
	return t.Format(layout + " 3:04 PM")
}

func MaxOf(vars ...int) int {
	max := vars[0]

	for _, i := range vars {
		if max < i {
			max = i
		}
	}

	return max
}

func GetDomainFromEmail(email string) string {
	mailParts := strings.Split(email, "@")
	if len(mailParts) != 2 {
		return ""
	}
	domain := strings.ToLower(mailParts[1])
	return domain
}

func GetRandomNumber(min, max int) int {
	if min >= max {
		return min
	}
	rnd := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return min + rnd.IntN(max-min)
}

func CSSDimensionsToPixels(value string) (float64, error) {
	const dpi = 96.0
	re := regexp.MustCompile(`^\s*([0-9]*\.?[0-9]+)\s*(px|pt|pc|mm|cm|in)?\s*$`)
	m := re.FindStringSubmatch(value)
	if m == nil {
		return 0, errors.New("invalid unit or format")
	}

	v, _ := strconv.ParseFloat(m[1], 64)
	unit := m[2]

	switch unit {
	case "", "px":
		return v, nil
	case "in":
		return v * dpi, nil
	case "cm":
		return v * dpi / 2.54, nil
	case "mm":
		return v * dpi / 25.4, nil
	case "pt":
		return v * dpi / 72.0, nil
	case "pc":
		return v * 16.0, nil
	default:
		return 0, errors.New("unsupported unit")
	}
}

func EscapeStringsInStruct(m interface{}) error {
	msValuePtr := reflect.ValueOf(m)
	msValue := msValuePtr.Elem()
	for i := 0; i < msValue.NumField(); i++ {
		field := msValue.Field(i)
		// Ignore fields that don't have the same type as a string
		if field.Type() != reflect.TypeOf("") {
			continue
		}
		str := field.Interface().(string)
		str = strings.TrimSpace(str)
		str = html.EscapeString(str)
		field.SetString(str)
	}
	return nil
}

// MaskEmail hides the local part of an e-mail address for use in log output,
// e.g. "john.doe@example.com" becomes "j***@example.com".
func MaskEmail(email string) string {
	local, domain, found := strings.Cut(email, "@")
	if !found {
		domain = ""
	} else {
		domain = "@" + domain
	}
	runes := []rune(local)
	if len(runes) == 0 {
		return "***" + domain
	}
	return string(runes[0]) + "***" + domain
}
