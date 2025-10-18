package tik_test

import (
	"bytes"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hoakus/tik"
)

// *****************************************************************************
//  ============================ PERFORMANCE TIMING ============================
// *****************************************************************************

func TestTimeIt(t *testing.T) {
	// Capture stdout to verify output
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Create a function that takes some time
	func() {
		defer tik.TimeIt("test operation")()
		time.Sleep(10 * time.Millisecond)
	}()

	// Restore stdout
	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Verify output contains expected elements
	if !strings.Contains(output, "tik |") {
		t.Errorf("TimeIt output missing 'tik |' prefix:\n     got: %q", output)
	}
	if !strings.Contains(output, "test operation") {
		t.Errorf("TimeIt output missing operation name:\n     got: %q", output)
	}
	if !strings.Contains(output, "took") {
		t.Errorf("TimeIt output missing 'took' keyword:\n     got: %q", output)
	}
}

// *****************************************************************************
//  ================================ STOP WATCH ================================
// *****************************************************************************

func TestNewStopwatch(t *testing.T) {
	sw := tik.NewStopwatch()
	if sw == nil {
		t.Fatal("NewStopwatch() returned nil")
	}
	if sw.IsRunning() {
		t.Error("New stopwatch should not be running")
	}
	if sw.Elapsed() != 0 {
		t.Errorf("New stopwatch elapsed time should be 0, got: %v", sw.Elapsed())
	}
}

func TestStopwatch_Start(t *testing.T) {
	sw := tik.NewStopwatch()
	sw.Start()

	if !sw.IsRunning() {
		t.Error("Stopwatch should be running after Start()")
	}

	time.Sleep(10 * time.Millisecond)
	elapsed := sw.Elapsed()

	if elapsed < 10*time.Millisecond {
		t.Errorf("Elapsed time too short:\n     got: %v\n     expected: >= 10ms", elapsed)
	}
}

func TestStopwatch_Stop(t *testing.T) {
	sw := tik.NewStopwatch()
	sw.Start()
	time.Sleep(10 * time.Millisecond)
	elapsed := sw.Stop()

	if sw.IsRunning() {
		t.Error("Stopwatch should not be running after Stop()")
	}

	if elapsed < 10*time.Millisecond {
		t.Errorf("Stopped elapsed time too short:\n     got: %v\n     expected: >= 10ms", elapsed)
	}

	// Verify elapsed time doesn't change after stopping
	time.Sleep(5 * time.Millisecond)
	elapsedAfter := sw.Elapsed()
	if elapsedAfter != elapsed {
		t.Errorf("Elapsed time changed after stop:\n     before: %v\n     after: %v", elapsed, elapsedAfter)
	}
}

func TestStopwatch_Resume(t *testing.T) {
	sw := tik.NewStopwatch()
	sw.Start()
	time.Sleep(10 * time.Millisecond)
	sw.Pause()

	firstElapsed := sw.Elapsed()

	sw.Resume()
	time.Sleep(10 * time.Millisecond)
	sw.Stop()

	totalElapsed := sw.Elapsed()

	if totalElapsed < 20*time.Millisecond {
		t.Errorf("Total elapsed time too short:\n     got: %v\n     expected: >= 20ms", totalElapsed)
	}

	if totalElapsed <= firstElapsed {
		t.Errorf("Total elapsed should be greater than first pause:\n     total: %v\n     first: %v", totalElapsed, firstElapsed)
	}
}

func TestStopwatch_Reset(t *testing.T) {
	sw := tik.NewStopwatch()
	sw.Start()
	time.Sleep(10 * time.Millisecond)
	sw.Lap()
	sw.Stop()

	sw.Reset()

	if sw.IsRunning() {
		t.Error("Stopwatch should not be running after Reset()")
	}
	if sw.Elapsed() != 0 {
		t.Errorf("Elapsed time should be 0 after Reset(), got: %v", sw.Elapsed())
	}
	if len(sw.Laps()) != 0 {
		t.Errorf("Laps should be empty after Reset(), got: %d laps", len(sw.Laps()))
	}
}

func TestStopwatch_Elapsed_WhileRunning(t *testing.T) {
	sw := tik.NewStopwatch()
	sw.Start()

	time.Sleep(10 * time.Millisecond)
	elapsed1 := sw.Elapsed()

	time.Sleep(10 * time.Millisecond)
	elapsed2 := sw.Elapsed()

	if elapsed2 <= elapsed1 {
		t.Errorf("Elapsed time should increase while running:\n     first: %v\n     second: %v", elapsed1, elapsed2)
	}
}

func TestStopwatch_Lap(t *testing.T) {
	sw := tik.NewStopwatch()
	sw.Start()

	time.Sleep(10 * time.Millisecond)
	lap1 := sw.Lap()

	time.Sleep(10 * time.Millisecond)
	lap2 := sw.Lap()

	time.Sleep(10 * time.Millisecond)
	lap3 := sw.Lap()

	laps := sw.Laps()
	if len(laps) != 3 {
		t.Errorf("Expected 3 laps, got: %d", len(laps))
	}

	if laps[0] != lap1 || laps[1] != lap2 || laps[2] != lap3 {
		t.Errorf("Laps() returned different values than Lap() calls")
	}

	// Each lap should be greater than the previous (cumulative)
	if lap2 <= lap1 || lap3 <= lap2 {
		t.Errorf("Laps should be cumulative and increasing:\n     lap1: %v\n     lap2: %v\n     lap3: %v", lap1, lap2, lap3)
	}
}

func TestStopwatch_SplitTimes(t *testing.T) {
	sw := tik.NewStopwatch()
	sw.Start()

	time.Sleep(10 * time.Millisecond)
	sw.Lap()

	time.Sleep(15 * time.Millisecond)
	sw.Lap()

	time.Sleep(20 * time.Millisecond)
	sw.Lap()

	splits := sw.SplitTimes()
	if len(splits) != 3 {
		t.Errorf("Expected 3 splits, got: %d", len(splits))
	}

	// First split should be around 10ms
	if splits[0] < 10*time.Millisecond {
		t.Errorf("First split too short:\n     got: %v\n     expected: >= 10ms", splits[0])
	}

	// Second split should be around 15ms
	if splits[1] < 15*time.Millisecond {
		t.Errorf("Second split too short:\n     got: %v\n     expected: >= 15ms", splits[1])
	}

	// Third split should be around 20ms
	if splits[2] < 20*time.Millisecond {
		t.Errorf("Third split too short:\n     got: %v\n     expected: >= 20ms", splits[2])
	}

	// Verify splits are independent (not cumulative)
	laps := sw.Laps()
	if splits[0] != laps[0] {
		t.Errorf("First split should equal first lap:\n     split: %v\n     lap: %v", splits[0], laps[0])
	}
	if splits[1] == laps[1] {
		t.Errorf("Second split should not equal second lap (should be delta):\n     split: %v\n     lap: %v", splits[1], laps[1])
	}
}

func TestStopwatch_SplitTimes_NoLaps(t *testing.T) {
	sw := tik.NewStopwatch()
	splits := sw.SplitTimes()

	if splits != nil {
		t.Errorf("SplitTimes() should return nil when no laps, got: %v", splits)
	}
}

func TestStopwatch_AvgLap(t *testing.T) {
	sw := tik.NewStopwatch()
	sw.Start()

	// Create 3 laps with known durations
	time.Sleep(10 * time.Millisecond)
	sw.Lap()

	time.Sleep(20 * time.Millisecond)
	sw.Lap()

	time.Sleep(30 * time.Millisecond)
	sw.Lap()

	avg := sw.AvgLap()

	// Average should be approximately (10 + 20 + 30) / 3 = 20ms
	if avg < 15*time.Millisecond || avg > 25*time.Millisecond {
		t.Errorf("Average lap time out of expected range:\n     got: %v\n     expected: ~20ms", avg)
	}
}

func TestStopwatch_AvgLap_NoLaps(t *testing.T) {
	sw := tik.NewStopwatch()
	avg := sw.AvgLap()

	if avg != 0 {
		t.Errorf("AvgLap() should return 0 when no laps, got: %v", avg)
	}
}

func TestStopwatch_MedianLap(t *testing.T) {
	sw := tik.NewStopwatch()
	sw.Start()

	// Create 5 laps with known durations
	time.Sleep(10 * time.Millisecond)
	sw.Lap()

	time.Sleep(15 * time.Millisecond)
	sw.Lap()

	time.Sleep(20 * time.Millisecond)
	sw.Lap()

	time.Sleep(25 * time.Millisecond)
	sw.Lap()

	time.Sleep(30 * time.Millisecond)
	sw.Lap()

	median := sw.MedianLap()

	// Median should be approximately the middle value (20ms)
	if median < 15*time.Millisecond || median > 25*time.Millisecond {
		t.Errorf("Median lap time out of expected range:\n     got: %v\n     expected: ~20ms", median)
	}
}

func TestStopwatch_MedianLap_EvenCount(t *testing.T) {
	sw := tik.NewStopwatch()
	sw.Start()

	// Create 4 laps
	time.Sleep(10 * time.Millisecond)
	sw.Lap()

	time.Sleep(15 * time.Millisecond)
	sw.Lap()

	time.Sleep(20 * time.Millisecond)
	sw.Lap()

	time.Sleep(25 * time.Millisecond)
	sw.Lap()

	median := sw.MedianLap()

	// Median should be average of two middle values
	if median < 12*time.Millisecond || median > 22*time.Millisecond {
		t.Errorf("Median lap time out of expected range:\n     got: %v\n     expected: ~17.5ms", median)
	}
}

func TestStopwatch_MedianLap_NoLaps(t *testing.T) {
	sw := tik.NewStopwatch()
	median := sw.MedianLap()

	if median != 0 {
		t.Errorf("MedianLap() should return 0 when no laps, got: %v", median)
	}
}

// *****************************************************************************
//  =============================== ACCUMULATOR ================================
// *****************************************************************************

func TestNewAccumulator(t *testing.T) {
	acc := tik.NewAccumulator()
	if acc == nil {
		t.Fatal("NewAccumulator() returned nil")
	}
	if acc.TotalTime() != 0 {
		t.Errorf("New accumulator should have 0 total time, got: %v", acc.TotalTime())
	}
}

func TestAccumulator_StartStop(t *testing.T) {
	acc := tik.NewAccumulator()

	stop := acc.Start()
	time.Sleep(10 * time.Millisecond)
	stop()

	totalTime := acc.TotalTime()
	if totalTime < 10*time.Millisecond {
		t.Errorf("Total time too short:\n     got: %v\n     expected: >= 10ms", totalTime)
	}
}

func TestAccumulator_DeferPattern(t *testing.T) {
	acc := tik.NewAccumulator()

	func() {
		defer acc.Start()()
		time.Sleep(10 * time.Millisecond)
	}()

	totalTime := acc.TotalTime()
	if totalTime < 10*time.Millisecond {
		t.Errorf("Total time too short:\n     got: %v\n     expected: >= 10ms", totalTime)
	}
}

func TestAccumulator_MultipleOperations(t *testing.T) {
	acc := tik.NewAccumulator()

	// Operation 1
	stop1 := acc.Start()
	time.Sleep(10 * time.Millisecond)
	stop1()

	// Operation 2
	stop2 := acc.Start()
	time.Sleep(10 * time.Millisecond)
	stop2()

	// Operation 3
	stop3 := acc.Start()
	time.Sleep(10 * time.Millisecond)
	stop3()

	totalTime := acc.TotalTime()
	if totalTime < 30*time.Millisecond {
		t.Errorf("Total time too short:\n     got: %v\n     expected: >= 30ms", totalTime)
	}
}

func TestAccumulator_Reset(t *testing.T) {
	acc := tik.NewAccumulator()

	stop := acc.Start()
	time.Sleep(10 * time.Millisecond)
	stop()

	acc.Reset()

	if acc.TotalTime() != 0 {
		t.Errorf("Expected 0 total time after Reset(), got: %v", acc.TotalTime())
	}
}

func TestAccumulator_ConcurrentOperations(t *testing.T) {
	// This test verifies concurrent operations are properly tracked
	acc := tik.NewAccumulator()
	numGoroutines := 10
	var wg sync.WaitGroup

	// Run multiple operations concurrently
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer acc.Start()()
			time.Sleep(10 * time.Millisecond)
		}()
	}

	wg.Wait()

	// All operations ran concurrently, so total time should be much less than sum
	// but we still accumulated all their individual times
	totalTime := acc.TotalTime()

	// Each operation is at least 10ms, so total should be at least 100ms
	minExpectedTime := time.Duration(numGoroutines) * 10 * time.Millisecond
	if totalTime < minExpectedTime {
		t.Errorf("Total time too short:\n     got: %v\n     expected: >= %v", totalTime, minExpectedTime)
	}

}

func TestAccumulator_PartialOperation(t *testing.T) {
	acc := tik.NewAccumulator()

	// Start but don't stop yet
	stop := acc.Start()
	time.Sleep(10 * time.Millisecond)

	// TotalTime should be 0 until we call stop
	if acc.TotalTime() != 0 {
		t.Errorf("TotalTime should be 0 before stop is called, got: %v", acc.TotalTime())
	}

	stop()

	// Now it should be recorded
	if acc.TotalTime() < 10*time.Millisecond {
		t.Errorf("Total time too short after stop:\n     got: %v\n     expected: >= 10ms", acc.TotalTime())
	}
}

// *****************************************************************************
//  ================================ BENCHMARKS ================================
// *****************************************************************************

func BenchmarkStopwatch_Start(b *testing.B) {
	sw := tik.NewStopwatch()
	for i := 0; i < b.N; i++ {
		sw.Start()
	}
}

func BenchmarkStopwatch_Stop(b *testing.B) {
	sw := tik.NewStopwatch()
	for i := 0; i < b.N; i++ {
		sw.Start()
		sw.Stop()
	}
}

func BenchmarkStopwatch_Lap(b *testing.B) {
	sw := tik.NewStopwatch()
	sw.Start()
	for i := 0; i < b.N; i++ {
		sw.Lap()
	}
}

func BenchmarkStopwatch_Elapsed(b *testing.B) {
	sw := tik.NewStopwatch()
	sw.Start()
	for i := 0; i < b.N; i++ {
		_ = sw.Elapsed()
	}
}

func BenchmarkAccumulator_StartStop(b *testing.B) {
	acc := tik.NewAccumulator()
	for i := 0; i < b.N; i++ {
		stop := acc.Start()
		stop()
	}
}

func BenchmarkAccumulator_TotalTime(b *testing.B) {
	acc := tik.NewAccumulator()
	for i := 0; i < b.N; i++ {
		_ = acc.TotalTime()
	}
}

func BenchmarkAccumulator_Defer(b *testing.B) {
	acc := tik.NewAccumulator()
	for i := 0; i < b.N; i++ {
		func() {
			defer acc.Start()()
		}()
	}
}
