package ui_test

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/textedit"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

const selectable = `body { margin: 0; user-select: text; font-size: 16px; line-height: 20px; } p { margin: 0 0 10px; }`

func selectableDoc(t *testing.T, css string, nodes ...*ui.Node) *live {
	t.Helper()
	return liveDocWith(t, []ui.DocumentOption{embercss.CSS(selectable + css)}, nodes...)
}

func textOf(n *ui.Node) *ui.Node { return n.Children()[0] }

// at is the point in the middle of the line of n's text where its
// character i begins.
func (l *live) at(t *testing.T, n *ui.Node, i int) geom.Vec2 {
	t.Helper()
	was := l.doc.Selection()
	l.doc.Select(ui.Position{Node: textOf(n), Offset: i}, ui.Position{Node: textOf(n), Offset: i + 1})
	rects := l.doc.SelectionRects()
	l.doc.Select(was.Anchor, was.Focus)
	require.NotEmpty(t, rects)
	return geom.V2(rects[0].X+0.5, rects[0].Y+rects[0].H/2)
}

func (l *live) down(at geom.Vec2) {
	in := l.win.Input()
	in.SetMouse(at)
	l.frames(1)
	in.SetMouseButton(input.MouseLeft, true)
	l.frames(1)
}

func (l *live) moveTo(at geom.Vec2) {
	l.win.Input().SetMouse(at)
	l.frames(1)
}

func (l *live) up() {
	l.win.Input().SetMouseButton(input.MouseLeft, false)
	l.frames(1)
}

func (l *live) dragged(from, to geom.Vec2) {
	l.down(from)
	l.moveTo(to)
	l.up()
}

func (l *live) held(mod, k input.Key) {
	in := l.win.Input()
	in.SetKey(mod, true)
	l.frames(1)
	in.SetKey(k, true)
	l.frames(1)
	in.SetKey(k, false)
	in.SetKey(mod, false)
	l.frames(1)
}

func TestADragSelectsTheTextBetweenItsEnds(t *testing.T) {
	first, second := html.P(ui.Text("The quick brown fox")), html.P(ui.Text("jumps over the dog"))
	l := selectableDoc(t, "", first, second)

	l.dragged(l.at(t, first, 4), l.at(t, first, 9))
	s := l.doc.Selection()
	assert.Equal(t, "quick", s.Text)
	assert.Equal(t, ui.Position{Node: textOf(first), Offset: 4}, s.Anchor)
	assert.Equal(t, ui.Position{Node: textOf(first), Offset: 9}, s.Focus)

	l.dragged(l.at(t, second, 5), l.at(t, first, 10))
	s = l.doc.Selection()
	assert.Equal(t, "brown fox\n\njumps", s.Text, "across two paragraphs, as Chrome's toString")
	assert.Equal(t, textOf(second), s.Anchor.Node, "the anchor stays where the press fell")
	assert.Equal(t, textOf(first), s.Focus.Node)
	assert.False(t, s.Empty())
}

func TestNothingIsSelectedOnAGameScreenByDefault(t *testing.T) {
	p := html.P(ui.Text("The quick brown fox"))
	label := kit.Label("A kit label")
	l := liveDocWith(t, []ui.DocumentOption{kit.Theme()}, p, label)
	box := l.doc.BorderBox(p)
	l.dragged(geom.V2(box.X+2, box.Y+box.H/2), geom.V2(box.X+80, box.Y+box.H/2))
	assert.True(t, l.doc.Selection().Empty())
	box = l.doc.BorderBox(label)
	l.dragged(geom.V2(box.X+2, box.Y+box.H/2), geom.V2(box.X+40, box.Y+box.H/2))
	assert.True(t, l.doc.Selection().Empty(), "kit takes no selection either")
	assert.False(t, l.doc.SelectAll(), "nothing to select")
	l.held(input.KeyLeftSuper, input.KeyA)
	assert.True(t, l.doc.Selection().Empty())
}

func TestBrowserSheetsLetAPageBeSelected(t *testing.T) {
	p := html.P(ui.Text("The quick brown fox"))
	l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets()}, p)
	l.dragged(l.at(t, p, 0), l.at(t, p, 3))
	assert.Equal(t, "The", l.doc.Selection().Text)
}

func TestADoubleClickTakesTheWordAndATripleTheBlock(t *testing.T) {
	ui.SetPlatform(t, textedit.Mac)
	p := html.P(ui.Text("The quick "), html.Strong(ui.Text("brown")), ui.Text(" fox"))
	next := html.P(ui.Text("jumps over"))
	l := selectableDoc(t, "", p, next)
	at := l.at(t, p, 6)

	l.down(at)
	l.up()
	assert.True(t, l.doc.Selection().Empty(), "a click selects nothing")
	l.down(at)
	assert.Equal(t, "quick", l.doc.Selection().Text)
	l.moveTo(l.at(t, next, 7))
	assert.Equal(t, "quick brown fox\n\njumps over", l.doc.Selection().Text, "the drag goes on by words")
	l.moveTo(l.at(t, p, 1))
	assert.Equal(t, "The quick", l.doc.Selection().Text, "backwards the first word stays")
	l.up()

	l.frames(30)
	for range 3 {
		l.down(at)
		l.up()
	}
	assert.Equal(t, "The quick brown fox", l.doc.Selection().Text, "the block, through its inline elements")
}

func TestADoubleClickTakesTheSpacesAfterTheWordOnWindowsOnly(t *testing.T) {
	for _, c := range []struct {
		platform textedit.Platform
		at       int
		want     string
	}{
		{textedit.Mac, 1, "The"},
		{textedit.Others, 1, "The"},
		{textedit.Windows, 1, "The "},
		{textedit.Mac, 5, "quick"},
		{textedit.Windows, 5, "quick   "},
		{textedit.Windows, 3, " "},
	} {
		ui.SetPlatform(t, c.platform)
		p := html.P(ui.Text("The qu"), html.Strong(ui.Text("ick")), ui.Text("   brown"))
		l := selectableDoc(t, "", p)
		at := l.at(t, p, c.at)
		for range 2 {
			l.down(at)
			l.up()
		}
		assert.Equal(t, c.want, l.doc.Selection().Text, "platform %d at %d", c.platform, c.at)
	}
}

func TestADoubleClickOnWindowsStopsAtTheLineBreak(t *testing.T) {
	ui.SetPlatform(t, textedit.Windows)
	p := html.P(embercss.Style("white-space: pre"), ui.Text("fox  \njumps"))
	l := selectableDoc(t, "", p)
	for range 2 {
		l.down(l.at(t, p, 1))
		l.up()
	}
	assert.Equal(t, 5, l.doc.Selection().Focus.Offset)
}

func TestShiftClickMovesTheFocusAndAClickElsewhereClears(t *testing.T) {
	p := html.P(ui.Text("The quick brown fox"))
	l := selectableDoc(t, "", p)
	l.dragged(l.at(t, p, 4), l.at(t, p, 9))
	in := l.win.Input()
	in.SetKey(input.KeyLeftShift, true)
	l.down(l.at(t, p, 15))
	l.up()
	in.SetKey(input.KeyLeftShift, false)
	l.frames(1)
	assert.Equal(t, "quick brown", l.doc.Selection().Text)

	l.down(l.at(t, p, 1))
	l.up()
	assert.True(t, l.doc.Selection().Empty(), "a click in the text clears")
}

func TestAPressOnAButtonALinkOrUnselectableTextKeepsTheSelection(t *testing.T) {
	p := html.P(ui.Text("The quick brown fox"))
	clicked := 0
	button := html.Button(ui.Text("Press"), ui.OnClick(func() { clicked++ }))
	link := html.A(ui.Attr("href", "#x"), ui.Text("a link"))
	none := html.P(embercss.Style("user-select: none"), ui.Text("not for selecting"))
	l := selectableDoc(t, "", p, button, html.P(link), none)
	l.dragged(l.at(t, p, 4), l.at(t, p, 9))

	l.clickAt(button)
	assert.Equal(t, 1, clicked)
	assert.Equal(t, "quick", l.doc.Selection().Text, "a button keeps it, as Chrome")
	box := l.doc.BorderBox(link)
	l.dragged(geom.V2(box.X+2, box.Y+box.H/2), geom.V2(box.X+30, box.Y+box.H/2))
	assert.Equal(t, "quick", l.doc.Selection().Text, "a drag from a link selects nothing")
	box = l.doc.BorderBox(none)
	l.dragged(geom.V2(box.X+2, box.Y+box.H/2), geom.V2(box.X+60, box.Y+box.H/2))
	assert.Equal(t, "quick", l.doc.Selection().Text, "user-select: none neither starts nor clears")
}

func TestUserSelectNoneIsSkippedAndAllIsTakenWhole(t *testing.T) {
	p := html.P(ui.Text("keep "), html.Span(embercss.Style("user-select: none"), ui.Text("skip")), ui.Text(" this"))
	all := html.P(
		ui.Text("an "),
		html.Code(embercss.Style("user-select: all"), ui.Text("install --all")),
		ui.Text(" line"),
	)
	l := selectableDoc(t, "", p, all)

	require.True(t, l.doc.SelectContents(p))
	assert.Equal(t, "keep  this", l.doc.Selection().Text)
	assert.Len(t, l.doc.SelectionRects(), 2, "the skipped text is not drawn selected")

	code := all.Children()[1]
	l.down(l.at(t, code, 3))
	assert.Equal(t, "install --all", l.doc.Selection().Text, "a press takes it whole")
	l.up()
	l.dragged(l.at(t, all, 1), l.at(t, code, 2))
	assert.Equal(t, "n install --all", l.doc.Selection().Text, "a drag into it takes all of it")
}

func TestTheSelectionCopiesAsChromeWritesIt(t *testing.T) {
	l := selectableDoc(t, `.up { text-transform: uppercase; } .gone { display: none; } .ghost { visibility: hidden; }
		li::before { content: "> "; }`,
		html.H2(ui.Text("Title")),
		html.P(ui.Text("  one\n   two  "), html.Br(), ui.Text("three")),
		html.Div(ui.Text("a "), html.Span(ui.Class("up"), ui.Text("shout")), html.Span(ui.Class("gone"), ui.Text("gone")),
			html.Span(ui.Class("ghost"), ui.Text("ghost")), ui.Text(" b")),
		html.Ul(html.Li(ui.Text("first")), html.Li(ui.Text("second"))),
		html.Table(html.Tbody(
			html.Tr(html.Td(ui.Text("a1")), html.Td(ui.Text("b1"))), html.Tr(html.Td(ui.Text("a2")), html.Td(ui.Text("b2"))))),
		html.Div(
			ui.Text("x "),
			html.Input(ui.Attr("value", "typed")),
			ui.Text(" y "),
			html.Button(ui.Text("btn")),
			ui.Text(" z"),
		),
		html.Pre(ui.Text("pre  two\n  lines")),
	)
	require.True(t, l.doc.SelectAll())
	assert.Equal(t, "Title\none two\nthree\n\na SHOUT b\nfirst\nsecond\na1\tb1\na2\tb2\nx  y btn z\npre  two\n  lines",
		l.doc.Selection().Text)
}

func TestSelectAllAndCopyAreTheKeysWhenNoFieldHasTheFocus(t *testing.T) {
	ui.SetPlatform(t, textedit.Mac)
	p := html.P(ui.Text("The quick\u00a0brown fox"))
	field := html.Input(ui.Attr("value", "typed here"))
	l := selectableDoc(t, "", p, field)

	l.held(input.KeyLeftSuper, input.KeyA)
	assert.Equal(t, "The quick\u00a0brown fox", l.doc.Selection().Text)
	l.held(input.KeyLeftSuper, input.KeyC)
	assert.Equal(t, "The quick brown fox", l.win.Clipboard(), "a no-break space is a plain one on the clipboard")

	l.key(input.KeyEscape)
	assert.False(t, l.doc.Selection().Empty(), "Escape keeps the selection, as Chrome")

	l.clickAt(field)
	assert.True(t, l.doc.Selection().Empty(), "a field taking the focus takes the selection")
	l.held(input.KeyLeftSuper, input.KeyA)
	assert.True(t, l.doc.Selection().Empty(), "select all is the field's")
	l.held(input.KeyLeftSuper, input.KeyC)
	assert.Equal(t, "typed here", l.win.Clipboard(), "and so is the copy")
}

func TestShiftAndTheMovingKeysMoveTheFocus(t *testing.T) {
	ui.SetPlatform(t, textedit.Mac)
	p := html.P(embercss.Style("width: 150px"), ui.Text("The quick brown fox jumps over the lazy dog"))
	l := selectableDoc(t, "", p)
	text := textOf(p)
	l.doc.Select(ui.Position{Node: text, Offset: 4}, ui.Position{Node: text, Offset: 5})

	l.held(input.KeyLeftShift, input.KeyRight)
	assert.Equal(t, "qu", l.doc.Selection().Text)
	l.held(input.KeyLeftShift, input.KeyLeft)
	assert.Equal(t, "q", l.doc.Selection().Text)
	l.pressWith([]input.Key{input.KeyLeftShift, input.KeyLeftSuper}, input.KeyRight)
	end := l.doc.Selection()
	assert.Equal(t, 4, end.Anchor.Offset)
	assert.Contains(t, end.Text, "quick")
	l.held(input.KeyLeftShift, input.KeyDown)
	assert.Greater(t, len(l.doc.Selection().Text), len(end.Text), "a line down")
	l.pressWith([]input.Key{input.KeyLeftShift, input.KeyLeftSuper}, input.KeyLeft)
	l.held(input.KeyLeftShift, input.KeyUp)
	l.held(input.KeyLeftShift, input.KeyUp)
	assert.Equal(t, "The ", l.doc.Selection().Text, "above the first line is the text's start")

	l.doc.ClearSelection()
	l.held(input.KeyLeftShift, input.KeyRight)
	assert.True(t, l.doc.Selection().Empty(), "nothing selected, nothing to move")
}

func TestTheSelectionSaysWhenItChanges(t *testing.T) {
	p := html.P(ui.Text("The quick brown fox"))
	l := selectableDoc(t, "", p)
	var heard []string
	ui.OnSelectionChange(func() { heard = append(heard, l.doc.Selection().Text) }).Apply(l.doc.Body())
	var r world.Reader[ui.SelectionChanged]
	count := func() int {
		n := 0
		for range 2 {
			l.w.RunFrames(1)
			for e := range r.Read(l.w) {
				assert.Same(t, l.doc.Body(), e.Node)
				n++
			}
		}
		return n
	}
	text := textOf(p)

	l.doc.Select(ui.Position{Node: text, Offset: 4}, ui.Position{Node: text, Offset: 9})
	assert.Equal(t, 1, count())
	l.doc.Select(ui.Position{Node: text, Offset: 4}, ui.Position{Node: text, Offset: 9})
	assert.Zero(t, count(), "the same selection again is no change")
	l.doc.ClearSelection()
	assert.Equal(t, 1, count())
	assert.Equal(t, []string{"quick", ""}, heard)
}

func TestTheSelectionOutlivesARestyleAndGoesWithItsNodes(t *testing.T) {
	first, second := html.P(ui.Text("The quick brown fox")), html.P(ui.Text("jumps over the dog"))
	l := selectableDoc(t, ".wide { letter-spacing: 2px; width: 120px; }", first, second)
	l.doc.Select(ui.Position{Node: textOf(first), Offset: 4}, ui.Position{Node: textOf(second), Offset: 5})
	l.frames(1)
	before := l.doc.SelectionRects()

	first.AddClass("wide")
	l.frames(2)
	assert.Equal(t, "quick brown fox\n\njumps", l.doc.Selection().Text, "the same text, laid out anew")
	assert.NotEqual(t, before, l.doc.SelectionRects())

	second.Remove()
	l.frames(2)
	assert.True(t, l.doc.Selection().Empty(), "an end gone, the selection goes")
	assert.Empty(t, l.doc.SelectionRects())
}

func TestTheTextCursorShowsOverSelectableText(t *testing.T) {
	p := html.P(ui.Text("The quick brown fox"))
	styled := html.P(embercss.Style("cursor: pointer"), ui.Text("an author's cursor"))
	none := html.P(embercss.Style("user-select: none"), ui.Text("not for selecting"))
	l := selectableDoc(t, "", p, styled, none)
	cursor := func(n *ui.Node) platform.Cursor {
		l.moveTo(l.at(t, n, 2))
		l.frames(1)
		return l.win.Cursor()
	}
	assert.Equal(t, platform.CursorText, cursor(p))
	assert.Equal(t, platform.CursorHand, cursor(styled), "the author's cursor wins")
	box := l.doc.BorderBox(none)
	l.moveTo(geom.V2(box.X+10, box.Y+box.H/2))
	l.frames(1)
	assert.Equal(t, platform.CursorArrow, l.win.Cursor())
	l.moveTo(geom.V2(500, l.doc.BorderBox(p).Y+5))
	l.frames(1)
	assert.Equal(t, platform.CursorArrow, l.win.Cursor(), "beside the text, the arrow")
}

func TestADragPastAScrollersEdgeScrollsIt(t *testing.T) {
	var lines []ui.Arg
	for range 30 {
		lines = append(lines, html.P(ui.Text("a line of text")))
	}
	scroller := html.Div(append(lines, embercss.Style("height: 100px; overflow: auto"))...)
	l := selectableDoc(t, "", scroller)
	first := scroller.Children()[0]
	l.down(l.at(t, first, 2))
	for range 30 {
		l.moveTo(geom.V2(40, 160))
	}
	scrolled := func() float32 { return l.doc.BorderBox(scroller).Y - l.doc.BorderBox(first).Y }
	scroll := scrolled()
	assert.Greater(t, scroll, float32(20), "held below the scroller, it scrolls")
	assert.Greater(t, len(l.doc.Selection().Text), len("a line of text\n\na line"), "and the selection follows")
	l.up()
	l.moveTo(geom.V2(40, 160))
	l.frames(3)
	assert.InDelta(t, scroll, scrolled(), 0.01, "the button up, it stops")
}

func TestADragPastASnapContainersEdgeSnapsItOnceItEnds(t *testing.T) {
	var lines []ui.Arg
	for range 100 {
		lines = append(lines, html.P(
			embercss.Style("margin: 0; height: 40px; scroll-snap-align: start"),
			ui.Text("a line of text"),
		))
	}
	scroller := html.Div(append(lines, embercss.Style("height: 100px; overflow: auto; scroll-snap-type: y mandatory"))...)
	l := selectableDoc(t, "", scroller)
	first := scroller.Children()[0]
	l.down(l.at(t, first, 2))
	scrolled := func() float32 { return l.doc.BorderBox(scroller).Y - l.doc.BorderBox(first).Y }
	unsnapped := false
	for range 30 {
		l.moveTo(geom.V2(40, 160))
		unsnapped = unsnapped || int(scrolled())%40 != 0
	}
	assert.True(t, unsnapped, "the drag scrolls freely")
	l.up()
	l.frames(40)
	assert.Positive(t, scrolled())
	assert.InDelta(t, 0, float32(int(scrolled()+0.5)%40), 0.01, "let go, it glides to a line's start: %v", scrolled())
}

func TestAutomationSelectsALabelsText(t *testing.T) {
	note := html.P(ui.ID("note"), ui.Text("The quick brown fox"))
	fixed := html.P(ui.ID("fixed"), embercss.Style("user-select: none"), ui.Text("not for selecting"))
	l := selectableDoc(t, "", note, fixed)
	acts := map[string][]string{}
	_, all := l.auto.Snapshot("", "")
	for _, e := range all {
		acts[e.ID] = e.Acts
	}
	assert.Equal(t, []string{"select-all"}, acts["note"])
	assert.Empty(t, acts["fixed"], "what takes no selection offers none")

	l.auto.Queue("note", "select-all", nil)
	l.frames(2)
	assert.Equal(t, "The quick brown fox", l.doc.Selection().Text)
}

func TestAPressFindsTheTextOfATurnedBoxAndOfAColumn(t *testing.T) {
	turned := html.P(embercss.Style("width: 200px; transform: translate(100px, 50px)"), ui.Text("The quick brown fox"))
	l := selectableDoc(t, "", turned)
	l.doc.Select(ui.Position{Node: textOf(turned), Offset: 4}, ui.Position{Node: textOf(turned), Offset: 9})
	r := l.doc.SelectionRects()[0]
	l.doc.ClearSelection()
	l.dragged(geom.V2(r.X+100.5, r.Y+60), geom.V2(r.X+r.W+100.5, r.Y+60))
	assert.Equal(t, "quick", l.doc.Selection().Text, "where the transform shows it")

	cols := html.Div(embercss.Style("width: 400px; column-count: 2; column-gap: 40px; white-space: pre"),
		html.P(ui.Text("one\ntwo\nthree\nfour")), html.P(ui.Text("five\nsix")))
	l = selectableDoc(t, "p { margin: 0 }", cols)
	l.dragged(geom.V2(2, 50), geom.V2(260, 30))
	assert.Equal(t, "three\nfour\n\nfive\nsix", l.doc.Selection().Text, "from the first column into the second")
}

func TestTypingInAFieldLeavesThePageUnselected(t *testing.T) {
	p := html.P(ui.Text("The quick brown fox"))
	field := html.Input(ui.Attr("value", "typed here"))
	l := selectableDoc(t, "", p, field)
	require.True(t, l.doc.SelectContents(p))
	l.doc.Focus(field)
	l.frames(2)
	assert.True(t, l.doc.Selection().Empty())
	require.True(t, l.doc.SelectContents(p))
	l.frames(1)
	assert.Equal(t, "The quick brown fox", l.doc.Selection().Text, "code may still select beside a focused field")
}

func TestADragPastTheWindowsEdgeScrollsAScrollingViewport(t *testing.T) {
	var lines []*ui.Node
	for range 40 {
		lines = append(lines, html.P(ui.Text("a line of text")))
	}
	l := liveDocWith(t, []ui.DocumentOption{embercss.CSS(selectable), ui.ScrollingViewport()}, lines...)
	l.down(l.at(t, lines[0], 2))
	for range 30 {
		l.moveTo(geom.V2(40, 400))
	}
	assert.Less(t, l.doc.BorderBox(lines[0]).Y, float32(-20), "held below the window, the page scrolls")
	assert.Greater(t, len(l.doc.Selection().Text), len("a line of text\n\na line"))
	l.up()
}

func TestSelectAllWorksWithAButtonFocused(t *testing.T) {
	ui.SetPlatform(t, textedit.Mac)
	p := html.P(ui.Text("The quick brown fox"))
	button := html.Button(ui.Text("Press"))
	l := selectableDoc(t, "", p, button)
	l.clickAt(button)
	l.held(input.KeyLeftSuper, input.KeyA)
	assert.Equal(t, "The quick brown fox\n\nPress", l.doc.Selection().Text, "as Chrome: the focus is in no field")
}

func TestASelectedTabIsCopiedAndDrawnInItsRoom(t *testing.T) {
	pre := html.Pre(ui.Text("one\t\ttwo"))
	l := selectableDoc(t, "pre { margin: 0; font: inherit; }", pre)
	n := textOf(pre)
	l.doc.Select(ui.Position{Node: n, Offset: 4}, ui.Position{Node: n, Offset: 5})
	assert.Equal(t, "\t", l.doc.Selection().Text)
	second := l.doc.SelectionRects()
	require.Len(t, second, 1, "the second tab's room")
	l.doc.Select(ui.Position{Node: n, Offset: 3}, ui.Position{Node: n, Offset: 5})
	both := l.doc.SelectionRects()
	require.Len(t, both, 1)
	assert.Greater(t, both[0].W, second[0].W, "the first tab's room before it")
	assert.InDelta(t, both[0].X+both[0].W, second[0].X+second[0].W, 0.01, "both end at the second's stop")
}

// unstyled is html without its style attributes.
func unstyled(html string) string {
	return regexp.MustCompile(` style="[^"]*"`).ReplaceAllString(html, "")
}

func TestTheCopiedHTMLKeepsWhatAPasteNeedsRoundTheSelection(t *testing.T) {
	link := html.A(ui.Attr("href", `a"b`), html.B(ui.Text("bold & <brave>")))
	p := html.P(ui.Text("a "), link, ui.Text(" end"))
	l := selectableDoc(t, "", p)
	word := textOf(link.Children()[0])
	assert.Empty(t, l.doc.SelectionHTML(), "nothing selected")
	l.doc.Select(ui.Position{Node: word, Offset: 0}, ui.Position{Node: word, Offset: 4})
	assert.Equal(t, `<a href="a&quot;b"><b>bold</b></a>`, unstyled(l.doc.SelectionHTML()), "a word of a bold link")
	l.doc.Select(ui.Position{Node: word, Offset: 5}, ui.Position{Node: textOf(p), Offset: 1})
	assert.Equal(t, "<span><span>\u00a0</span></span><a href=\"a&quot;b\"><b>bold<span>\u00a0</span></b></a>",
		unstyled(l.doc.SelectionHTML()), "backwards, out of it: the spaces at its ends kept")
	l.doc.Select(ui.Position{Node: word, Offset: 5}, ui.Position{Node: word, Offset: 14})
	assert.Equal(t, `<a href="a&quot;b"><b>&amp; &lt;brave&gt;</b></a>`, unstyled(l.doc.SelectionHTML()), "escaped")
}

func TestTheCopiedHTMLWritesTheStylesTheTextShowsIn(t *testing.T) {
	p := html.P(ui.Class("p"), ui.Text("plain "), html.Span(ui.Class("hot"), ui.Text("hot")), ui.Text(" end"))
	l := selectableDoc(t, ".p { color: #102030; letter-spacing: 2px; } .hot { color: red; font-size: 150%; }", p)
	l.doc.Select(ui.Position{Node: textOf(p), Offset: 2}, ui.Position{Node: p.Children()[2], Offset: 2})
	got := l.doc.SelectionHTML()
	assert.Contains(t, got, `<span style="color: rgb(16, 32, 48); font-family: Go, sans-serif; font-size: 16px;`,
		"the paragraph's text styles round its own text")
	assert.Contains(t, got, `letter-spacing: 2px;`)
	assert.Contains(t, got, `display: inline !important; float: none;">ain </span>`)
	assert.Contains(t, got, `<span class="hot" style="box-sizing: border-box; color: red; font-size: 24px; `,
		"its rules first, a percentage as computed, the wrapping styles after")
}

func TestTheCopiedHTMLEndsWithANewlineAtAParagraphsStart(t *testing.T) {
	first, second := html.P(ui.Text("first")), html.P(ui.Text("second"))
	l := selectableDoc(t, "", first, second)
	l.doc.Select(ui.Position{Node: textOf(first), Offset: 0}, ui.Position{Node: textOf(second), Offset: 0})
	assert.Equal(t, `<p>first</p><br class="Apple-interchange-newline">`, unstyled(l.doc.SelectionHTML()))
	l.doc.Select(ui.Position{Node: textOf(first), Offset: 5}, ui.Position{Node: textOf(second), Offset: 3})
	assert.Equal(t, `<br class="Apple-interchange-newline"><span>sec</span>`, unstyled(l.doc.SelectionHTML()))
}

func TestTheCopiedHTMLKeepsTheListOfAWholeItem(t *testing.T) {
	item := html.Li(ui.Text("one item"))
	l := selectableDoc(t, "", html.Ul(item, html.Li(ui.Text("two"))))
	require.True(t, l.doc.SelectContents(item))
	assert.Equal(t, `<ul><li>one item</li></ul>`, unstyled(l.doc.SelectionHTML()))
	l.doc.Select(ui.Position{Node: textOf(item), Offset: 1}, ui.Position{Node: textOf(item), Offset: 5})
	assert.Equal(t, `<span>ne i</span>`, unstyled(l.doc.SelectionHTML()), "part of it")
}

func TestACopyPutsTheSelectionsHTMLBesideItsText(t *testing.T) {
	ui.SetPlatform(t, textedit.Mac)
	p := html.P(ui.Text("plain "), html.B(ui.Text("bold")))
	l := selectableDoc(t, "", p)
	require.True(t, l.doc.SelectContents(p))
	l.held(input.KeyLeftSuper, input.KeyC)
	assert.Equal(t, "plain bold", l.win.Clipboard())
	assert.Equal(t, "<span>plain </span><b>bold</b>", unstyled(l.win.ClipboardHTML()))
}

func TestAFirstLetterIsSelectedWithItsText(t *testing.T) {
	p := html.P(ui.Class("drop"), ui.Text("Lantern light"))
	l := selectableDoc(t, ".drop::first-letter { float: left; font-size: 40px; }", p)
	require.True(t, l.doc.SelectContents(p))
	assert.Equal(t, "Lantern light", l.doc.Selection().Text)
	rects := l.doc.SelectionRects()
	require.Len(t, rects, 2, "the letter's, then the rest's")
	assert.Greater(t, rects[0].H, rects[1].H, "the letter as high as its own line")

	n := textOf(p)
	l.doc.Select(ui.Position{Node: n, Offset: 1}, ui.Position{Node: n, Offset: 4})
	assert.Equal(t, "ant", l.doc.Selection().Text)
	assert.Len(t, l.doc.SelectionRects(), 1, "the letter left out")
}

func TestATextOfItsFirstLetterAloneIsPressedAndSelected(t *testing.T) {
	p := html.P(ui.Class("big"), ui.Text("A"), html.B(ui.Text("lone")))
	l := selectableDoc(t, ".big::first-letter { font-size: 40px; }", p)
	n := textOf(p)
	l.doc.Select(ui.Position{Node: n, Offset: 0}, ui.Position{Node: n, Offset: 1})
	assert.Equal(t, "A", l.doc.Selection().Text)
	require.Len(t, l.doc.SelectionRects(), 1)
	r := l.doc.SelectionRects()[0]
	l.doc.ClearSelection()
	l.frames(30)
	l.down(geom.V2(r.X+r.W*0.8, r.Y+r.H/2))
	l.up()
	assert.Equal(t, ui.Position{Node: n, Offset: 1}, l.doc.Selection().Focus, "a press on the letter's right half")
}

func TestTextOfVerticalLinesIsSelectedDownThem(t *testing.T) {
	ui.SetPlatform(t, textedit.Mac)
	p := html.P(ui.Text("The quick brown fox jumps"))
	l := selectableDoc(t, `p { writing-mode: vertical-rl; height: 100px; }`, p)
	n := textOf(p)
	l.doc.Select(ui.Position{Node: n, Offset: 4}, ui.Position{Node: n, Offset: 9})
	rects := l.doc.SelectionRects()
	require.Len(t, rects, 1)
	word := rects[0]
	assert.Greater(t, word.H, word.W, "the part runs down its line")
	assert.Equal(t, "quick", l.doc.Selection().Text)

	l.doc.ClearSelection()
	l.frames(30)
	l.dragged(geom.V2(word.X+word.W/2, word.Y+1), geom.V2(word.X+word.W/2, word.Y+word.H-1))
	assert.Equal(t, "quick", l.doc.Selection().Text, "a drag down the line takes what it passes")

	l.doc.ClearSelection()
	l.frames(30)
	at := geom.V2(word.X+word.W/2, word.Y+word.H/2)
	for range 2 {
		l.down(at)
		l.up()
	}
	assert.Equal(t, "quick", l.doc.Selection().Text, "a double click takes the word")

	l.doc.Select(ui.Position{Node: n, Offset: 4}, ui.Position{Node: n, Offset: 5})
	l.held(input.KeyLeftShift, input.KeyDown)
	assert.Equal(t, "qu", l.doc.Selection().Text, "the arrow down the line steps on through the text")
	l.held(input.KeyLeftShift, input.KeyLeft)
	assert.Greater(t, l.doc.Selection().Focus.Offset, 9, "the arrow towards the next line goes on to it")
}

func TestTheMarksOfVerticalLinesGoAcrossThem(t *testing.T) {
	pre := html.Pre(ui.Text("ab\n\ncd\ta"))
	br := html.P(ui.Text("ab"), html.Br(), html.Br(), ui.Text("cd"))
	l := selectableDoc(t, `pre, p { writing-mode: vertical-rl; height: 100px; margin: 0; font: inherit; }`, pre, br)
	n := textOf(pre)
	l.doc.Select(ui.Position{Node: n, Offset: 1}, ui.Position{Node: n, Offset: 6})
	rects := l.doc.SelectionRects()
	require.Len(t, rects, 3)
	empty := rects[1]
	assert.Greater(t, rects[0].X, empty.X, "the empty line is the next line, on the left")
	assert.Greater(t, empty.X, rects[2].X, "before the line after it")
	assert.InDelta(t, 20, empty.W, 0.01, "as wide as its line")
	assert.Less(t, empty.H, empty.W, "a space long, down the line")

	l.doc.Select(ui.Position{Node: n, Offset: 6}, ui.Position{Node: n, Offset: 7})
	rects = l.doc.SelectionRects()
	require.Len(t, rects, 1, "the tab alone is selected")
	assert.Greater(t, rects[0].H, float32(10), "its room down the line, up to the tab stop")

	l.doc.Select(ui.Position{Node: textOf(br), Offset: 1}, ui.Position{Node: br.Children()[3], Offset: 1})
	rects = l.doc.SelectionRects()
	require.Len(t, rects, 3, "the br ending a line of text marks nothing, the one alone on its line its empty line")
	assert.Greater(t, rects[0].X, rects[1].X)
	assert.InDelta(t, 20, rects[1].W, 0.01, "the empty line's mark goes across it")
	assert.Less(t, rects[1].H, rects[1].W)
}

// A drag over the text of a modal dialog selects it, as on a page, though
// the dialog holds no control to take the press.
func TestADragOverTheTextOfAModalDialogSelectsIt(t *testing.T) {
	said := html.P(ui.Text("The quick brown fox"))
	dlg := html.Dialog(said)
	l := selectableDoc(t, "", dlg)
	l.doc.ShowModal(dlg, ui.CallerCloses())
	l.frames(2)

	l.dragged(l.at(t, said, 4), l.at(t, said, 9))

	assert.Equal(t, "quick", l.doc.Selection().Text)
}

// The copy's style attribute folds the declarations as the cascade orders
// them: an !important declaration over a later, more specific normal one,
// a shorthand of sides back from its sides, custom properties left out of
// both the rules' and the attribute's.
func TestTheCopiedStyleFoldsTheCascadesOrderAndLeavesCustomPropertiesOut(t *testing.T) {
	hot := html.Span(ui.Class("hot"), embercss.Style("--x: 2; margin: 1px 2px"), ui.Text("hot"))
	p := html.P(ui.Text("a "), hot, ui.Text(" z"))
	l := selectableDoc(t, ".hot { color: red !important; --x: 1 } p .hot { color: blue }", p)
	require.True(t, l.doc.SelectContents(p))

	got := l.doc.SelectionHTML()

	assert.Contains(t, got, `color: red !important;`, "the important declaration over the later normal one")
	assert.NotContains(t, got, "color: blue")
	assert.NotContains(t, got, "--x")
	assert.Contains(t, got, `margin: 1px 2px;`, "the sides folded back")
}

// A declaration written in Go on the element is copied with its text beside
// the style attribute's, both blocks of the element's own; the one written
// last wins on a property both give (decision 0299).
func TestTheCopiedStyleWritesADeclarationWrittenInGoBesideTheAttributes(t *testing.T) {
	hot := html.Span(ui.Class("hot"), embercss.Style("margin: 1px 2px; color: red"), ui.Text("hot"))
	rules.SetStyled(hot, style.PaddingLeft(style.Px(3)), style.MarginLeft(style.Px(4)))
	p := html.P(ui.Text("a "), hot, ui.Text(" z"))
	l := selectableDoc(t, "", p)
	require.True(t, l.doc.SelectContents(p))

	got := l.doc.SelectionHTML()

	assert.Contains(t, got, `padding-left: 3px;`, "written in Go")
	assert.Contains(t, got, `color: red;`, "written in the attribute")
	assert.Contains(t, got, `margin: 1px 2px 1px 4px;`, "the typed left side, written last, over the attribute's")
}

func TestATableOfNoTagIsCopiedInRowsAndColumns(t *testing.T) {
	part := func(name string, display style.DisplayKind, args ...ui.Arg) *ui.Node {
		n := ui.Element(name, ui.Styled(style.Display(display)))
		for _, arg := range args {
			arg.Apply(n)
		}

		return n
	}
	cell := func(text string) *ui.Node {
		return part("x-cell", style.DisplayTableCell, ui.Text(text))
	}
	row := func(cells ...ui.Arg) *ui.Node {
		return part("x-row", style.DisplayTableRow, cells...)
	}
	table := part("x-table", style.DisplayTable,
		part("x-rows", style.DisplayTableRowGroup,
			row(cell("a1"), cell("b1")),
			row(cell("a2"), cell("b2")),
		),
	)
	l := selectableDoc(t, "", table)

	require.True(t, l.doc.SelectAll())

	assert.Equal(t, "a1\tb1\na2\tb2", l.doc.Selection().Text)
}

func TestASelectionAfterAControlTakesTheLettersUnderThePointer(t *testing.T) {
	before, text := html.P(ui.Text("漢字仮\u2069")), html.P(ui.Text("\u2069漢字仮"))
	l := selectableDoc(t, "", before, text)
	require.NotEmpty(t, l.doc.TextRects(textOf(before), 0, 1), "the line of the same length is measured first")

	box := l.doc.BorderBox(text)
	sign := l.doc.TextRects(textOf(text), 3, 4)[0].W
	l.dragged(geom.V2(box.X+0.5, box.Y+10), geom.V2(box.X+2*sign, box.Y+10))

	assert.Equal(t, "\u2069漢字", l.doc.Selection().Text)
}

func TestASelectionAfterAFormFeedCoversTheLettersAsked(t *testing.T) {
	fed := html.P(ui.Text("ab\fcd"))
	plain := html.P(ui.Text("cd"))
	l := selectableDoc(t, "", fed, plain)
	width := func(n *ui.Node, from, to int) float32 {
		l.doc.Select(ui.Position{Node: textOf(n), Offset: from}, ui.Position{Node: textOf(n), Offset: to})
		rects := l.doc.SelectionRects()
		require.Len(t, rects, 1)

		return rects[0].W
	}

	assert.InDelta(t, width(plain, 0, 1), width(fed, 3, 4), 0.05)
}
