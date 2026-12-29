package ui

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

const (
	typeDate          = "date"
	typeMonth         = "month"
	typeWeek          = "week"
	typeTime          = "time"
	typeDateTimeLocal = "datetime-local"

	daysAWeek = 7
)

var (
	writtenDate  = regexp.MustCompile(`^([0-9]{4,6})-([0-9]{2})-([0-9]{2})$`)
	writtenMonth = regexp.MustCompile(`^([0-9]{4,6})-([0-9]{2})$`)
	writtenWeek  = regexp.MustCompile(`^([0-9]{4,6})-W([0-9]{2})$`)
	writtenTime  = regexp.MustCompile(`^(?:[01][0-9]|2[0-3]):[0-5][0-9](?::[0-5][0-9](?:\.[0-9]{1,3})?)?$`)
)

// lastDay is the last that a page's dates reach, as JavaScript's.
func lastDay() time.Time { return time.Date(275760, time.September, 13, 0, 0, 0, 0, time.UTC) }

// heldValue is what the field n holds of the value v that a page gives it, in its markup, by a
// script or as it changes type: nothing where n asks for a number or a date and v writes none, as
// in Chrome. A game's field holds v as it is.
func (d *Document) heldValue(n *Node, v string) string {
	if !d.browserPage() || dom.TagOf(n) != dom.Input {
		return v
	}

	reads := true
	switch inputType(n) {
	case typeNumber:
		reads = finiteNumber(v)
	case typeDate:
		reads = isDate(v)
	case typeMonth:
		reads = isMonth(v)
	case typeWeek:
		reads = isWeek(v)
	case typeTime:
		reads = writtenTime.MatchString(v)
	case typeDateTimeLocal:
		return dateTimeIn(v)
	}
	if !reads {
		return ""
	}

	return v
}

// holdRead leaves in t, the text of the field n, what n holds of it.
func (d *Document) holdRead(n *Node, t *control.Text) {
	was := t.Value()
	if held := d.heldValue(n, was); held != was {
		t.SetValue(held)
	}
}

func finiteNumber(v string) bool {
	if !validFloat(v) {
		return false
	}
	f, err := strconv.ParseFloat(v, 64)

	return err == nil && !math.IsInf(f, 0)
}

func isDate(v string) bool {
	parts := writtenDate.FindStringSubmatch(v)
	if parts == nil {
		return false
	}
	year, month, day := whole(parts[1]), time.Month(whole(parts[2])), whole(parts[3])
	at := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	stands := at.Month() == month && at.Day() == day

	return stands && inReach(year, at)
}

func isMonth(v string) bool {
	parts := writtenMonth.FindStringSubmatch(v)
	if parts == nil {
		return false
	}
	year, month := whole(parts[1]), whole(parts[2])
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)

	return month >= 1 && month <= 12 && inReach(year, first)
}

func isWeek(v string) bool {
	parts := writtenWeek.FindStringSubmatch(v)
	if parts == nil {
		return false
	}
	year, week := whole(parts[1]), whole(parts[2])
	fourth := time.Date(year, time.January, 4, 0, 0, 0, 0, time.UTC) // always in week 1
	sinceMonday := (int(fourth.Weekday()) + daysAWeek - 1) % daysAWeek
	monday := fourth.AddDate(0, 0, (week-1)*daysAWeek-sinceMonday)
	_, last := time.Date(year, time.December, 28, 0, 0, 0, 0, time.UTC).ISOWeek()

	return week >= 1 && week <= last && inReach(year, monday)
}

// dateTimeIn is the date and time of day that v writes, in HTML's shortest form, "" where it
// writes none.
func dateTimeIn(v string) string {
	at := strings.IndexAny(v, "T ")
	if at < 0 {
		return ""
	}
	day, hour := v[:at], v[at+1:]
	if !isDate(day) || !writtenTime.MatchString(hour) {
		return ""
	}

	if upToSeconds, fraction, split := strings.Cut(hour, "."); split {
		fraction = strings.TrimRight(fraction, "0")
		hour = strings.TrimSuffix(upToSeconds+"."+fraction, ".")
	}
	const withSeconds = len("10:00:00")
	if len(hour) == withSeconds {
		hour = strings.TrimSuffix(hour, ":00")
	}

	return day + "T" + hour
}

func inReach(year int, at time.Time) bool { return year >= 1 && !at.After(lastDay()) }

// whole is the number that digits writes.
func whole(digits string) int {
	v, err := strconv.Atoi(digits)
	if err != nil {
		return 0
	}

	return v
}
