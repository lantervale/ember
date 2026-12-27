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

const trimSheet = `
.outer {
  display: flow-root;
  width: 200px;
}
.trim {
  margin-trim: block;
}
.item {
  height: 10px;
  margin: 20px 0 30px;
}
.empty {
  margin: 50px 0 100px;
}`

func trimmed(content ...ui.Arg) (*ui.Document, *ui.Node) {
	outer := html.Div(append(content, ui.Class("outer"))...)
	d := usual.Document(css.CSS(trimSheet))
	d.Body().Append(outer)
	d.Layout(geom.V2(400, 600))

	return d, outer
}

// topIn is how far below the top of outer n's border box starts.
func topIn(d *ui.Document, outer, n *ui.Node) float32 {
	from, _ := d.BoxOf(outer)
	at, _ := d.BoxOf(n)

	return at.Y - from.Y
}

func TestMarginTrimTakesTheMarginsThatMeetTheEdges(t *testing.T) {
	t.Parallel()

	for value, want := range map[string]struct{ first, height float32 }{
		"none":        {first: 20, height: 100},
		"block-start": {first: 0, height: 80},
		"block-end":   {first: 20, height: 70},
		"block":       {first: 0, height: 50},
	} {
		first := html.Div(ui.Class("item"))
		last := html.Div(ui.Class("item"))
		d, outer := trimmed(css.Style("margin-trim: "+value), first, last)

		box, _ := d.BoxOf(outer)
		assert.InDelta(t, want.first, topIn(d, outer, first), 0.01, value)
		assert.InDelta(t, want.height, box.H, 0.01, value)
	}
}

func TestMarginTrimHoldsPastThePaddingAndAFlowRoot(t *testing.T) {
	t.Parallel()

	item := html.Div(ui.Class("item"))
	d, outer := trimmed(ui.Class("trim"), css.Style("padding: 5px 0"), item)

	box, _ := d.BoxOf(outer)
	assert.InDelta(t, 0, topIn(d, outer, item), 0.01, "from the content's top")
	assert.InDelta(t, 10, box.H, 0.01)
}

// The blocks and the empty ones after them are of WPT's
// block-container-block-end-self-collapsing-children-nested-at-bottom.
func TestMarginTrimBringsTheEmptyBlocksAtItsEndToTheLastOne(t *testing.T) {
	t.Parallel()

	inside := html.Div(ui.Class("empty"))
	deeper := html.Div(ui.Class("empty"), html.Div(ui.Class("empty")))
	after := html.Div(ui.Class("empty"))
	d, outer := trimmed(
		ui.Class("trim"),
		html.Div(
			html.Div(ui.Class("item")),
			inside,
			deeper,
		),
		after,
	)

	box, _ := d.BoxOf(outer)
	assert.InDelta(t, 10, box.H, 0.01)
	for name, n := range map[string]*ui.Node{"inside": inside, "deeper": deeper, "after": after} {
		assert.InDelta(t, 10, topIn(d, outer, n), 0.01, name)
	}
}

func TestMarginTrimStopsAtABlockWhoseEndMeetsNoMargin(t *testing.T) {
	t.Parallel()

	for style, want := range map[string]float32{
		"":                        10,
		"padding-bottom:1px":      41,
		"border-bottom:1px solid": 41,
		"height: 60px":            60,
		"display: flow-root":      40,
	} {
		d, outer := trimmed(
			ui.Class("trim"),
			html.Div(css.Style(style), html.Div(css.Style("margin-top: 0"), ui.Class("item"))),
		)

		box, _ := d.BoxOf(outer)
		assert.InDelta(t, want, box.H, 0.01, style)
	}
}

func TestAChangeOfMarginTrimLaysTheBlocksInsideAgain(t *testing.T) {
	t.Parallel()

	empty := html.Div(ui.Class("empty"))
	d, outer := trimmed(html.Div(html.Div(ui.Class("item")), empty))
	assert.InDelta(t, 80, topIn(d, outer, empty), 0.01, "below the item's margins and its own")

	for range 2 {
		outer.AddClass("trim")
		d.Layout(geom.V2(400, 600))
		assert.InDelta(t, 10, topIn(d, outer, empty), 0.01, "trimmed")

		outer.RemoveClass("trim")
		d.Layout(geom.V2(400, 600))
		assert.InDelta(t, 80, topIn(d, outer, empty), 0.01, "no more")
	}
}

func TestAMultiColumnBoxTrimsItsFirstAndLastPartAlone(t *testing.T) {
	t.Parallel()

	spanner := func() *ui.Node {
		return html.Div(css.Style("column-span: all"), ui.Class("item"))
	}
	first, last := spanner(), spanner()
	d, outer := trimmed(
		ui.Class("trim"),
		css.Style("columns: 2"),
		first,
		html.Div(css.Style("height: 40px")),
		last,
	)

	box, _ := d.BoxOf(outer)
	assert.InDelta(t, 0, topIn(d, outer, first), 0.01)
	assert.InDelta(t, 80, topIn(d, outer, last), 0.01, "10, its margin 30, columns of 20, a margin of 20")
	assert.InDelta(t, 90, box.H, 0.01)
}

func TestATrimmedMarginReadsAsZero(t *testing.T) {
	t.Parallel()

	first := html.Div(ui.Class("item"))
	last := html.Div(ui.Class("item"))
	d, _ := trimmed(ui.Class("trim"), first, last)

	marginsOf := func(n *ui.Node) [2]string {
		top, _ := css.ComputedValue(d, n, "margin-top")
		bottom, _ := css.ComputedValue(d, n, "margin-bottom")

		return [2]string{top, bottom}
	}
	assert.Equal(t, [2]string{"0px", "30px"}, marginsOf(first))
	assert.Equal(t, [2]string{"20px", "0px"}, marginsOf(last))
}
