// Package kept says whether a Document draws its still frames from the
// recording the GPU keeps of them (decision 0286), for the tests that
// hold a replay to a whole paint: EMBER_UI_KEPT=off paints every frame
// whole, and EMBER_UI_KEPT=check has every replayed frame compared with a
// whole paint of the same, triangle for triangle, and a difference
// reported.
package kept

import (
	"os"
	"sync/atomic"
)

// Mode is how a Document draws a frame nothing changed in.
type Mode int32

const (
	// On replays the frame from its recording.
	On Mode = iota
	// Off paints every frame whole.
	Off
	// Check replays and paints whole, and reports where they differ.
	Check
)

//nolint:gochecknoglobals // one switch for the process, set from the environment or by a test
var (
	mode    atomic.Int32
	differ  atomic.Pointer[func(what string)]
	holding atomic.Bool
	held    atomic.Int64
	between atomic.Bool
)

//nolint:gochecknoinits // the environment's switch, read once
func init() {
	switch os.Getenv("EMBER_UI_KEPT") {
	case "off":
		mode.Store(int32(Off))
	case "check":
		mode.Store(int32(Check))
	}
}

// Now is the mode Documents draw in.
func Now() Mode { return Mode(mode.Load()) }

// Set has Documents draw in mode m and, when report is not nil, tells it
// of each difference Check finds, which panics otherwise. It returns what
// puts the last mode and report back.
func Set(m Mode, report func(what string)) func() {
	was, told := mode.Swap(int32(m)), differ.Load()
	if report != nil {
		differ.Store(&report)
	} else {
		differ.Store(nil)
	}

	return func() {
		mode.Store(was)
		differ.Store(told)
	}
}

// Differ reports a difference Check found.
func Differ(what string) {
	if report := differ.Load(); report != nil {
		(*report)(what)
		return
	}
	panic("ui: a replayed frame differs from a whole paint: " + what)
}

// Hold runs check, a whole paint held against a replay: what paints
// meanwhile draws for the comparison alone, so a Document met in it
// replays what it last drew instead of drawing a frame of its own.
func Hold(check func()) {
	holding.Store(true)
	defer holding.Store(false)
	held.Add(1)

	check()
}

// Held is how many checks have run: a test's proof that a frame was held.
func Held() int { return int(held.Load()) }

// Between notes that a frame drawn under Check has a chunk placed between two pixels, by a
// transform that moves: its text keeps the part of a pixel it was drawn at, where a whole
// paint has it on another (decision 0286). TookBetween reports it, once.
func Between() {
	if Now() == Check {
		between.Store(true)
	}
}

func TookBetween() bool { return between.Swap(false) }

// Holding reports whether a check is painting.
func Holding() bool { return holding.Load() }
