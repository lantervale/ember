package cascade

import (
	"iter"
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// writtenTogether are the longhands style.Transition and style.Animation give, in their
// order, by the first of them.
//
//nolint:gochecknoglobals // lookup table
var writtenTogether = map[string][]string{
	computed.PropTransitionProperty: properties.Shorthands["transition"],
	computed.PropAnimationName: {
		computed.PropAnimationName,
		computed.PropAnimationDuration,
		computed.PropAnimationTiming,
		computed.PropAnimationDelay,
		computed.PropAnimationCount,
		computed.PropAnimationDir,
		computed.PropAnimationFill,
		computed.PropAnimationPlay,
		computed.PropAnimationComposition,
	},
}

// keptTogether are the declarations of decls, in order, that are kept or dropped as one:
// the longhands of a transition or an animation written in Go, as its text is, and any
// other alone. A transition that lost its transition-property alone would move every
// property.
func keptTogether(decls []*rules.Declaration) iter.Seq[[]*rules.Declaration] {
	return func(yield func([]*rules.Declaration) bool) {
		for len(decls) > 0 {
			count := 1
			longhands := writtenTogether[decls[0].Name()]
			if startsWith(decls, longhands) {
				count = max(count, len(longhands))
			}

			if !yield(decls[:count]) {
				return
			}
			decls = decls[count:]
		}
	}
}

// startsWith reports whether decls begin with those of the properties names, in order.
func startsWith(decls []*rules.Declaration, names []string) bool {
	if len(decls) < len(names) {
		return false
	}

	for i, name := range names {
		if decls[i].Name() != name {
			return false
		}
	}

	return true
}

// refusedOf is the first of decls whose property does not take its value, nil for none.
func refusedOf(decls []*rules.Declaration) *rules.Declaration {
	for _, d := range decls {
		if refuses(d) {
			return d
		}
	}

	return nil
}

// refusedTargets reports whether transition-property does not take names: one the
// engine does not know, or none beside another.
func refusedTargets(names []string) bool {
	if len(names) == 1 && names[0] == computed.WordNone {
		return false
	}

	return slices.ContainsFunc(names, func(name string) bool { return !properties.Moves(name) })
}

// meantTargets asks whether each name of d that no property has, d being a
// transition-property, was meant to be the one nearest to it; "" for any other d, and where
// no name is near.
func meantTargets(d *rules.Declaration) string {
	specified, _ := d.Specified()
	names, listed := specified.([]string)
	if !listed || d.Name() != computed.PropTransitionProperty {
		return ""
	}

	var asked strings.Builder
	for _, name := range names {
		if properties.Moves(name) {
			continue
		}
		if meant := properties.Nearest(name); meant != "" {
			asked.WriteString("; " + name + ": did you mean " + meant + "?")
		}
	}

	return asked.String()
}

// refusedTransition reports whether the property, a longhand of transition or animation,
// does not take specified: durations with one that is no time from 0, a wait that is no
// time, iterations under 0, easings with one that is no timing function, or a word CSS
// has not.
func refusedTransition(property string, specified any) bool {
	switch value := specified.(type) {
	case []float32:
		return refusedNumbers(property, value)
	case []computed.Easing:
		return slices.ContainsFunc(value, refusedEasing)
	case []computed.AnimationDirection:
		return slices.Max(value) > computed.AnimateAlternateReverse
	case []computed.AnimationFill:
		return slices.Max(value) > computed.FillBoth
	case []computed.Composite:
		return slices.Max(value) > computed.ComposeAccumulate
	default:
		return false
	}
}

// refusedNumbers reports whether the property does not take one of numbers.
func refusedNumbers(property string, numbers []float32) bool {
	return slices.ContainsFunc(numbers, func(number float32) bool {
		switch property {
		case computed.PropTransitionDuration, computed.PropAnimationDuration:
			return !fromZero(number)
		case computed.PropAnimationDelay:
			return !fromZero(max(number, -number))
		case computed.PropAnimationCount:
			forever := math.IsInf(float64(number), 1)

			return !forever && !fromZero(number)
		default:
			return false
		}
	})
}

// refusedEasing reports whether easing is no timing function: steps under 1, or under 2
// with jump-none, or a curve with a time outside 0 to 1 or a number that is none.
func refusedEasing(easing computed.Easing) bool {
	switch easing.Kind {
	case computed.Stepped:
		if easing.Jump == computed.JumpNone {
			return easing.Steps < 2
		}

		return easing.Steps < 1
	case computed.CubicBezier:
		return refusedCurve(easing.Curve)
	case computed.Ease, computed.Linear, computed.EaseIn, computed.EaseOut, computed.EaseInOut:
	}

	return false
}

func refusedCurve(curve [4]float64) bool {
	for i, number := range curve {
		isTime := i%2 == 0
		if isTime && (number < 0 || number > 1) {
			return true
		}
		if math.IsNaN(number) || math.IsInf(number, 0) {
			return true
		}
	}

	return false
}
