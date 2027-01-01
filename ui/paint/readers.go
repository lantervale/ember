package paint

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// A reader is an element that mixes with the page under it, or filters it. While one can be seen the page is
// one picture, for it to read, and a picture is painted whole. One out of view reads nothing: the page is
// drawn straight then, in parts that are kept, as any other page.

// reading is where the readers of a page are.
type reading uint8

const (
	// outOfSight is that no reader is in what the paint draws.
	outOfSight reading = iota
	// nearSight is that one is in what the paint draws ahead of the window, and none in the window.
	nearSight
	inSight
)

// readers says where those of the page t are. It goes down to them alone, by the marks of their boxes.
func (p *painter) readers(t *box.Tree) reading {
	root := t.Root
	if !readsPage(root) {
		return outOfSight
	}
	if root.TopReads {
		return inSight
	}

	return p.readersIn(root, root.Pos)
}

// readersIn is readers for b, whose corner is at in the space of the viewport, and what it holds.
func (p *painter) readersIn(b *box.Box, at geom.Vec2) reading {
	if !b.Blends && !b.Backdrops {
		return outOfSight
	}
	st := shown(b)
	inside := b.Kind == box.Element && st.KeepsFloats() // it may scroll, a hidden one by a script
	if movesUnpainted(st) || inside && b.Escapes {
		return inSight // it may come into view with nothing painted
	}

	seen := outOfSight
	switch {
	case b.Kind != box.Element:
	case inside || st.BlendMode != computed.BlendNormal:
		seen = p.allOf(b, at)
	case len(st.BackdropFilters) > 0:
		seen = p.sightOf(b, at)
	}
	if inside {
		return seen // any part of it may be scrolled into view
	}

	scroll := p.scrollOf(b)
	for _, c := range b.Children {
		if seen == inSight {
			break
		}
		seen = max(seen, p.readersIn(c, at.Add(c.Pos).Sub(scroll)))
	}

	return seen
}

// movesUnpainted reports a box that may come into view with nothing painted.
func movesUnpainted(st *computed.Computed) bool {
	return st.Transformed() || st.Position == computed.FixedPosition || st.Position == computed.Sticky
}

// allOf is where b is, whose corner is at, with the boxes in it that its ink leaves out.
func (p *painter) allOf(b *box.Box, at geom.Vec2) reading {
	seen := p.sightOf(b, at)
	scroll := p.scrollOf(b)
	for _, c := range b.Children {
		switch {
		case seen == inSight:
			return seen
		case !c.Loose:
		case movesUnpainted(shown(c)):
			return inSight
		default:
			seen = max(seen, p.allOf(c, at.Add(c.Pos).Sub(scroll)))
		}
	}

	return seen
}

// sightOf is where the ink of b is, whose corner is at.
func (p *painter) sightOf(b *box.Box, at geom.Vec2) reading {
	ink := geom.Rect{X: at.X + b.Ink.X, Y: at.Y + b.Ink.Y, W: b.Ink.W, H: b.Ink.H}
	switch {
	case shows(ink, p.window):
		return inSight
	case shows(ink, p.viewport):
		return nearSight
	default:
		return outOfSight
	}
}
