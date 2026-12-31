//go:build chrome

package ui_test

import (
	"encoding/json"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// dropCapWithin is how far a drop cap's box may stand from Chrome's: on
// Linux and Windows Chrome rounds a letter's ink out to whole pixels.
func dropCapWithin() float32 {
	if runtime.GOOS != "darwin" {
		return 2
	}
	return uichrome.Tolerance
}

// Chrome reads initial-letter on an element, the first inline child of
// its block included, and lays it out as if it were normal: only a
// ::first-letter is a drop cap.
func TestInitialLetterOnAnElementIsChromes(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 8px; font-size: 16px; width: 360px; }
p { margin: 0 0 10px; }
.il { initial-letter: 3; }
.ib { display: inline-block; }
.bl { display: block; }
.fl { float: left; }
img.il { width: 20px; height: 20px; }
`))
	first := func(lead ui.Arg) *ui.Node {
		return html.P(append([]ui.Arg{lead, ui.Text(" ")}, words(prose)...)...)
	}
	d.Body().Append(
		first(html.Span(ui.Class("il"), ui.Text("Down"))),
		first(html.Span(ui.Class("il", "ib"), ui.Text("D"))),
		first(html.Span(ui.Class("il", "bl"), ui.Text("D"))),
		first(html.Span(ui.Class("il", "fl"), ui.Text("D"))),
		first(html.Img(ui.Class("il"))),
	)
	r := uichrome.Match(t, d, geom.V2(400, 600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
	out, err := uichrome.Eval(d, geom.V2(400, 600),
		`return getComputedStyle(document.querySelector(".il")).fontSize`)
	require.NoError(t, err)
	assert.JSONEq(t, `"16px"`, string(out), "Chrome sizes the element as without initial-letter")
}

// Chrome has no initial-letter-align: it drops the declaration, as ui
// does with a warning.
func TestInitialLetterAlignIsRefusedAsChromeRefusesIt(t *testing.T) {
	d := usual.Document(css.CSS(`p::first-letter { initial-letter: 3; initial-letter-align: alphabetic; }`))
	out, err := uichrome.Eval(d, geom.V2(200, 100), `return ["alphabetic", "ideographic", "hanging", "leading",
	"border-box alphabetic"].some(v => CSS.supports("initial-letter-align", v))`)
	require.NoError(t, err)
	assert.JSONEq(t, "false", string(out))
	require.Len(t, d.Warnings(), 1)
	assert.Contains(t, d.Warnings()[0].Error(), "initial-letter-align")
}

// A drop cap in vertical text stands at the start of its lines as in
// horizontal text turned: its capitals across the size's lines, the lines
// beside it going round it.
func TestVerticalInitialLettersMatchChrome(t *testing.T) {
	for _, mode := range []string{"vertical-rl", "vertical-lr", "sideways-rl", "sideways-lr"} {
		t.Run(mode, func(t *testing.T) {
			d := usual.Document(css.CSS(`
body { margin: 8px; font-size: 16px; }
p { margin: 0 12px 0 0; writing-mode: ` + mode + `; height: 300px; display: inline-block; }
.i3::first-letter { initial-letter: 3; }
.i2::first-letter { initial-letter: 2; color: #a00; }
.raise::first-letter { initial-letter: 3 2; }
.boxed::first-letter { initial-letter: 2; padding: 2px 4px; margin-right: 4px; border: 2px solid #357; }
.upright { text-orientation: upright; }
.upright::first-letter { initial-letter: 2; }
`))
			for _, c := range []string{"i3", "i2", "raise", "boxed", "upright"} {
				d.Body().Append(html.P(append([]ui.Arg{ui.Class(c), ui.Text("Down ")}, words(prose)...)...))
			}
			r := uichrome.MatchWithin(t, d, geom.V2(800, 400), dropCapWithin())
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

// An ideograph standing upright as a drop cap takes down its lines what
// its ink takes down its room.
func TestVerticalIdeographInitialLettersMatchChrome(t *testing.T) {
	d := cjkDocument(t, `
body { margin: 8px; font-size: 16px; line-height: 20px; }
p { margin: 0 12px 0 0; writing-mode: vertical-rl; height: 240px; display: inline-block; }
.lr { writing-mode: vertical-lr; }
p::first-letter { initial-letter: 2; }
.i3::first-letter { initial-letter: 3; }
`)
	text := []string{"丄丅丆", "万丈三上下", "不与丏丐丑", "丒专且丕世", "丗丘丙一丁", "丂七丄丅丆"}
	for _, c := range [][]string{{"rl"}, {"lr"}, {"rl", "i3"}} {
		d.Body().Append(html.P(append([]ui.Arg{ui.Class(c...), ui.Text("一丁丂七 ")}, wordSpans(text...)...)...))
	}
	landed(t, d, geom.V2(800, 300))
	r := uichrome.MatchWithin(t, d, geom.V2(800, 300), dropCapWithin())
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// A drop cap stands where its block's text-indent has the first line start, and the text
// beside it starts after it, on every line, where Chrome starts it.
//
// The lines are of a length at which a letter three points wider moves no word to the next: Windows measures it
// up to two wider.
func TestAnIndentedDropCapMovesTheTextBesideItAsInChrome(t *testing.T) {
	const text = "Xe text of some words that go on for lines and lines"
	const sheet = `
		body { margin: 8px; }
		p { display: flow-root; margin: 0; font-size: 16px; line-height: 18px; }
		.one::first-letter { initial-letter: 1; }
		.three::first-letter { initial-letter: 3; }
		.raised::first-letter { initial-letter: 3 1; }
	`
	blocks := []string{
		"padding-left: 40px; width: 222px",
		"padding-right: 40px; width: 222px; direction: rtl",
		"padding-top: 40px; height: 222px; writing-mode: vertical-rl",
		"padding-bottom: 40px; height: 222px; writing-mode: vertical-lr; direction: rtl",
		"padding-left: 40px; width: 222px; text-align: justify",
		"padding-left: 40px; width: max-content; max-width: 222px",
	}

	d := usual.Document(css.CSS(sheet))
	var samples []string
	var paragraphs []*ui.Node
	for _, block := range blocks {
		for _, letter := range []string{"one", "three", "raised"} {
			for _, indent := range []string{"0", "16px", "-10px", "10%", "calc(10% + 8px)"} {
				style := block + "; text-indent: " + indent
				p := html.P(ui.Class(letter), css.Style(style), ui.Text(text))
				d.Body().Append(p)
				samples = append(samples, letter+", "+style)
				paragraphs = append(paragraphs, p)
			}
		}
	}

	size := geom.V2(400, 400)
	d.Layout(size)
	out, err := uichrome.Eval(d, size, `
		const range = document.createRange();
		return [...document.querySelectorAll("p")].map(p => [...p.firstChild.data].map((_, i) => {
			range.setStart(p.firstChild, i);
			range.setEnd(p.firstChild, i + 1);
			const box = range.getBoundingClientRect(), from = p.getBoundingClientRect();
			return [box.x - from.x, box.y - from.y];
		}));`)
	require.NoError(t, err)
	var want [][][2]float64
	require.NoError(t, json.Unmarshal(out, &want))
	require.Len(t, want, len(samples))

	for k, p := range paragraphs {
		from := d.BorderBox(p)
		for i, r := range text {
			rects := d.TextRects(p.Children()[0], i, i+1)
			if i == 0 || r == ' ' || len(rects) == 0 {
				continue
			}
			at := [2]float32{rects[0].X - from.X, rects[0].Y - from.Y}
			assert.InDelta(t, want[k][i][0], at[0], float64(dropCapWithin()), "x of %q %d, %s", r, i, samples[k])
			assert.InDelta(t, want[k][i][1], at[1], float64(dropCapWithin()), "y of %q %d, %s", r, i, samples[k])
		}
	}
}
