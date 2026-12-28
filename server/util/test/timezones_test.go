package test

import (
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

func TestAttachSomeTimezoneMultipleTimes(t *testing.T) {
	time := time.Date(2024, 6, 15, 10, 0, 0, 0, time.UTC)
	timeString1 := time.String()

	time, _ = AttachTimezoneInformationTz(time, "Europe/Berlin")
	timeString2 := time.String()
	CheckTestBool(t, true, timeString1 != timeString2)

	time, _ = AttachTimezoneInformationTz(time, "Europe/Berlin")
	timeString3 := time.String()
	CheckTestBool(t, true, timeString2 == timeString3)
}

func TestAttachTimezoneInformationTzLoaded(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	CheckTestIsNil(t, err)

	// Summer and winter offsets must match the string-based variant.
	for _, ts := range []time.Time{
		time.Date(2024, 6, 15, 10, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
	} {
		expected, err := AttachTimezoneInformationTz(ts, "Europe/Berlin")
		CheckTestIsNil(t, err)
		CheckTestString(t, expected.String(), AttachTimezoneInformationTzLoaded(ts, berlin).String())
	}

	// A timestamp already in the target zone is returned unchanged.
	utc, err := time.LoadLocation("UTC")
	CheckTestIsNil(t, err)
	ts := time.Date(2024, 6, 15, 10, 0, 0, 0, time.UTC)
	CheckTestString(t, ts.String(), AttachTimezoneInformationTzLoaded(ts, utc).String())
}
