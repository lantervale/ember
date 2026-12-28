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

// A drop cap inherits its block's text-indent, which moves it in its own box after the line
// has: the text beside it starts where Chrome starts it.
func TestAnIndentedDropCapMovesTheTextBesideItAsInChrome(t *testing.T) {
	const text = "Xe text of some words that go on for lines"
	for _, letter := range []string{"1", "3", "3 1"} {
		for _, indent := range []string{"0", "16px", "-10px", "-30px", "10%", "calc(10% + 8px)"} {
			t.Run(letter+", "+indent, func(t *testing.T) {
				d := usual.Document(css.CSS(`
					body { margin: 8px; font-size: 16px; }
					p { margin: 0; padding-left: 40px; width: 200px; text-indent: ` + indent + `; }
					p::first-letter { initial-letter: ` + letter + `; }
				`))
				p := html.P(ui.Text(text))
				d.Body().Append(p)
				size := geom.V2(400, 300)
				d.Layout(size)

				out, err := uichrome.Eval(d, size, `
					const range = document.createRange();
					range.setStart(document.querySelector("p").firstChild, 1);
					range.setEnd(document.querySelector("p").firstChild, 2);
					return range.getBoundingClientRect().x;`)
				require.NoError(t, err)
				var want float64
				require.NoError(t, json.Unmarshal(out, &want))
				second := d.TextRects(p.Children()[0], 1, 2)
				require.Len(t, second, 1)
				assert.InDelta(t, want, second[0].X, float64(dropCapWithin()))
			})
		}
	}
}
