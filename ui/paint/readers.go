package paint

import (
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// A reader is an element that mixes with the page or filters what of it is behind it, in no
// group of its own. While one shows, the page is drawn as one picture for it to read, and
// nothing in a picture is kept. While none does, the page is drawn straight.

// readersNear is how near the readers of a page are.
type readersNear uint8

const (
	// readersFar is no reader in what the paint draws.
	readersFar readersNear = iota
	// readersAhead is one within what is drawn ahead of the window, and none in the window.
	readersAhead
	// readersShow is one in the window.
	readersShow
)

// readers is how near those under root are, the page's root.
func (p *painter) readers(root *box.Box) readersNear {
	switch {
	case root.TopReads:
		return readersShow
	case !root.Blends && !root.Backdrops:
		return readersFar
	}

	return p.readersIn(root)
}

// readersIn is readers for b, which reads or holds one that does.
func (p *painter) readersIn(b *box.Box) readersNear {
	st := shown(b)
	if standsApart(b, st) {
		return readersShow
	}
	if b.Kind == box.Element && (st.BlendMode != computed.BlendNormal || len(st.BackdropFilters) > 0) {
		return p.nearness(b)
	}

	nearest := readersFar
	for _, c := range b.Children {
		if c.Blends || c.Backdrops {
			nearest = max(nearest, p.readersIn(c))
		}
	}

	return nearest
}

// standsApart reports whether b stands where its place among the boxes round it does not tell.
func standsApart(b *box.Box, st *computed.Computed) bool {
	if b.Kind != box.Element {
		return false
	}

	return st.Transformed() || st.InTopLayer() || isBackdrop(b)
}

// nearness is where b shows: in the window, in what is drawn ahead of it, or past that.
func (p *painter) nearness(b *box.Box) readersNear {
	at := At(b, p.scale)
	ink := grow(geom.Rect{X: at.X + b.Ink.X, Y: at.Y + b.Ink.Y, W: b.Ink.W, H: b.Ink.H}, inkSlack)
	loose := func(c *box.Box) bool { return c.Loose }
	switch {
	case slices.ContainsFunc(b.Children, loose) || overlaps(ink, p.window):
		return readersShow
	case overlaps(ink, p.viewport):
		return readersAhead
	}

	return readersFar
}
