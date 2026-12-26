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

// keptTogether are the declarations of decls, in order, that are kept or dropped as one:
// the longhands of a transition written in Go, as its text is, and any other alone. A
// transition that lost its transition-property alone would move every property.
func keptTogether(decls []*rules.Declaration) iter.Seq[[]*rules.Declaration] {
	return func(yield func([]*rules.Declaration) bool) {
		for len(decls) > 0 {
			count := 1
			if startsATransition(decls) {
				count = len(properties.Shorthands["transition"])
			}

			if !yield(decls[:count]) {
				return
			}
			decls = decls[count:]
		}
	}
}

// startsATransition reports whether decls begin with the longhands of a transition, in
// the order style.Transition gives them.
func startsATransition(decls []*rules.Declaration) bool {
	if decls[0].Name() != computed.PropTransitionProperty {
		return false
	}

	longhands := properties.Shorthands["transition"]
	if len(decls) < len(longhands) {
		return false
	}

	for i, name := range longhands {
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

	return slices.ContainsFunc(names, func(name string) bool { return !movable(name) })
}

// movable reports whether a transition may name a property so: all, a variable, a
// longhand or a shorthand, a logical one too.
func movable(name string) bool {
	if name == computed.WordAll || strings.HasPrefix(name, "--") {
		return true
	}

	physical := properties.Physical(name, properties.Flow{})
	_, longhand := properties.Known[physical]

	return longhand || properties.Shorthands[physical] != nil
}

// refusedTransition reports whether the property does not take specified: durations with
// one that is no time from 0, or easings with one that is no timing function.
func refusedTransition(property string, specified any) bool {
	switch value := specified.(type) {
	case []float32:
		untimed := slices.ContainsFunc(value, func(seconds float32) bool { return !fromZero(seconds) })

		return property == computed.PropTransitionDuration && untimed
	case []computed.Easing:
		return slices.ContainsFunc(value, refusedEasing)
	default:
		return false
	}
}

// refusedEasing reports whether easing is no timing function: steps under 1, or a curve
// with a time outside 0 to 1 or a number that is none.
func refusedEasing(easing computed.Easing) bool {
	switch easing.Kind {
	case computed.Stepped:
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
