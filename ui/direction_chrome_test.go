//go:build chrome

package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestChromeComputesDirection has Chrome compute direction and
// unicode-bidi from the dir attribute, bdo, bdi, dir="auto" read from
// the text, inheritance and declarations, and ember match each.
func TestChromeComputesDirection(t *testing.T) {
	doc := usual.Document(css.CSS(".r { direction: rtl } .l { direction: ltr } .e { unicode-bidi: embed } " +
		".o { unicode-bidi: bidi-override } .i { direction: inherit } .n { direction: initial }"))
	rtl := ui.Attr("dir", "rtl")
	doc.Body().Append(
		html.Div(rtl, html.P(html.Span(ui.Text("a"))), html.Div(ui.Attr("dir", "ltr")), html.Bdi(ui.Text("abc")),
			html.Span(ui.Class("i")), html.Span(ui.Class("n"))),
		html.Div(ui.Attr("dir", "auto"), ui.Text("שלום")),
		html.Div(ui.Attr("dir", "auto"), ui.Text("1, hello")),
		html.P(ui.Attr("dir", "RTL")),
		html.Div(ui.Attr("dir", "sideways"), html.Span()),
		html.Bdo(rtl), html.Bdo(), html.Bdi(ui.Text("עברית")), html.Bdi(),
		html.Span(ui.Class("r"), html.Span(ui.Class("e")), html.Span(ui.Class("o"), ui.Class("l"))),
		html.Textarea(ui.Attr("dir", "auto")), html.Pre(ui.Attr("dir", "AUTO")),
		html.Section(), html.Article(), html.Footer(), html.Ul(html.Li()),
		html.Header(), html.Nav(), html.Main(), html.Aside(), html.H1(), html.H6(), html.Details(html.Summary()),
		html.Dialog(),
		html.Hr(), html.Ol(), html.Menu(), html.Dl(html.Dt(), html.Dd()), html.Blockquote(), html.Figure(html.Figcaption()),
		html.Form(), html.Address(), html.Hgroup(), html.Search(), html.Center(), html.Fieldset(html.Legend()),
		html.Table(
			html.Caption(),
			html.Colgroup(html.Col()),
			html.Thead(html.Tr(html.Th())),
			html.Tbody(html.Tr(html.Td())),
			html.Tfoot(),
		),
		html.Button(), html.Input(), html.Select(), html.Img(), html.Label(), html.A(), html.Em(), html.Progress(),
		html.Meter(),
	)
	size := geom.V2(400, 300)
	doc.Layout(size)
	styles, err := uichrome.Styles(doc, size, []string{"direction", "unicode-bidi"})
	if err != nil {
		t.Fatal(err)
	}
	nodes := elementsOf(doc)
	if len(nodes) != len(styles) {
		t.Fatalf("%d elements, Chrome styled %d", len(nodes), len(styles))
	}
	for i, n := range nodes {
		dir, bidi := ui.Bidi(n)
		if dir != styles[i]["direction"] || bidi != styles[i]["unicode-bidi"] {
			t.Errorf("element %d (%s): %s %s, Chrome %s %s", i, dom.TagOf(n), dir, bidi, styles[i]["direction"],
				styles[i]["unicode-bidi"])
		}
	}
}

// rtlCases are pages laid out right to left, compared box by box with
// Chrome's.
//
//nolint:gochecknoglobals // a test's table
var rtlCases = map[string]func() []*ui.Node{
	"logical margins, paddings, borders and insets": func() []*ui.Node {
		box := func(dir, style string) *ui.Node {
			return html.Div(ui.Attr("dir", dir), css.Style("position: relative; width: 300px; height: 40px"),
				html.Div(css.Style("width: 100px; height: 10px; "+style)))
		}
		var out []*ui.Node
		for _, dir := range []string{"ltr", "rtl"} {
			out = append(out,
				box(dir, "margin-inline-start: 30px"),
				box(dir, "margin-inline: 10px 50px; padding-inline-end: 7px"),
				box(dir, "border-inline-start: 6px solid; padding-inline-start: 4px"),
				box(dir, "border-style: solid; border-inline-width: 2px 9px"),
				box(dir, "position: absolute; inset-inline-start: 12px"),
				box(dir, "position: absolute; inset-inline: 5px auto"),
				box(dir, "margin-left: 20px; margin-inline-start: 40px"),
				box(dir, "margin-inline-start: 40px; margin-left: 20px"),
				html.Div(ui.Attr("dir", dir), css.Style("width: 300px"),
					html.Div(css.Style("float: inline-start; width: 50px; height: 10px")),
					html.Div(css.Style("float: inline-end; width: 60px; height: 10px")),
					html.Div(css.Style("clear: inline-end; height: 5px"))),
			)
		}
		return out
	},
	"lines of a right-to-left paragraph": func() []*ui.Node {
		words := func() []ui.Arg {
			return []ui.Arg{html.Span(ui.Text("Lead")), ui.Text(" words "), html.Span(ui.Text("then")),
				ui.Text(" a "), html.Span(css.Style("padding: 0 10px 0 4px; border-left: 3px solid; margin-right: 6px"),
					ui.Text("padded")), ui.Text(" span that wraps "), html.Span(ui.Text("twice over."))}
		}
		var out []*ui.Node
		for _, align := range []string{"start", "end", "left", "right", "center", "justify"} {
			out = append(out, html.P(append(words(), ui.Attr("dir", "rtl"),
				css.Style("width: 140px; text-align: "+align))...))
		}
		return append(out,
			html.P(append(words(), ui.Attr("dir", "rtl"), css.Style("width: 160px; text-indent: 20px"))...),
			html.P(append(words(), css.Style("width: 160px; direction: rtl; unicode-bidi: plaintext"))...),
			html.Div(ui.Attr("dir", "rtl"), css.Style("width: 150px"), html.Span(ui.Text("one")), html.Br(),
				html.Span(ui.Text("two")), ui.Text(" "), html.Span(ui.Text("three"))),
		)
	},
	"paragraphs of a plaintext block, each in its own direction": func() []*ui.Node {
		// the mark that opens a paragraph makes it right to left, in the face of the rest
		const content = "Left first\n\u200fthen right, on lines that wrap\nand left again"
		var out []*ui.Node
		for _, align := range []string{"start", "end", "center", "justify"} {
			style := css.Style("width: 140px; unicode-bidi: plaintext; white-space: pre-line; text-align: " + align)
			out = append(out,
				html.P(style, html.Span(ui.Text(content))),
				html.P(style, html.Span(ui.Text("\u200fRight")), html.Br(), html.Span(ui.Text("left"))),
			)
		}

		return out
	},
	"flex and grid from the right": func() []*ui.Node {
		item := func(style string) *ui.Node { return html.Div(css.Style("height: 10px; " + style)) }
		rtl := ui.Attr("dir", "rtl")
		return []*ui.Node{
			html.Div(rtl, css.Style("display: flex; width: 300px; gap: 5px; padding: 0 3px 0 11px; border-left: 4px solid"),
				item("width: 40px; margin-left: 7px"), item("width: 50px; margin-inline-start: 9px"), item("flex: 1")),
			html.Div(rtl, css.Style("display: flex; width: 300px; justify-content: flex-end"),
				item("width: 40px"), item("width: 50px")),
			html.Div(rtl, css.Style("display: flex; width: 300px; justify-content: space-between; flex-direction: row-reverse"),
				item("width: 40px"), item("width: 50px"), item("width: 60px")),
			html.Div(rtl, css.Style("display: flex; width: 200px; flex-wrap: wrap"),
				item("width: 80px"), item("width: 90px"), item("width: 70px; margin-left: auto")),
			html.Div(rtl, css.Style("display: flex; flex-direction: column; width: 200px; align-items: flex-start"),
				item("width: 80px"), item("width: 90px; align-self: flex-end"), item("width: 70px; align-self: center")),
			html.Div(rtl, css.Style("display: grid; width: 300px; grid-template-columns: 50px 1fr 70px; gap: 4px 6px"),
				item(""), item(""), item(""), item("grid-column: 1 / 3"), item("justify-self: start; width: 20px")),
			html.Div(rtl, css.Style("display: grid; width: 300px; grid-template-columns: repeat(3, 60px); "+
				"justify-content: start; padding-right: 13px"), item(""), item("justify-self: end; width: 10px")),
			html.Div(rtl, css.Style("position: relative; display: flex; width: 300px; height: 30px"),
				item("width: 30px"), item("position: absolute; width: 20px")),
		}
	},
	"tables and lists from the right": func() []*ui.Node {
		cell := func(w string, args ...ui.Arg) *ui.Node {
			return html.Td(append(args, html.Div(css.Style("height: 10px; width: "+w)))...)
		}
		return []*ui.Node{
			html.Table(ui.Attr("dir", "rtl"), css.Style("border-spacing: 3px; padding-left: 9px; border: 1px solid"),
				html.Caption(ui.Text("cap")),
				html.Colgroup(html.Col(), html.Col(ui.Attr("span", "2"))),
				html.Tbody(html.Tr(cell("20px"), cell("30px"), cell("40px")),
					html.Tr(cell("20px", ui.Attr("colspan", "2")), cell("10px"))),
				html.Tr(cell("5px"), cell("6px"), cell("7px"))),
			html.Table(ui.Attr("dir", "rtl"), css.Style("width: 300px"),
				html.Tr(html.Td(ui.Text("one")), html.Td(css.Style("width: 100px"), ui.Text("two")))),
			html.Ul(ui.Attr("dir", "rtl"), html.Li(ui.Text("one")), html.Li(ui.Text("two"))),
			html.Ol(ui.Attr("dir", "rtl"), html.Li(ui.Text("one")), html.Dl(html.Dd(ui.Text("two")))),
		}
	},
	"positioned boxes and scrollers": func() []*ui.Node {
		rtl := ui.Attr("dir", "rtl")
		return []*ui.Node{
			html.Div(rtl, css.Style("position: relative; width: 300px; height: 40px; padding-left: 5px"),
				html.Div(css.Style("height: 10px")),
				html.Div(css.Style("position: absolute; width: 20px; height: 10px")),
				html.Span(ui.Text("ab "), html.Span(css.Style("position: absolute; width: 8px; height: 8px")))),
			html.Div(rtl, css.Style("overflow-y: scroll; width: 200px; height: 50px"),
				html.Div(css.Style("height: 80px")), html.Div(css.Style("width: 50px; height: 10px"))),
			html.Div(rtl, css.Style("overflow-y: scroll; width: 200px; height: 50px; display: flex"),
				html.Div(css.Style("width: 50px; height: 80px"))),
			html.Div(rtl, css.Style("overflow-y: scroll; width: 200px; height: 50px; display: grid; "+
				"grid-template-columns: 50px 30px"),
				html.Div(css.Style("height: 80px")), html.Div(css.Style("height: 10px"))),
			html.Div(rtl, css.Style("overflow-y: auto; scrollbar-gutter: stable both-edges; width: 200px; "+
				"height: 50px; display: flex"),
				html.Div(css.Style("width: 50px; height: 80px"))),
		}
	},
	"atoms and spans reordered": func() []*ui.Node {
		block := func(w string) *ui.Node {
			return html.Span(css.Style("display: inline-block; height: 10px; width: " + w))
		}
		return []*ui.Node{
			html.Div(ui.Attr("dir", "rtl"), css.Style("width: 300px"), block("20px"), ui.Text(" "), block("30px"),
				ui.Text(" "), block("40px")),
			html.Div(css.Style("width: 300px"), ui.Text("ab "),
				html.Span(ui.Attr("dir", "rtl"), block("20px"), ui.Text(" "), block("30px")), ui.Text(" cd")),
			html.Div(css.Style("width: 300px"), html.Bdo(ui.Attr("dir", "rtl"), html.Span(ui.Text("abc")),
				html.Span(ui.Text("def")), ui.Text(" "), html.Span(css.Style("padding-left: 5px"), ui.Text("gh")))),
			html.Div(css.Style("width: 300px"), html.Span(ui.Text("one ")),
				html.Span(css.Style("direction: rtl; unicode-bidi: bidi-override"), html.Span(ui.Text("two")),
					html.Span(ui.Text("three"))), html.Span(ui.Text(" four"))),
			html.Div(ui.Attr("dir", "rtl"), css.Style("width: 300px"), html.Span(ui.Text("one ")),
				html.Span(css.Style("unicode-bidi: isolate; direction: ltr"), block("10px"), block("20px")),
				html.Span(css.Style("unicode-bidi: embed; direction: ltr"), block("12px"), block("22px"))),
			html.Div(css.Style("width: 300px"), html.Span(ui.Text("ab "), html.Bdo(ui.Attr("dir", "rtl"), ui.Text("cd"))),
				html.Bdo(ui.Attr("dir", "rtl"), ui.Text("ef")), html.Bdi(ui.Attr("dir", "rtl"), ui.Text("gh"))),
			html.Div(ui.Attr("dir", "rtl"), css.Style("width: 300px"),
				html.Span(css.Style("padding-left: 10px; padding-right: 20px; border: 2px solid"), ui.Text("abc")),
				ui.Text(" "), html.Span(css.Style("direction: ltr; padding-left: 7px"), block("15px"))),
		}
	},
}

// TestChromeOrdersMixedTextAsChrome has Chrome and ember lay out
// Hebrew among Latin, numbers and brackets in a font both draw alike,
// each word in a span, and compares where each stands.
func TestChromeOrdersMixedTextAsChrome(t *testing.T) {
	font := hebrewFont(t)
	doc := usual.Document(ui.FetchFonts(usual.NoneHeld(func(_, _ string) ([]byte, error) { return font, nil })),
		css.CSS(`@font-face { font-family: Hebrew; src: url(hebrew.ttf); } body { font-family: Hebrew; }`))
	words := func(ws ...string) []ui.Arg {
		var out []ui.Arg
		for i, w := range ws {
			if i > 0 {
				out = append(out, ui.Text(" "))
			}
			out = append(out, html.Span(ui.Text(w)))
		}
		return out
	}
	p := func(dir string, ws ...string) *ui.Node {
		return html.P(append(words(ws...), ui.Attr("dir", dir), css.Style("width: 220px"))...)
	}
	doc.Body().Append(
		p("rtl", "שלום", "עולם"),
		p("ltr", "abc", "שלום", "עולם", "def"),
		p("rtl", "abc", "שלום", "123", "עולם", "def"),
		p("ltr", "שלום", "123", "45", "abc"),
		p("rtl", "(abc)", "שלום", "[עולם]", "1,5%"),
		p("auto", "שלום", "abc"),
		p("rtl", "אבג", "דהו", "זחט", "יכל", "מנס", "עפצ", "קרש", "abc", "def", "ghi"),
		html.P(ui.Attr("dir", "rtl"), css.Style("width: 220px"), ui.Text("שלום "),
			html.Span(ui.Text("abc"), html.Span(ui.Text("עולם")), ui.Text("def")), ui.Text(" xyz")),
		html.P(css.Style("width: 220px"), ui.Text("abc "),
			html.Span(ui.Attr("dir", "rtl"), html.Span(ui.Text("12")), ui.Text(" "), html.Span(ui.Text("שלום"))),
			ui.Text(" def")),
	)
	size := geom.V2(800, 600)
	landed(t, doc, size)
	r := uichrome.Match(t, doc, size)
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

func TestChromeLaysOutRightToLeft(t *testing.T) {
	for name, nodes := range rtlCases {
		t.Run(name, func(t *testing.T) {
			doc := usual.Document()
			doc.Body().Append(nodes()...)
			r := uichrome.Match(t, doc, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

// TestFirstLettersAndLinesRightToLeftMatchChrome has ::first-letter and
// ::first-line style paragraphs of direction rtl, of Latin and of Hebrew
// in a font both draw alike, a first letter floated to the start.
func TestFirstLettersAndLinesRightToLeftMatchChrome(t *testing.T) {
	font := hebrewFont(t)
	doc := usual.Document(ui.FetchFonts(usual.NoneHeld(func(_, _ string) ([]byte, error) { return font, nil })), css.CSS(`
@font-face { font-family: Hebrew; src: url(hebrew.ttf); }
body { font-family: Hebrew; margin: 8px; font-size: 16px; width: 300px; }
p { margin: 0 0 10px; }
.big::first-letter { font-size: 200%; }
.drop::first-letter { float: inline-start; font-size: 3em; line-height: 1; margin-inline-end: 6px; }
.line::first-line { font-size: 22px; letter-spacing: 1px; }
`))
	para := func(class, text string) *ui.Node {
		return html.P(append([]ui.Arg{ui.Attr("dir", "rtl"), ui.Class(class)}, words(text)...)...)
	}
	latin := "Lines from the right, every word in a span of its own, wrapping over three lines or so."
	hebrew := "אבג דהו זחט יכל מנס עפצ קרש תאב גדה וזח טיכ למנ סעפ צקר"
	doc.Body().Append(
		para("big", latin), para("drop", latin+" "+latin), para("line", latin),
		para("big", hebrew), para("drop", hebrew+" "+hebrew), para("line", hebrew+" 123 abc"),
	)
	size := geom.V2(400, 900)
	landed(t, doc, size)
	r := uichrome.Match(t, doc, size)
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// TestChromeScrollsRightToLeft has scrollers of direction rtl start at
// their right end and scroll left by negative offsets, as Chrome's
// scrollLeft, each compared box by box at its start and scrolled.
func TestChromeScrollsRightToLeft(t *testing.T) {
	scrollers := func() (*ui.Document, []*ui.Node) {
		rtl := ui.Attr("dir", "rtl")
		box := func(style string) *ui.Node { return html.Div(css.Style("height: 20px; " + style)) }
		s := []*ui.Node{
			html.Div(rtl, css.Style("overflow-x: auto; width: 200px; height: 60px"), box("width: 350px"), box("width: 50px")),
			html.Div(
				rtl,
				css.Style("overflow: scroll; width: 200px; height: 60px; padding: 4px 10px 6px 7px; border: 3px solid"),
				box("width: 300px; margin-left: 15px"),
				box("height: 90px"),
			),
			html.Div(rtl, css.Style("overflow-x: auto; width: 150px; white-space: nowrap; padding: 0 5px"),
				html.Span(ui.Text("a line of text far too long for its box")), ui.Text(" and more")),
			html.Div(rtl, css.Style("overflow-x: auto; width: 200px; display: flex; gap: 10px"),
				box("flex: none; width: 120px"), box("flex: none; width: 140px")),
			html.Div(rtl, css.Style("overflow-x: auto; width: 200px; display: grid; grid-template-columns: 130px 130px"),
				box(""), box("")),
			html.Div(rtl, css.Style("overflow: auto; width: 200px; height: 50px; position: relative"),
				box("width: 100px"), box("position: absolute; top: 0; left: -120px; width: 30px")),
			html.Div(rtl, css.Style("overflow-x: auto; width: 200px"), box("width: 100px")),
		}
		d := usual.Document()
		d.Body().Append(s...)
		return d, s
	}
	for _, by := range []float32{0, -40, -1000, 30} {
		t.Run(fmt.Sprint(by), func(t *testing.T) {
			d, s := scrollers()
			d.Layout(geom.V2(800, 600))
			for _, n := range s {
				d.SetScroll(n, geom.V2(by, 0))
			}
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

// TestChromeLaysOutControlsRightToLeft has text fields, a textarea,
// selects and buttons of direction rtl hold their text from the right,
// a select its arrow on its left, compared box by box with Chrome's in a
// font both draw alike. The selects' line-height is the font's normal one,
// set: Chrome on Linux makes a select's normal line a point shorter.
func TestChromeLaysOutControlsRightToLeft(t *testing.T) {
	font := hebrewFont(t)
	doc := usual.Document(ui.FetchFonts(usual.NoneHeld(func(_, _ string) ([]byte, error) { return font, nil })),
		css.CSS(`@font-face { font-family: Hebrew; src: url(hebrew.ttf); }
body { font-family: Hebrew; } input, select, textarea, button { width: 160px; display: block; margin-bottom: 4px; }
select { line-height: 18px; }`))
	rtl := ui.Attr("dir", "rtl")
	doc.Body().Append(
		html.Input(rtl, ui.Attr("value", "שלום abc")),
		html.Input(rtl, ui.Attr("placeholder", "abc שלום")),
		html.Input(rtl, ui.Attr("value", "a value far too long for the width of its field")),
		html.Input(ui.Attr("value", "שלום עולם"), css.Style("direction: rtl; text-align: left")),
		html.Textarea(rtl, ui.Text("שלום\nabc def")),
		html.Select(rtl, html.Option(ui.Text("שלום"))),
		html.Select(rtl, css.Style("width: auto; display: inline-block"), html.Option(ui.Text("abc")),
			html.Option(ui.Text("a longer option"))),
		html.Button(rtl, ui.Text("שלום abc")),
		html.Button(rtl, css.Style("width: auto; display: inline-block; padding-left: 20px"), ui.Text("abc")),
		html.Input(rtl, ui.Attr("type", "button"), ui.Attr("value", "abc שלום"),
			css.Style("width: auto; display: inline-block")),
		html.Div(rtl, html.Input(ui.Attr("type", "checkbox")), html.Input(ui.Attr("type", "radio")),
			html.Input(css.Style("display: inline-block; width: 50px"))),
	)
	size := geom.V2(400, 500)
	landed(t, doc, size)
	r := uichrome.Match(t, doc, size)
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
