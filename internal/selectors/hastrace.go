package selectors

import (
	"fmt"

	"github.com/lantervale/ember/internal/dom"
)

// hasTrace is measure only (ember#1635): the last answer of each :has()
// asked in a restyle pass, and how the answers of this one compare.
//
//nolint:gochecknoglobals // measure only
var hasTrace = struct {
	last                map[hasKey]bool
	first, same, turned int
	turnedOn            []string
}{last: map[hasKey]bool{}}

// traceAnswer compares an answer worked out in a pass with the last one.
func traceAnswer(key hasKey, answer bool) {
	was, asked := hasTrace.last[key]
	hasTrace.last[key] = answer
	switch {
	case !asked:
		hasTrace.first++
	case was == answer:
		hasTrace.same++
	default:
		hasTrace.turned++
		if len(hasTrace.turnedOn) < 12 {
			hasTrace.turnedOn = append(hasTrace.turnedOn,
				fmt.Sprintf("part has turned %v>%v on %s: %.120s", was, answer, tracedAnchor(key.anchor), key.rels.String()))
		}
	}
}

func tracedAnchor(n *dom.Node) string {
	name := n.TagName()
	if n.ID() != "" {
		name += "#" + n.ID()
	}
	for _, c := range n.Classes()[:min(len(n.Classes()), 2)] {
		name += "." + c
	}
	return name
}

// TakeHasTrace are the lines of the answers since it was last called.
func TakeHasTrace() []string {
	if hasTrace.first+hasTrace.same+hasTrace.turned == 0 {
		return nil
	}
	lines := append([]string{fmt.Sprintf("part has answers: %d first, %d unchanged, %d turned",
		hasTrace.first, hasTrace.same, hasTrace.turned)}, hasTrace.turnedOn...)
	hasTrace.first, hasTrace.same, hasTrace.turned, hasTrace.turnedOn = 0, 0, 0, nil
	return lines
}
