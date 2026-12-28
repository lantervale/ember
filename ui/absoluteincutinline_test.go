package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const cutHolder = heldAbsolutes + `
div {
  box-sizing: content-box;
}
.above {
  height: 50px;
}
.moved {
  position: relative;
  left: 7px;
  top: 3px;
}
.end {
  position: absolute;
  bottom: 0;
  right: 0;
  width: 10px;
  height: 10px;
}
.still {
  position: absolute;
  width: 10px;
  height: 10px;
}`

// placedInCut is where placed goes in a page of a block 50 tall, then a line opening on a
// box 40 wide and the inline element holder, which kids cut.
func placedInCut(placed *ui.Node, holder ui.Arg, kids ...ui.Arg) geom.Rect {
	d := usual.Document(css.CSS(cutHolder))
	d.Body().Append(
		html.Div(ui.Class("above")),
		html.Div(
			html.Span(ui.Class("before")),
			html.Span(append([]ui.Arg{holder, ui.Text("x")}, kids...)...),
		),
	)
	d.Layout(geom.V2(400, 300))
	at, _ := d.BoxOf(placed)

	return at
}

func TestAnAbsoluteBoxInABlockGoesToThePositionedInlineTheBlockCuts(t *testing.T) {
	t.Parallel()
	inBlock := func(placed *ui.Node) ui.Arg { return html.Div(ui.Text("y"), placed) }

	for name, c := range map[string]struct {
		class, holder string
		want          geom.Vec2
	}{
		"at the start of its first line": {"placed", "holder", geom.V2(40, 50)},
		"moved with it":                  {"placed", "moved", geom.V2(47, 53)},
		"past one that is not":           {"placed", "plain", geom.V2(0, 0)},
	} {
		placed := html.Div(ui.Class(c.class))
		at := placedInCut(placed, ui.Class(c.holder), inBlock(placed), ui.Text("z"))

		assert.InDelta(t, c.want.X, at.X, 0.01, name)
		assert.InDelta(t, c.want.Y, at.Y, 4, name)
	}
}

func TestAnAbsoluteBoxInAPartOfACutInlineGoesToTheWholeInline(t *testing.T) {
	t.Parallel()
	placed := html.Div(ui.Class("placed"))

	at := placedInCut(placed, ui.Class("holder"), html.Div(ui.Text("y")), ui.Text("z"), placed)

	assert.InDelta(t, 40, at.X, 0.01, "the start of the first part, not of the last")
	assert.InDelta(t, 50, at.Y, 4)
}

// cutRow is a row 300 wide holding an inline element that a block cuts, with a box at the
// element's start corner and one at its end corner, and where Chrome 158 has them.
type cutRow struct {
	name       string
	block      string
	holder     string
	first      bool
	after      string
	start, end geom.Vec2
}

const margined = "width: 100px; margin: 7px 11px 13px 17px"

// cornersIn is where row has its two boxes, from the row's corner.
func cornersIn(row cutRow, dir string) (geom.Vec2, geom.Vec2) {
	start := html.Div(ui.Class("placed"))
	end := html.Div(ui.Class("end"))
	kids := []ui.Arg{ui.Class("holder"), css.Style(row.holder)}
	if !row.first {
		kids = append(kids, ui.Text("x"))
	}
	kids = append(kids, html.Div(css.Style(row.block), ui.Text("y"), start, end))
	if row.after != "" {
		kids = append(kids, ui.Text(row.after))
	}

	line := []ui.Arg{ui.Attr("dir", dir), css.Style("width: 300px; border: 1px solid transparent")}
	if !row.first {
		line = append(line, html.Span(ui.Class("before")))
	}
	line = append(line, html.Span(kids...))

	d := usual.Document(css.CSS(cutHolder))
	d.Body().Append(html.Div(line...))
	d.Layout(geom.V2(400, 300))
	from, _ := d.BoxOf(start)
	to, _ := d.BoxOf(end)

	return geom.V2(from.X-1, from.Y-1), geom.V2(to.X-1, to.Y-1)
}

func TestABlockIsALineOfItsOwnInTheInlineItCuts(t *testing.T) {
	t.Parallel()
	const textTop = 4

	for dir, rows := range map[string][]cutRow{
		"ltr": {
			{name: "of a width", block: "width: 100px", start: geom.V2(40, textTop), end: geom.V2(290, 30)},
			{name: "with side margins", block: "margin: 0 11px 0 17px", start: geom.V2(40, textTop), end: geom.V2(290, 30)},
			{name: "with a width and margins", block: margined, start: geom.V2(40, textTop), end: geom.V2(290, 37)},
			{name: "centred", block: "width: 100px; margin: 0 auto", start: geom.V2(40, textTop), end: geom.V2(290, 30)},
			{name: "with a bottom margin", block: "margin-bottom: 13px", start: geom.V2(40, textTop), end: geom.V2(290, 30)},
			{name: "with a top margin", block: "margin-top: 7px", start: geom.V2(40, textTop), end: geom.V2(290, 37)},
			{name: "wider than the row", block: "width: 350px", start: geom.V2(40, textTop), end: geom.V2(290, 30)},
			{
				name:  "with a padding and a border",
				block: "width: 100px; padding: 3px; border: 2px solid",
				start: geom.V2(40, textTop), end: geom.V2(290, 40),
			},
			{name: "alone", block: margined, first: true, end: geom.V2(290, 17)},
			{name: "before text", block: margined, first: true, after: "zz", end: geom.V2(0, 45)},
			{
				name: "in an inline that is moved", block: margined, holder: "left: 7px; top: 3px",
				start: geom.V2(47, textTop+3), end: geom.V2(297, 40),
			},
		},
		"rtl": {
			{name: "of a width", block: "width: 100px", start: geom.V2(0, textTop), end: geom.V2(250, 30)},
			{name: "with side margins", block: "margin: 0 11px 0 17px", start: geom.V2(0, textTop), end: geom.V2(250, 30)},
			{name: "with a width and margins", block: margined, start: geom.V2(0, textTop), end: geom.V2(250, 37)},
			{name: "centred", block: "width: 100px; margin: 0 auto", start: geom.V2(0, textTop), end: geom.V2(250, 30)},
			{name: "wider than the row", block: "width: 350px", start: geom.V2(0, textTop), end: geom.V2(250, 30)},
			{name: "alone", block: margined, first: true, end: geom.V2(290, 17)},
			{name: "before text", block: margined, first: true, after: "zz", start: geom.V2(290, 0), end: geom.V2(290, 45)},
		},
	} {
		for _, row := range rows {
			start, end := cornersIn(row, dir)

			name := dir + ", " + row.name
			assert.InDelta(t, row.start.X, start.X, 1.5, name)
			assert.InDelta(t, row.start.Y, start.Y, 1.5, name)
			assert.InDelta(t, row.end.X, end.X, 1.5, name)
			assert.InDelta(t, row.end.Y, end.Y, 1.5, name)
		}
	}
}

func TestACutInlineThatEndsBeforeTextEndsOnTheTextsLine(t *testing.T) {
	t.Parallel()
	end := html.Div(ui.Class("end"))
	d := usual.Document(css.CSS(cutHolder))
	d.Body().Append(html.Div(
		html.Span(ui.Class("holder"), ui.Text("x"), html.Div(ui.Text("y"), end)),
		ui.Text("after"),
	))
	d.Layout(geom.V2(400, 300))

	at, _ := d.BoxOf(end)

	assert.InDelta(t, -10, at.X, 0.01, "it ends where the text after it starts, at the left edge")
	assert.InDelta(t, 45, at.Y, 1.5, "on that text's line")
}

func TestAnAbsoluteBoxWithoutInsetsMovesWithTheInlineItsBlockCuts(t *testing.T) {
	t.Parallel()
	still := html.Div(ui.Class("still"))
	moved := html.Div(ui.Class("still"))

	at := placedInCut(still, ui.Class("holder"), html.Div(still))
	shifted := placedInCut(moved, ui.Class("moved"), html.Div(moved))

	assert.InDelta(t, at.X+7, shifted.X, 0.01)
	assert.InDelta(t, at.Y+3, shifted.Y, 0.01)
}
