package cascade

import (
	"slices"

	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// Answers are what a reader asks of the element: what a late value asks
// (rules.Element), and what the token path asks besides.
type Answers interface {
	rules.Element
	// Alone says the value being settled is the element's own, whatever the
	// rest of what is asked.
	Alone()
	// SettledCustom is the custom property name as the element stands: its
	// own once they are worked out, those it starts from until then.
	SettledCustom(name string) (computed.Custom, bool)
	// ParentCustom is the custom property name of the element's parent.
	ParentCustom(name string) (computed.Custom, bool)
	// LeftUnder is the declaration that gives the property name its value once d is
	// rolled back by keyword, a revert or a revert-layer it came to on the element; nil
	// for none.
	LeftUnder(name string, d *rules.Declaration, keyword rules.Keyword) *rules.Declaration
	// IsRoot reports whether the element is the root, whose root units are
	// its own.
	IsRoot() bool
	// Registered are the custom properties and functions the page defines, nil
	// for none: the language's own (registryIn).
	Registered() RegisteredProperties
	// Dark reports whether the element's colours are those of a dark scheme.
	Dark() bool
	// Units are what the units of d stand for on the element.
	Units(d *values.Dim) *values.Units
	// MediumMatches reports whether one of queries holds on the medium.
	MediumMatches(queries *conditions.List) bool
	// Path tells the element from the others of its document, for a
	// random() of its own.
	Path() string
}

// What the element answers its reader (answers), besides what it answers a
// late value (late.go).

// Alone has the value being settled kept for no other element.
func (x *ctx) Alone() { x.late.unshared = true }

func (x *ctx) SettledCustom(name string) (computed.Custom, bool) {
	x.reads = append(x.reads, name)

	return x.c.Customs.Get(name)
}

func (x *ctx) ParentCustom(name string) (computed.Custom, bool) {
	x.reads = append(x.reads, name)

	return x.parent.Customs.Get(name)
}

// readNames are the custom properties the element's values read, sorted
// once each, nil for none.
func (x *ctx) readNames() []string {
	if len(x.reads) == 0 {
		return nil
	}
	slices.Sort(x.reads)

	return slices.Clone(slices.Compact(x.reads))
}

func (x *ctx) IsRoot() bool { return x.root }

func (x *ctx) Registered() RegisteredProperties { return x.env.props }

// MediumMatches notes the medium was read, so a change of it styles again
// what asked.
func (x *ctx) MediumMatches(queries *conditions.List) bool {
	x.env.mediaRead = true

	return conditions.MatchesMedium(queries, x.env.media)
}

// Path marks the style as the element's own (perNode), as a number drawn for
// the element is no other's.
func (x *ctx) Path() string {
	x.perNode = true

	return nodeKey(x.node)
}

// nodeKey names n for random()'s keys: its path from the root.
func nodeKey(n *dom.Node) string {
	var b strings.Builder
	for ; n != nil; n = dom.ParentOf(n) {
		i, _ := siblings(n)
		b.WriteString(strconv.Itoa(i))
		b.WriteByte('.')
	}
	return b.String()
}

// siblings are the element's place among its parent's elements, from 1,
// and how many they are; a pseudo-element's are its element's.
func siblings(n *dom.Node) (int, int) {
	for n != nil && dom.PseudoOf(n) != dom.NoPseudo {
		n = dom.ParentOf(n)
	}
	if n == nil || !dom.IsChild(n) {
		return 1, 1
	}
	index, count := 0, 0
	for k := range dom.ChildrenOf(dom.FamilyOf(n)) {
		if k.IsText() || dom.PseudoOf(k) != dom.NoPseudo {
			continue
		}
		count++
		if k == n {
			index = count
		}
	}
	return index, count
}
