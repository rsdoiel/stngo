package stngo

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The ISO 8601 forms an entry's times may take, beside the plain H:MM and
// HH:MM. A time is written as
//
//	[DATE T] CLOCK [ZONE]    or    T CLOCK [ZONE]    or    CLOCK [ZONE]
//
// where DATE is YYYY-MM-DD or YYYYMMDD, CLOCK is HH:MM, HH:MM:SS, HHMM or
// HHMMSS, and ZONE is Z or an offset: +HH:MM, +HHMM or +HH. The plain forms
// are told from these by being H:MM or HH:MM with nothing else; they alone are
// guessed at for morning and afternoon.
const (
	isoDatePattern  = `(?:[0-9]{4}-[0-9]{2}-[0-9]{2}|[0-9]{8})`
	isoClockPattern = `(?:[0-9]{2}:[0-9]{2}(?::[0-9]{2})?|[0-9]{4}(?:[0-9]{2})?)`
	isoZonePattern  = `(?:Z|[+-][0-9]{2}(?::?[0-9]{2})?)`
	plainPattern    = `(?:[0-2][0-9]:[0-6][0-9]|[0-9]:[0-6][0-9])`
	// timePattern is one time of an entry's range.
	timePattern = `(?:` + isoDatePattern + `T` + isoClockPattern + isoZonePattern + `?` +
		`|T?` + isoClockPattern + isoZonePattern + `?` +
		`|` + plainPattern + `)`
)

var (
	basicDateRE = regexp.MustCompile(`^[0-9]{4}(?:0[1-9]|1[0-2])(?:0[1-9]|[12][0-9]|3[01])$`)
	plainTimeRE = regexp.MustCompile(`^[0-9]{1,2}:[0-9]{2}$`)
	isoClockRE  = regexp.MustCompile(`^(?:([0-9]{2}):([0-9]{2})(?::([0-9]{2}))?|([0-9]{2})([0-9]{2})([0-9]{2})?)$`)
	isoZoneRE   = regexp.MustCompile(`^(?:Z|([+-])([0-9]{2})(?::?([0-9]{2}))?)$`)
)

// isoTime is one parsed time of an entry's range.
type isoTime struct {
	plain   bool           // H:MM or HH:MM, which is guessed at; the others are as written
	date    string         // YYYY-MM-DD, or "" when the time carries no date
	h, m, s int            // the clock; 24:00:00 is the end of the day
	loc     *time.Location // the zone written, or nil when there is none
}

// parseISODate reads YYYY-MM-DD or YYYYMMDD and returns YYYY-MM-DD.
func parseISODate(value string) (string, error) {
	layout := DateFmt
	if !strings.Contains(value, "-") {
		layout = "20060102"
	}
	d, err := time.Parse(layout, value)
	if err != nil {
		return "", fmt.Errorf("[%s] is not a date: %v", value, err)
	}
	return d.Format(DateFmt), nil
}

// parseZone reads Z or an offset and returns the zone it names.
func parseZone(value string) (*time.Location, error) {
	m := isoZoneRE.FindStringSubmatch(value)
	if m == nil {
		return nil, fmt.Errorf("[%s] is not a time zone", value)
	}
	if value == "Z" {
		return time.UTC, nil
	}
	hours, _ := strconv.Atoi(m[2])
	minutes, _ := strconv.Atoi(m[3])
	if hours > 23 || minutes > 59 {
		return nil, fmt.Errorf("time zone [%s] is out of range", value)
	}
	offset := hours*3600 + minutes*60
	if m[1] == "-" {
		offset = -offset
	}
	return time.FixedZone("", offset), nil
}

// parseTimeToken reads one time of an entry's range: a plain H:MM or HH:MM, or
// an ISO 8601 time with the date, the T, and the zone it may carry.
func parseTimeToken(token string) (isoTime, error) {
	token = strings.TrimSpace(token)
	if plainTimeRE.MatchString(token) {
		h, m, err := parseClock(token)
		return isoTime{plain: true, h: h, m: m}, err
	}
	var t isoTime
	rest := token
	if i := strings.IndexByte(rest, 'T'); i >= 0 {
		if i > 0 {
			date, err := parseISODate(rest[:i])
			if err != nil {
				return t, err
			}
			t.date = date
		}
		rest = rest[i+1:]
	}
	if i := strings.IndexAny(rest, "Z+-"); i >= 0 {
		loc, err := parseZone(rest[i:])
		if err != nil {
			return t, err
		}
		t.loc, rest = loc, rest[:i]
	}
	m := isoClockRE.FindStringSubmatch(rest)
	if m == nil {
		return t, fmt.Errorf("[%s] is not a time", token)
	}
	// The colon form is groups 1 to 3, the basic form 4 to 6.
	parts := m[1:4]
	if m[1] == "" {
		parts = m[4:7]
	}
	t.h, _ = strconv.Atoi(parts[0])
	t.m, _ = strconv.Atoi(parts[1])
	t.s, _ = strconv.Atoi(parts[2])
	if t.m > 59 || t.s > 59 || t.h > 24 || (t.h == 24 && (t.m != 0 || t.s != 0)) {
		return t, fmt.Errorf("parsing time %q: hour, minute or second out of range", token)
	}
	return t, nil
}

// at is the time on a day (YYYY-MM-DD) in a zone. time.Date normalizes 24:00
// to midnight of the next day.
func (t isoTime) at(day string, loc *time.Location) (time.Time, error) {
	d, err := time.ParseInLocation(DateFmt, day, loc)
	if err != nil {
		return time.Time{}, err
	}
	y, mo, dd := d.Date()
	return time.Date(y, mo, dd, t.h, t.m, t.s, 0, loc), nil
}

// parseISORange turns the two times of an entry, at least one of them ISO, into
// times. Each is as written: nothing is guessed. A time with no date is on the
// active date; an end with no date is on the start's date. A time with no zone
// is local, and an end with no zone is in the start's zone.
func parseISORange(activeDate string, a, b isoTime) (time.Time, time.Time, error) {
	day := a.date
	if day == "" {
		if !IsDateLine(activeDate) {
			return time.Time{}, time.Time{}, errors.New("an entry with no date of its own needs a date line before it")
		}
		day = ParseDateLine(activeDate)
	}
	loc := a.loc
	if loc == nil {
		loc = time.Local
	}
	start, err := a.at(day, loc)
	if err != nil {
		return start, start, err
	}
	endDay, endLoc := b.date, b.loc
	if endDay == "" {
		endDay = day
	}
	if endLoc == nil {
		endLoc = loc
	}
	end, err := b.at(endDay, endLoc)
	if err != nil {
		return start, end, err
	}
	if end.Before(start) {
		return start, end, errors.New("the entry ends before it starts; write the date of the end to cross midnight")
	}
	return start, end, nil
}
