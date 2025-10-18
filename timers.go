package tik

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

// *****************************************************************************
//  ============================ PERFORMANCE TIMING ============================
// *****************************************************************************

// TimeIt can be deferred at the start of a function which will print
// to console the time it took for the enclosing function to return.
func TimeIt(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("tik | %s took %v\n", name, time.Since(start))
	}
}

// *****************************************************************************
//  ================================ STOP WATCH ================================
// *****************************************************************************

// Stopwatch struct on which methods act to reproduce general timer behavior.
type Stopwatch struct {
	startTime time.Time
	elapsed   time.Duration
	running   bool
	laps      []time.Duration
}

// NewStopWatch returns pointer to a new instance of Stopwatch.
// Stopwatch.Reset() may be used in place of repeating calls to NewStopwatch()
func NewStopwatch() *Stopwatch {
	return &Stopwatch{}
}

// Start activates the stopwatch.
// Sets current start time to time.Now and sets running to true.
func (s *Stopwatch) Start() {
	if !s.running {
		s.startTime = time.Now()
		s.running = true
	}
}

// Resume is a wrapper for Stopwatch.Start() to distinguish the initial start
// of the stopwatch vs. resuming an existing timer in the calling code.
func (s *Stopwatch) Resume() {
	s.Start()
}

// Stop halts the stopwatch. Returns the time.Duration that has elapsed
// since the timer was last started or resumed and sets running to false.
func (s *Stopwatch) Stop() time.Duration {
	if s.running {
		s.elapsed += time.Since(s.startTime)
		s.running = false
	}
	return s.elapsed
}

// Pause is a wrapper for Stopwatch.Stop() to distinguish the final stop of the
// stopwatch vs. pausing an existing timer in the calling code.
func (s *Stopwatch) Pause() time.Duration {
	return s.Stop()
}

// Reset sets all stopwatch values to default 0 values, except startTime,
// which will be set automatically on next call to Stopwatch.Start() (or resume)
func (s *Stopwatch) Reset() {
	s.elapsed = 0
	s.running = false
	s.laps = nil
}

// Elapsed returns the time.Duration that was last set by Stopwatch.Stop()
// or Stopwatch.Pause() or, if the Stopwatch is still runnning, returns
// elapsed time + the time since last start
func (s *Stopwatch) Elapsed() time.Duration {
	if s.running {
		return s.elapsed + time.Since(s.startTime)
	}
	return s.elapsed
}

// Lap calls Stopwatch.Elapsed() and appends the time.Duration
// to Stopwatch.laps slice. To get slice of laps, call Stopwatch.Laps()
func (s *Stopwatch) Lap() time.Duration {
	lapTime := s.Elapsed()
	s.laps = append(s.laps, lapTime)

	return lapTime
}

// Laps returns the slice of laps created by calling Stopwatch.Lap().
// Each lap will be an absolute time.Duration reflecting the time that passed
// since last call to Stopwatch.Start() or Stopwatch.Resume()
func (s *Stopwatch) Laps() []time.Duration {
	return s.laps
}

// AvgLap returns the average split time of all laps recorded so far
func (s *Stopwatch) AvgLap() time.Duration {
	splits := s.SplitTimes()
	if len(splits) == 0 {
		return 0
	}

	var totalTime time.Duration
	for _, t := range splits {
		totalTime += t
	}

	return totalTime / time.Duration(len(splits))
}

// AvgLap returns the median split time of all laps recorded so far
func (s *Stopwatch) MedianLap() time.Duration {
	splits := s.SplitTimes()
	if len(splits) == 0 {
		return 0
	}

	// Copy and sort
	sorted := make([]time.Duration, len(splits))
	copy(sorted, splits)
	slices.Sort(sorted)

	mid := len(sorted) / 2
	if len(sorted)%2 == 0 {
		// Even number of splits: return average of two middle values
		return (sorted[mid-1] + sorted[mid]) / 2
	}
	// Odd number of splits: return middle index
	return sorted[mid]
}

// SplitTimes returns a slice of time.Duration where [0] is the time that elapsed
// between initial start & first lap being called, and every entry following is
// the time.Duration that elapsed between current & prior entry.
func (s *Stopwatch) SplitTimes() []time.Duration {
	if len(s.laps) == 0 {
		return nil
	}

	splits := make([]time.Duration, len(s.laps))
	splits[0] = s.laps[0]

	for i := 1; i < len(s.laps); i++ {
		splits[i] = s.laps[i] - s.laps[i-1]
	}
	return splits
}

// IsRunning returns whether or not the current Stopwatch is currently active
func (s *Stopwatch) IsRunning() bool {
	return s.running
}

// *****************************************************************************
//  =============================== ACCUMULATOR ================================
// *****************************************************************************

// Accumulator struct used to safely track total time across multiple
// concurrent operations. Thread-safe for concurrent use.
type Accumulator struct {
	mu        sync.Mutex
	totalTime time.Duration
}

// NewAccumulator returns a pointer to new instance of Accumulator
func NewAccumulator() *Accumulator {
	return &Accumulator{}
}

// Start begins timing an operation and returns a function to call when done.
// The returned function should be called to record the elapsed time.
// This design allows multiple operations to run concurrently.
//
// Example usage:
//
//	defer acc.Start()()
//
// Or:
//
//	stop := acc.Start()
//
//	// ... do work ...
//
//	stop()
func (a *Accumulator) Start() func() {
	start := time.Now()
	return func() {
		elapsed := time.Since(start)
		a.mu.Lock()
		defer a.mu.Unlock()
		a.totalTime += elapsed
	}
}

// TotalTime returns the total time accumulated across all completed operations
func (a *Accumulator) TotalTime() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.totalTime
}

// Reset sets all Accumulator values to default state
func (a *Accumulator) Reset() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.totalTime = 0
}
