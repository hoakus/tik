package tik

import (
	"fmt"
	"strings"
	"time"
)

// ============================ TIME RANGES ============================
type TimeRange struct {
	Newest time.Time
	Oldest time.Time
	Label  string
}

// NewTimeRange returns a DateRange with the provided times sorted.
func NewTimeRange(t1, t2 time.Time, label string) TimeRange {
	if t1.Before(t2) {
		// t2 is newer, so it's Newest
		return TimeRange{
			Newest: t2,
			Oldest: t1,
			Label:  label,
		}
	}
	// t1 is newer or they are the same
	return TimeRange{
		Newest: t1,
		Oldest: t2,
		Label:  label,
	}
}

// NewTimeRangeFromStrings takes two strings and attempts to parse them with the provided format.
// Returns a sorted TimeRange on success, otherwise returns an error
func NewTimeRangeFromStrings(s1, s2 string, label, format string) (TimeRange, error) {
	s1 = strings.TrimSpace(s1)
	if s1 == "" {
		return TimeRange{}, fmt.Errorf("tik | s1 cannot be an empty string")
	}

	s2 = strings.TrimSpace(s2)
	if s2 == "" {
		return TimeRange{}, fmt.Errorf("tik | s2 cannot be an empty string")
	}

	t1, err := time.Parse(format, s1)
	if err != nil {
		return TimeRange{}, fmt.Errorf("tik | failed to parse s1 %s to format %s\n error: %w", s1, format, err)
	}

	t2, err := time.Parse(format, s2)
	if err != nil {
		return TimeRange{}, fmt.Errorf("tik | failed to parse s2 %s to format %s\n error: %w", s2, format, err)
	}

	return NewTimeRange(t1, t2, label), nil
}

//  ============================ TIME BOUNDARIES ============================

// ToDateStart returns a time of the provided date set to midnight (Similar to date only)
func ToDayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// ToDateEnd returns a time of the provided date set to end-of-day (Just before midnight)
func ToDayEnd(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, t.Location())
}

//  ============================ ADD DAYS ============================

// Add days adds the specified number of days to the provided time
// Negative values subtract days from the provided time
func AddDays(t time.Time, days int) time.Time {
	return t.AddDate(0, 0, days)
}

// Add weeks adds the specified number of weeks to the provided time
// Negative values subtract weeks from the provided time
func AddWeeks(t time.Time, weeks int) time.Time {
	return t.AddDate(0, 0, weeks*7)
}

// Add months adds the specified number of months to the provided time
// Negative values subtract months from the provided time
func AddMonths(t time.Time, months int) time.Time {
	return t.AddDate(0, months, 0)
}

// Add years adds the specified number of years to the provided time
// Negative values subtract years from the provided time
func AddYears(t time.Time, years int) time.Time {
	return t.AddDate(years, 0, 0)
}
