//ember:token-free
package css

import (
	"slices"
	"sync"

	"github.com/lantervale/ember/ui/internal/agent"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

// placedHint is a hint by its place among all of them, which tells its values
// from another's.
type placedHint struct {
	rules.Hint
	place int
}

// hintsByTag are the typed hints of each element by its tag, in their order.
//
//nolint:gochecknoglobals // made once a program
var hintsByTag = sync.OnceValue(func() [][]placedHint {
	byTag := make([][]placedHint, dom.Unknown+1)
	for place, hint := range agent.Hints() {
		for _, name := range hint.Elements {
			tag, known := dom.TagNamed(name)
			if !known {
				tag = dom.Unknown
			}
			byTag[tag] = append(byTag[tag], placedHint{Hint: hint, place: place})
		}
	}

	return byTag
})

// hintValue is what the declarations of a hint depend on.
type hintValue struct {
	place int
	value string
}

// keptHints keeps the declarations of each hint and value: elements alike hold
// the same ones, which is how the style cache knows them alike.
type keptHints struct {
	declared map[hintValue][]Declaration
}

// of is what hint says of value, kept for the next element unless k is nil.
func (k *keptHints) of(hint placedHint, value string) []Declaration {
	if k == nil {
		return hint.Declares(value)
	}

	key := hintValue{place: hint.place, value: value}
	declared, known := k.declared[key]
	if known {
		return declared
	}

	declared = hint.Declares(value)
	if k.declared == nil || len(k.declared) >= inlineCap {
		k.declared = map[hintValue][]Declaration{}
	}
	k.declared[key] = declared

	return declared
}

// appendTypedHints adds to list the declarations n's attributes stand for by
// their typed hints, kept in kept unless it is nil.
func appendTypedHints(list []*Declaration, n *dom.Node, kept *keptHints) []*Declaration {
	for _, hint := range hintsByTag()[n.Tag()] {
		carrier := n
		if hint.OfSource {
			carrier = dom.DimensionSource(n)
		}
		value, written := carrier.Attr(hint.Attribute)
		if !written {
			continue
		}
		list = appendDeclarations(list, kept.of(hint, value))
	}

	return list
}

// appendDeclarations adds each of declarations to list, where it stands.
func appendDeclarations(list []*Declaration, declarations []Declaration) []*Declaration {
	list = slices.Grow(list, len(declarations))
	for i := range declarations {
		list = append(list, &declarations[i])
	}

	return list
}
