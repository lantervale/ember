package clock_test

import (
	"testing"
	"time"

	"github.com/lantervale/ember/clock"
	"github.com/stretchr/testify/assert"
)

func TestTheClockMovesInStepsFarFinerThanAFrame(t *testing.T) {
	finest := time.Hour
	for range 20 {
		start := clock.Now()
		step := time.Duration(0)
		for step == 0 {
			step = clock.Since(start)
		}
		finest = min(finest, step)
	}

	assert.Less(t, finest, 100*time.Microsecond, "Windows' own time.Now steps by half a millisecond or more")
}

func TestTheClockNeverGoesBack(t *testing.T) {
	last := clock.Now()
	for range 10_000 {
		now := clock.Now()
		if now.Before(last) {
			t.Fatalf("%v came after %v", now, last)
		}
		last = now
	}
}

func TestTheClockKeepsPaceWithTheSystems(t *testing.T) {
	const nap = 100 * time.Millisecond
	systemStart := time.Now()
	start := clock.Now()

	time.Sleep(nap)

	took := clock.Since(start)
	systemTook := time.Since(systemStart)
	assert.InDelta(t, systemTook, took, float64(40*time.Millisecond), "within two of Windows' ticks")
}

func TestSinceIsWhatLiesBetweenTwoOfTheClocksTimes(t *testing.T) {
	start := clock.Now()

	before := clock.Now().Sub(start)
	since := clock.Since(start)
	after := clock.Now().Sub(start)

	assert.LessOrEqual(t, before, since)
	assert.LessOrEqual(t, since, after)
}

func TestTheClockTellsTheTimeOfDay(t *testing.T) {
	systems := time.Now().Round(0)
	clocks := clock.Now().Round(0)

	assert.WithinDuration(t, systems, clocks, time.Second)
}

func TestReadingTheClockAllocatesNothing(t *testing.T) {
	start := clock.Now()
	var told time.Time
	var took time.Duration

	now := testing.AllocsPerRun(1000, func() { told = clock.Now() })
	since := testing.AllocsPerRun(1000, func() { took = clock.Since(start) })

	assert.Zero(t, now, "Now, read at %v", told)
	assert.Zero(t, since, "Since, %v on", took)
}
