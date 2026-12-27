package ui

import (
	"sort"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/layout"
)

// ShownOffset is the place, in the text the text node n shows, of the character written
// of the text it holds. Position and TextRects count in the text shown, where
// text-transform may show one character as several: an "ß" in upper case is "SS". It is
// written itself where n is not laid out, or shows a translation.
func (d *Document) ShownOffset(n *Node, written int) int {
	st, recounted := d.recounted(n)
	if !recounted {
		return written
	}
	text := []rune(n.Text())
	before := text[:min(max(written, 0), len(text))]

	return layout.ShownCharacters(n, string(before), st)
}

// WrittenOffset is the place, in the text the text node n holds, of the character shown of
// the text it shows: the reverse of ShownOffset. Inside the several characters one is
// shown as, it is the place of that one.
func (d *Document) WrittenOffset(n *Node, shown int) int {
	st, recounted := d.recounted(n)
	if !recounted {
		return shown
	}
	text := []rune(n.Text())

	return sort.Search(len(text), func(i int) bool {
		through := string(text[:i+1])

		return layout.ShownCharacters(n, through, st) > shown
	})
}

// recounted is the style the text node n is shown in, and whether its text-transform may
// show another number of characters than n holds.
func (d *Document) recounted(n *Node) (*computed.Computed, bool) {
	if d.tree == nil || n == nil || !n.IsText() {
		return nil, false
	}
	b := d.tree.Of[n]
	if b == nil || b.Style == nil || b.Style.TextTransform == (computed.TextTransform{}) {
		return nil, false
	}

	return b.Style, d.shown(n) == n.Text()
}
