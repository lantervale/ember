package ui

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/box"
)

// TextRects are the rectangles the characters from to to of the text
// node n take, counted as Position counts them, in the Document's space
// and in the text's order: each line's part, as high as its line, as a
// selection of them is drawn, whatever its user-select, but no wider than
// its characters: the space a line wraps at takes none. None for a node the
// Document doesn't lay out, or no character.
func (d *Document) TextRects(n *Node, from, to int) []geom.Rect {
	if d.tree == nil || n == nil || from >= to {
		return nil
	}
	b := d.tree.Of[n]
	if b == nil || b.Kind != box.TextRun || !d.holds(n) {
		return nil
	}
	d.textRuns()
	at := b.Rect()

	var out []geom.Rect
	for _, p := range d.partsOf(n, b, from, to, false, noTail) {
		out = append(out, geom.Rect{X: at.X + p.Rect.X, Y: at.Y + p.Rect.Y, W: p.Rect.W, H: p.Rect.H})
	}

	return out
}
