package test

import (
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

func TestEscapeStringsInStruct(t *testing.T) {
	type TestStruct struct {
		Name    string
		Comment string
		Age     int
	}

	input := TestStruct{
		Name:    `<script>alert("XSS")</script>`,
		Comment: `Hello & welcome to <b>Go</b>!`,
		Age:     30,
	}

	expected := TestStruct{
		Name:    `&lt;script&gt;alert(&#34;XSS&#34;)&lt;/script&gt;`,
		Comment: `Hello &amp; welcome to &lt;b&gt;Go&lt;/b&gt;!`,
		Age:     30,
	}

	err := EscapeStringsInStruct(&input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if input != expected {
		t.Errorf("expected %+v, got %+v", expected, input)
	}
}

func TestMaskEmail(t *testing.T) {
	if got := MaskEmail("john.doe@example.com"); got != "j***@example.com" {
		t.Errorf("unexpected mask: %s", got)
	}
	if got := MaskEmail("ü@example.com"); got != "ü***@example.com" {
		t.Errorf("unexpected mask: %s", got)
	}
	if got := MaskEmail("@example.com"); got != "***@example.com" {
		t.Errorf("unexpected mask: %s", got)
	}
	if got := MaskEmail("nodomain"); got != "n***" {
		t.Errorf("unexpected mask: %s", got)
	}
	if got := MaskEmail(""); got != "***" {
		t.Errorf("unexpected mask: %s", got)
	}
}

func TestFormatDateTime(t *testing.T) {
	ts := time.Date(2026, 3, 7, 14, 5, 0, 0, time.UTC)
	CheckTestString(t, "2026-03-07 14:05", FormatDateTime(ts, "Y-m-d", true))
	CheckTestString(t, "07.03.2026 14:05", FormatDateTime(ts, "d.m.Y", true))
	CheckTestString(t, "03/07/2026 2:05 PM", FormatDateTime(ts, "m/d/Y", false))
	CheckTestString(t, "07/03/2026 2:05 PM", FormatDateTime(ts, "d/m/Y", false))
	morning := time.Date(2026, 3, 7, 0, 30, 0, 0, time.UTC)
	CheckTestString(t, "2026-03-07 12:30 AM", FormatDateTime(morning, "Y-m-d", false))
}

func TestFormatDateTimeInvalidFormat(t *testing.T) {
	ts := time.Date(2026, 3, 7, 14, 5, 0, 0, time.UTC)
	CheckTestString(t, "2026-03-07 14:05", FormatDateTime(ts, "", true))
	CheckTestString(t, "2026-03-07 14:05", FormatDateTime(ts, "Y/d/m", true))
}
