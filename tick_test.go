package tik_test

import (
	"strings"
	"testing"
	"time"

	"github.com/hoakus/tik"
)

func TestTimeBoundaries(t *testing.T) {
	// Test date value
	testTime := time.Date(1995, 11, 30, 3, 47, 29, 789000000, time.UTC)

	// Define test cases
	testCases := []struct {
		name     string
		fn       func(time.Time) time.Time
		expected time.Time
	}{
		{
			name:     "ToDayStart",
			fn:       tik.ToDayStart,
			expected: time.Date(1995, 11, 30, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "ToDayEnd",
			fn:       tik.ToDayEnd,
			expected: time.Date(1995, 11, 30, 23, 59, 59, 999999999, time.UTC),
		},
	}

	// For each test...
	for _, tc := range testCases {
		// Run the test case
		t.Run(tc.name, func(t *testing.T) {
			// Call the test case function with test value
			result := tc.fn(testTime)

			// Use the time.Equal method to compare against expected value
			if !result.Equal(tc.expected) {
				t.Errorf("%s failed:\n     got: %v\n     expected:%v",
					tc.name, result, tc.expected)
			} else {
				t.Logf("%s passed: %v", tc.name, result.Format(tik.Format.Dashes.YYYYMMDD.DateTimeMillis))
			}
		})
	}
}

func TestNewTimeRange(t *testing.T) {
	t1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC)

	tests := []struct {
		name       string
		t1         time.Time
		t2         time.Time
		label      string
		wantNewest time.Time
		wantOldest time.Time
		wantLabel  string
	}{
		{
			name:       "t1 before t2",
			t1:         t1,
			t2:         t2,
			label:      "Year 2024",
			wantNewest: t2,
			wantOldest: t1,
			wantLabel:  "Year 2024",
		},
		{
			name:       "t2 before t1",
			t1:         t2,
			t2:         t1,
			label:      "Reversed",
			wantNewest: t2,
			wantOldest: t1,
			wantLabel:  "Reversed",
		},
		{
			name:       "equal times",
			t1:         t1,
			t2:         t1,
			label:      "Same time",
			wantNewest: t1,
			wantOldest: t1,
			wantLabel:  "Same time",
		},
		{
			name:       "empty label",
			t1:         t1,
			t2:         t2,
			label:      "",
			wantNewest: t2,
			wantOldest: t1,
			wantLabel:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tik.NewTimeRange(tt.t1, tt.t2, tt.label)

			if !got.Newest.Equal(tt.wantNewest) {
				t.Errorf("%s failed:\n     got: %v\n     expected: %v", tt.name, got.Newest, tt.wantNewest)
			}
			if !got.Oldest.Equal(tt.wantOldest) {
				t.Errorf("%s failed:\n     got: %v\n     expected: %v", tt.name, got.Oldest, tt.wantOldest)
			}
			if got.Label != tt.wantLabel {
				t.Errorf("%s failed:\n     got: %v\n     expected: %v", tt.name, got.Label, tt.wantLabel)
			}
		})
	}
}

func TestNewTimeRangeFromStrings(t *testing.T) {
	tests := []struct {
		name        string
		s1          string
		s2          string
		label       string
		format      string
		wantErr     bool
		errContains string
		checkResult func(t *testing.T, tr tik.TimeRange)
	}{
		{
			name:    "valid dates - ISO format",
			s1:      "2024-01-01",
			s2:      "2024-12-31",
			label:   "Year 2024",
			format:  tik.Format.ISO8601.DateOnly,
			wantErr: false,
			checkResult: func(t *testing.T, tr tik.TimeRange) {
				if tr.Label != "Year 2024" {
					t.Errorf("label check failed:\n     got: %v\n     expected: %v", tr.Label, "Year 2024")
				}
				if tr.Oldest.Year() != 2024 || tr.Oldest.Month() != 1 || tr.Oldest.Day() != 1 {
					t.Errorf("oldest check failed:\n     got: %v\n     expected: 2024-01-01", tr.Oldest)
				}
				if tr.Newest.Year() != 2024 || tr.Newest.Month() != 12 || tr.Newest.Day() != 31 {
					t.Errorf("newest check failed:\n     got: %v\n     expected: 2024-12-31", tr.Newest)
				}
			},
		},
		{
			name:    "valid dates - reversed order",
			s1:      "2024-12-31",
			s2:      "2024-01-01",
			label:   "Reversed",
			format:  tik.Format.ISO8601.DateOnly,
			wantErr: false,
			checkResult: func(t *testing.T, tr tik.TimeRange) {
				// Should still be sorted correctly
				if tr.Oldest.Year() != 2024 || tr.Oldest.Month() != 1 {
					t.Errorf("oldest check failed:\n     got: %v\n     expected: 2024-01-01", tr.Oldest)
				}
				if tr.Newest.Year() != 2024 || tr.Newest.Month() != 12 {
					t.Errorf("newest check failed:\n     got: %v\n     expected: 2024-12-31", tr.Newest)
				}
			},
		},
		{
			name:    "valid dates with time - RFC3339",
			s1:      "2024-01-01T00:00:00Z",
			s2:      "2024-01-01T23:59:59Z",
			label:   "First day of 2024",
			format:  tik.Format.RFC3339.Full,
			wantErr: false,
			checkResult: func(t *testing.T, tr tik.TimeRange) {
				duration := tr.Newest.Sub(tr.Oldest)
				expectedDuration := 23*time.Hour + 59*time.Minute + 59*time.Second
				if duration != expectedDuration {
					t.Errorf("duration check failed:\n     got: %v\n     expected: %v", duration, expectedDuration)
				}
			},
		},
		{
			name:        "empty s1",
			s1:          "",
			s2:          "2024-12-31",
			label:       "Invalid",
			format:      tik.Format.ISO8601.DateOnly,
			wantErr:     true,
			errContains: "s1 cannot be an empty string",
		},
		{
			name:        "empty s2",
			s1:          "2024-01-01",
			s2:          "",
			label:       "Invalid",
			format:      tik.Format.ISO8601.DateOnly,
			wantErr:     true,
			errContains: "s2 cannot be an empty string",
		},
		{
			name:        "whitespace only s1",
			s1:          "   ",
			s2:          "2024-12-31",
			label:       "Invalid",
			format:      tik.Format.ISO8601.DateOnly,
			wantErr:     true,
			errContains: "s1 cannot be an empty string",
		},
		{
			name:        "whitespace only s2",
			s1:          "2024-01-01",
			s2:          "   ",
			label:       "Invalid",
			format:      tik.Format.ISO8601.DateOnly,
			wantErr:     true,
			errContains: "s2 cannot be an empty string",
		},
		{
			name:        "invalid s1 format",
			s1:          "not-a-date",
			s2:          "2024-12-31",
			label:       "Invalid",
			format:      tik.Format.ISO8601.DateOnly,
			wantErr:     true,
			errContains: "failed to parse s1",
		},
		{
			name:        "invalid s2 format",
			s1:          "2024-01-01",
			s2:          "not-a-date",
			label:       "Invalid",
			format:      tik.Format.ISO8601.DateOnly,
			wantErr:     true,
			errContains: "failed to parse s2",
		},
		{
			name:        "wrong format for input",
			s1:          "2024-01-01",
			s2:          "2024-12-31",
			label:       "Wrong format",
			format:      tik.Format.Slashes.MMDDYYYY.DateOnly,
			wantErr:     true,
			errContains: "failed to parse s1",
		},
		{
			name:    "US date format",
			s1:      "01/15/2024",
			s2:      "12/31/2024",
			label:   "US dates",
			format:  tik.Format.Slashes.MMDDYYYY.DateOnly,
			wantErr: false,
			checkResult: func(t *testing.T, tr tik.TimeRange) {
				if tr.Oldest.Month() != 1 || tr.Oldest.Day() != 15 {
					t.Errorf("oldest check failed:\n     got: %v\n     expected: January 15", tr.Oldest)
				}
				if tr.Newest.Month() != 12 || tr.Newest.Day() != 31 {
					t.Errorf("newest check failed:\n     got: %v\n     expected: December 31", tr.Newest)
				}
			},
		},
		{
			name:    "same date strings",
			s1:      "2024-06-15",
			s2:      "2024-06-15",
			label:   "Same day",
			format:  tik.Format.ISO8601.DateOnly,
			wantErr: false,
			checkResult: func(t *testing.T, tr tik.TimeRange) {
				if !tr.Oldest.Equal(tr.Newest) {
					t.Errorf("oldest and newest should be equal:\n     got Oldest: %v\n     got Newest: %v", tr.Oldest, tr.Newest)
				}
			},
		},
		{
			name:    "dates with leading/trailing whitespace",
			s1:      "  2024-01-01  ",
			s2:      "  2024-12-31  ",
			label:   "Whitespace trimmed",
			format:  tik.Format.ISO8601.DateOnly,
			wantErr: false,
			checkResult: func(t *testing.T, tr tik.TimeRange) {
				if tr.Oldest.Year() != 2024 || tr.Newest.Year() != 2024 {
					t.Errorf("failed to parse dates with whitespace:\n     got Oldest.Year: %d, Newest.Year: %d\n     expected: 2024", tr.Oldest.Year(), tr.Newest.Year())
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tik.NewTimeRangeFromStrings(tt.s1, tt.s2, tt.label, tt.format)

			// Check error expectation
			if tt.wantErr && err == nil {
				t.Errorf("%s failed:\n     expected error but got none", tt.name)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("%s failed:\n     unexpected error: %v", tt.name, err)
			}

			// Check error message contains expected text
			if tt.wantErr && err != nil && tt.errContains != "" {
				if !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("%s failed:\n     got error: %v\n     expected error containing: %v", tt.name, err, tt.errContains)
				}
			}

			// Run custom result checks if provided
			if !tt.wantErr && tt.checkResult != nil {
				tt.checkResult(t, got)
			}
		})
	}
}

func TestTimeRange_Consistency(t *testing.T) {
	// Test that NewTimeRange and NewTimeRangeFromStrings produce consistent results
	t1 := time.Date(2024, 3, 15, 14, 30, 0, 0, time.UTC)
	t2 := time.Date(2024, 9, 20, 16, 45, 0, 0, time.UTC)

	// Create range directly
	tr1 := tik.NewTimeRange(t1, t2, "Direct")

	// Create range from strings
	s1 := t1.Format(tik.Format.RFC3339.Full)
	s2 := t2.Format(tik.Format.RFC3339.Full)
	tr2, err := tik.NewTimeRangeFromStrings(s1, s2, "From Strings", tik.Format.RFC3339.Full)
	if err != nil {
		t.Fatalf("NewTimeRangeFromStrings() unexpected error: %v", err)
	}

	// They should have the same Oldest and Newest times
	if !tr1.Oldest.Equal(tr2.Oldest) {
		t.Errorf("oldest times don't match:\n     got direct: %v\n     got from_strings: %v", tr1.Oldest, tr2.Oldest)
	}
	if !tr1.Newest.Equal(tr2.Newest) {
		t.Errorf("newest times don't match:\n     got direct: %v\n     got from_strings: %v", tr1.Newest, tr2.Newest)
	}
}

func TestTimeRange_AlwaysSorted(t *testing.T) {
	// Property test: Newest should always be >= Oldest
	testCases := []struct {
		name string
		t1   time.Time
		t2   time.Time
	}{
		{
			name: "far apart",
			t1:   time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
			t2:   time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
		},
		{
			name: "one second apart",
			t1:   time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC),
			t2:   time.Date(2024, 6, 15, 12, 0, 1, 0, time.UTC),
		},
		{
			name: "reversed inputs",
			t1:   time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			t2:   time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tr := tik.NewTimeRange(tc.t1, tc.t2, "Test")
			if tr.Newest.Before(tr.Oldest) {
				t.Errorf("%s failed:\n     TimeRange not properly sorted\n     Newest: %v\n     Oldest: %v", tc.name, tr.Newest, tr.Oldest)
			}
		})
	}
}
