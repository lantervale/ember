package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

func listItem(ls computed.ListStyle) func(*computed.Computed) {
	return func(st *computed.Computed) { st.Display, st.ListItem, st.ListStyle = computed.Block, true, ls }
}

func markerOfBox(b *box.Box) *box.Box {
	for _, c := range b.Children {
		if c.Kind == box.Marker {
			return c
		}
	}
	return nil
}

func TestAListItemsMarkerStandsOutsideItBesideItsFirstLine(t *testing.T) {
	list := func(st *computed.Computed) { st.Display = computed.Block; st.Padding.Left = computed.Px(40) }
	a := el(dom.Li, listItem(computed.ListDisc), text("HH HH"))
	b := el(dom.Li, listItem(computed.ListCounter), text("HH"))
	c := el(dom.Li, listItem(computed.ListCounter), el(dom.P, block, text("HH")))
	none := el(dom.Li, listItem(computed.ListNone), text("HH"))
	ol := el(dom.Ol, list, a, b, c, none)
	dom.Data(b).SetMarkerText("8. ")
	dom.Data(c).SetMarkerText("9. ")
	dom.Data(b).SetHasMarkerText(true)
	dom.Data(c).SetHasMarkerText(true)
	tr := lay(el(dom.Div, width(100), ol), 200)

	assert.Equal(t, geom.Rect{X: 40, W: 60, H: 10}, tr.Of[a].Rect(), "the marker takes no room in the item")
	disc := markerOfBox(tr.Of[a])
	require.NotNil(t, disc)
	assert.Less(t, disc.Pos.X+disc.Size.X, float32(0), "a bullet stands before the item's content")
	assert.Greater(t, disc.Pos.X, float32(-40), "within the list's padding")

	num := markerOfBox(tr.Of[b])
	require.NotNil(t, num)
	require.Len(t, num.Lines, 1)
	assert.Equal(t, "8. ", num.Lines[0].Text, "the number css counted for the item")
	assert.Equal(t, float32(0), num.Pos.X+num.Size.X, "a number ends where the content starts")
	assert.Equal(t, float32(-30), num.Pos.X, "three glyphs wide")

	inner := markerOfBox(tr.Of[c])
	require.NotNil(t, inner, "the first line may be a block's inside the item")
	assert.Equal(t, "9. ", inner.Lines[0].Text)
	assert.Nil(t, markerOfBox(tr.Of[none]), "list-style-type: none draws no marker")
}

func TestAnEmptyListItemTakesTheLineOfItsMarker(t *testing.T) {
	list := func(st *computed.Computed) { st.Display = computed.Block; st.Padding.Left = computed.Px(40) }
	a := el(dom.Li, listItem(computed.ListCounter))
	b := el(dom.Li, listItem(computed.ListDisc))
	none := el(dom.Li, listItem(computed.ListNone))
	dom.Data(a).SetMarkerText("1. ")
	dom.Data(a).SetHasMarkerText(true)
	tr := lay(el(dom.Div, width(100), el(dom.Ol, list, a, b, none)), 200)

	assert.Equal(t, geom.Rect{X: 40, W: 60, H: 10}, tr.Of[a].Rect(), "one line, as Chrome's")
	num := markerOfBox(tr.Of[a])
	require.NotNil(t, num)
	require.Len(t, num.Lines, 1)
	assert.Equal(t, "1. ", num.Lines[0].Text)
	assert.Equal(t, float32(0), num.Pos.X+num.Size.X, "the number ends where the content starts")
	assert.Equal(t, float32(0), num.Pos.Y)

	assert.Equal(t, geom.Rect{X: 40, Y: 10, W: 60, H: 10}, tr.Of[b].Rect())
	disc := markerOfBox(tr.Of[b])
	require.NotNil(t, disc)
	assert.Less(t, disc.Pos.X+disc.Size.X, float32(0), "a bullet stands before the item's content")
	assert.Len(t, tr.Of[b].Children, 1, "the marker alone: no run of text")

	assert.Equal(t, geom.Rect{X: 40, Y: 20, W: 60}, tr.Of[none].Rect(), "without a marker the item is empty")
}

func TestABrBreaksTheLine(t *testing.T) {
	br := el(dom.Br, nil)
	p := el(dom.P, block, text("HH"), br, text("HHH HH"))
	tr := lay(el(dom.Div, width(100), p), 200)
	assert.Equal(t, []fragmentAt{{"HH", 0, 0}, {"HHH HH", 0, 10}}, fragments(tr.Of[p]))
	assert.Equal(t, float32(20), tr.Of[p].Size.Y)
	assert.Equal(t, geom.Rect{X: 20, W: 0, H: 10}, tr.Of[br].Rect(),
		"the br is at the end of its line, no wider than nothing")

	two := el(dom.P, block, text("HH"), el(dom.Br, nil), el(dom.Br, nil), text("HH"))
	tr = lay(el(dom.Div, width(100), two), 200)
	assert.Equal(t, float32(30), tr.Of[two].Size.Y, "two in a row leave an empty line")
}

func TestAnEmptyInlineAfterAnEndingBrStandsALineLower(t *testing.T) {
	empty := el(dom.Span, nil)
	p := el(dom.P, block, text("HH"), el(dom.Br, nil), empty)
	tr := lay(el(dom.Div, width(100), p), 200)
	assert.Equal(t, geom.Rect{Y: 10}, tr.Of[empty].Rect(), "at the start of the line after the br, of no size")
	assert.Equal(t, float32(10), tr.Of[p].Size.Y, "a line holding nothing has no height")
}

func TestAFieldsetsLegendStandsOnItsTopBorder(t *testing.T) {
	legend := el(dom.Legend, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Width = computed.Length{Kind: computed.FitContent}
	}, text("HHH"))
	p := el(dom.P, func(st *computed.Computed) { st.Display = computed.Block; st.Margin.Top = computed.Px(6) }, text("HH"))
	set := el(dom.Fieldset, func(st *computed.Computed) {
		st.Display, st.FlowRoot = computed.Block, true
		st.Border = computed.Sides[float32]{Top: 2, Right: 2, Bottom: 2, Left: 2}
		st.Padding = computed.Sides[computed.Length]{Top: computed.Px(4), Right: computed.Px(8), Bottom: computed.Px(5),
			Left: computed.Px(8)}
	}, legend, p)
	tr := lay(el(dom.Div, width(100), set), 200)

	assert.Equal(t, geom.Rect{X: 10, Y: 0, W: 30, H: 10}, tr.Of[legend].Rect(),
		"from the fieldset's top, as wide as its text")
	assert.Equal(t, geom.Rect{X: 10, Y: 20, W: 80, H: 10}, tr.Of[p].Rect(),
		"below the legend, the padding and its own margin")
	assert.Equal(t, float32(37), tr.Of[set].Size.Y)
	assert.Equal(t, float32(4), tr.Of[set].Wrap.Top, "the border is drawn through the legend's middle")

	bare := el(dom.Fieldset, func(st *computed.Computed) {
		st.Display, st.FlowRoot = computed.Block, true
		st.Border = computed.Sides[float32]{Top: 2, Right: 2, Bottom: 2, Left: 2}
	}, el(dom.P, block, text("HH")))
	tr = lay(el(dom.Div, width(100), bare), 200)
	assert.Equal(t, float32(14), tr.Of[bare].Size.Y, "without a legend, a plain bordered block")
	assert.Equal(t, float32(0), tr.Of[bare].Wrap.Top)
}

func TestSubAndSuperShiftTheirTextFromTheBaseline(t *testing.T) {
	baselines := func(b *box.Box) map[string]float32 {
		out := map[string]float32{}
		var walk func(b *box.Box, y float32)
		walk = func(b *box.Box, y float32) {
			for _, f := range b.Lines {
				out[f.Text] = y + f.Baseline
			}
			for _, c := range b.Children {
				walk(c, y+c.Pos.Y)
			}
		}
		walk(b, 0)
		return out
	}
	plain := el(dom.P, block, text("HH"))
	tr := lay(el(dom.Div, width(200), plain), 200)
	base := baselines(tr.Of[plain])["HH"]

	sub := el(dom.Sub, func(st *computed.Computed) { st.VerticalAlign = computed.AlignSub }, text("HHH"))
	sup := el(dom.Sup, func(st *computed.Computed) { st.VerticalAlign = computed.AlignSuper }, text("HHHH"))
	p := el(dom.P, block, text("HH"), sub, sup)
	tr = lay(el(dom.Div, width(200), p), 200)
	got := baselines(tr.Of[p])
	// a fifth of the parent's 10px font and one more below, a third and one more above, cut
	// to the layout unit
	assert.InDelta(t, 3, got["HHH"]-got["HH"], 0.001)
	assert.InDelta(t, -277.0/64, got["HHHH"]-got["HH"], 0.001)
	assert.InDelta(t, 277.0/64, got["HH"]-base, 0.001, "the line grows above for the sup")
	assert.InDelta(t, 10+3+277.0/64, tr.Of[p].Size.Y, 0.001, "and below for the sub")
	assert.InDelta(t, tr.Of[sup].Pos.Y+3+277.0/64, tr.Of[sub].Pos.Y, 0.001, "their boxes move with their text")
}
