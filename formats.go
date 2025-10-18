package tik

import (
	"fmt"
	"strings"
	"time"
)

// *****************************************************************************
// ============================== FORMAT STRUCTS ===============================
// *****************************************************************************

// DateFormats groups variations of a date pattern
type DateFormats struct {
	DateOnly       string // Date only
	DateTime       string // Date with time (HH:MM:SS)
	DateTimeMillis string // Date with time and milliseconds
	DateTimeMicros string // Date with time and microseconds
	DateTimeNanos  string // Date with time and nanoseconds
}

// TimeFormats groups time-only patterns
type TimeFormats struct {
	Hour24        string // 15:04
	Hour24Seconds string // 15:04:05
	Hour24Millis  string // 15:04:05.000
	Hour24Micros  string // 15:04:05.000000
	Hour24Nanos   string // 15:04:05.000000000
	Hour12        string // 3:04PM
	Hour12Seconds string // 3:04:05PM
	Hour12Millis  string // 3:04:05.000PM
	Kitchen       string // 3:04PM (stdlib alias)
}

// SlashFormats groups slash-separated date formats
type SlashFormats struct {
	YYYYMMDD DateFormats // 2006/01/02
	DDMMYYYY DateFormats // 02/01/2006
	MMDDYYYY DateFormats // 01/02/2006 (US format)
	YYYYMD   DateFormats // 2006/1/2 (no leading zeros)
	DDMYYYY  DateFormats // 2/1/2006 (no leading zeros)
	MDDYYYY  DateFormats // 1/2/2006 (no leading zeros)
}

// DashFormats groups dash-separated date formats
type DashFormats struct {
	YYYYMMDD DateFormats // 2006-01-02
	DDMMYYYY DateFormats // 02-01-2006
	MMDDYYYY DateFormats // 01-02-2006
	YYYYMD   DateFormats // 2006-1-2 (no leading zeros)
	DDMYYYY  DateFormats // 2-1-2006 (no leading zeros)
	MDDYYYY  DateFormats // 1-2-2006 (no leading zeros)
}

// DotFormats groups dot-separated date formats (common in Europe)
type DotFormats struct {
	DDMMYYYY DateFormats // 02.01.2006
	YYYYMMDD DateFormats // 2006.01.02
	DDMYYYY  DateFormats // 2.1.2006 (no leading zeros)
}

// CompactFormats groups formats without separators
type CompactFormats struct {
	YYYYMMDD     DateFormats // 20060102
	HHMMSS       string      // 150405
	HHMMSSMillis string      // 150405000
}

// ISO8601Formats groups ISO 8601 compliant formats
type ISO8601Formats struct {
	Basic          string // 20060102T150405Z0700 (basic format)
	Extended       string // 2006-01-02T15:04:05Z0700 (extended format)
	ExtendedMillis string // 2006-01-02T15:04:05.000Z0700
	ExtendedMicros string // 2006-01-02T15:04:05.000000Z0700
	ExtendedNanos  string // 2006-01-02T15:04:05.000000000Z0700
	DateOnly       string // 2006-01-02
	TimeOnly       string // 15:04:05
	WeekDate       string // 2006-W01-1 (year-week-day)
	OrdinalDate    string // 2006-002 (year-dayofyear)
}

// RFC3339Formats groups RFC 3339 compliant formats
type RFC3339Formats struct {
	Full     string // 2006-01-02T15:04:05Z07:00 (stdlib RFC3339)
	Millis   string // 2006-01-02T15:04:05.000Z07:00
	Micros   string // 2006-01-02T15:04:05.000000Z07:00
	Nanos    string // 2006-01-02T15:04:05.000000000Z07:00 (stdlib RFC3339Nano)
	DateOnly string // 2006-01-02
}

// UnixFormats groups Unix-style timestamp formats
type UnixFormats struct {
	Date        string // Mon Jan _2 15:04:05 MST 2006 (stdlib UnixDate)
	ANSIC       string // Mon Jan _2 15:04:05 2006 (stdlib ANSIC)
	Stamp       string // Jan _2 15:04:05 (stdlib Stamp)
	StampMillis string // Jan _2 15:04:05.000 (stdlib StampMilli)
	StampMicros string // Jan _2 15:04:05.000000 (stdlib StampMicro)
	StampNanos  string // Jan _2 15:04:05.000000000 (stdlib StampNano)
}

// RFCFormats groups various RFC standard formats
type RFCFormats struct {
	RFC822      string // 02 Jan 06 15:04 MST (stdlib RFC822)
	RFC822Z     string // 02 Jan 06 15:04 -0700 (stdlib RFC822Z)
	RFC850      string // Monday, 02-Jan-06 15:04:05 MST (stdlib RFC850)
	RFC1123     string // Mon, 02 Jan 2006 15:04:05 MST (stdlib RFC1123)
	RFC1123Z    string // Mon, 02 Jan 2006 15:04:05 -0700 (stdlib RFC1123Z)
	RFC3339     string // 2006-01-02T15:04:05Z07:00 (stdlib RFC3339)
	RFC3339Nano string // 2006-01-02T15:04:05.999999999Z07:00 (stdlib RFC3339Nano)
}

// SQLFormats groups database-friendly formats
type SQLFormats struct {
	DateTime       string // 2006-01-02 15:04:05
	DateTimeMillis string // 2006-01-02 15:04:05.000
	DateTimeMicros string // 2006-01-02 15:04:05.000000
	DateOnly       string // 2006-01-02
	TimeOnly       string // 15:04:05
}

// HumanFormats groups human-readable formats
type HumanFormats struct {
	Long           string // Monday, January 2, 2006
	LongWithTime   string // Monday, January 2, 2006 at 3:04:05 PM
	Medium         string // Jan 2, 2006
	MediumWithTime string // Jan 2, 2006, 3:04 PM
	Short          string // 1/2/06
	ShortWithTime  string // 1/2/06, 3:04 PM
	MonthDay       string // January 2
	MonthYear      string // January 2006
	YearOnly       string // 2006
}

// LogFormats groups formats commonly used in logging
type LogFormats struct {
	Standard       string // 2006/01/02 15:04:05
	StandardMillis string // 2006/01/02 15:04:05.000
	Compact        string // 20060102-150405
	CompactMillis  string // 20060102-150405.000
	ISO8601        string // 2006-01-02T15:04:05Z0700
}

// FormatsType is the top-level organizer for all format patterns
type FormatsType struct {
	Slashes SlashFormats
	Dashes  DashFormats
	Dots    DotFormats
	Compact CompactFormats
	ISO8601 ISO8601Formats
	RFC3339 RFC3339Formats
	Unix    UnixFormats
	RFC     RFCFormats
	SQL     SQLFormats
	Human   HumanFormats
	Log     LogFormats
	Time    TimeFormats
}

// *****************************************************************************
// ============================== DEFINE FORMATS ===============================
// *****************************************************************************

// Format provides organized access to common date/time format strings.
// Use with time.Format() or time.Parse().
//
// Example:
//
//	t.Format(tik.Format.Slashes.YYYYMMDD.DateOnly)       // "2024/10/17"
//	t.Format(tik.Format.ISO8601.ExtendedMillis)          // "2024-10-17T15:30:45.123-0400"
//	t.Format(tik.Format.Human.Long)                      // "Thursday, October 17, 2024"
var Format = FormatsType{
	Slashes: SlashFormats{
		YYYYMMDD: DateFormats{
			DateOnly:       "2006/01/02",
			DateTime:       "2006/01/02 15:04:05",
			DateTimeMillis: "2006/01/02 15:04:05.000",
			DateTimeMicros: "2006/01/02 15:04:05.000000",
			DateTimeNanos:  "2006/01/02 15:04:05.000000000",
		},
		DDMMYYYY: DateFormats{
			DateOnly:       "02/01/2006",
			DateTime:       "02/01/2006 15:04:05",
			DateTimeMillis: "02/01/2006 15:04:05.000",
			DateTimeMicros: "02/01/2006 15:04:05.000000",
			DateTimeNanos:  "02/01/2006 15:04:05.000000000",
		},
		MMDDYYYY: DateFormats{
			DateOnly:       "01/02/2006",
			DateTime:       "01/02/2006 15:04:05",
			DateTimeMillis: "01/02/2006 15:04:05.000",
			DateTimeMicros: "01/02/2006 15:04:05.000000",
			DateTimeNanos:  "01/02/2006 15:04:05.000000000",
		},
		YYYYMD: DateFormats{
			DateOnly:       "2006/1/2",
			DateTime:       "2006/1/2 15:04:05",
			DateTimeMillis: "2006/1/2 15:04:05.000",
			DateTimeMicros: "2006/1/2 15:04:05.000000",
			DateTimeNanos:  "2006/1/2 15:04:05.000000000",
		},
		DDMYYYY: DateFormats{
			DateOnly:       "2/1/2006",
			DateTime:       "2/1/2006 15:04:05",
			DateTimeMillis: "2/1/2006 15:04:05.000",
			DateTimeMicros: "2/1/2006 15:04:05.000000",
			DateTimeNanos:  "2/1/2006 15:04:05.000000000",
		},
		MDDYYYY: DateFormats{
			DateOnly:       "1/2/2006",
			DateTime:       "1/2/2006 15:04:05",
			DateTimeMillis: "1/2/2006 15:04:05.000",
			DateTimeMicros: "1/2/2006 15:04:05.000000",
			DateTimeNanos:  "1/2/2006 15:04:05.000000000",
		},
	},

	Dashes: DashFormats{
		YYYYMMDD: DateFormats{
			DateOnly:       "2006-01-02",
			DateTime:       "2006-01-02 15:04:05",
			DateTimeMillis: "2006-01-02 15:04:05.000",
			DateTimeMicros: "2006-01-02 15:04:05.000000",
			DateTimeNanos:  "2006-01-02 15:04:05.000000000",
		},
		DDMMYYYY: DateFormats{
			DateOnly:       "02-01-2006",
			DateTime:       "02-01-2006 15:04:05",
			DateTimeMillis: "02-01-2006 15:04:05.000",
			DateTimeMicros: "02-01-2006 15:04:05.000000",
			DateTimeNanos:  "02-01-2006 15:04:05.000000000",
		},
		MMDDYYYY: DateFormats{
			DateOnly:       "01-02-2006",
			DateTime:       "01-02-2006 15:04:05",
			DateTimeMillis: "01-02-2006 15:04:05.000",
			DateTimeMicros: "01-02-2006 15:04:05.000000",
			DateTimeNanos:  "01-02-2006 15:04:05.000000000",
		},
		YYYYMD: DateFormats{
			DateOnly:       "2006-1-2",
			DateTime:       "2006-1-2 15:04:05",
			DateTimeMillis: "2006-1-2 15:04:05.000",
			DateTimeMicros: "2006-1-2 15:04:05.000000",
			DateTimeNanos:  "2006-1-2 15:04:05.000000000",
		},
		DDMYYYY: DateFormats{
			DateOnly:       "2-1-2006",
			DateTime:       "2-1-2006 15:04:05",
			DateTimeMillis: "2-1-2006 15:04:05.000",
			DateTimeMicros: "2-1-2006 15:04:05.000000",
			DateTimeNanos:  "2-1-2006 15:04:05.000000000",
		},
		MDDYYYY: DateFormats{
			DateOnly:       "1-2-2006",
			DateTime:       "1-2-2006 15:04:05",
			DateTimeMillis: "1-2-2006 15:04:05.000",
			DateTimeMicros: "1-2-2006 15:04:05.000000",
			DateTimeNanos:  "1-2-2006 15:04:05.000000000",
		},
	},

	Dots: DotFormats{
		DDMMYYYY: DateFormats{
			DateOnly:       "02.01.2006",
			DateTime:       "02.01.2006 15:04:05",
			DateTimeMillis: "02.01.2006 15:04:05.000",
			DateTimeMicros: "02.01.2006 15:04:05.000000",
			DateTimeNanos:  "02.01.2006 15:04:05.000000000",
		},
		YYYYMMDD: DateFormats{
			DateOnly:       "2006.01.02",
			DateTime:       "2006.01.02 15:04:05",
			DateTimeMillis: "2006.01.02 15:04:05.000",
			DateTimeMicros: "2006.01.02 15:04:05.000000",
			DateTimeNanos:  "2006.01.02 15:04:05.000000000",
		},
		DDMYYYY: DateFormats{
			DateOnly:       "2.1.2006",
			DateTime:       "2.1.2006 15:04:05",
			DateTimeMillis: "2.1.2006 15:04:05.000",
			DateTimeMicros: "2.1.2006 15:04:05.000000",
			DateTimeNanos:  "2.1.2006 15:04:05.000000000",
		},
	},

	Compact: CompactFormats{
		YYYYMMDD: DateFormats{
			DateOnly:       "20060102",
			DateTime:       "20060102150405",
			DateTimeMillis: "20060102150405000",
			DateTimeMicros: "20060102150405000000",
			DateTimeNanos:  "20060102150405000000000",
		},
		HHMMSS:       "150405",
		HHMMSSMillis: "150405.000",
	},

	ISO8601: ISO8601Formats{
		Basic:          "20060102T150405Z0700",
		Extended:       "2006-01-02T15:04:05Z0700",
		ExtendedMillis: "2006-01-02T15:04:05.000Z0700",
		ExtendedMicros: "2006-01-02T15:04:05.000000Z0700",
		ExtendedNanos:  "2006-01-02T15:04:05.000000000Z0700",
		DateOnly:       "2006-01-02",
		TimeOnly:       "15:04:05",
		WeekDate:       "2006-W01-1",
		OrdinalDate:    "2006-002",
	},

	RFC3339: RFC3339Formats{
		Full:     "2006-01-02T15:04:05Z07:00",
		Millis:   "2006-01-02T15:04:05.000Z07:00",
		Micros:   "2006-01-02T15:04:05.000000Z07:00",
		Nanos:    "2006-01-02T15:04:05.000000000Z07:00",
		DateOnly: "2006-01-02",
	},

	Unix: UnixFormats{
		Date:        "Mon Jan _2 15:04:05 MST 2006",
		ANSIC:       "Mon Jan _2 15:04:05 2006",
		Stamp:       "Jan _2 15:04:05",
		StampMillis: "Jan _2 15:04:05.000",
		StampMicros: "Jan _2 15:04:05.000000",
		StampNanos:  "Jan _2 15:04:05.000000000",
	},

	RFC: RFCFormats{
		RFC822:      "02 Jan 06 15:04 MST",
		RFC822Z:     "02 Jan 06 15:04 -0700",
		RFC850:      "Monday, 02-Jan-06 15:04:05 MST",
		RFC1123:     "Mon, 02 Jan 2006 15:04:05 MST",
		RFC1123Z:    "Mon, 02 Jan 2006 15:04:05 -0700",
		RFC3339:     "2006-01-02T15:04:05Z07:00",
		RFC3339Nano: "2006-01-02T15:04:05.999999999Z07:00",
	},

	SQL: SQLFormats{
		DateTime:       "2006-01-02 15:04:05",
		DateTimeMillis: "2006-01-02 15:04:05.000",
		DateTimeMicros: "2006-01-02 15:04:05.000000",
		DateOnly:       "2006-01-02",
		TimeOnly:       "15:04:05",
	},

	Human: HumanFormats{
		Long:           "Monday, January 2, 2006",
		LongWithTime:   "Monday, January 2, 2006 at 3:04:05 PM",
		Medium:         "Jan 2, 2006",
		MediumWithTime: "Jan 2, 2006, 3:04 PM",
		Short:          "1/2/06",
		ShortWithTime:  "1/2/06, 3:04 PM",
		MonthDay:       "January 2",
		MonthYear:      "January 2006",
		YearOnly:       "2006",
	},

	Log: LogFormats{
		Standard:       "2006/01/02 15:04:05",
		StandardMillis: "2006/01/02 15:04:05.000",
		Compact:        "20060102-150405",
		CompactMillis:  "20060102-150405.000",
		ISO8601:        "2006-01-02T15:04:05Z0700",
	},

	Time: TimeFormats{
		Hour24:        "15:04",
		Hour24Seconds: "15:04:05",
		Hour24Millis:  "15:04:05.000",
		Hour24Micros:  "15:04:05.000000",
		Hour24Nanos:   "15:04:05.000000000",
		Hour12:        "3:04PM",
		Hour12Seconds: "3:04:05PM",
		Hour12Millis:  "3:04:05.000PM",
		Kitchen:       "3:04PM",
	},
}

// *****************************************************************************
// ============================== DETECT FORMATS ===============================
// *****************************************************************************

// FormatMatch represents a successful parse result
type FormatMatch struct {
	Format      string    // The format string used (e.g., "2006-01-02")
	Name        string    // Human-readable name (e.g., "ISO8601 Date Only")
	ParsedValue time.Time // The parsed time value
}

// DetectSharedFormats attempts to find formats that can successfully parse
// all of the given input strings. If no shared matches are found, or if any
// one inputs has no parsable formats, an error is returned
func DetectSharedFormats(inputs []string) ([]FormatMatch, error) {
	if len(inputs) == 0 {
		return nil, nil
	}

	// Get formats for first input as starting candidates
	sharedFormats, err := DetectFormats(inputs[0])
	if err != nil {
		return nil, err
	}

	// For each remaining input, keep only formats that work for it too
	for i := 1; i < len(inputs); i++ {
		// Get parsable formats for current input
		possibleFormats, err := DetectFormats(inputs[i])
		if err != nil {
			return nil, err
		}

		// Create map for O(1) lookup
		formatSet := make(map[string]bool)
		for _, f := range possibleFormats {
			formatSet[f.Format] = true
		}

		// Filter sharedFormats to only keep formats that exist in current input
		filtered := make([]FormatMatch, 0, len(sharedFormats))
		for _, f := range sharedFormats {
			// Check formats from sharedInputs against parsable
			// formats for the current input
			if formatSet[f.Format] {
				filtered = append(filtered, f)
			}
		}

		// Update sharedFormats to only the formats we found in common
		sharedFormats = filtered

		// Early exit if no shared formats remain
		if len(sharedFormats) == 0 {
			return nil, fmt.Errorf("tik | no common parsable across %d input values", len(inputs))
		}
	}

	return sharedFormats, nil
}

// DetectFormats attempts to detect all possible time formats for the given string.
// Returns a slice of FormatMatch containing all formats that successfully parse the input.
// Returns an error only if no formats match at all.
func DetectFormats(input string) ([]FormatMatch, error) {
	input = strings.TrimSpace(input)

	// Define format candidates with their names
	type candidate struct {
		format string
		name   string
	}

	candidates := []candidate{
		// RFC and ISO formats (very specific with T separator and timezone)
		{Format.RFC3339.Nanos, "RFC3339 with Nanoseconds"},
		{Format.RFC3339.Micros, "RFC3339 with Microseconds"},
		{Format.RFC3339.Millis, "RFC3339 with Milliseconds"},
		{Format.RFC3339.Full, "RFC3339"},
		{Format.ISO8601.ExtendedNanos, "ISO8601 Extended with Nanoseconds"},
		{Format.ISO8601.ExtendedMicros, "ISO8601 Extended with Microseconds"},
		{Format.ISO8601.ExtendedMillis, "ISO8601 Extended with Milliseconds"},
		{Format.ISO8601.Extended, "ISO8601 Extended"},
		{Format.ISO8601.Basic, "ISO8601 Basic"},
		{Format.RFC.RFC3339Nano, "RFC3339Nano (stdlib)"},
		{Format.RFC.RFC3339, "RFC3339 (stdlib)"},
		{Format.RFC.RFC1123Z, "RFC1123Z"},
		{Format.RFC.RFC1123, "RFC1123"},
		{Format.RFC.RFC850, "RFC850"},
		{Format.RFC.RFC822Z, "RFC822Z"},
		{Format.RFC.RFC822, "RFC822"},

		// Unix formats
		{Format.Unix.Date, "Unix Date"},
		{Format.Unix.ANSIC, "ANSI C"},
		{Format.Unix.StampNanos, "Unix Stamp with Nanoseconds"},
		{Format.Unix.StampMicros, "Unix Stamp with Microseconds"},
		{Format.Unix.StampMillis, "Unix Stamp with Milliseconds"},
		{Format.Unix.Stamp, "Unix Stamp"},

		// Human readable formats
		{Format.Human.LongWithTime, "Long Date with Time"},
		{Format.Human.Long, "Long Date"},
		{Format.Human.MediumWithTime, "Medium Date with Time"},
		{Format.Human.Medium, "Medium Date"},
		{Format.Human.ShortWithTime, "Short Date with Time"},
		{Format.Human.Short, "Short Date"},
		{Format.Human.MonthYear, "Month and Year"},
		{Format.Human.MonthDay, "Month and Day"},
		{Format.Human.YearOnly, "Year Only"},

		// SQL formats
		{Format.SQL.DateTimeMicros, "SQL DateTime with Microseconds"},
		{Format.SQL.DateTimeMillis, "SQL DateTime with Milliseconds"},
		{Format.SQL.DateTime, "SQL DateTime"},

		// Log formats
		{Format.Log.CompactMillis, "Log Compact with Milliseconds"},
		{Format.Log.Compact, "Log Compact"},
		{Format.Log.StandardMillis, "Log Standard with Milliseconds"},
		{Format.Log.Standard, "Log Standard"},
		{Format.Log.ISO8601, "Log ISO8601"},

		// Compact formats (no separators)
		{Format.Compact.YYYYMMDD.DateTimeNanos, "Compact YYYYMMDD DateTime with Nanoseconds"},
		{Format.Compact.YYYYMMDD.DateTimeMicros, "Compact YYYYMMDD DateTime with Microseconds"},
		{Format.Compact.YYYYMMDD.DateTimeMillis, "Compact YYYYMMDD DateTime with Milliseconds"},
		{Format.Compact.YYYYMMDD.DateTime, "Compact YYYYMMDD DateTime"},
		{Format.Compact.YYYYMMDD.DateOnly, "Compact YYYYMMDD Date Only"},
		{Format.Compact.HHMMSSMillis, "Compact Time with Milliseconds"},
		{Format.Compact.HHMMSS, "Compact Time"},

		// Dash-separated formats (ISO-like)
		{Format.Dashes.YYYYMMDD.DateTimeNanos, "YYYY-MM-DD DateTime with Nanoseconds"},
		{Format.Dashes.YYYYMMDD.DateTimeMicros, "YYYY-MM-DD DateTime with Microseconds"},
		{Format.Dashes.YYYYMMDD.DateTimeMillis, "YYYY-MM-DD DateTime with Milliseconds"},
		{Format.Dashes.YYYYMMDD.DateTime, "YYYY-MM-DD DateTime"},
		{Format.Dashes.YYYYMMDD.DateOnly, "YYYY-MM-DD Date Only"},
		{Format.Dashes.DDMMYYYY.DateTimeNanos, "DD-MM-YYYY DateTime with Nanoseconds"},
		{Format.Dashes.DDMMYYYY.DateTimeMicros, "DD-MM-YYYY DateTime with Microseconds"},
		{Format.Dashes.DDMMYYYY.DateTimeMillis, "DD-MM-YYYY DateTime with Milliseconds"},
		{Format.Dashes.DDMMYYYY.DateTime, "DD-MM-YYYY DateTime"},
		{Format.Dashes.DDMMYYYY.DateOnly, "DD-MM-YYYY Date Only"},
		{Format.Dashes.MMDDYYYY.DateTimeNanos, "MM-DD-YYYY DateTime with Nanoseconds (US)"},
		{Format.Dashes.MMDDYYYY.DateTimeMicros, "MM-DD-YYYY DateTime with Microseconds (US)"},
		{Format.Dashes.MMDDYYYY.DateTimeMillis, "MM-DD-YYYY DateTime with Milliseconds (US)"},
		{Format.Dashes.MMDDYYYY.DateTime, "MM-DD-YYYY DateTime (US)"},
		{Format.Dashes.MMDDYYYY.DateOnly, "MM-DD-YYYY Date Only (US)"},
		{Format.Dashes.YYYYMD.DateTimeNanos, "YYYY-M-D DateTime with Nanoseconds"},
		{Format.Dashes.YYYYMD.DateTimeMicros, "YYYY-M-D DateTime with Microseconds"},
		{Format.Dashes.YYYYMD.DateTimeMillis, "YYYY-M-D DateTime with Milliseconds"},
		{Format.Dashes.YYYYMD.DateTime, "YYYY-M-D DateTime"},
		{Format.Dashes.YYYYMD.DateOnly, "YYYY-M-D Date Only"},
		{Format.Dashes.DDMYYYY.DateTimeNanos, "D-M-YYYY DateTime with Nanoseconds"},
		{Format.Dashes.DDMYYYY.DateTimeMicros, "D-M-YYYY DateTime with Microseconds"},
		{Format.Dashes.DDMYYYY.DateTimeMillis, "D-M-YYYY DateTime with Milliseconds"},
		{Format.Dashes.DDMYYYY.DateTime, "D-M-YYYY DateTime"},
		{Format.Dashes.DDMYYYY.DateOnly, "D-M-YYYY Date Only"},
		{Format.Dashes.MDDYYYY.DateTimeNanos, "M-D-YYYY DateTime with Nanoseconds (US)"},
		{Format.Dashes.MDDYYYY.DateTimeMicros, "M-D-YYYY DateTime with Microseconds (US)"},
		{Format.Dashes.MDDYYYY.DateTimeMillis, "M-D-YYYY DateTime with Milliseconds (US)"},
		{Format.Dashes.MDDYYYY.DateTime, "M-D-YYYY DateTime (US)"},
		{Format.Dashes.MDDYYYY.DateOnly, "M-D-YYYY Date Only (US)"},

		// Slash-separated formats
		{Format.Slashes.YYYYMMDD.DateTimeNanos, "YYYY/MM/DD DateTime with Nanoseconds"},
		{Format.Slashes.YYYYMMDD.DateTimeMicros, "YYYY/MM/DD DateTime with Microseconds"},
		{Format.Slashes.YYYYMMDD.DateTimeMillis, "YYYY/MM/DD DateTime with Milliseconds"},
		{Format.Slashes.YYYYMMDD.DateTime, "YYYY/MM/DD DateTime"},
		{Format.Slashes.YYYYMMDD.DateOnly, "YYYY/MM/DD Date Only"},
		{Format.Slashes.DDMMYYYY.DateTimeNanos, "DD/MM/YYYY DateTime with Nanoseconds"},
		{Format.Slashes.DDMMYYYY.DateTimeMicros, "DD/MM/YYYY DateTime with Microseconds"},
		{Format.Slashes.DDMMYYYY.DateTimeMillis, "DD/MM/YYYY DateTime with Milliseconds"},
		{Format.Slashes.DDMMYYYY.DateTime, "DD/MM/YYYY DateTime"},
		{Format.Slashes.DDMMYYYY.DateOnly, "DD/MM/YYYY Date Only"},
		{Format.Slashes.MMDDYYYY.DateTimeNanos, "MM/DD/YYYY DateTime with Nanoseconds (US)"},
		{Format.Slashes.MMDDYYYY.DateTimeMicros, "MM/DD/YYYY DateTime with Microseconds (US)"},
		{Format.Slashes.MMDDYYYY.DateTimeMillis, "MM/DD/YYYY DateTime with Milliseconds (US)"},
		{Format.Slashes.MMDDYYYY.DateTime, "MM/DD/YYYY DateTime (US)"},
		{Format.Slashes.MMDDYYYY.DateOnly, "MM/DD/YYYY Date Only (US)"},
		{Format.Slashes.YYYYMD.DateTimeNanos, "YYYY/M/D DateTime with Nanoseconds"},
		{Format.Slashes.YYYYMD.DateTimeMicros, "YYYY/M/D DateTime with Microseconds"},
		{Format.Slashes.YYYYMD.DateTimeMillis, "YYYY/M/D DateTime with Milliseconds"},
		{Format.Slashes.YYYYMD.DateTime, "YYYY/M/D DateTime"},
		{Format.Slashes.YYYYMD.DateOnly, "YYYY/M/D Date Only"},
		{Format.Slashes.DDMYYYY.DateTimeNanos, "D/M/YYYY DateTime with Nanoseconds"},
		{Format.Slashes.DDMYYYY.DateTimeMicros, "D/M/YYYY DateTime with Microseconds"},
		{Format.Slashes.DDMYYYY.DateTimeMillis, "D/M/YYYY DateTime with Milliseconds"},
		{Format.Slashes.DDMYYYY.DateTime, "D/M/YYYY DateTime"},
		{Format.Slashes.DDMYYYY.DateOnly, "D/M/YYYY Date Only"},
		{Format.Slashes.MDDYYYY.DateTimeNanos, "M/D/YYYY DateTime with Nanoseconds (US)"},
		{Format.Slashes.MDDYYYY.DateTimeMicros, "M/D/YYYY DateTime with Microseconds (US)"},
		{Format.Slashes.MDDYYYY.DateTimeMillis, "M/D/YYYY DateTime with Milliseconds (US)"},
		{Format.Slashes.MDDYYYY.DateTime, "M/D/YYYY DateTime (US)"},
		{Format.Slashes.MDDYYYY.DateOnly, "M/D/YYYY Date Only (US)"},

		// Dot-separated formats (European)
		{Format.Dots.DDMMYYYY.DateTimeNanos, "DD.MM.YYYY DateTime with Nanoseconds"},
		{Format.Dots.DDMMYYYY.DateTimeMicros, "DD.MM.YYYY DateTime with Microseconds"},
		{Format.Dots.DDMMYYYY.DateTimeMillis, "DD.MM.YYYY DateTime with Milliseconds"},
		{Format.Dots.DDMMYYYY.DateTime, "DD.MM.YYYY DateTime"},
		{Format.Dots.DDMMYYYY.DateOnly, "DD.MM.YYYY Date Only"},
		{Format.Dots.YYYYMMDD.DateTimeNanos, "YYYY.MM.DD DateTime with Nanoseconds"},
		{Format.Dots.YYYYMMDD.DateTimeMicros, "YYYY.MM.DD DateTime with Microseconds"},
		{Format.Dots.YYYYMMDD.DateTimeMillis, "YYYY.MM.DD DateTime with Milliseconds"},
		{Format.Dots.YYYYMMDD.DateTime, "YYYY.MM.DD DateTime"},
		{Format.Dots.YYYYMMDD.DateOnly, "YYYY.MM.DD Date Only"},
		{Format.Dots.DDMYYYY.DateTimeNanos, "D.M.YYYY DateTime with Nanoseconds"},
		{Format.Dots.DDMYYYY.DateTimeMicros, "D.M.YYYY DateTime with Microseconds"},
		{Format.Dots.DDMYYYY.DateTimeMillis, "D.M.YYYY DateTime with Milliseconds"},
		{Format.Dots.DDMYYYY.DateTime, "D.M.YYYY DateTime"},
		{Format.Dots.DDMYYYY.DateOnly, "D.M.YYYY Date Only"},

		// Time-only formats
		{Format.Time.Hour24Nanos, "24-Hour Time with Nanoseconds"},
		{Format.Time.Hour24Micros, "24-Hour Time with Microseconds"},
		{Format.Time.Hour24Millis, "24-Hour Time with Milliseconds"},
		{Format.Time.Hour24Seconds, "24-Hour Time with Seconds"},
		{Format.Time.Hour24, "24-Hour Time"},
		{Format.Time.Hour12Millis, "12-Hour Time with Milliseconds"},
		{Format.Time.Hour12Seconds, "12-Hour Time with Seconds"},
		{Format.Time.Hour12, "12-Hour Time"},
		{Format.Time.Kitchen, "Kitchen Time (12-Hour)"},

		// ISO8601 special formats
		{Format.ISO8601.DateOnly, "ISO8601 Date Only"},
		{Format.ISO8601.TimeOnly, "ISO8601 Time Only"},
		{Format.ISO8601.WeekDate, "ISO8601 Week Date"},
		{Format.ISO8601.OrdinalDate, "ISO8601 Ordinal Date"},

		// SQL simple formats
		{Format.SQL.DateOnly, "SQL Date Only"},
		{Format.SQL.TimeOnly, "SQL Time Only"},
	}

	var matches []FormatMatch

	// Try each format
	for _, c := range candidates {
		if parsed, err := time.Parse(c.format, input); err == nil {
			matches = append(matches, FormatMatch{
				Format:      c.format,
				Name:        c.name,
				ParsedValue: parsed,
			})
		}
	}

	if len(matches) == 0 {
		return nil, &time.ParseError{
			Layout:  "any known format",
			Value:   input,
			Message: "no matching format found",
		}
	}

	return matches, nil
}

// DetectFormat is a convenience function that returns first matching format.
// Use DetectFormats if you need to see all possible interpretations.
func DetectFirstParsableFormat(input string) (string, error) {
	matches, err := DetectFormats(input)
	if err != nil {
		return "", err
	}
	return matches[0].Format, nil
}
