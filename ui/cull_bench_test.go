package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/cull"
	"github.com/lantervale/ember/world"
)

const longSheet = `
html { scrollbar-width: none; }
body { margin: 0 24px; font-size: 14px; }
h2 { margin: 12px 0 4px; border-bottom: 1px solid #a2a9b1; }
p { margin: 6px 0; }
a { color: #3366cc; }
a:hover { text-decoration: underline; }
.thumb { float: right; width: 180px; height: 120px; margin: 0 0 8px 12px; background: #eaecf0;
  border: 1px solid #c8ccd1; }
.note { position: relative; top: -2px; font-size: 11px; }
`

// longPage is an article of sections, each a heading, a floated thumbnail
// and three paragraphs of text with links and raised notes, in a window of
// 1000×700 whose viewport scrolls: some 16,000 boxes for 1,000 sections,
// as a long encyclopedia article has.
func longPage(tb testing.TB, sections int) (*ui.Document, *world.World, *platform.Window) {
	tb.Helper()
	return longPageUnder(tb, sections, nil)
}

// longPageUnder is longPage under top, an element over its sections.
func longPageUnder(tb testing.TB, sections int, top *ui.Node) (*ui.Document, *world.World, *platform.Window) {
	tb.Helper()
	return longPageStyled(tb, sections, top, longSheet)
}

// longPageStyled is longPageUnder with the page's sheet.
func longPageStyled(
	tb testing.TB,
	sections int,
	top *ui.Node,
	sheet string,
) (*ui.Document, *world.World, *platform.Window) {
	tb.Helper()
	doc := usual.Document(ui.ScrollingViewport(), css.CSS(sheet))
	if top != nil {
		doc.Body().Append(top)
	}
	for i := range sections {
		doc.Body().Append(html.H2(ui.Text(fmt.Sprintf("Section %d", i))), html.Div(ui.Class("thumb")))
		for range 3 {
			doc.Body().Append(html.P(
				ui.Text("A paragraph of the article, long enough to wrap over a few lines of the window, with "),
				html.A(ui.Attr("href", "#"), ui.Text("a link")), ui.Text(" in it and a note"),
				html.Span(ui.Class("note"), ui.Text("[1]")),
				ui.Text(" after which the text goes on for a while, as an article's does, to the end of its paragraph.")))
		}
	}
	win := platform.NewWindow(platform.Size(1000, 700))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)
	return doc, w, win
}

// eachWalk runs bench with paint skipping the boxes out of view, as it
// does, and walking every box, as it did before decision 0101.
func eachWalk(b *testing.B, bench func(b *testing.B)) {
	for _, m := range []struct {
		name string
		mode cull.Mode
	}{{"culled", cull.On}, {"whole", cull.Off}} {
		b.Run(m.name, func(b *testing.B) {
			defer cull.Set(m.mode, nil)()
			bench(b)
		})
	}
}

// BenchmarkLongPageScrollFrame is a whole frame of a long page whose
// viewport scrolled: input, the layout's refresh, the hit test, the paint
// and the draw list, with the vertices the frame made.
func BenchmarkLongPageScrollFrame(b *testing.B) {
	eachWalk(b, func(b *testing.B) {
		doc, w, win := longPage(b, 1000)
		high := ui.ScrollSize(doc, doc.HTML()).Y - 700
		vertices := 0
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			ui.ScrollTo(doc, doc.HTML(), geom.V2(0, float32(i*37%int(high))))
			w.RunFrames(1)
			vertices += len(draw.FrontFor(w, win).Vertices)
		}
		b.ReportMetric(float64(vertices)/float64(b.N), "vertices/frame")
	})
}

// BenchmarkStickyPageScrollFrame is BenchmarkLongPageScrollFrame on a
// page with a sticky header and a fixed badge: a scroll frame places the
// page, the header and the badge, and paints nothing (decision 0286).
func BenchmarkStickyPageScrollFrame(b *testing.B) {
	eachWalk(b, func(b *testing.B) {
		top := html.Div(css.Style("position: sticky; top: 0; height: 40px; background: #246"),
			ui.Text("A header stuck to the top"),
			html.Div(css.Style("position: fixed; right: 20px; bottom: 20px; width: 40px; height: 40px; background: #c33")))
		doc, w, win := longPageUnder(b, 1000, top)
		high := ui.ScrollSize(doc, doc.HTML()).Y - 700
		vertices := 0
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			ui.ScrollTo(doc, doc.HTML(), geom.V2(0, float32(i*37%int(high))))
			w.RunFrames(1)
			vertices += len(draw.FrontFor(w, win).Vertices)
		}
		b.ReportMetric(float64(vertices)/float64(b.N), "vertices/frame")
	})
}

// BenchmarkLongPagePointerFrame is a whole frame of a long page, scrolled
// to its middle, in which the pointer moved.
func BenchmarkLongPagePointerFrame(b *testing.B) {
	eachWalk(b, func(b *testing.B) {
		doc, w, win := longPage(b, 1000)
		ui.ScrollTo(doc, doc.HTML(), geom.V2(0, ui.ScrollSize(doc, doc.HTML()).Y/2))
		w.RunFrames(2)
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			win.Input().SetMouse(geom.V2(float32(40+i*13%900), float32(30+i*7%640)))
			w.RunFrames(1)
		}
	})
}

// BenchmarkLongPageElementAt is one hit test of a long page scrolled to
// its middle.
func BenchmarkLongPageElementAt(b *testing.B) {
	eachWalk(b, func(b *testing.B) {
		doc, w, _ := longPage(b, 1000)
		ui.ScrollTo(doc, doc.HTML(), geom.V2(0, ui.ScrollSize(doc, doc.HTML()).Y/2))
		w.RunFrames(2)
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			doc.ElementAt(geom.V2(float32(40+i*13%900), float32(30+i*7%640)))
		}
	})
}

// hoverPage is a long article whose sections are each a div, raised into
// a stacking context of its own when raised: a hover inside one draws
// that section's chunk again and replays the rest (decision 0286). It
// returns two links of the middle of the page, in view, to hover in turn.
func hoverPage(tb testing.TB, sections int, raised bool) (*world.World, *platform.Window, [2]*ui.Node) {
	tb.Helper()
	sheet := longSheet + "a:hover { color: #c33; }"
	if raised {
		sheet += ".section { position: relative; z-index: 0; }"
	}
	doc := usual.Document(ui.ScrollingViewport(), css.CSS(sheet))
	var links [2]*ui.Node
	for i := range sections {
		section := html.Div(ui.Class("section"), html.H2(ui.Text(fmt.Sprintf("Section %d", i))), html.Div(ui.Class("thumb")))
		for j := range 3 {
			link := html.A(ui.Attr("href", "#"), ui.Text("a link"))
			if j == 0 && (i == sections/2 || i == sections/2+1) {
				links[i-sections/2] = link
			}
			section.Append(html.P(
				ui.Text("A paragraph of the article, long enough to wrap over a few lines of the window, with "),
				link, ui.Text(" in it and a note"),
				html.Span(ui.Class("note"), ui.Text("[1]")),
				ui.Text(" after which the text goes on for a while, as an article's does, to the end of its paragraph.")))
		}
		doc.Body().Append(section)
	}
	win := platform.NewWindow(platform.Size(1000, 700))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)
	ui.ScrollTo(doc, doc.HTML(), geom.V2(0, doc.BorderBox(links[0]).Y-100))
	w.RunFrames(2)

	return w, win, links
}

// BenchmarkLongPageHoverFrame is a whole frame of a long page in which the
// pointer moves from one link to another each frame: the hover restyles
// the two links; in a page of raised sections the section's chunk is
// drawn again and the rest replayed, in a plain page the frame paints
// whole (the kept-paint plan's PR 4; PR 5 cuts the plain page into slabs).
func BenchmarkLongPageHoverFrame(b *testing.B) {
	for _, page := range []struct {
		name   string
		raised bool
	}{{"raised-sections", true}, {"plain", false}} {
		b.Run(page.name, func(b *testing.B) {
			w, win, links := hoverPage(b, 1000, page.raised)
			at := [2]geom.Vec2{}
			for i, link := range links {
				r := dom.BorderBoxOf(link)
				at[i] = geom.V2(r.X+r.W/2, r.Y+r.H/2)
			}
			vertices := 0
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				win.Input().SetMouse(at[i%2])
				w.RunFrames(1)
				vertices += len(draw.FrontFor(w, win).Vertices)
			}
			b.ReportMetric(float64(vertices)/float64(b.N), "vertices/frame")
		})
	}
}
