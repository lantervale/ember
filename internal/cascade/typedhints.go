package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// hinting is what attributes say of the elements they stand on by the hints of a
// sheet, sorted once for every Document that reads it.
type hinting struct {
	// byTag are the hints of each element by its tag, in their order.
	byTag [][]*rules.Hint
	// below are the attributes that hint what is inside the element they are on,
	// keyed as dom.Pipeline.Changed: those of a table its cells and groups read.
	below map[string]bool
}

// newHinting is hints sorted, nil for none.
func newHinting(hints []rules.Hint) *hinting {
	if len(hints) == 0 {
		return nil
	}

	h := &hinting{
		byTag: make([][]*rules.Hint, dom.Unknown+1),
		below: map[string]bool{},
	}
	for i := range hints {
		h.add(&hints[i])
	}

	return h
}

func (h *hinting) add(hint *rules.Hint) {
	for _, name := range hint.Elements {
		tag, known := dom.TagNamed(name)
		if !known {
			tag = dom.Unknown
		}
		h.byTag[tag] = append(h.byTag[tag], hint)
	}

	if hint.From != rules.TableAttributes {
		return
	}
	for _, attribute := range hint.Attributes {
		h.below["["+attribute] = true
	}
}

// hintingsOf are those of sheets, in their order.
func hintingsOf(sheets []*rules.Sheet) []*hinting {
	var out []*hinting
	for _, s := range sheets {
		h := indexed(s).hinting
		if h != nil {
			out = append(out, h)
		}
	}

	return out
}

// hintsBelow reports whether key, as dom.Pipeline.Changed writes an attribute,
// hints what is inside the element it is on.
func hintsBelow(hintings []*hinting, key string) bool {
	return slices.ContainsFunc(hintings, func(h *hinting) bool { return h.below[key] })
}

// hintKey is what the declarations of a hint depend on: which hint it is, and the
// attributes it reads that are written, in their order.
type hintKey struct {
	hint    *rules.Hint
	written [rules.HintAttributes]rules.Attribute
	count   int
}

// keptHints keeps the declarations of each hint and what it reads: elements alike
// hold the same ones, which is how the style cache knows them alike.
type keptHints struct {
	declared map[hintKey][]rules.Declaration
}

// of is what the hint of key says by it, kept for the next element unless k is nil.
func (k *keptHints) of(key hintKey) []rules.Declaration {
	if k != nil {
		declared, known := k.declared[key]
		if known {
			return declared
		}
	}

	written := slices.Clone(key.written[:key.count])
	declared := key.hint.Declares(written)
	if k != nil {
		k.keep(key, declared)
	}

	return declared
}

// hintCap is how many hints the cache keeps before it starts over.
const hintCap = 4096

func (k *keptHints) keep(key hintKey, declared []rules.Declaration) {
	if k.declared == nil || len(k.declared) >= hintCap {
		k.declared = map[hintKey][]rules.Declaration{}
	}
	k.declared[key] = declared
}

// readOn is what hint reads on carrier, false for nothing.
func readOn(carrier *dom.Node, hint *rules.Hint) (hintKey, bool) {
	key := hintKey{hint: hint}
	for _, attribute := range dom.AttributesOf(carrier) {
		if key.count == len(key.written) || !slices.Contains(hint.Attributes, attribute.Name) {
			continue
		}
		key.written[key.count] = rules.Attribute(attribute.Attr)
		key.count++
	}

	return key, key.count > 0
}

// appendHints adds to list the declarations n's presentational attributes stand
// for by hintings, as HTML maps them and Chrome reads them, kept in kept unless it
// is nil.
func appendHints(list []*rules.Declaration, n *dom.Node, hintings []*hinting, kept *keptHints) []*rules.Declaration {
	if dom.TagOf(n) == dom.Svg {
		for _, hint := range svgHints {
			if key, written := readOn(n, hint); written {
				list = appendDeclarations(list, kept.of(key))
			}
		}
	}
	for _, h := range hintings {
		for _, hint := range h.byTag[dom.TagOf(n)] {
			carrier := hintCarrier(hint.From, n)
			if carrier == nil {
				continue
			}
			key, written := readOn(carrier, hint)
			if !written {
				continue
			}
			list = appendDeclarations(list, kept.of(key))
		}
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

	ancestor := dom.ParentOf(n)
	for range levels {
		if ancestor == nil || dom.TagOf(ancestor) == dom.Table {
			return ancestor
		}
		ancestor = dom.ParentOf(ancestor)
	}

	return nil
}

// handedDown are the other changes that restyle what is inside: valign, which a
// row hands its cells, lang, whose language picks how lines break and where
// they are underlined, and the element put in another place.
//
//nolint:gochecknoglobals // lookup table
var handedDown = map[string]bool{
	dom.Moved:             true,
	"[valign":             true,
	selectors.LangChanged: true,
}

// appendDeclarations adds each of declarations to list, where it stands.
func appendDeclarations(list []*rules.Declaration, declarations []rules.Declaration) []*rules.Declaration {
	list = slices.Grow(list, len(declarations))
	for i := range declarations {
		list = append(list, &declarations[i])
	}

	return list
}
