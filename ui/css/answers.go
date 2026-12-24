//ember:token-free
package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
)

// What the element answers its reader (answers), besides what it answers a
// late value (late.go).

// reader is what reads a declaration on x, as x stands now: made for each
// reading, never kept.
func (x *ctx) reader() reader {
	return reader{reading: &x.reading, on: x}
}

func (x *ctx) settledCustom(name string) (computed.Custom, bool) {
	return x.c.Customs.Get(name)
}

func (x *ctx) parentCustom(name string) (computed.Custom, bool) {
	return x.parent.Customs.Get(name)
}

func (x *ctx) isRoot() bool { return x.root }

func (x *ctx) dark() bool { return x.c.Dark }

func (x *ctx) registration(name string) *registration {
	return registryIn(x.env.props).get(name)
}

func (x *ctx) function(name string) *customFunction {
	return registryIn(x.env.props).function(name)
}

// mediumMatches notes the medium was read, so a change of it styles again
// what asked.
func (x *ctx) mediumMatches(queries *conditions.List) bool {
	x.env.mediaRead = true

	return matches(queries, x.env.media)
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
