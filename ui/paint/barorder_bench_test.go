package paint //nolint:testpackage // white-box: builds box trees by hand

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

const manyRows = 10_000

// listUnderABadge is a page of a scroller of rows, its overlay bars over
// them, and a badge painted after it. Each row, styled by row, holds a
// title of one line.
func listUnderABadge(row func(at int) func(s *computed.Computed)) *box.Tree {
	list := overlaid(200, relative)
	list.Content = geom.V2(200, manyRows*20)
	for i := range manyRows {
		title := el(0, 0, 200, 20, nil)
		title.Append(text(0, 0, "a row", title.Style))
		list.Append(el(0, float32(i)*20, 200, 20, row(i), title))
	}
	badge := el(0, 0, 50, 50, above(green, 1))

	page := tree(el(0, 0, 400, 400, nil, list, badge))
	page.NoTopLayer = true

	return page
}

// BenchmarkAListUnderABadge paints a long list whose bars have to find
// their place before a badge painted after it.
func BenchmarkAListUnderABadge(b *testing.B) {
	plain := func(int) func(s *computed.Computed) { return bg(red) }
	last := func(at int) func(s *computed.Computed) {
		if at == manyRows-1 {
			return seeThrough(red)
		}

		return bg(red)
	}
	each := func(int) func(s *computed.Computed) { return relative }

	for _, rows := range []struct {
		name string
		row  func(at int) func(s *computed.Computed)
	}{
		{"plain rows", plain},
		{"one faint row", last},
		{"positioned rows", each},
	} {
		b.Run(rows.name, func(b *testing.B) {
			page := listUnderABadge(rows.row)
			r := &tally{xf: geom.Identity2D()}
			b.ReportAllocs()
			for b.Loop() {
				r.drawn = r.drawn[:0]
				paintOn(r, page, nil, false)
			}
		})
	}
}
