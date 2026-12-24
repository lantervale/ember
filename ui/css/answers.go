//ember:token-free
package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// answers are what a reader asks of the element: what a late value asks
// (rules.Element), and what the token path asks besides.
type answers interface {
	rules.Element
	// alone says the value being settled is the element's own, whatever the
	// rest of what is asked.
	alone()
	// settledCustom is the custom property name as the element stands: its
	// own once they are worked out, those it starts from until then.
	settledCustom(name string) (computed.Custom, bool)
	// parentCustom is the custom property name of the element's parent.
	parentCustom(name string) (computed.Custom, bool)
	// isRoot reports whether the element is the root, whose root units are
	// its own.
	isRoot() bool
	// registered are the custom properties and functions the page defines, nil
	// for none: the language's own (registryIn).
	registered() registeredProperties
	// dark reports whether the element's colours are those of a dark scheme.
	dark() bool
	// units are what the units of d stand for on the element.
	units(d *values.Dim) *values.Units
	// mediumMatches reports whether one of queries holds on the medium.
	mediumMatches(queries *conditions.List) bool
	// path tells the element from the others of its document, for a
	// random() of its own.
	path() string
}

// What the element answers its reader (answers), besides what it answers a
// late value (late.go).

// alone has the value being settled kept for no other element.
func (x *ctx) alone() { x.late.unshared = true }

func (x *ctx) settledCustom(name string) (computed.Custom, bool) {
	return x.c.Customs.Get(name)
}

func (x *ctx) parentCustom(name string) (computed.Custom, bool) {
	return x.parent.Customs.Get(name)
}

func (x *ctx) isRoot() bool { return x.root }

func (x *ctx) dark() bool { return x.c.Dark }

func (x *ctx) registered() registeredProperties { return x.env.props }

// mediumMatches notes the medium was read, so a change of it styles again
// what asked.
func (x *ctx) mediumMatches(queries *conditions.List) bool {
	x.env.mediaRead = true

	return conditions.MatchesMedium(queries, x.env.media)
}

// path marks the style as the element's own (perNode), as a number drawn for
// the element is no other's.
func (x *ctx) path() string {
	x.perNode = true

	return nodeKey(x.node)
}

// nodeKey names n for random()'s keys: its path from the root.
func nodeKey(n *dom.Node) string {
	var b strings.Builder
	for ; n != nil; n = n.Parent() {
		i, _ := siblings(n)
		b.WriteString(strconv.Itoa(i))
		b.WriteByte('.')
	}
	return b.String()
}

// siblings are the element's place among its parent's elements, from 1,
// and how many they are; a pseudo-element's are its element's.
func siblings(n *dom.Node) (int, int) {
	for n != nil && n.Pseudo() != dom.NoPseudo {
		n = n.Parent()
	}
	if n == nil || n.Parent() == nil {
		return 1, 1
	}
	index, count := 0, 0
	for _, k := range n.Parent().Children() {
		if k.IsText() || k.Pseudo() != dom.NoPseudo {
			continue
		}
		count++
		if k == n {
			index = count
		}
	}
	return index, count
}
