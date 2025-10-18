package tik

import (
	"fmt"
	"strings"
	"time"
)

// *****************************************************************************
// ================================ TIME RANGES ================================
// *****************************************************************************

// TimeRange struct for easy collection / comparison of any two time.Time values.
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

// MaximizeTimeRange returns a new TimeRange from the provided range with the
// newest time being set to the end of the day, and oldest being set to day start.
// Useful when you want newest & oldest times to be inclusive.
func MaximizeRangeBoundaries(tr TimeRange) TimeRange {
	return TimeRange{
		Newest: ToDayEnd(tr.Newest),
		Oldest: ToDayStart(tr.Oldest),
		Label:  tr.Label,
	}
}

// MinimizeTimeRange returns a new TimeRange from the provided range with the
// newest time being set to the beginning of the next day,
// and oldest being set to end of day prior.
// Useful when you want newest & oldest times to be exclusive.
// WARNING: Should only be called on ranges that span at least 3 calendar days
// Otherwise, an inverse range will be returned (Newest < Oldest)
func MinimizeRangeBoundaries(tr TimeRange) TimeRange {
	return TimeRange{
		Newest: ToDayEnd(AddDays(tr.Newest, -1)),
		Oldest: ToDayStart(AddDays(tr.Oldest, 1)),
		Label:  tr.Label,
	}
}

// NewTimeRangeFromStrings attempts parsing two strings with provided format.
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
		return TimeRange{}, fmt.Errorf(
			"tik | failed to parse s1 %s to format %s\n error: %w",
			s1, format, err)
	}

	t2, err := time.Parse(format, s2)
	if err != nil {
		return TimeRange{}, fmt.Errorf(
			"tik | failed to parse s2 %s to format %s\n error: %w",
			s2, format, err)
	}

	return NewTimeRange(t1, t2, label), nil
}

// *****************************************************************************
// ============================== TIME BOUNDARIES ==============================
// *****************************************************************************

// ToDateStart returns a time of the provided date set to midnight (i.e Date only)
func ToDayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// ToDateEnd returns a time of the provided date set to end-of-day (Nearly midnight)
func ToDayEnd(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, t.Location())
}

// ToLastBusinessDay returns the most recent business day to the provided time.
// Optional slice of businessDays (Sun = 0, Mon = 1, etc) can be provided.
// Otherwise, default is 1-5 (M-F).
func ToLastBusinessDay(t time.Time, businessDays ...int) time.Time {
	return toBusinessDay(t, -1, businessDays...)
}

// ToNextBusinessDay returns the next business day to the provided time.
// Optional slice of businessDays (Sun = 0, Mon = 1, etc) can be provided.
// Otherwise, default is 1-5 (M-F).
func ToNextBusinessDay(t time.Time, businessDays ...int) time.Time {
	return toBusinessDay(t, 1, businessDays...)
}

// IsBusinessDay returns true if provided time is found in slice of businessDays
// Optional slice of businessDays (Sun = 0, Mon = 1, etc) can be provided.
// Otherwise, default is 1-5 (M-F).
func IsBusinessDay(t time.Time, businessDays ...int) bool {
	if len(businessDays) == 0 {
		businessDays = []int{
			int(time.Monday),
			int(time.Tuesday),
			int(time.Wednesday),
			int(time.Thursday),
			int(time.Friday),
		}
	}

	for _, d := range businessDays {
		if d == int(t.Weekday()) {
			return true
		}
	}

	return false
}

// toBusinessDay finds the next or previous business day from the provided time.
// Increments or decrements the day based on operator provided by caller.
func toBusinessDay(t time.Time, operator int, businessDays ...int) time.Time {
	var result time.Time

	// Declare default weekdays if none provided
	if len(businessDays) == 0 {
		businessDays = []int{
			int(time.Monday),
			int(time.Tuesday),
			int(time.Wednesday),
			int(time.Thursday),
			int(time.Friday),
		}
	}

	// Create map for O(1) lookup
	businessDaysMap := make(map[int]bool)
	for _, d := range businessDays {
		businessDaysMap[d] = true
	}

	// Move the day forward or back, so as not to return the same day
	// if t.Weekday is already a businessDay
	t = AddDays(t, operator)

	for {
		// Get the int value for current weekday
		day := int(t.Weekday())

		// If day exists in map, set result and break
		if _, ok := businessDaysMap[day]; ok {
			result = t
			break
		}

		// Increment or decrement the day and loop again
		t = AddDays(t, operator)
	}

	return result
}

// *****************************************************************************
//  ================================= ADD TIME =================================
// *****************************************************************************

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
