//ember:token-free
package css

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// compositeWords are the keywords of animation-composition, by the value of each.
//
//nolint:gochecknoglobals // lookup table
var compositeWords = []string{"replace", "add", "accumulate"}

// animationNamesDeclared is a list of animation-name as a declaration says it.
func animationNamesDeclared(names []values.AnimationName) string {
	texts := make([]string, len(names))
	for i, name := range names {
		texts[i] = kwNone
		if !name.None {
			texts[i] = keyframesNameDeclared(name.Name)
		}
	}

	return strings.Join(texts, ", ")
}

// keyframesNameDeclared is name as CSS names keyframes: the plain word where it reads
// back as one, a string otherwise.
func keyframesNameDeclared(name string) string {
	read := componentsOf(name)
	isWhole := len(read) == 1 && read[0].Kind == Ident && read[0].Text == name
	if isWhole && keyframesName(read[0]) == nil && !cssWide(name) {
		return name
	}

	return cssQuoted(name)
}

// iterationsDeclared is a list of animation-iteration-count as a declaration says it.
func iterationsDeclared(counts []float32) string {
	texts := make([]string, len(counts))
	for i, count := range counts {
		texts[i] = iterationsText(float64(count))
	}

	return strings.Join(texts, ", ")
}

var _ = writes(computed.PropAnimationCount, iterationsComputed, always)

// iterationsComputed is animation-iteration-count as getComputedStyle writes it.
func iterationsComputed(s *computed.Computed) string {
	if s.AnimationLists == nil {
		return ""
	}

	counts := s.AnimationLists.Iterations
	texts := make([]string, len(counts))
	for i, count := range counts {
		texts[i] = kwInfinite
		if !math.IsInf(float64(count), 1) {
			texts[i] = cssNum(float64(count))
		}
	}

	return strings.Join(texts, ", ")
}

func iterationsText(count float64) string {
	switch {
	case math.IsInf(count, 1):
		return kwInfinite
	case math.IsNaN(count), math.IsInf(count, -1):
		return fnCalc + "(" + calcNumber(count) + ")"
	default:
		return strconv.FormatFloat(count, 'f', -1, 32)
	}
}

func playStatesDeclared(paused []bool) string {
	texts := make([]string, len(paused))
	for i, held := range paused {
		texts[i] = kwRunning
		if held {
			texts[i] = kwPaused
		}
	}

	return strings.Join(texts, ", ")
}

func directionsDeclared(directions []computed.AnimationDirection) string {
	return wordsDeclared(directions, animationDirections)
}

func fillsDeclared(fills []computed.AnimationFill) string {
	return wordsDeclared(fills, animationFills)
}

func compositesDeclared(composites []computed.Composite) string {
	return wordsDeclared(composites, compositeWords)
}

// wordsDeclared is a list of values, each by its word; "" where one has none.
func wordsDeclared[T ~uint8](given []T, words []string) string {
	texts := make([]string, len(given))
	for i, value := range given {
		if int(value) >= len(words) {
			return ""
		}
		texts[i] = words[value]
	}

	return strings.Join(texts, ", ")
}
