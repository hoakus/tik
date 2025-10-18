# tik

Time and date utilities for Go - without having to futz around with annoying time.Time methods directly.

## Installation
```bash
go get github.com/hoakus/tik
```

## Usage
```go
package main

import (
	"fmt"
	"os"

	"github.com/hoakus/tik"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("must provide at least two date arguments")
		os.Exit(1)
	}

	// Simple deferrable function timer
	defer tik.TimeIt("Detect & Print Parsable Formats for Inputs")()

	// Get provided string arguments in any time/date format
	dateStrings := os.Args[1:3]

	// DetectSharedFormats returns an error only if no formats are found
	sharedFormats, err := tik.DetectSharedFormats(dateStrings)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Create a sorted DateRange directly from provided strings
	// using the first common parsable format
	timeRange, _ := tik.NewTimeRangeFromStrings(
		dateStrings[0], dateStrings[1],
		"user-input date/time range",
		sharedFormats[0].Format)

	// MaximizeTimeRange returns a new TimeRange from the provided range with the
	// newest time being set to the end of the day, and oldest being set to day start.
	// Useful when you want newest & oldest date/times to be inclusive.
	maxBoundsRange := tik.MaximizeRangeBoundaries(timeRange)

	current := maxBoundsRange.Oldest
	newestDay := tik.ToDayStart(maxBoundsRange.Newest)
	for {
		// Easily set the HH:MM:SS to start of provided day
		currentDay := tik.ToDayStart(current)

		// Print results using all shared formats
		for _, shared := range sharedFormats {
			fmt.Println(current.Format(shared.Format))
		}

		if currentDay.Equal(newestDay) {
			break
		}

		// Simply increment or decrement the current day with a single value
		current = tik.AddDays(current, 1)
	}
	
	// tik.Timeit prints run time to console
}
```

