//ember:token-free
package css

import (
	"slices"
	"sync"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
	"github.com/lantervale/ember/ui/internal/agent"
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

// hintKey is what the declarations of a hint depend on: which hint it is, and the
// attributes it reads that are written, in their order.
type hintKey struct {
	place   int
	written [rules.HintAttributes]rules.Attribute
	count   int
}

// keptHints keeps the declarations of each hint and what it reads: elements alike
// hold the same ones, which is how the style cache knows them alike.
type keptHints struct {
	declared map[hintKey][]Declaration
}

// of is what hint says by key, kept for the next element unless k is nil.
func (k *keptHints) of(hint placedHint, key hintKey) []Declaration {
	if k != nil {
		declared, known := k.declared[key]
		if known {
			return declared
		}
	}

	written := slices.Clone(key.written[:key.count])
	declared := hint.Declares(written)
	if k != nil {
		k.keep(key, declared)
	}

	return declared
}

func (k *keptHints) keep(key hintKey, declared []Declaration) {
	if k.declared == nil || len(k.declared) >= inlineCap {
		k.declared = map[hintKey][]Declaration{}
	}
	k.declared[key] = declared
}

// readOn is what hint reads on carrier, false for nothing.
func (h placedHint) readOn(carrier *dom.Node) (hintKey, bool) {
	key := hintKey{place: h.place}
	for _, attribute := range carrier.Attrs() {
		if key.count == len(key.written) || !slices.Contains(h.Attributes, attribute.Name) {
			continue
		}
		key.written[key.count] = rules.Attribute(attribute)
		key.count++
	}

	return key, key.count > 0
}

// hints are the declarations an element's presentational attributes stand for, as
// HTML maps them and Chrome reads them (agent.Hints).
func hints(n *dom.Node) []*Declaration {
	return appendTypedHints(nil, n, nil)
}

// appendTypedHints adds to list the declarations n's attributes stand for by
// their typed hints, kept in kept unless it is nil.
func appendTypedHints(list []*Declaration, n *dom.Node, kept *keptHints) []*Declaration {
	for _, hint := range hintsByTag()[n.Tag()] {
		carrier := hintCarrier(hint.From, n)
		if carrier == nil {
			continue
		}
		key, written := hint.readOn(carrier)
		if !written {
			continue
		}
		list = appendDeclarations(list, kept.of(hint, key))
	}

	return list
}

// hintCarrier is the element whose attributes hint n, nil for none.
func hintCarrier(from rules.HintCarrier, n *dom.Node) *dom.Node {
	switch from {
	case rules.SourceAttributes:
		return dom.DimensionSource(n)
	case rules.TableAttributes:
		return tableOf(n)
	case rules.OwnAttributes:
		return n
	}

	return n
}

// tableOf is the table a cell, a row, a row group, a column or a column group
// belongs to.
func tableOf(n *dom.Node) *dom.Node {
	const levels = 3

	ancestor := n.Parent()
	for range levels {
		if ancestor == nil || ancestor.Tag() == dom.Table {
			return ancestor
		}
		ancestor = ancestor.Parent()
	}

	return nil
}

// hintedBelow are the attributes that hint what is inside the element they are on,
// keyed as dom.Pipeline.Changed: those of a table its cells and groups read.
//
//nolint:gochecknoglobals // made once a program
var hintedBelow = sync.OnceValue(func() map[string]bool {
	below := map[string]bool{}
	for _, hint := range agent.Hints() {
		if hint.From != rules.TableAttributes {
			continue
		}
		for _, attribute := range hint.Attributes {
			below["["+attribute] = true
		}
	}

	return below
})

// handedDown are the other attributes that restyle what is inside: valign, which a
// row hands its cells, and lang, whose language picks how lines break and where
// they are underlined.
//
//nolint:gochecknoglobals // lookup table
var handedDown = map[string]bool{
	"[valign":             true,
	selectors.LangChanged: true,
}

// appendDeclarations adds each of declarations to list, where it stands.
func appendDeclarations(list []*Declaration, declarations []Declaration) []*Declaration {
	list = slices.Grow(list, len(declarations))
	for i := range declarations {
		list = append(list, &declarations[i])
	}

	return list
}
