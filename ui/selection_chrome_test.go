//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const selectionSheet = `body { margin: 8px; user-select: text; font-size: 16px; line-height: 20px; width: 300px; }
p { margin: 0 0 10px; } h2 { margin: 0 0 6px; font-size: 16px; } ul { margin: 0 0 8px; } table { border-spacing: 2px; }
.up { text-transform: uppercase; } .cap { text-transform: capitalize; } .gone { display: none; }
.ghost { visibility: hidden; } .none { user-select: none; } .all { user-select: all; } .text { user-select: text; }
.box { display: inline-block; } .row { display: flex; gap: 8px; } li::before { content: "> "; }
.pre { white-space: pre; margin: 0; font: inherit; }`

// selectionPage is a page of the text a copy must write as Chrome does,
// and the text nodes its selections end in.
func selectionPage() (*ui.Document, map[string]*ui.Node) {
	d := usual.Document(css.CSS(selectionSheet))
	texts, wanted := map[string]*ui.Node{}, map[string]string{}
	named := func(name, s string) ui.Arg {
		wanted[s] = name
		return ui.Text(s)
	}
	d.Body().Append(
		html.H2(named("title", "A title")),
		html.P(named("long", "The quick brown fox jumps over the lazy dog and then runs on past the end of its line"),
			html.Br(), named("after", "after the break")),
		html.P(ui.Text("  spaces   between\n   words  "), html.Span(ui.Class("up"), named("shout", "shout it out")),
			ui.Text(" "), html.Span(ui.Class("cap"), ui.Text("hello world"))),
		html.P(named("keep", "keep "), html.Span(ui.Class("none"), ui.Text("skip")), ui.Text(" this "),
			html.Span(ui.Class("gone"), ui.Text("gone")), html.Span(ui.Class("ghost"), ui.Text("ghost")), named("end", "end")),
		html.Div(ui.Class("none"), ui.Text("none of this "), html.Span(ui.Class("text"), ui.Text("but this")),
			html.Span(ui.Text(" nor this"))),
		html.P(ui.Text("an "), html.Code(ui.Class("all"), named("all", "install --all")), ui.Text(" line")),
		html.Ul(html.Li(ui.Text("first")), html.Li(ui.Text("second"), html.Ul(html.Li(ui.Text("nested"))))),
		html.Table(html.Tbody(html.Tr(html.Th(ui.Text("h1")), html.Th(ui.Text("h2"))),
			html.Tr(html.Td(ui.Text("a1")), html.Td(ui.Text("b1"))))),
		html.Div(ui.Text("x "), html.Input(ui.Attr("value", "typed")), ui.Text(" y "), html.Button(ui.Text("btn")),
			ui.Text(" z "), html.Textarea(ui.Text("area")), ui.Text(" w")),
		html.Div(ui.Text("in "), html.Span(ui.Class("box"), ui.Text("a box")), ui.Text(" line"),
			html.Img(ui.Attr("alt", "a picture"), css.Style("width: 10px; height: 10px")), ui.Text("tail")),
		html.Div(ui.Class("row"), html.Div(ui.Text("flex one")), html.Div(ui.Text("flex two"))),
		html.Pre(ui.Class("pre"), ui.Text("pre  two\n  lines")),
		html.Div(ui.Text("non breaking"), html.Div(ui.Text("a block in a div")), named("last", "the last")),
	)
	dom.Walk(d.Body(), func(n *ui.Node) bool {
		if name, ok := wanted[n.Text()]; ok && n.IsText() {
			texts[name] = n
		}
		return true
	})
	d.Layout(geom.V2(400, 800))
	return d, texts
}

func chromeSelection(t *testing.T, d *ui.Document) string {
	t.Helper()
	out, err := uichrome.Eval(d, geom.V2(400, 800), `return getSelection().toString()`)
	require.NoError(t, err)
	var s string
	require.NoError(t, json.Unmarshal(out, &s))
	return s
}

func TestTheCopiedTextIsChromesSelectionToString(t *testing.T) {
	d, texts := selectionPage()
	at := func(name string, off int) ui.Position { return ui.Position{Node: texts[name], Offset: off} }
	for name, ends := range map[string][2]ui.Position{
		"a word":                 {at("long", 4), at("long", 9)},
		"across a soft wrap":     {at("long", 10), at("long", 70)},
		"across a br":            {at("long", 80), at("after", 5)},
		"title into paragraph":   {at("title", 2), at("long", 3)},
		"from a paragraph's end": {at("after", 15), at("shout", 3)},
		"backwards":              {at("end", 2), at("keep", 1)},
		"through none":           {at("keep", 0), at("end", 3)},
		"into all":               {at("end", 1), at("all", 4)},
		"to the last":            {at("all", 0), at("last", 8)},
	} {
		d.Select(ends[0], ends[1])
		assert.Equal(t, chromeSelection(t, d), d.Selection().Text, name)
	}
	require.True(t, d.SelectAll())
	assert.Equal(t, chromeSelection(t, d), d.Selection().Text, "the whole page")
}

func TestUserSelectResolvesAsChromes(t *testing.T) {
	for _, opts := range [][]ui.DocumentOption{nil, {ui.BrowserSheets()}} {
		d := usual.Document(append(opts, css.CSS(`.none { user-select: none; } .all { user-select: all; }
.text { user-select: text; } .auto { user-select: auto; }`))...)
		d.Body().Append(
			html.P(ui.Text("plain"), html.Span(ui.Text("span"))),
			html.Div(ui.Class("none"), html.Span(ui.Text("in none")), html.Span(ui.Class("text"), ui.Text("text in none")),
				html.Span(ui.Class("auto"), ui.Text("auto in none")), html.Span(ui.Class("all"), html.B(ui.Text("all in none")))),
			html.Div(ui.Class("all"), html.Span(ui.Text("in all")), html.Span(ui.Class("none"), ui.Text("none in all")),
				html.Span(ui.Class("text"), html.I(ui.Text("text in all")))),
			html.Div(ui.Class("text"), html.Span(ui.Class("auto"), ui.Text("auto in text")), html.Button(ui.Text("button")),
				html.A(ui.Attr("href", "#"), ui.Text("link"))),
		)
		d.Layout(geom.V2(400, 400))
		// Chrome's computed value keeps auto; what a selection takes is
		// what selectAllChildren then copies of each element.
		out, err := uichrome.Eval(d, geom.V2(400, 400), `
			return [...document.body.querySelectorAll("*")].map(e => {
				getSelection().selectAllChildren(e);
				return getSelection().toString() !== "";
			})`)
		require.NoError(t, err)
		var want []bool
		require.NoError(t, json.Unmarshal(out, &want))
		var got []bool
		var names []string
		dom.Walk(d.Body(), func(n *ui.Node) bool {
			if !n.IsText() && n != d.Body() {
				d.SelectContents(n)
				got = append(got, d.Selection().Text != "")
				names = append(names, dom.TagOf(n).String()+"."+strings.Join(dom.ClassNames(n), "."))
				d.ClearSelection()
			}
			return true
		})
		require.Len(t, got, len(want))
		for i := range want {
			assert.Equal(t, want[i], got[i], "%s (%d), browser sheets %v", names[i], i, opts != nil)
		}
		assert.Equal(t, computed.SelectAll, dom.Data(d.Body().Children()[2]).Style.UserSelect)
	}
}

func TestTheSelectionsRectanglesAreChromesRangeRects(t *testing.T) {
	d, texts := selectionPage()
	at := func(name string, off int) ui.Position { return ui.Position{Node: texts[name], Offset: off} }
	d.Select(at("keep", 0), at("keep", 5))
	space := d.SelectionRects()[0].W
	d.Select(at("keep", 0), at("keep", 4))
	space -= d.SelectionRects()[0].W
	require.Greater(t, space, float32(2))

	for name, ends := range map[string][2]ui.Position{
		"a word":             {at("long", 4), at("long", 9)},
		"three lines":        {at("long", 10), at("long", 80)},
		"across a br":        {at("long", 80), at("after", 5)},
		"title to paragraph": {at("title", 2), at("long", 3)},
		"cased, to the next": {at("shout", 2), at("keep", 4)},
	} {
		d.Select(ends[0], ends[1])
		out, err := uichrome.Eval(d, geom.V2(400, 800), `
			return [...getSelection().getRangeAt(0).getClientRects()].map(r => [r.x, r.y, r.width, r.height])`)
		require.NoError(t, err)
		var all, want [][4]float32
		require.NoError(t, json.Unmarshal(out, &all))
		// Chrome gives an element wholly in the range a rectangle of its
		// own beside its text's, and a br an empty one.
		for _, r := range all {
			if r[2] > 0 && (len(want) == 0 || want[len(want)-1] != r) {
				want = append(want, r)
			}
		}
		got := d.SelectionRects()
		if !assert.Len(t, got, len(want), "%s: ember %v, Chrome %v", name, got, want) {
			continue
		}
		for i, w := range want {
			g := got[i]
			assert.InDelta(t, w[0], g.X, 0.51, "%s: rect %d starts where Chrome's does", name, i)
			assert.InDelta(t, w[1]+w[3]/2, g.Y+g.H/2, 1.01, "%s: rect %d on Chrome's line", name, i)
			assert.GreaterOrEqual(t, g.H, w[3]-0.01, "%s: rect %d as high as its line, Chrome's as its glyphs", name, i)
			if extra := g.W - w[2]; extra > 0.51 {
				assert.InDelta(t, space, extra, 0.51,
					"%s: rect %d is Chrome's, and a space more where the selection goes past its line's end", name, i)
			} else {
				assert.InDelta(t, w[2], g.W, 0.51, "%s: rect %d as wide as Chrome's", name, i)
			}
		}
	}
}

// TestARightToLeftSelectionsRectanglesAreChromes selects inside text
// shown right to left, Hebrew in a font both draw alike, and compares
// the rectangles with Chrome's range rects, line by line from the left.
func TestARightToLeftSelectionsRectanglesAreChromes(t *testing.T) {
	font := hebrewFont(t)
	d := usual.Document(ui.FetchFonts(usual.NoneHeld(func(_, _ string) ([]byte, error) { return font, nil })),
		css.CSS(selectionSheet+`@font-face { font-family: Hebrew; src: url(hebrew.ttf); } body { font-family: Hebrew; }`))
	d.Body().Append(html.P(ui.Attr("dir", "rtl"), ui.Text("אבג דהו זחט יכל מנס עפצ קרש תאב גדה וזח טיכ")),
		html.P(ui.Attr("dir", "rtl"), ui.Text("שלום abc def עולם")),
		html.P(ui.Text("abc "), html.Span(ui.Attr("dir", "rtl"), ui.Text("שלום עולם")), ui.Text(" def")),
		html.P(ui.Attr("dir", "rtl"), ui.Text("abc שלום")))
	size := geom.V2(400, 800)
	landed(t, d, size)
	var texts []*ui.Node
	dom.Walk(d.Body(), func(n *ui.Node) bool {
		if n.IsText() && strings.ContainsFunc(n.Text(), func(r rune) bool { return r >= 0x0590 }) {
			texts = append(texts, n)
		}
		return true
	})
	hebrew, mixed, third, fourth := texts[0], texts[1], texts[2], texts[3]
	for name, ends := range map[string][2]ui.Position{
		"inside a word":  {{Node: hebrew, Offset: 1}, {Node: hebrew, Offset: 3}},
		"across lines":   {{Node: hebrew, Offset: 5}, {Node: hebrew, Offset: 30}},
		"hebrew":         {{Node: mixed, Offset: 1}, {Node: mixed, Offset: 3}},
		"latin":          {{Node: mixed, Offset: 6}, {Node: mixed, Offset: 11}},
		"an rtl span":    {{Node: third, Offset: 1}, {Node: third, Offset: 7}},
		"into latin":     {{Node: mixed, Offset: 3}, {Node: mixed, Offset: 6}},
		"into hebrew":    {{Node: fourth, Offset: 2}, {Node: fourth, Offset: 6}},
		"through hebrew": {{Node: third, Offset: 2}, {Node: third, Offset: 10}},
	} {
		d.Select(ends[0], ends[1])
		out, err := uichrome.Eval(d, size, `
			return [...getSelection().getRangeAt(0).getClientRects()].map(r => [r.x, r.y, r.width, r.height])`)
		require.NoError(t, err)
		var all [][4]float32
		require.NoError(t, json.Unmarshal(out, &all))
		var want []geom.Rect
		for _, r := range all {
			if r[2] > 0 {
				want = append(want, geom.Rect{X: r[0], Y: r[1], W: r[2], H: r[3]})
			}
		}
		got := d.SelectionRects()
		byLine := func(rs []geom.Rect) []geom.Rect {
			out := slices.Clone(rs)
			slices.SortFunc(out, func(a, b geom.Rect) int {
				if d := a.Y + a.H/2 - b.Y - b.H/2; d < -1 || d > 1 {
					return int(d)
				}
				return int(a.X - b.X)
			})
			return mergedRects(out)
		}
		g, w := byLine(got), byLine(want)
		if !assert.Len(t, g, len(w), "%s: ember %v, Chrome %v", name, g, w) {
			continue
		}
		for i := range w {
			assert.InDelta(t, w[i].X, g[i].X, 0.51, "%s: rect %d starts where Chrome's does: %v %v", name, i, g, w)
			assert.InDelta(t, w[i].W, g[i].W, 0.51, "%s: rect %d as wide as Chrome's: %v %v", name, i, g, w)
			assert.InDelta(t, w[i].Y+w[i].H/2, g[i].Y+g[i].H/2, 1.01, "%s: rect %d on Chrome's line", name, i)
		}
	}
}

// mergedRects joins rectangles of a line that touch, as Chrome gives a
// rectangle per text box where ember gives one per fragment.
func mergedRects(rs []geom.Rect) []geom.Rect {
	var out []geom.Rect
	for _, r := range rs {
		if n := len(out); n > 0 && abs32(out[n-1].Y-r.Y) < 1 && abs32(out[n-1].X+out[n-1].W-r.X) < 0.6 {
			out[n-1].W = r.X + r.W - out[n-1].X
			continue
		}
		out = append(out, r)
	}
	return out
}

func abs32(v float32) float32 { return max(v, -v) }

// TestADoubleClickTakesChromesWord compares the word a double click takes
// with the one Chrome's Selection.modify reaches from the same place, a
// word back then a word on: headless Chrome takes no clicks.
func TestADoubleClickTakesChromesWord(t *testing.T) {
	p := html.P(ui.Text("a wo"), html.B(ui.Text("rd")), ui.Text(" sp"), html.I(ui.Text("l"), html.Span(ui.Text("it"))),
		ui.Text("s and"), html.Br(), ui.Text("x "), html.Em(ui.Text("tail")), ui.Text("ed."))
	l := selectableDoc(t, "", p)
	kids := p.Children()
	for _, c := range []struct {
		path []int
		at   int
	}{{[]int{0}, 3}, {[]int{1, 0}, 1}, {[]int{2}, 2}, {[]int{3, 1, 0}, 1}, {[]int{4}, 3}, {[]int{7, 0}, 2}} {
		n := kids[c.path[0]]
		for _, i := range c.path[1:] {
			n = n.Children()[i]
		}
		path, err := json.Marshal(c.path)
		require.NoError(t, err)
		out, err := uichrome.Eval(l.doc, geom.V2(640, 360), fmt.Sprintf(`
			let n = document.querySelector("p");
			for (const i of %s) n = n.childNodes[i];
			const s = getSelection();
			s.collapse(n, %d);
			s.modify("move", "backward", "word");
			s.modify("extend", "forward", "word");
			return s.toString();`, path, c.at))
		require.NoError(t, err)
		var want string
		require.NoError(t, json.Unmarshal(out, &want))

		l.doc.Select(ui.Position{Node: n, Offset: c.at}, ui.Position{Node: n, Offset: c.at + 1})
		r := l.doc.SelectionRects()[0]
		l.doc.ClearSelection()
		at := geom.V2(r.X+0.5, r.Y+r.H/2)
		l.frames(30)
		for range 2 {
			l.down(at)
			l.up()
		}
		assert.Equal(t, want, l.doc.Selection().Text, "pressed in %q at %d", n.Text(), c.at)
	}
}

// TestASelectedTabsRoomIsChromes selects a tab of text that keeps it,
// alone and with its neighbours: its room is selected, between the
// characters around it, and copied as a tab.
func TestASelectedTabsRoomIsChromes(t *testing.T) {
	d := usual.Document(css.CSS(`body { margin: 8px; user-select: text; font-size: 16px; }
pre { margin: 0 0 6px; font: inherit; } .wrap { white-space: pre-wrap; } .line { white-space: pre-line; }`))
	d.Body().Append(html.Pre(ui.Text("a\tb")), html.Div(ui.Class("wrap"), ui.Text("one\t\ttwo")),
		html.Div(ui.Class("line"), ui.Text("x\ty")))
	sameSelections(t, d, geom.V2(400, 300), map[string][3]int{
		"a tab whole":     {0, 0, 3},
		"the tab alone":   {0, 1, 2},
		"from the tab":    {0, 1, 3},
		"up to the tab":   {0, 0, 2},
		"two tabs":        {1, 2, 6},
		"the second tab":  {1, 4, 5},
		"a collapsed tab": {2, 0, 3},
	})
}

// TestAFirstLetterIsSelectedAndCopiedWithItsText selects text whose first
// letter a ::first-letter box shows, floated, boxed, inline and taking
// quotes with it, from its start and from inside the letter's part.
func TestAFirstLetterIsSelectedAndCopiedWithItsText(t *testing.T) {
	d := usual.Document(css.CSS(`body { margin: 8px; user-select: text; font-size: 16px; line-height: 20px; width: 300px; }
p { margin: 0 0 8px; }
.drop::first-letter { float: left; font-size: 40px; line-height: 34px; margin-right: 4px; }
.boxed::first-letter { font-size: 22px; padding: 1px 5px; margin-right: 3px; border: 2px solid #234; }
.quoted::first-letter { font-size: 24px; }`))
	d.Body().Append(html.P(ui.Class("drop"), ui.Text("Lantern light over the crypt stairs")),
		html.P(ui.Class("boxed"), ui.Text("Every step rang hollow")),
		html.P(ui.Class("quoted"), ui.Text("  “Well,” said the warden")))
	sameSelections(t, d, geom.V2(400, 300), map[string][3]int{
		"a drop cap and its word":   {0, 0, 7},
		"from inside the word":      {0, 3, 10},
		"a boxed letter alone":      {1, 0, 1},
		"a boxed letter and more":   {1, 0, 10},
		"the quotes and the letter": {2, 2, 6},
		"inside the quoted letter":  {2, 3, 9},
	})
}

// sameSelections selects in d, laid out at size, each span of its text
// nodes, {node, from, to} in the order a walk meets them, and compares
// the copied text and the rectangles with Chrome's toString and range
// rects.
func sameSelections(t *testing.T, d *ui.Document, size geom.Vec2, spans map[string][3]int) {
	t.Helper()
	d.Layout(size)
	var texts []*ui.Node
	dom.Walk(d.Body(), func(n *ui.Node) bool {
		if n.IsText() {
			texts = append(texts, n)
		}
		return true
	})
	for name, span := range spans {
		n := texts[span[0]]
		d.Select(ui.Position{Node: n, Offset: span[1]}, ui.Position{Node: n, Offset: span[2]})
		out, err := uichrome.Eval(d, size, `
			return [getSelection().toString(),
				[...getSelection().getRangeAt(0).getClientRects()].map(r => [r.x, r.y, r.width, r.height])]`)
		require.NoError(t, err)
		var res []json.RawMessage
		require.NoError(t, json.Unmarshal(out, &res))
		var text string
		var all [][4]float32
		require.NoError(t, json.Unmarshal(res[0], &text))
		require.NoError(t, json.Unmarshal(res[1], &all))
		assert.Equal(t, text, d.Selection().Text, "%s: copied as Chrome copies it", name)
		var want []geom.Rect
		for _, r := range all {
			if r[2] > 0 {
				want = append(want, geom.Rect{X: r[0], Y: r[1], W: r[2], H: r[3]})
			}
		}
		g, w := mergedRects(d.SelectionRects()), mergedRects(want)
		if !assert.Len(t, g, len(w), "%s: ember %v, Chrome %v", name, g, w) {
			continue
		}
		for i := range w {
			assert.InDelta(t, w[i].X, g[i].X, 0.51, "%s: rect %d starts where Chrome's does", name, i)
			assert.InDelta(t, w[i].W, g[i].W, 0.51, "%s: rect %d as wide as Chrome's", name, i)
		}
	}
}
