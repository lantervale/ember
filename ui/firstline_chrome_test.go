//go:build chrome

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const prose = "The lantern swung over the crypt stairs, and every step below it rang hollow under the boots of the " +
	"three who went down."

// words is text cut at its spaces, each word in a span of its own, so
// Chrome's boxes tell where each word stands.
func words(text string) []ui.Arg {
	var out []ui.Arg
	start := 0
	for i := 0; i <= len(text); i++ {
		if i < len(text) && text[i] != ' ' {
			continue
		}
		if i > start {
			out = append(out, html.Span(ui.Text(text[start:i])))
		}
		if i < len(text) {
			out = append(out, ui.Text(" "))
		}
		start = i + 1
	}
	return out
}

func TestFirstLettersMatchChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 8px; font-size: 16px; width: 360px; }
p { margin: 0 0 10px; }
.big::first-letter { font-size: 200%; color: #a00; }
.drop::first-letter { float: left; font-size: 3.2em; line-height: 1; margin: 2px 6px 0 0; }
.boxed::first-letter { padding: 2px 4px; border: 2px solid #357; margin-right: 3px; background-color: #def; }
.punct::first-letter { font-size: 24px; }
.raised::first-letter { vertical-align: 6px; letter-spacing: 4px; }
.cased::first-letter { text-transform: uppercase; font-weight: 700; }
.before::before { content: "Once "; }
.before::first-letter { font-size: 28px; }
div.outer::first-letter { font-size: 30px; }
li::first-letter { font-size: 22px; }
.cell { display: table-cell; width: 160px; }
.cell::first-letter, .ib::first-letter { font-size: 26px; }
.ib { display: inline-block; width: 150px; }
.none::first-letter { font-size: 40px; }
`))
	d.Body().Append(
		html.P(append([]ui.Arg{ui.Class("big")}, words(prose)...)...),
		html.P(append([]ui.Arg{ui.Class("drop")}, words(prose+" "+prose)...)...),
		html.P(append([]ui.Arg{ui.Class("boxed")}, words(prose)...)...),
		html.P(append([]ui.Arg{ui.Class("punct")}, words(`"(Well," said the warden, "go on.")`)...)...),
		html.P(append([]ui.Arg{ui.Class("raised")}, words("raised letters "+prose)...)...),
		html.P(append([]ui.Arg{ui.Class("cased")}, words("quiet now, "+prose)...)...),
		html.P(ui.Class("big"), html.B(ui.Text("Bold")), ui.Text(" "), html.Span(ui.Text("start")), ui.Text(" "),
			html.Span(ui.Text("here"))),
		html.P(append([]ui.Arg{ui.Class("before")}, words("upon a time")...)...),
		html.Div(ui.Class("outer"), html.P(append([]ui.Arg{css.Style("margin: 0")}, words("nested block")...)...)),
		html.Ol(html.Li(words("listed one")...), html.Li(words("(second) one")...)),
		html.Div(html.Div(ui.Class("cell"), html.Span(ui.Text("cell")), ui.Text(" "), html.Span(ui.Text("text")))),
		html.Div(html.Span(ui.Class("ib"), html.Span(ui.Text("inline")), ui.Text(" "), html.Span(ui.Text("block")))),
		html.P(ui.Class("none"), html.Img(css.Style("width: 10px; height: 10px")), html.Span(ui.Text("after")),
			ui.Text(" "), html.Span(ui.Text("picture"))),
	)
	r := uichrome.Match(t, d, geom.V2(400, 900))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// capRoom is how far the words beside an initial letter may stand from Chrome's. On Linux
// it rounds the letter's ink out to whole pixels, so its box is up to a pixel wider on each
// side than ui's and macOS's. On Windows the ink spills by a ClearType subpixel, a third of
// a pixel, on each side before that. Each first line of these tests keeps more room.
func capRoom() float32 {
	const subpixel = 1.0 / 3
	switch runtime.GOOS {
	case "darwin":
		return uichrome.Tolerance
	case "windows":
		return 2 * (1 + subpixel)
	}

	return 2
}

func TestInitialLettersMatchChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 8px; font-size: 16px; width: 360px; }
p { margin: 0 0 12px; }
.i3::first-letter { initial-letter: 3; }
.i2::first-letter { initial-letter: 2; color: #a00; }
.raise::first-letter { initial-letter: 3 2; }
.up::first-letter { initial-letter: 2 raise; }
.boxed::first-letter { initial-letter: 2; padding: 2px 4px; margin-right: 4px; border: 2px solid #357; }
.tall { line-height: 26px; }
.tall::first-letter { initial-letter: 3 drop; }
.large { font-size: 20px; line-height: 1.5; }
.large::first-letter { initial-letter: 4; }
`))
	for _, c := range []string{"i3", "i2", "raise", "up", "boxed", "tall", "large"} {
		d.Body().Append(html.P(append([]ui.Arg{ui.Class(c), ui.Text("Down ")}, words(prose+" "+prose)...)...))
	}
	within := capRoom()
	r := uichrome.MatchWithin(t, d, geom.V2(400, 1400), within)
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// A letter whose ink goes under its baseline, a round one by its
// overshoot, a Q, a J or a p by its tail, ends the lines beside it where
// Chrome's does. The width leaves 2 pt after the last word of each of these
// lines: Chrome on Linux has a wider letter (TestInitialLettersMatchChrome),
// which would push out a word that only just fits.
func TestInitialLettersReachingUnderTheirBaselineMatchChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 8px; font-size: 16px; width: 350px; }
p { margin: 0 0 12px; }
p::first-letter { initial-letter: 3; }
.tight { line-height: 16px; }
.boxed::first-letter { padding: 2px 4px; border: 2px solid #357; }
`))
	for _, class := range []string{"plain", "tight", "boxed"} {
		for _, opening := range []string{"Over ", "Queens ", "Jumping ", "over ", "pages "} {
			args := []ui.Arg{ui.Class(class), ui.Text(opening)}
			args = append(args, words(prose+" "+prose)...)
			d.Body().Append(html.P(args...))
		}
	}
	within := capRoom()

	r := uichrome.MatchWithin(t, d, geom.V2(400, 2600), within)
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// In vertical-rl and vertical-lr a letter's ink is centered on its capitals: a p or a Q
// ends the lines beside it about where a D does, an x sooner. In the sideways modes they
// end as in horizontal lines. The line height keeps the end of each letter over half a
// point from a line's edge, and the height leaves 3 pt after the last word beside it:
// Chrome on Linux rounds the ink to whole pixels.
func TestVerticalInitialLettersEndTheLinesBesideThemWhereChromesDo(t *testing.T) {
	for _, mode := range []string{"vertical-rl", "vertical-lr", "sideways-rl", "sideways-lr"} {
		t.Run(mode, func(t *testing.T) {
			for _, size := range []string{"2", "3", "4"} {
				d := usual.Document(css.CSS(`
body { margin: 8px; font-size: 16px; }
p { margin: 0 20px 0 0; height: 294px; float: left; line-height: 30px; writing-mode: ` + mode + `; }
p::first-letter { initial-letter: ` + size + `; }
`))
				for _, opening := range []string{"Down ", "Queens ", "Jumping ", "pages ", "yes ", "xylem "} {
					args := []ui.Arg{ui.Text(opening)}
					args = append(args, words(prose+" "+prose)...)
					d.Body().Append(html.P(args...))
				}
				within := capRoom()

				r := uichrome.MatchWithin(t, d, geom.V2(2600, 400), within)
				t.Logf("size %s: %d boxes, max delta %.3f pt", size, r.Boxes, r.MaxDelta)
			}
		})
	}
}

// A drop cap of a fractional size sinks its size rounded down and rises
// over the first line by the rest, pushing the lines down, as Chrome 158.
func TestFractionalInitialLettersMatchChrome(t *testing.T) {
	uichrome.UnlikePinned(t, "a fractional initial-letter sinks its size rounded up")
	for _, size := range []string{"1.5", "2.3", "2.5", "2.7", "3.5", "2.5 drop", "2.5 raise", "2.5 3"} {
		t.Run(size, func(t *testing.T) {
			d := usual.Document(css.CSS(`
body { margin: 8px; font-size: 16px; width: 360px; }
p { margin: 0 0 12px; }
.x::first-letter { initial-letter: ` + size + `; }
`))
			d.Body().Append(html.P(append([]ui.Arg{ui.Class("x"), ui.Text("Down ")}, words(prose+" "+prose)...)...))
			within := capRoom()
			r := uichrome.MatchWithin(t, d, geom.V2(400, 600), within)
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

func TestFirstLinesMatchChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 8px; font-size: 16px; width: 360px; }
p { margin: 0 0 10px; }
.big::first-line { font-size: 22px; letter-spacing: 1px; }
.spaced::first-line { word-spacing: 6px; font-weight: 700; }
.tall::first-line { line-height: 40px; }
.small::first-line { font-size: 11px; }
.ems span { font-size: 0.75em; }
.ems::first-line { font-size: 24px; }
.cased::first-line { text-transform: uppercase; }
div.outer::first-line { font-size: 20px; }
.both::first-line { font-size: 20px; }
.both::first-letter { font-size: 40px; float: left; line-height: 1; }
li::first-line { font-size: 20px; }
.ib { display: inline-block; width: 150px; }
.ib::first-line { font-size: 20px; }
`))
	d.Body().Append(
		html.P(append([]ui.Arg{ui.Class("big")}, words(prose)...)...),
		html.P(append([]ui.Arg{ui.Class("spaced")}, words(prose)...)...),
		html.P(append([]ui.Arg{ui.Class("tall")}, words(prose)...)...),
		html.P(append([]ui.Arg{ui.Class("small")}, words(prose)...)...),
		html.P(append([]ui.Arg{ui.Class("ems")}, words(prose)...)...),
		html.P(append([]ui.Arg{ui.Class("cased")}, words(prose)...)...),
		html.Div(ui.Class("outer"), html.P(append([]ui.Arg{css.Style("margin: 0")}, words(prose)...)...)),
		html.P(append([]ui.Arg{ui.Class("both")}, words(prose+" "+prose)...)...),
		html.Ul(html.Li(words(prose)...)),
		html.Div(html.Span(append([]ui.Arg{ui.Class("ib")}, words("an inline block of a few words")...)...)),
	)
	r := uichrome.Match(t, d, geom.V2(400, 1000))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// TestFirstLineSizesMatchChrome sizes to their content blocks whose first
// line is styled, as Chrome measures them: every line in the first
// line's styles, the padding, border and margin in em of the inline
// elements on it resolved in its font; and vertical-align on a first
// line, which Chrome reads and lays out nothing by.
func TestFirstLineSizesMatchChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 8px; font-size: 16px; width: 380px; }
p { margin: 0; }
.big::first-line { font-size: 30px; }
.small::first-line { font-size: 8px; }
.min { width: min-content; margin-bottom: 6px; }
.max { width: max-content; margin-bottom: 6px; }
.fit { float: left; clear: left; margin-bottom: 6px; }
.lines { white-space: pre-line; }
.ems span { padding: 0 1em; margin: 0 0.5em; border: 0.125em solid #357; }
.ib { display: inline-block; }
.ib::first-line { font-size: 24px; }
.raised::first-line { vertical-align: 10px; }
.super::first-line { vertical-align: super; font-size: 20px; }
.after { clear: left; }
`))
	d.Body().Append(
		html.Div(
			ui.Class("min"),
			html.P(ui.Class("big"), html.Span(ui.Text("aa")), ui.Text(" "), html.Span(ui.Text("bbbbbb"))),
		),
		html.Div(ui.Class("min"), html.P(ui.Class("small"), html.Span(ui.Text("aa")), ui.Text(" "),
			html.Span(ui.Text("bbbbbb")))),
		html.Div(ui.Class("max"), html.P(ui.Class("big", "lines"), html.Span(ui.Text("aa bb")), ui.Text("\n"),
			html.Span(ui.Text("cc dddddd")))),
		html.Div(ui.Class("fit"), html.P(ui.Class("small", "lines"), html.Span(ui.Text("aa bb")), ui.Text("\n"),
			html.Span(ui.Text("cc dddddd")))),
		html.Div(ui.Class("fit"), html.P(ui.Class("big", "ems"), ui.Text("aa "), html.Span(ui.Text("bb")))),
		html.Div(ui.Class("min"), html.P(ui.Class("big", "ems"), ui.Text("aa "), html.Span(ui.Text("bb")))),
		html.P(ui.Class("big", "ems", "after"), ui.Text("aa "), html.Span(ui.Text("bb")), ui.Text(" cc "),
			html.Span(ui.Text("dd")), ui.Text(" over and over past the end of the line "), html.Span(ui.Text("ee"))),
		html.Div(html.Span(ui.Class("ib"), html.Span(ui.Text("an")), ui.Text(" "), html.Span(ui.Text("inline"))),
			ui.Text(" "), html.Span(ui.Text("after"))),
		html.P(append([]ui.Arg{ui.Class("raised")}, words(prose)...)...),
		html.P(append([]ui.Arg{ui.Class("super")}, words(prose)...)...),
	)
	r := uichrome.Match(t, d, geom.V2(400, 700))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// TestFirstLettersAfterKeptSpacesMatchChrome takes the first letter of
// text whose spaces white-space keeps, the spaces before it going with
// it into its box, in its size; and the first letter of text a
// translation changes, taken from what the translation says.
func TestFirstLettersAfterKeptSpacesMatchChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 8px; font-size: 16px; width: 380px; }
p { margin: 0 0 6px; float: left; clear: left; }
p::first-letter { font-size: 32px; }
.pre { white-space: pre; }
.wrap { white-space: pre-wrap; }
.line { white-space: pre-line; }
.boxed::first-letter { padding: 0 4px; border: 2px solid #357; }
.drop::first-letter { float: left; font-size: 40px; line-height: 1; }
`), ui.WithTranslator(translator{"greeting": "Willkommen", "quote": "«Ça va»", "night": "Úlfur"}))
	d.Body().Append(
		html.P(ui.Class("pre"), ui.Text("   Lantern "), html.Span(ui.Text("light"))),
		html.P(ui.Class("pre"), ui.Text("  “Well” "), html.Span(ui.Text("said"))),
		html.P(ui.Class("wrap"), ui.Text("   Lantern "), html.Span(ui.Text("light"))),
		html.P(ui.Class("line"), ui.Text("   Lantern "), html.Span(ui.Text("light"))),
		html.P(ui.Class("pre", "boxed"), ui.Text("  Every "), html.Span(ui.Text("step"))),
		html.P(ui.Class("pre", "drop"), ui.Text("  Every "), html.Span(ui.Text("step"))),
		html.P(ui.Class("pre"), html.Span(ui.Text("  ")), ui.Text("  Under "), html.Span(ui.Text("boots"))),
		html.P(ui.Text("greeting"), ui.Text(" "), html.Span(ui.Text("friend"))),
		html.P(ui.Text("quote"), ui.Text(" "), html.Span(ui.Text("friend"))),
		html.P(ui.Class("boxed"), ui.Text("night"), ui.Text(" "), html.Span(ui.Text("friend"))),
		html.P(ui.Attr("translate", "no"), ui.Text("night"), ui.Text(" "), html.Span(ui.Text("friend"))),
	)
	r := uichrome.Match(t, d, geom.V2(400, 700))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// translator says a few words otherwise.
type translator map[string]string

func (tr translator) Tr(m string) string {
	if s, ok := tr[m]; ok {
		return s
	}
	return m
}
