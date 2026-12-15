package stngo

import (
	"strings"
	"testing"
	"time"
)

// ISO 8601 forms, accepted beside the plain H:MM notation. An ISO clock is 24
// hour and is taken as written: the morning and afternoon guess is for the
// plain H:MM and HH:MM forms only.

func TestIsDateLineAcceptsTheBasicISODate(t *testing.T) {
	for line, want := range map[string]bool{
		"20261016": true, "19991231": true,
		"20261316": false, "20260032": false, "2026101": false, "202610160": false, "2026-10-16": true, "10/16/2026": true,
	} {
		if got := IsDateLine(line); got != want {
			t.Errorf("IsDateLine(%q) = %v, want %v", line, got, want)
		}
	}
	if got := ParseDateLine("20261016"); got != "2026-10-16" {
		t.Errorf("ParseDateLine(20261016) = %q", got)
	}
}

func TestIsEntryAcceptsISOClocksAndDateTimes(t *testing.T) {
	for _, line := range []string{
		"T08:30 - T09:15; a",
		"08:30:15 - 09:15:30; a",
		"T08:30:15 - T09:15:30; a",
		"0830 - 0915; a",
		"083015 - 091530; a",
		"T0830 - T0915; a",
		"08:30Z - 09:15Z; a",
		"08:30-08:00 - 09:15-08:00; a",
		"08:30+05:30 - 09:15+05:30; a",
		"0830-0800 - 0915-0800; a",
		"2026-10-16T08:30 - 2026-10-16T09:15; a",
		"20261016T0830 - 20261016T0915; a",
		"2026-10-16T08:30:00-08:00 - 2026-10-16T09:15:00-08:00; a",
		"2026-10-16T23:30 - 2026-10-17T00:15; a",
		"8:30 - T09:15; a",
		"2026-10-16T08:30 - 9:15; a",
	} {
		if !IsEntry(line) {
			t.Errorf("IsEntry(%q) = false", line)
		}
	}
	for _, line := range []string{
		"T8:30 - T9:15; a",
		"2026-10-16T8:30 - 2026-10-16T9:15; a",
		"T08:30 - T09:15 a",
		"2026-10-16T08:30 - 2026-10-16T09:15 a",
		"08:30:1 - 09:15:30; a",
		"2026-10-16 - 2026-10-17; a",
		"0830 - 091; a",
		"T08:30 -T09:15; a",
	} {
		if IsEntry(line) {
			t.Errorf("IsEntry(%q) = true", line)
		}
	}
}

func TestLooksLikeEntryCatchesTyposInISOEntries(t *testing.T) {
	for line, want := range map[string]bool{
		"T08:30 - T09:15 Acme":                     true,
		"2026-10-16T08:30 - 2026-10-16T09:15 Acme": true,
		"20261016T0830 - 20261016T0915 Acme":       true,
		"08:30:15 - 09:15:30 Acme":                 true,
		"T08:30 - T09:15; Acme":                    false, // an entry
		"2026 - budget notes":                      false,
		"Tuesday - the meeting":                    false,
		"2026-10-16 - the day of the meeting":      false,
		"2026-10-16":                               false,
		"Thursday 08:30 - 09:15":                   false,
	} {
		if got := LooksLikeEntry(line); got != want {
			t.Errorf("LooksLikeEntry(%q) = %v, want %v", line, got, want)
		}
	}
}

func isoEntry(t *testing.T, day, line string, previous *Entry) *Entry {
	t.Helper()
	e, err := ParseEntryAfter(day, line, previous)
	if err != nil {
		t.Fatalf("%q: %v", line, err)
	}
	return e
}

func local(y int, mo time.Month, d, h, mi, s int) time.Time {
	return time.Date(y, mo, d, h, mi, s, 0, time.Local)
}

func TestISOClocksAreTakenAsWritten(t *testing.T) {
	previous := isoEntry(t, "2026-10-16", "12:00 - 12:30; a", nil)
	// The plain form after noon is read as the afternoon, as it always was.
	if e := isoEntry(t, "2026-10-16", "1:00 - 2:00; a", previous); !e.Start.Equal(local(2026, 10, 16, 13, 0, 0)) {
		t.Errorf("plain 1:00 after 12:00 started %v", e.Start)
	}
	// An ISO clock is not guessed at.
	for _, line := range []string{"T01:00 - T02:00; a", "01:00:00 - 02:00:00; a", "0100 - 0200; a"} {
		e := isoEntry(t, "2026-10-16", line, previous)
		if !e.Start.Equal(local(2026, 10, 16, 1, 0, 0)) || !e.End.Equal(local(2026, 10, 16, 2, 0, 0)) {
			t.Errorf("%q: %v to %v", line, e.Start, e.End)
		}
	}
	// A plain HH:MM with a leading zero is still the plain form.
	if e := isoEntry(t, "2026-10-16", "01:00 - 02:00; a", previous); !e.Start.Equal(local(2026, 10, 16, 13, 0, 0)) {
		t.Errorf("plain 01:00 after 12:00 started %v", e.Start)
	}
	// A plain end beside an ISO start is as written too.
	e := isoEntry(t, "2026-10-16", "T08:30 - 9:15; a", nil)
	if !e.Start.Equal(local(2026, 10, 16, 8, 30, 0)) || !e.End.Equal(local(2026, 10, 16, 9, 15, 0)) {
		t.Errorf("mixed: %v to %v", e.Start, e.End)
	}
	// There is no afternoon guess for the end beside an ISO time either.
	if e, err := ParseEntryAfter("2026-10-16", "8:30 - T01:15; a", nil); err == nil {
		t.Errorf("an entry that ends before it starts was accepted: %v to %v", e.Start, e.End)
	}
}

func TestISOSecondsAndBasicForm(t *testing.T) {
	for _, line := range []string{"08:30:15 - 09:15:30; a", "083015 - 091530; a", "T083015 - T091530; a", "T08:30:15 - T09:15:30; a"} {
		e := isoEntry(t, "2026-10-16", line, nil)
		if !e.Start.Equal(local(2026, 10, 16, 8, 30, 15)) || !e.End.Equal(local(2026, 10, 16, 9, 15, 30)) {
			t.Errorf("%q: %v to %v", line, e.Start, e.End)
		}
	}
	e := isoEntry(t, "2026-10-16", "0830 - 0915; a; notes", nil)
	if !e.Start.Equal(local(2026, 10, 16, 8, 30, 0)) || len(e.Annotations) != 2 || e.Annotations[1] != "notes" {
		t.Errorf("basic form: %+v", e)
	}
	e = isoEntry(t, "2026-10-16", "T23:30 - T24:00; a", nil)
	if !e.End.Equal(local(2026, 10, 17, 0, 0, 0)) {
		t.Errorf("24:00 ends at %v", e.End)
	}
}

func TestISOZoneDesignatorsOverrideTheLocalZone(t *testing.T) {
	for line, want := range map[string][2]string{
		"08:30Z - 09:15Z; a":                             {"2026-10-16T08:30:00Z", "2026-10-16T09:15:00Z"},
		"08:30-08:00 - 09:15-08:00; a":                   {"2026-10-16T08:30:00-08:00", "2026-10-16T09:15:00-08:00"},
		"0830-0800 - 0915-0800; a":                       {"2026-10-16T08:30:00-08:00", "2026-10-16T09:15:00-08:00"},
		"T08:30+05:30 - T09:15+05:30; a":                 {"2026-10-16T08:30:00+05:30", "2026-10-16T09:15:00+05:30"},
		"08:30-08 - 09:15-08; a":                         {"2026-10-16T08:30:00-08:00", "2026-10-16T09:15:00-08:00"},
		"08:30-08:00 - 09:15; a":                         {"2026-10-16T08:30:00-08:00", "2026-10-16T09:15:00-08:00"}, // the end takes the start's zone
		"2026-10-16T08:30:00Z - 2026-10-16T09:15:00Z; a": {"2026-10-16T08:30:00Z", "2026-10-16T09:15:00Z"},
	} {
		e := isoEntry(t, "2026-10-16", line, nil)
		if got := [2]string{e.Start.Format(time.RFC3339), e.End.Format(time.RFC3339)}; got != want {
			t.Errorf("%q: %v, want %v", line, got, want)
		}
	}
	// What is written out reads back as the same instants.
	e := isoEntry(t, "2026-10-16", "08:30-08:00 - 09:15-08:00; a; b", nil)
	back := new(Entry)
	if !back.FromString(e.String()) || !back.Start.Equal(e.Start) || !back.End.Equal(e.End) {
		t.Errorf("round trip: %+v", back)
	}
}

func TestISODateTimeCarriesItsOwnDate(t *testing.T) {
	// No date line is needed, nor an active date at all.
	for _, day := range []string{"", "not a date", "2020-01-01"} {
		e := isoEntry(t, day, "2026-10-16T08:30 - 2026-10-16T09:15; a", nil)
		if !e.Start.Equal(local(2026, 10, 16, 8, 30, 0)) || !e.End.Equal(local(2026, 10, 16, 9, 15, 0)) {
			t.Errorf("active date %q: %v to %v", day, e.Start, e.End)
		}
	}
	e := isoEntry(t, "", "20261016T0830 - 20261016T0915; a", nil)
	if !e.Start.Equal(local(2026, 10, 16, 8, 30, 0)) {
		t.Errorf("basic datetime: %v", e.Start)
	}
	// It crosses midnight when the end says its date.
	e = isoEntry(t, "", "2026-10-16T23:30 - 2026-10-17T00:15; a", nil)
	if !e.End.Equal(local(2026, 10, 17, 0, 15, 0)) || e.End.Sub(e.Start) != 45*time.Minute {
		t.Errorf("across midnight: %v to %v", e.Start, e.End)
	}
	// An end with no date is on the start's date.
	e = isoEntry(t, "", "2026-10-16T08:30 - T09:15; a", nil)
	if !e.End.Equal(local(2026, 10, 16, 9, 15, 0)) {
		t.Errorf("end with no date: %v", e.End)
	}
	// A start with no date is on the active date.
	e = isoEntry(t, "2026-10-16", "T08:30 - 2026-10-17T01:00; a", nil)
	if !e.Start.Equal(local(2026, 10, 16, 8, 30, 0)) || !e.End.Equal(local(2026, 10, 17, 1, 0, 0)) {
		t.Errorf("start on the active date: %v to %v", e.Start, e.End)
	}
}

func TestISOEntryErrors(t *testing.T) {
	for line, day := range map[string]string{
		"T08:30 - T09:15; a":                     "",     // no date to put it on
		"T08:30 - T09:15; a ":                    "nope", // nor an invalid one
		"2026-10-16T23:30 - T00:15; a":           "",     // ends before it starts; the end's date must be written
		"T25:00 - T26:00; a":                     "2026-10-16",
		"T08:61 - T09:15; a":                     "2026-10-16",
		"T08:30:61 - T09:15; a":                  "2026-10-16",
		"T24:30 - T24:45; a":                     "2026-10-16",
		"2026-02-30T08:30 - 2026-02-30T09:00; a": "",
		"2026-13-01T08:30 - 2026-13-01T09:00; a": "",
		"T08:30+25:00 - T09:15+25:00; a":         "2026-10-16",
		"T08:30-08:61 - T09:15; a":               "2026-10-16",
	} {
		if e, err := ParseEntryAfter(day, line, nil); err == nil {
			t.Errorf("%q on %q: parsed as %v to %v", line, day, e.Start, e.End)
		} else if strings.TrimSpace(err.Error()) == "" {
			t.Errorf("%q: the error is empty", line)
		}
	}
}
