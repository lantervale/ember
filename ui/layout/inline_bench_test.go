package layout_test

import (
	"strconv"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
	"github.com/lantervale/ember/ui/layout"
)

// BenchmarkInlineText lays out fifty wrapped paragraphs with spans, in the Go font, as each
// frame does.
func BenchmarkInlineText(b *testing.B) {
	const words = "The quick brown fox jumps over the lazy dog, then naps in the warm afternoon sun."
	d := usual.Document()
	for range 50 {
		d.Body().Append(html.P(css.Style("width: 240px"), ui.Text(words+" "),
			html.Span(css.Style("font-weight: bold"), ui.Text("Bold part")), ui.Text(" "+words)))
	}
	size := geom.V2(800, 600)
	d.Layout(size)
	fs := fonts.Of(d)
	b.ReportAllocs()
	for b.Loop() {
		layout.Layout(d.HTML(), size, fs)
	}
}

// BenchmarkAWidthResizeOfProse lays fifty kept paragraphs out again at another width, as a
// window's edge dragged does each frame: every line breaks and is written again.
func BenchmarkAWidthResizeOfProse(b *testing.B) {
	const words = "The quick brown fox jumps over the lazy dog, then naps in the warm afternoon sun."
	d := usual.Document()
	for range 50 {
		d.Body().Append(html.P(ui.Text(words+" "),
			html.Span(css.Style("font-weight: bold"), ui.Text("Bold part")), ui.Text(" "+words)))
	}
	widths := []float32{800, 700}
	d.Layout(geom.V2(widths[0], 600))
	fs := fonts.Of(d)
	var kept layout.Retained
	layout.Layout(d.HTML(), geom.V2(widths[0], 600), fs, layout.Retain(&kept))
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		layout.Layout(d.HTML(), geom.V2(widths[i%2], 600), fs, layout.Retain(&kept))
	}
}

// preOfManySpannedLines is a Document of one preformatted text of six thousand lines, two
// spans on each, as a source listing.
func preOfManySpannedLines() *ui.Document {
	d := usual.Document()
	var lines []ui.Arg
	for i := range 6000 {
		lines = append(lines,
			html.Span(css.Style("color: #246"), ui.Text("func line"+strconv.Itoa(i)+"() {")),
			ui.Text("  "),
			html.Span(css.Style("font-weight: bold"), ui.Text("return "+strconv.Itoa(i*7))),
			ui.Text("\n"))
	}
	d.Body().Append(html.Pre(lines...))

	return d
}

// BenchmarkAPreOfManySpannedLinesBuilt lays the preformatted text out afresh each time, as
// its first layout does: the runs cut into pieces, the spans opened and closed round them.
func BenchmarkAPreOfManySpannedLinesBuilt(b *testing.B) {
	d := preOfManySpannedLines()
	size := geom.V2(800, 600)
	d.Layout(size)
	fs := fonts.Of(d)
	b.ReportAllocs()
	for b.Loop() {
		layout.Layout(d.HTML(), size, fs)
	}
}

// BenchmarkAPreOfManySpannedLinesResized lays a preformatted text of six thousand lines,
// two spans on each, out again at another width, as a source listing in a window dragged.
func BenchmarkAPreOfManySpannedLinesResized(b *testing.B) {
	d := preOfManySpannedLines()
	widths := []float32{800, 700}
	d.Layout(geom.V2(widths[0], 600))
	fs := fonts.Of(d)
	var kept layout.Retained
	layout.Layout(d.HTML(), geom.V2(widths[0], 600), fs, layout.Retain(&kept))
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		layout.Layout(d.HTML(), geom.V2(widths[i%2], 600), fs, layout.Retain(&kept))
	}
}
