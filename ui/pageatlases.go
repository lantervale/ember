package ui

import (
	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/twod"
)

// pageAtlases is the glyph atlases of a Document's faces as one cache of its
// (caches.Cache): the faces its text is drawn in, built for it from the page's
// fonts and the machine's, with their fallbacks. They are the Document's, made
// again as its fonts land, so they are read where the Document holds them
// rather than listed one by one.
type pageAtlases struct {
	d *Document
}

func (a pageAtlases) Stats() caches.Stats {
	out := caches.Stats{Name: "glyph atlases", Owner: "the page's faces"}
	for _, f := range a.faces() {
		s := f.Stats()
		out.Entries += s.Entries
		out.Bytes += s.Bytes
		out.Hits += s.Hits
		out.Misses += s.Misses
		out.Drops += s.Drops
	}

	return out
}

// Empty lets go of the letters drawn, and of the last paint, which holds them too.
func (a pageAtlases) Empty() {
	for _, f := range a.faces() {
		f.Empty()
	}
	a.d.dropPaint()
}

// faces is every face the Document draws with, each once, fallbacks included.
func (a pageAtlases) faces() []*draw.Face {
	seen := map[*draw.Face]bool{}
	var out []*draw.Face

	var visit func(f *draw.Face)
	visit = func(f *draw.Face) {
		if f == nil || seen[f] {
			return
		}
		seen[f] = true
		out = append(out, f)
		for _, fb := range f.Fallbacks() {
			visit(fb)
		}
	}

	wrapped := func(tf *twod.Face) {
		visit(draw.Unwrap(tf))
	}
	for _, tf := range a.d.faces {
		wrapped(tf)
	}
	for _, tf := range a.d.pageFonts.chained {
		wrapped(tf)
	}

	return out
}
