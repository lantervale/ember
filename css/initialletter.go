package css

import (
	"fmt"
	"math"

	"github.com/lantervale/ember/internal/computed"
)

// checkInitialLetter takes normal, or a size of one line or more, then
// the line it sinks to, or drop or raise.
func checkInitialLetter(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNormal) {
		return nil
	}
	if len(v) == 0 || len(v) > 2 || v[0].Kind != Number || v[0].Num < 1 {
		return fmt.Errorf("expected normal, or a size of 1 or more and a sink")
	}
	if len(v) == 2 && !isWord(v[1], "drop", "raise") &&
		(v[1].Kind != Number || v[1].Num < 1 || v[1].Num != math.Trunc(v[1].Num)) {
		return fmt.Errorf("a sink is a whole number of lines from 1, drop or raise")
	}
	return nil
}

// initialLetterOf is initial-letter: no sink, or drop, is the size
// rounded down, as Chrome sinks it, and raise is 1.
func initialLetterOf(v []Component) computed.InitialLetter {
	if isWord(v[0], kwNormal) {
		return computed.InitialLetter{}
	}
	size := float32(v[0].Num)
	sink := max(int(math.Floor(float64(size))), 1)
	switch {
	case len(v) < 2 || isWord(v[1], "drop"):
	case isWord(v[1], "raise"):
		sink = 1
	default:
		sink = int(v[1].Num)
	}
	return computed.InitialLetter{Size: size, Sink: sink}
}
