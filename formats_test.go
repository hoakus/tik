package tik

import (
	"testing"
	"time"
)

func TestFormats(t *testing.T) {
	// Create a test time with all components
	testTime := time.Date(2024, 10, 17, 15, 30, 45, 123456789, time.UTC)

	// Define which formats are "partial" and won't round-trip perfectly
	partialFormats := map[string]bool{
		// Date-only formats (lose time)
		"2006/01/02": true,
		"02/01/2006": true,
		"01/02/2006": true,
		"2006/1/2":   true,
		"2/1/2006":   true,
		"1/2/2006":   true,
		"2006-01-02": true,
		"02-01-2006": true,
		"01-02-2006": true,
		"2006-1-2":   true,
		"2-1-2006":   true,
		"1-2-2006":   true,
		"02.01.2006": true,
		"2006.01.02": true,
		"2.1.2006":   true,
		"20060102":   true,

		// Time-only formats (lose date) - ALL variations
		"15:04:05":           true,
		"15:04:05.000":       true, // ← ADD THIS
		"15:04:05.000000":    true, // ← ADD THIS
		"15:04:05.000000000": true, // ← ADD THIS
		"15:04":              true,
		"3:04PM":             true,
		"3:04:05PM":          true, // ← ADD THIS
		"3:04:05.000PM":      true, // ← ADD THIS
		"150405":             true,
		"150405.000":         true,

		// Formats without year
		"Jan _2 15:04:05":           true,
		"Jan _2 15:04:05.000":       true,
		"Jan _2 15:04:05.000000":    true,
		"Jan _2 15:04:05.000000000": true,
		"January 2":                 true,

		// Formats without seconds
		"02 Jan 06 15:04 MST":   true,
		"02 Jan 06 15:04 -0700": true,
		"Jan 2, 2006, 3:04 PM":  true,
		"1/2/06, 3:04 PM":       true,

		// Formats with only partial date info
		"Monday, January 2, 2006": true,
		"Jan 2, 2006":             true,
		"1/2/06":                  true,
		"January 2006":            true,
		"2006":                    true,
	}

	// Helper function to test a format
	testFormat := func(name, format string) {
		t.Run(name, func(t *testing.T) {
			// Format the time
			formatted := testTime.Format(format)

			// Parse it back
			parsed, err := time.Parse(format, formatted)
			if err != nil {
				t.Errorf("failed to parse %q with format %q:\n     error: %v", formatted, format, err)
				return
			}

			// Only validate round-trip for complete formats
			if !partialFormats[format] {
				// Compare Unix timestamps for complete formats
				if testTime.Unix() != parsed.Unix() {
					t.Errorf("time mismatch for format %q:\n     got: %d\n     expected: %d",
						format, parsed.Unix(), testTime.Unix())
					return
				}
			}

			t.Logf("Format: %q -> %q", format, formatted)
		})
	}

	// Test all Slash formats
	t.Run("Slashes", func(t *testing.T) {
		testFormat("YYYYMMDD.DateOnly", Format.Slashes.YYYYMMDD.DateOnly)
		testFormat("YYYYMMDD.DateTime", Format.Slashes.YYYYMMDD.DateTime)
		testFormat("YYYYMMDD.DateTimeMillis", Format.Slashes.YYYYMMDD.DateTimeMillis)
		testFormat("YYYYMMDD.DateTimeMicros", Format.Slashes.YYYYMMDD.DateTimeMicros)
		testFormat("YYYYMMDD.DateTimeNanos", Format.Slashes.YYYYMMDD.DateTimeNanos)

		testFormat("DDMMYYYY.DateOnly", Format.Slashes.DDMMYYYY.DateOnly)
		testFormat("DDMMYYYY.DateTime", Format.Slashes.DDMMYYYY.DateTime)
		testFormat("DDMMYYYY.DateTimeMillis", Format.Slashes.DDMMYYYY.DateTimeMillis)
		testFormat("DDMMYYYY.DateTimeMicros", Format.Slashes.DDMMYYYY.DateTimeMicros)
		testFormat("DDMMYYYY.DateTimeNanos", Format.Slashes.DDMMYYYY.DateTimeNanos)

		testFormat("MMDDYYYY.DateOnly", Format.Slashes.MMDDYYYY.DateOnly)
		testFormat("MMDDYYYY.DateTime", Format.Slashes.MMDDYYYY.DateTime)
		testFormat("MMDDYYYY.DateTimeMillis", Format.Slashes.MMDDYYYY.DateTimeMillis)
		testFormat("MMDDYYYY.DateTimeMicros", Format.Slashes.MMDDYYYY.DateTimeMicros)
		testFormat("MMDDYYYY.DateTimeNanos", Format.Slashes.MMDDYYYY.DateTimeNanos)

		testFormat("YYYYMD.DateOnly", Format.Slashes.YYYYMD.DateOnly)
		testFormat("YYYYMD.DateTime", Format.Slashes.YYYYMD.DateTime)
		testFormat("YYYYMD.DateTimeMillis", Format.Slashes.YYYYMD.DateTimeMillis)
		testFormat("YYYYMD.DateTimeMicros", Format.Slashes.YYYYMD.DateTimeMicros)
		testFormat("YYYYMD.DateTimeNanos", Format.Slashes.YYYYMD.DateTimeNanos)

		testFormat("DDMYYYY.DateOnly", Format.Slashes.DDMYYYY.DateOnly)
		testFormat("DDMYYYY.DateTime", Format.Slashes.DDMYYYY.DateTime)
		testFormat("DDMYYYY.DateTimeMillis", Format.Slashes.DDMYYYY.DateTimeMillis)
		testFormat("DDMYYYY.DateTimeMicros", Format.Slashes.DDMYYYY.DateTimeMicros)
		testFormat("DDMYYYY.DateTimeNanos", Format.Slashes.DDMYYYY.DateTimeNanos)

		testFormat("MDDYYYY.DateOnly", Format.Slashes.MDDYYYY.DateOnly)
		testFormat("MDDYYYY.DateTime", Format.Slashes.MDDYYYY.DateTime)
		testFormat("MDDYYYY.DateTimeMillis", Format.Slashes.MDDYYYY.DateTimeMillis)
		testFormat("MDDYYYY.DateTimeMicros", Format.Slashes.MDDYYYY.DateTimeMicros)
		testFormat("MDDYYYY.DateTimeNanos", Format.Slashes.MDDYYYY.DateTimeNanos)
	})

	// Test all Dash formats
	t.Run("Dashes", func(t *testing.T) {
		testFormat("YYYYMMDD.DateOnly", Format.Dashes.YYYYMMDD.DateOnly)
		testFormat("YYYYMMDD.DateTime", Format.Dashes.YYYYMMDD.DateTime)
		testFormat("YYYYMMDD.DateTimeMillis", Format.Dashes.YYYYMMDD.DateTimeMillis)
		testFormat("YYYYMMDD.DateTimeMicros", Format.Dashes.YYYYMMDD.DateTimeMicros)
		testFormat("YYYYMMDD.DateTimeNanos", Format.Dashes.YYYYMMDD.DateTimeNanos)

		testFormat("DDMMYYYY.DateOnly", Format.Dashes.DDMMYYYY.DateOnly)
		testFormat("DDMMYYYY.DateTime", Format.Dashes.DDMMYYYY.DateTime)
		testFormat("DDMMYYYY.DateTimeMillis", Format.Dashes.DDMMYYYY.DateTimeMillis)
		testFormat("DDMMYYYY.DateTimeMicros", Format.Dashes.DDMMYYYY.DateTimeMicros)
		testFormat("DDMMYYYY.DateTimeNanos", Format.Dashes.DDMMYYYY.DateTimeNanos)

		testFormat("MMDDYYYY.DateOnly", Format.Dashes.MMDDYYYY.DateOnly)
		testFormat("MMDDYYYY.DateTime", Format.Dashes.MMDDYYYY.DateTime)
		testFormat("MMDDYYYY.DateTimeMillis", Format.Dashes.MMDDYYYY.DateTimeMillis)
		testFormat("MMDDYYYY.DateTimeMicros", Format.Dashes.MMDDYYYY.DateTimeMicros)
		testFormat("MMDDYYYY.DateTimeNanos", Format.Dashes.MMDDYYYY.DateTimeNanos)

		testFormat("YYYYMD.DateOnly", Format.Dashes.YYYYMD.DateOnly)
		testFormat("YYYYMD.DateTime", Format.Dashes.YYYYMD.DateTime)
		testFormat("YYYYMD.DateTimeMillis", Format.Dashes.YYYYMD.DateTimeMillis)
		testFormat("YYYYMD.DateTimeMicros", Format.Dashes.YYYYMD.DateTimeMicros)
		testFormat("YYYYMD.DateTimeNanos", Format.Dashes.YYYYMD.DateTimeNanos)

		testFormat("DDMYYYY.DateOnly", Format.Dashes.DDMYYYY.DateOnly)
		testFormat("DDMYYYY.DateTime", Format.Dashes.DDMYYYY.DateTime)
		testFormat("DDMYYYY.DateTimeMillis", Format.Dashes.DDMYYYY.DateTimeMillis)
		testFormat("DDMYYYY.DateTimeMicros", Format.Dashes.DDMYYYY.DateTimeMicros)
		testFormat("DDMYYYY.DateTimeNanos", Format.Dashes.DDMYYYY.DateTimeNanos)

		testFormat("MDDYYYY.DateOnly", Format.Dashes.MDDYYYY.DateOnly)
		testFormat("MDDYYYY.DateTime", Format.Dashes.MDDYYYY.DateTime)
		testFormat("MDDYYYY.DateTimeMillis", Format.Dashes.MDDYYYY.DateTimeMillis)
		testFormat("MDDYYYY.DateTimeMicros", Format.Dashes.MDDYYYY.DateTimeMicros)
		testFormat("MDDYYYY.DateTimeNanos", Format.Dashes.MDDYYYY.DateTimeNanos)
	})

	// Test all Dot formats
	t.Run("Dots", func(t *testing.T) {
		testFormat("DDMMYYYY.DateOnly", Format.Dots.DDMMYYYY.DateOnly)
		testFormat("DDMMYYYY.DateTime", Format.Dots.DDMMYYYY.DateTime)
		testFormat("DDMMYYYY.DateTimeMillis", Format.Dots.DDMMYYYY.DateTimeMillis)
		testFormat("DDMMYYYY.DateTimeMicros", Format.Dots.DDMMYYYY.DateTimeMicros)
		testFormat("DDMMYYYY.DateTimeNanos", Format.Dots.DDMMYYYY.DateTimeNanos)

		testFormat("YYYYMMDD.DateOnly", Format.Dots.YYYYMMDD.DateOnly)
		testFormat("YYYYMMDD.DateTime", Format.Dots.YYYYMMDD.DateTime)
		testFormat("YYYYMMDD.DateTimeMillis", Format.Dots.YYYYMMDD.DateTimeMillis)
		testFormat("YYYYMMDD.DateTimeMicros", Format.Dots.YYYYMMDD.DateTimeMicros)
		testFormat("YYYYMMDD.DateTimeNanos", Format.Dots.YYYYMMDD.DateTimeNanos)

		testFormat("DDMYYYY.DateOnly", Format.Dots.DDMYYYY.DateOnly)
		testFormat("DDMYYYY.DateTime", Format.Dots.DDMYYYY.DateTime)
		testFormat("DDMYYYY.DateTimeMillis", Format.Dots.DDMYYYY.DateTimeMillis)
		testFormat("DDMYYYY.DateTimeMicros", Format.Dots.DDMYYYY.DateTimeMicros)
		testFormat("DDMYYYY.DateTimeNanos", Format.Dots.DDMYYYY.DateTimeNanos)
	})

	// Test Compact formats
	t.Run("Compact", func(t *testing.T) {
		testFormat("YYYYMMDD.DateOnly", Format.Compact.YYYYMMDD.DateOnly)
		testFormat("YYYYMMDD.DateTime", Format.Compact.YYYYMMDD.DateTime)
		testFormat("YYYYMMDD.DateTimeMillis", Format.Compact.YYYYMMDD.DateTimeMillis)
		testFormat("YYYYMMDD.DateTimeMicros", Format.Compact.YYYYMMDD.DateTimeMicros)
		testFormat("YYYYMMDD.DateTimeNanos", Format.Compact.YYYYMMDD.DateTimeNanos)
		testFormat("HHMMSS", Format.Compact.HHMMSS)
		testFormat("HHMMSSMillis", Format.Compact.HHMMSSMillis)
	})

	// Test ISO8601 formats
	t.Run("ISO8601", func(t *testing.T) {
		testFormat("Basic", Format.ISO8601.Basic)
		testFormat("Extended", Format.ISO8601.Extended)
		testFormat("ExtendedMillis", Format.ISO8601.ExtendedMillis)
		testFormat("ExtendedMicros", Format.ISO8601.ExtendedMicros)
		testFormat("ExtendedNanos", Format.ISO8601.ExtendedNanos)
		testFormat("DateOnly", Format.ISO8601.DateOnly)
		testFormat("TimeOnly", Format.ISO8601.TimeOnly)
	})

	// Test RFC3339 formats
	t.Run("RFC3339", func(t *testing.T) {
		testFormat("Full", Format.RFC3339.Full)
		testFormat("Millis", Format.RFC3339.Millis)
		testFormat("Micros", Format.RFC3339.Micros)
		testFormat("Nanos", Format.RFC3339.Nanos)
		testFormat("DateOnly", Format.RFC3339.DateOnly)
	})

	// Test Unix formats
	t.Run("Unix", func(t *testing.T) {
		testFormat("Date", Format.Unix.Date)
		testFormat("ANSIC", Format.Unix.ANSIC)
		testFormat("Stamp", Format.Unix.Stamp)
		testFormat("StampMillis", Format.Unix.StampMillis)
		testFormat("StampMicros", Format.Unix.StampMicros)
		testFormat("StampNanos", Format.Unix.StampNanos)
	})

	// Test RFC formats
	t.Run("RFC", func(t *testing.T) {
		testFormat("RFC822", Format.RFC.RFC822)
		testFormat("RFC822Z", Format.RFC.RFC822Z)
		testFormat("RFC850", Format.RFC.RFC850)
		testFormat("RFC1123", Format.RFC.RFC1123)
		testFormat("RFC1123Z", Format.RFC.RFC1123Z)
		testFormat("RFC3339", Format.RFC.RFC3339)
		testFormat("RFC3339Nano", Format.RFC.RFC3339Nano)
	})

	// Test SQL formats
	t.Run("SQL", func(t *testing.T) {
		testFormat("DateTime", Format.SQL.DateTime)
		testFormat("DateTimeMillis", Format.SQL.DateTimeMillis)
		testFormat("DateTimeMicros", Format.SQL.DateTimeMicros)
		testFormat("DateOnly", Format.SQL.DateOnly)
		testFormat("TimeOnly", Format.SQL.TimeOnly)
	})

	// Test Human formats
	t.Run("Human", func(t *testing.T) {
		testFormat("Long", Format.Human.Long)
		testFormat("LongWithTime", Format.Human.LongWithTime)
		testFormat("Medium", Format.Human.Medium)
		testFormat("MediumWithTime", Format.Human.MediumWithTime)
		testFormat("Short", Format.Human.Short)
		testFormat("ShortWithTime", Format.Human.ShortWithTime)
		testFormat("MonthDay", Format.Human.MonthDay)
		testFormat("MonthYear", Format.Human.MonthYear)
		testFormat("YearOnly", Format.Human.YearOnly)
	})

	// Test Log formats
	t.Run("Log", func(t *testing.T) {
		testFormat("Standard", Format.Log.Standard)
		testFormat("StandardMillis", Format.Log.StandardMillis)
		testFormat("Compact", Format.Log.Compact)
		testFormat("CompactMillis", Format.Log.CompactMillis)
		testFormat("ISO8601", Format.Log.ISO8601)
	})

	// Test Time formats
	t.Run("Time", func(t *testing.T) {
		testFormat("Hour24", Format.Time.Hour24)
		testFormat("Hour24Seconds", Format.Time.Hour24Seconds)
		testFormat("Hour24Millis", Format.Time.Hour24Millis)
		testFormat("Hour24Micros", Format.Time.Hour24Micros)
		testFormat("Hour24Nanos", Format.Time.Hour24Nanos)
		testFormat("Hour12", Format.Time.Hour12)
		testFormat("Hour12Seconds", Format.Time.Hour12Seconds)
		testFormat("Hour12Millis", Format.Time.Hour12Millis)
		testFormat("Kitchen", Format.Time.Kitchen)
	})
}

// BenchmarkFormats benchmarks all format operations
func BenchmarkFormats(b *testing.B) {
	testTime := time.Date(2024, 10, 17, 15, 30, 45, 123456789, time.UTC)

	b.Run("Format", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = testTime.Format(Format.ISO8601.ExtendedMillis)
		}
	})

	b.Run("Parse", func(b *testing.B) {
		formatted := testTime.Format(Format.ISO8601.ExtendedMillis)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = time.Parse(Format.ISO8601.ExtendedMillis, formatted)
		}
	})
}

func TestDetectFormats(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		wantError     bool
		minMatches    int      // minimum number of matches expected
		maxMatches    int      // maximum number of matches expected
		expectedNames []string // some names we expect to find
	}{
		{
			name:          "RFC3339 format",
			input:         "2024-10-17T15:30:45Z",
			wantError:     false,
			minMatches:    1,
			maxMatches:    10,
			expectedNames: []string{"RFC3339"},
		},
		{
			name:          "ISO date only",
			input:         "2024-10-17",
			wantError:     false,
			minMatches:    1,
			maxMatches:    20,
			expectedNames: []string{"YYYY-MM-DD Date Only", "ISO8601 Date Only"},
		},
		{
			name:       "Ambiguous slash date",
			input:      "01/02/2006",
			wantError:  false,
			minMatches: 2, // Should match both MM/DD and DD/MM
			maxMatches: 10,
		},
		{
			name:          "Time only",
			input:         "15:04:05",
			wantError:     false,
			minMatches:    1,
			maxMatches:    10,
			expectedNames: []string{"24-Hour Time with Seconds"},
		},
		{
			name:       "Invalid format",
			input:      "not-a-date",
			wantError:  true,
			minMatches: 0,
			maxMatches: 0,
		},
		{
			name:          "Compact format",
			input:         "20241017",
			wantError:     false,
			minMatches:    1,
			maxMatches:    5,
			expectedNames: []string{"Compact YYYYMMDD Date Only"},
		},
		{
			name:          "Human readable",
			input:         "Oct 17, 2024",
			wantError:     false,
			minMatches:    1,
			maxMatches:    5,
			expectedNames: []string{"Medium Date"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches, err := DetectFormats(tt.input)

			// Check error expectation
			if tt.wantError && err == nil {
				t.Errorf("%s failed:\n     expected error but got none", tt.name)
			}
			if !tt.wantError && err != nil {
				t.Errorf("%s failed:\n     unexpected error: %v", tt.name, err)
			}

			// Check number of matches
			if len(matches) < tt.minMatches {
				t.Errorf("%s failed:\n     got: %d matches\n     expected: at least %d", tt.name, len(matches), tt.minMatches)
			}
			if len(matches) > tt.maxMatches {
				t.Errorf("%s failed:\n     got: %d matches\n     expected: at most %d", tt.name, len(matches), tt.maxMatches)
			}

			// Check for expected names
			if len(tt.expectedNames) > 0 {
				foundNames := make(map[string]bool)
				for _, match := range matches {
					foundNames[match.Name] = true
				}
				for _, expectedName := range tt.expectedNames {
					if !foundNames[expectedName] {
						t.Errorf("%s failed:\n     expected to find format name: %s", tt.name, expectedName)
					}
				}
			}

			// Verify all matches have required fields
			for i, match := range matches {
				if match.Format == "" {
					t.Errorf("%s failed:\n     match %d has empty Format field", tt.name, i)
				}
				if match.Name == "" {
					t.Errorf("%s failed:\n     match %d has empty Name field", tt.name, i)
				}
				if match.ParsedValue.IsZero() && !tt.wantError {
					t.Errorf("%s failed:\n     match %d has zero ParsedValue", tt.name, i)
				}
			}
		})
	}
}

func TestDetectFirstParsableFormat(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantError bool
	}{
		{
			name:      "Valid date",
			input:     "2024-10-17",
			wantError: false,
		},
		{
			name:      "Invalid date",
			input:     "invalid",
			wantError: true,
		},
		{
			name:      "Valid RFC3339",
			input:     "2024-10-17T15:30:45Z",
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			format, err := DetectFirstParsableFormat(tt.input)

			if tt.wantError && err == nil {
				t.Errorf("%s failed:\n     expected error but got none", tt.name)
			}
			if !tt.wantError && err != nil {
				t.Errorf("%s failed:\n     unexpected error: %v", tt.name, err)
			}
			if !tt.wantError && format == "" {
				t.Errorf("%s failed:\n     returned empty format string", tt.name)
			}
		})
	}
}

func TestDetectFormats_ParsedValues(t *testing.T) {
	// Test that parsed values are correct
	input := "2024-10-17"
	matches, err := DetectFormats(input)
	if err != nil {
		t.Fatalf("DetectFormats() unexpected error: %v", err)
	}

	if len(matches) == 0 {
		t.Fatal("DetectFormats() returned no matches")
	}

	// All matches should parse to the same date
	expectedDate := time.Date(2024, 10, 17, 0, 0, 0, 0, time.UTC)
	for _, match := range matches {
		if match.ParsedValue.Year() != expectedDate.Year() ||
			match.ParsedValue.Month() != expectedDate.Month() ||
			match.ParsedValue.Day() != expectedDate.Day() {
			t.Errorf("match '%s' parsed to wrong date:\n     got: %v\n     expected: %v",
				match.Name, match.ParsedValue, expectedDate)
		}
	}
}

func TestDetectFormats_AmbiguousDate(t *testing.T) {
	// Test that ambiguous dates return multiple interpretations
	input := "01/02/2006"
	matches, err := DetectFormats(input)
	if err != nil {
		t.Fatalf("DetectFormats() unexpected error: %v", err)
	}

	if len(matches) < 2 {
		t.Errorf("ambiguous date test failed:\n     got: %d matches\n     expected: at least 2", len(matches))
	}

	// Check that we get different date interpretations
	uniqueDates := make(map[string]bool)
	for _, match := range matches {
		dateKey := match.ParsedValue.Format("2006-01-02")
		uniqueDates[dateKey] = true
	}

	if len(uniqueDates) < 2 {
		t.Errorf("ambiguous date '01/02/2006' test failed:\n     got: %d unique interpretations\n     expected: at least 2", len(uniqueDates))
	}
}

func TestDetectSharedFormats(t *testing.T) {
	tests := []struct {
		name          string
		inputs        []string
		wantError     bool
		minMatches    int
		expectedNames []string // some names we expect to find
	}{
		{
			name:       "Empty input slice",
			inputs:     []string{},
			wantError:  false,
			minMatches: 0,
		},
		{
			name:       "Single input",
			inputs:     []string{"2024-10-17"},
			wantError:  false,
			minMatches: 1,
		},
		{
			name: "Multiple inputs with shared ISO format",
			inputs: []string{
				"2024-10-17",
				"2024-10-18",
				"2024-10-19",
			},
			wantError:     false,
			minMatches:    1,
			expectedNames: []string{"YYYY-MM-DD Date Only", "ISO8601 Date Only"},
		},
		{
			name: "Multiple RFC3339 timestamps",
			inputs: []string{
				"2024-10-17T15:30:45Z",
				"2024-10-18T16:45:30Z",
			},
			wantError:  false,
			minMatches: 1,
		},
		{
			name: "Mixed formats with some overlap",
			inputs: []string{
				"2024-10-17",
				"2024/10/18", // Different separator but same order
			},
			wantError:  true, // No shared formats due to separator difference
			minMatches: 0,
		},
		{
			name: "No shared formats",
			inputs: []string{
				"2024-10-17",           // Dash-separated
				"17.10.2024",           // Dot-separated, different order
				"Oct 17, 2024",         // Human readable
			},
			wantError: true, // Should error when no formats are shared
		},
		{
			name: "One unparseable input",
			inputs: []string{
				"2024-10-17",
				"invalid-date",
			},
			wantError: true,
		},
		{
			name: "All unparseable inputs",
			inputs: []string{
				"not-a-date",
				"also-not-a-date",
			},
			wantError: true,
		},
		{
			name: "Same format different dates",
			inputs: []string{
				"2024-10-17 15:30:45",
				"2023-01-01 12:00:00",
				"2025-12-31 23:59:59",
			},
			wantError:     false,
			minMatches:    1,
			expectedNames: []string{"YYYY-MM-DD DateTime"},
		},
		{
			name: "Time only - shared format",
			inputs: []string{
				"15:30:45",
				"08:15:22",
				"23:59:59",
			},
			wantError:     false,
			minMatches:    1,
			expectedNames: []string{"24-Hour Time with Seconds"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches, err := DetectSharedFormats(tt.inputs)

			// Check error expectation
			if tt.wantError && err == nil {
				t.Errorf("%s failed:\n     expected error but got none", tt.name)
			}
			if !tt.wantError && err != nil {
				t.Errorf("%s failed:\n     unexpected error: %v", tt.name, err)
			}

			// Check number of matches
			if !tt.wantError && len(matches) < tt.minMatches {
				t.Errorf("%s failed:\n     got: %d matches\n     expected: at least %d", tt.name, len(matches), tt.minMatches)
			}

			// Check for expected names
			if len(tt.expectedNames) > 0 {
				foundNames := make(map[string]bool)
				for _, match := range matches {
					foundNames[match.Name] = true
				}
				for _, expectedName := range tt.expectedNames {
					if !foundNames[expectedName] {
						t.Errorf("%s failed:\n     expected to find format name: %s", tt.name, expectedName)
						t.Logf("     available formats: %v", getFormatNames(matches))
					}
				}
			}

			// Verify all matches have required fields
			for i, match := range matches {
				if match.Format == "" {
					t.Errorf("%s failed:\n     match %d has empty Format field", tt.name, i)
				}
				if match.Name == "" {
					t.Errorf("%s failed:\n     match %d has empty Name field", tt.name, i)
				}
			}
		})
	}
}

func TestDetectSharedFormats_VerifyParsing(t *testing.T) {
	// Test that shared formats can actually parse all inputs correctly
	inputs := []string{
		"2024-10-17",
		"2024-10-18",
		"2024-10-19",
	}

	matches, err := DetectSharedFormats(inputs)
	if err != nil {
		t.Fatalf("DetectSharedFormats() unexpected error: %v", err)
	}

	if len(matches) == 0 {
		t.Fatal("DetectSharedFormats() returned no matches")
	}

	// For each shared format, verify it can parse all inputs
	for _, match := range matches {
		for _, input := range inputs {
			_, parseErr := time.Parse(match.Format, input)
			if parseErr != nil {
				t.Errorf("shared format '%s' (%s) failed to parse input '%s': %v",
					match.Name, match.Format, input, parseErr)
			}
		}
	}
}

// Helper function to extract format names from matches
func getFormatNames(matches []FormatMatch) []string {
	names := make([]string, len(matches))
	for i, m := range matches {
		names[i] = m.Name
	}
	return names
}
