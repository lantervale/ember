//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/values"
)

// alwaysHolds is a feature every medium has, for a condition of no question.
const alwaysHolds = "(min-width: 0px)"

// mediaWritten is a media query list as its author wrote it, or as CSS for one of a
// condition written in Go.
func mediaWritten(list *conditions.List) string {
	if asked := list.Asked(); asked != nil {
		return conditionText(asked)
	}

	return list.Written()
}

// conditionText is c, a condition written in Go, as a media query.
func conditionText(c *conditions.Condition) string {
	said := conditions.Say(c)
	switch said.Form {
	case conditions.SaidNot:
		return "not " + conditionInParens(&said.Kids[0])
	case conditions.SaidAll:
		if len(said.Kids) == 0 {
			return alwaysHolds
		}

		return joinedConditions(said.Kids, " and ")
	case conditions.SaidAny:
		if len(said.Kids) == 0 {
			return "not " + alwaysHolds
		}

		return joinedConditions(said.Kids, " or ")
	case conditions.SaidWord:
		return "(" + featureName(said.Feature) + ": " + said.Word + ")"
	case conditions.SaidBound:
		return boundText(said)
	case conditions.SaidUnknown:
	}

	return "(unknown)"
}

// joinedConditions are kids side by side, one alone as it is.
func joinedConditions(kids []conditions.Condition, joiner string) string {
	if len(kids) == 1 {
		return conditionText(&kids[0])
	}

	texts := make([]string, len(kids))
	for i := range kids {
		texts[i] = conditionInParens(&kids[i])
	}

	return strings.Join(texts, joiner)
}

// conditionInParens is c where a query takes one question in parentheses: a feature has
// its own.
func conditionInParens(c *conditions.Condition) string {
	text := conditionText(c)
	if isOneFeature(c) {
		return text
	}

	return "(" + text + ")"
}

// isOneFeature reports whether c is written as one feature, which conditions of one
// question are too.
func isOneFeature(c *conditions.Condition) bool {
	said := conditions.Say(c)
	switch said.Form {
	case conditions.SaidNot:
		return false
	case conditions.SaidAll:
		return len(said.Kids) == 0 || len(said.Kids) == 1 && isOneFeature(&said.Kids[0])
	case conditions.SaidAny:
		return len(said.Kids) == 1 && isOneFeature(&said.Kids[0])
	case conditions.SaidUnknown, conditions.SaidWord, conditions.SaidBound:
	}

	return true
}

// boundText is a feature held to a length, at least or at most.
func boundText(said conditions.Said) string {
	bound := "min-"
	if said.Comparison == conditions.LessOrEqual {
		bound = "max-"
	}
	length := sizeDeclared(values.NewSize(computed.Fixed, values.Pixels(said.Number)))

	return "(" + bound + featureName(said.Feature) + ": " + length + ")"
}

// featureName is the name a media query asks feature by.
func featureName(feature *conditions.Feature) string {
	for name, named := range mediaFeatures {
		if named == feature && !strings.HasPrefix(name, "device-") {
			return name
		}
	}

	return ""
}
