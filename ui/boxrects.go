package ui

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

// BoxRects are the rectangles n's border box takes, in the space Box answers in and in
// the order Chrome's getClientRects gives them: one on each line an inline element
// spans, one in each column that cuts a block, and Box alone for a box in one piece.
// None for an element that has no box: not laid out, hidden, or not in the Document.
func (d *Document) BoxRects(n *Node) []geom.Rect {
	if d.tree == nil || n == nil || !d.holds(n) || undisplayed(n) {
		return nil
	}
	b := d.tree.Of[n]
	if b == nil || b.Style != nil && b.Style.Display == computed.Contents {
		return nil
	}

	whole := b.Rect()
	if len(b.Fragments) == 0 {
		return []geom.Rect{whole}
	}

	rects := make([]geom.Rect, len(b.Fragments))
	for i, part := range b.Fragments {
		rects[i] = geom.Rect{
			X: whole.X + part.X,
			Y: whole.Y + part.Y,
			W: part.W,
			H: part.H,
		}
	}

	return rects
}
