package css

import (
	"math"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// readEntries reads a comma-separated list of entries of one component, each
// with read. A list with one that reads as nothing reads as nothing.
func readEntries[T any](v []Component, read func(c Component) (T, bool)) ([]T, bool) {
	entries := make([]T, 0, len(v)/2+1)
	ok := len(v) > 0
	for _, c := range v {
		if c.Kind == Comma {
			continue
		}

		value, reads := read(c)
		entries = append(entries, value)
		ok = ok && reads
	}

	return entries, ok
}

// readTime reads one time in seconds, a negative one as it is.
func readTime(c Component) (float32, bool) {
	seconds, err := duration(c)

	return float32(seconds), err == nil
}

// readEasing reads one timing function, kept as its text.
func readEasing(c Component) (string, bool) {
	return c.String(), true
}

// readTransitionTarget reads what one entry of transition-property names, a
// custom property's name as written.
func readTransitionTarget(c Component) (string, bool) {
	if strings.HasPrefix(c.Text, "--") {
		return c.Text, true
	}

	return strings.ToLower(c.Text), true
}

// readDiscrete reads one entry of transition-behavior: whether it is
// allow-discrete.
func readDiscrete(c Component) (bool, bool) {
	return isWord(c, kwAllowDiscrete), true
}

// specifiedAnimationName is one entry of animation-name: a name, or none,
// which a name in quotes can also read.
type specifiedAnimationName struct {
	name string
	none bool
}

func readAnimationName(c Component) (specifiedAnimationName, bool) {
	if isWord(c, kwNone) {
		return specifiedAnimationName{none: true}, true
	}

	return specifiedAnimationName{name: c.Text}, true
}

// readIterations reads one iteration count, +Inf for infinite.
func readIterations(c Component) (float32, bool) {
	if c.Kind == Number {
		return float32(c.Num), true
	}

	return float32(math.Inf(1)), isWord(c, kwInfinite)
}

func readPlayDirection(c Component) (computed.AnimationDirection, bool) {
	for i, name := range animationDirections {
		if isWord(c, name) {
			return computed.AnimationDirection(i), true
		}
	}

	return computed.AnimateNormal, false
}

func readFill(c Component) (computed.AnimationFill, bool) {
	for i, name := range animationFills {
		if isWord(c, name) {
			return computed.AnimationFill(i), true
		}
	}

	return computed.FillNone, false
}

func readPaused(c Component) (bool, bool) {
	return isWord(c, kwPaused), true
}

func readComposite(c Component) (computed.Composite, bool) {
	return compositeOf(c), true
}

// compositeOf reads an animation-composition keyword.
func compositeOf(c Component) computed.Composite {
	switch {
	case isWord(c, "add"):
		return computed.ComposeAdd
	case isWord(c, "accumulate"):
		return computed.ComposeAccumulate
	}

	return computed.ComposeReplace
}
