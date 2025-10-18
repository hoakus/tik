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

func TestIsBusinessDay(t *testing.T) {
	testCases := []struct {
		name         string
		date         time.Time
		businessDays []int
		expected     bool
	}{
		{
			name:     "Monday - default business days",
			date:     time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), // Monday
			expected: true,
		},
		{
			name:     "Tuesday - default business days",
			date:     time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC), // Tuesday
			expected: true,
		},
		{
			name:     "Wednesday - default business days",
			date:     time.Date(2024, 1, 3, 12, 0, 0, 0, time.UTC), // Wednesday
			expected: true,
		},
		{
			name:     "Thursday - default business days",
			date:     time.Date(2024, 1, 4, 12, 0, 0, 0, time.UTC), // Thursday
			expected: true,
		},
		{
			name:     "Friday - default business days",
			date:     time.Date(2024, 1, 5, 12, 0, 0, 0, time.UTC), // Friday
			expected: true,
		},
		{
			name:     "Saturday - default business days",
			date:     time.Date(2024, 1, 6, 12, 0, 0, 0, time.UTC), // Saturday
			expected: false,
		},
		{
			name:     "Sunday - default business days",
			date:     time.Date(2024, 1, 7, 12, 0, 0, 0, time.UTC), // Sunday
			expected: false,
		},
		{
			name:         "Monday - custom business days (Tue-Sat)",
			date:         time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), // Monday
			businessDays: []int{2, 3, 4, 5, 6},
			expected:     false,
		},
		{
			name:         "Tuesday - custom business days (Tue-Sat)",
			date:         time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC), // Tuesday
			businessDays: []int{2, 3, 4, 5, 6},
			expected:     true,
		},
		{
			name:         "Saturday - custom business days (Tue-Sat)",
			date:         time.Date(2024, 1, 6, 12, 0, 0, 0, time.UTC), // Saturday
			businessDays: []int{2, 3, 4, 5, 6},
			expected:     true,
		},
		{
			name:         "Sunday - custom business days (Sun only)",
			date:         time.Date(2024, 1, 7, 12, 0, 0, 0, time.UTC), // Sunday
			businessDays: []int{0},
			expected:     true,
		},
		{
			name:         "Monday - custom business days (Sun only)",
			date:         time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), // Monday
			businessDays: []int{0},
			expected:     false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var result bool
			if len(tc.businessDays) > 0 {
				result = tik.IsBusinessDay(tc.date, tc.businessDays...)
			} else {
				result = tik.IsBusinessDay(tc.date)
			}

			if result != tc.expected {
				t.Errorf("%s failed:\n     got: %v\n     expected: %v", tc.name, result, tc.expected)
			}
		})
	}
}

func TestToNextBusinessDay(t *testing.T) {
	testCases := []struct {
		name         string
		date         time.Time
		businessDays []int
		expected     time.Time
	}{
		{
			name:     "Monday to Tuesday",
			date:     time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), // Monday
			expected: time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC), // Tuesday
		},
		{
			name:     "Friday to Monday",
			date:     time.Date(2024, 1, 5, 12, 0, 0, 0, time.UTC), // Friday
			expected: time.Date(2024, 1, 8, 12, 0, 0, 0, time.UTC), // Monday
		},
		{
			name:     "Saturday to Monday",
			date:     time.Date(2024, 1, 6, 12, 0, 0, 0, time.UTC), // Saturday
			expected: time.Date(2024, 1, 8, 12, 0, 0, 0, time.UTC), // Monday
		},
		{
			name:     "Sunday to Monday",
			date:     time.Date(2024, 1, 7, 12, 0, 0, 0, time.UTC), // Sunday
			expected: time.Date(2024, 1, 8, 12, 0, 0, 0, time.UTC), // Monday
		},
		{
			name:         "Monday to Tuesday - custom (Tue-Sat)",
			date:         time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), // Monday
			businessDays: []int{2, 3, 4, 5, 6},
			expected:     time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC), // Tuesday
		},
		{
			name:         "Saturday to Tuesday - custom (Tue-Sat)",
			date:         time.Date(2024, 1, 6, 12, 0, 0, 0, time.UTC), // Saturday
			businessDays: []int{2, 3, 4, 5, 6},
			expected:     time.Date(2024, 1, 9, 12, 0, 0, 0, time.UTC), // Tuesday
		},
		{
			name:         "Monday to Sunday - custom (Sun only)",
			date:         time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), // Monday
			businessDays: []int{0},
			expected:     time.Date(2024, 1, 7, 12, 0, 0, 0, time.UTC), // Sunday
		},
		{
			name:     "preserves time of day",
			date:     time.Date(2024, 1, 5, 15, 30, 45, 123456789, time.UTC), // Friday
			expected: time.Date(2024, 1, 8, 15, 30, 45, 123456789, time.UTC), // Monday
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var result time.Time
			if len(tc.businessDays) > 0 {
				result = tik.ToNextBusinessDay(tc.date, tc.businessDays...)
			} else {
				result = tik.ToNextBusinessDay(tc.date)
			}

			if !result.Equal(tc.expected) {
				t.Errorf("%s failed:\n     got: %v\n     expected: %v", tc.name, result, tc.expected)
			}
		})
	}
}

func TestMaximizeRangeBoundaries(t *testing.T) {
	testCases := []struct {
		name         string
		inputRange   tik.TimeRange
		expectedOldest time.Time
		expectedNewest time.Time
	}{
		{
			name: "basic range - should expand to full days",
			inputRange: tik.NewTimeRange(
				time.Date(2024, 1, 1, 14, 30, 0, 0, time.UTC),
				time.Date(2024, 1, 5, 10, 15, 0, 0, time.UTC),
				"test",
			),
			expectedOldest: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			expectedNewest: time.Date(2024, 1, 5, 23, 59, 59, 999999999, time.UTC),
		},
		{
			name: "same day range - should expand to full day",
			inputRange: tik.NewTimeRange(
				time.Date(2024, 6, 15, 9, 0, 0, 0, time.UTC),
				time.Date(2024, 6, 15, 17, 0, 0, 0, time.UTC),
				"same day",
			),
			expectedOldest: time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC),
			expectedNewest: time.Date(2024, 6, 15, 23, 59, 59, 999999999, time.UTC),
		},
		{
			name: "month boundary - December to January",
			inputRange: tik.NewTimeRange(
				time.Date(2023, 12, 31, 12, 0, 0, 0, time.UTC),
				time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
				"year boundary",
			),
			expectedOldest: time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
			expectedNewest: time.Date(2024, 1, 1, 23, 59, 59, 999999999, time.UTC),
		},
		{
			name: "already at boundaries - should remain the same",
			inputRange: tik.NewTimeRange(
				time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC),
				time.Date(2024, 3, 10, 23, 59, 59, 999999999, time.UTC),
				"at boundaries",
			),
			expectedOldest: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC),
			expectedNewest: time.Date(2024, 3, 10, 23, 59, 59, 999999999, time.UTC),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tik.MaximizeRangeBoundaries(tc.inputRange)

			if !result.Oldest.Equal(tc.expectedOldest) {
				t.Errorf("%s failed - Oldest:\n     got: %v\n     expected: %v", tc.name, result.Oldest, tc.expectedOldest)
			}
			if !result.Newest.Equal(tc.expectedNewest) {
				t.Errorf("%s failed - Newest:\n     got: %v\n     expected: %v", tc.name, result.Newest, tc.expectedNewest)
			}
		})
	}
}

func TestMinimizeRangeBoundaries(t *testing.T) {
	testCases := []struct {
		name         string
		inputRange   tik.TimeRange
		expectedOldest time.Time
		expectedNewest time.Time
	}{
		{
			name: "basic range - should shrink by one day on each end",
			inputRange: tik.NewTimeRange(
				time.Date(2024, 1, 1, 14, 30, 0, 0, time.UTC),
				time.Date(2024, 1, 5, 10, 15, 0, 0, time.UTC),
				"test",
			),
			expectedOldest: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
			expectedNewest: time.Date(2024, 1, 4, 23, 59, 59, 999999999, time.UTC),
		},
		{
			name: "three day range - should shrink to middle day only",
			inputRange: tik.NewTimeRange(
				time.Date(2024, 6, 10, 9, 0, 0, 0, time.UTC),
				time.Date(2024, 6, 12, 17, 0, 0, 0, time.UTC),
				"three days",
			),
			expectedOldest: time.Date(2024, 6, 11, 0, 0, 0, 0, time.UTC),
			expectedNewest: time.Date(2024, 6, 11, 23, 59, 59, 999999999, time.UTC),
		},
		{
			name: "month boundary - December to January",
			inputRange: tik.NewTimeRange(
				time.Date(2023, 12, 31, 12, 0, 0, 0, time.UTC),
				time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC),
				"year boundary",
			),
			expectedOldest: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			expectedNewest: time.Date(2024, 1, 1, 23, 59, 59, 999999999, time.UTC),
		},
		{
			name: "two consecutive days - should result in empty/inverted range",
			inputRange: tik.NewTimeRange(
				time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC),
				time.Date(2024, 3, 2, 12, 0, 0, 0, time.UTC),
				"consecutive days",
			),
			expectedOldest: time.Date(2024, 3, 2, 0, 0, 0, 0, time.UTC),
			expectedNewest: time.Date(2024, 3, 1, 23, 59, 59, 999999999, time.UTC),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tik.MinimizeRangeBoundaries(tc.inputRange)

			if !result.Oldest.Equal(tc.expectedOldest) {
				t.Errorf("%s failed - Oldest:\n     got: %v\n     expected: %v", tc.name, result.Oldest, tc.expectedOldest)
			}
			if !result.Newest.Equal(tc.expectedNewest) {
				t.Errorf("%s failed - Newest:\n     got: %v\n     expected: %v", tc.name, result.Newest, tc.expectedNewest)
			}
		})
	}
}

func TestToLastBusinessDay(t *testing.T) {
	testCases := []struct {
		name         string
		date         time.Time
		businessDays []int
		expected     time.Time
	}{
		{
			name:     "Tuesday to Monday",
			date:     time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC), // Tuesday
			expected: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), // Monday
		},
		{
			name:     "Monday to Friday",
			date:     time.Date(2024, 1, 8, 12, 0, 0, 0, time.UTC), // Monday
			expected: time.Date(2024, 1, 5, 12, 0, 0, 0, time.UTC), // Friday
		},
		{
			name:     "Sunday to Friday",
			date:     time.Date(2024, 1, 7, 12, 0, 0, 0, time.UTC), // Sunday
			expected: time.Date(2024, 1, 5, 12, 0, 0, 0, time.UTC), // Friday
		},
		{
			name:     "Saturday to Friday",
			date:     time.Date(2024, 1, 6, 12, 0, 0, 0, time.UTC), // Saturday
			expected: time.Date(2024, 1, 5, 12, 0, 0, 0, time.UTC), // Friday
		},
		{
			name:         "Tuesday to Saturday - custom (Tue-Sat)",
			date:         time.Date(2024, 1, 9, 12, 0, 0, 0, time.UTC), // Tuesday
			businessDays: []int{2, 3, 4, 5, 6},
			expected:     time.Date(2024, 1, 6, 12, 0, 0, 0, time.UTC), // Saturday
		},
		{
			name:         "Monday to Saturday - custom (Tue-Sat)",
			date:         time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), // Monday
			businessDays: []int{2, 3, 4, 5, 6},
			expected:     time.Date(2023, 12, 30, 12, 0, 0, 0, time.UTC), // Saturday
		},
		{
			name:         "Monday to Sunday - custom (Sun only)",
			date:         time.Date(2024, 1, 8, 12, 0, 0, 0, time.UTC), // Monday
			businessDays: []int{0},
			expected:     time.Date(2024, 1, 7, 12, 0, 0, 0, time.UTC), // Sunday
		},
		{
			name:     "preserves time of day",
			date:     time.Date(2024, 1, 8, 15, 30, 45, 123456789, time.UTC), // Monday
			expected: time.Date(2024, 1, 5, 15, 30, 45, 123456789, time.UTC), // Friday
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var result time.Time
			if len(tc.businessDays) > 0 {
				result = tik.ToLastBusinessDay(tc.date, tc.businessDays...)
			} else {
				result = tik.ToLastBusinessDay(tc.date)
			}

			if !result.Equal(tc.expected) {
				t.Errorf("%s failed:\n     got: %v\n     expected: %v", tc.name, result, tc.expected)
			}
		})
	}
}
