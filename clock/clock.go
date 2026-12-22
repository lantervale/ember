// Package clock tells the time finely enough to measure the parts of a
// frame on every system. Go's own time.Now moves on Windows with the
// system's timer tick, half a millisecond to sixteen, so a part shorter
// than a tick reads as nothing; this clock reads Windows' performance
// counter there, and is time.Now elsewhere.
//
// Its times are time.Times, to be compared with one another: beside one
// of time.Now they may stand a tick apart, and drift further on Windows
// over a long run. ui.Costs' runs are told by it, so whatever places them
// in a frame reads the frame's times from it too.
package clock

import "time"

// Now is the clock's time.
func Now() time.Time { return now() }

// Since is how long ago t, a time of this clock, was.
func Since(t time.Time) time.Duration { return now().Sub(t) }

// elapsed is how long ticks of a counter of frequency ticks a second
// last: whole seconds apart from the rest, as ticks times a second's
// nanoseconds overflows after a quarter of an hour.
func elapsed(ticks, frequency int64) time.Duration {
	seconds := ticks / frequency
	rest := ticks % frequency
	nanoseconds := rest * int64(time.Second) / frequency

	return time.Duration(seconds)*time.Second + time.Duration(nanoseconds)
}
