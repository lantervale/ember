package align_test

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/align"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func laid(nodes ...*ui.Node) *ui.Document {
	d := usual.Document()
	d.Body().Append(nodes...)
	d.Layout(geom.V2(600, 400))
	return d
}

func rules(fs []align.Fault) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule+" "+f.Path)
	}
	return out
}

func TestAnAlignedRowPasses(t *testing.T) {
	row := html.Div(css.Style("display: flex; align-items: center; gap: 8px"),
		html.Button(css.Style("height: 26px; padding: 0 10px"), ui.Text("Save")),
		html.Button(css.Style("height: 26px; padding: 0 10px"), ui.Text("Cancel")),
	)
	assert.Empty(t, align.Check(laid(row)))
}

func TestControlsOfARowShareTheirHeight(t *testing.T) {
	row := html.Div(css.Style("display: flex; align-items: center; gap: 8px"),
		html.Button(css.Style("height: 26px; padding: 0 10px"), ui.Text("Save")),
		html.Input(ui.Type("text"), ui.Placeholder("Name"), css.Style("height: 30px")),
		html.Button(ui.Class("own-height"), css.Style("height: 40px; padding: 0 10px"), ui.Text("Big")),
	)
	fs := align.Check(laid(row))
	assert.Equal(t, []string{"height name"}, rules(fs), "the input differs; own-height opts out")
	assert.Contains(t, fs[0].Detail, "30")
}

func TestAControlsLabelIsCentred(t *testing.T) {
	low := html.Button(css.Style("height: 26px; padding: 6px 10px 0"), ui.Text("Low"))
	aside := html.Button(css.Style("height: 26px; width: 120px; padding: 0 0 0 30px"), ui.Text("Aside"))
	left := html.Button(css.Style("height: 26px; width: 120px; padding: 0 10px; text-align: left"), ui.Text("Left"))
	menu := html.Button(css.Style("height: 26px; padding: 0 10px; position: relative"), ui.Text("Menu"),
		html.Div(css.Style("position: absolute; top: 100%; left: 0"), ui.Attr(align.OverflowOK, ""), ui.Text("an open list")))
	fs := align.Check(laid(low, aside, left, menu))
	assert.ElementsMatch(t, []string{"centre low", "centre aside"}, rules(fs),
		"a left-aligned label, or text hanging out of flow, is no fault")
	assert.True(t, strings.Contains(fs[0].Detail, "pt"))
}

func TestACardOfStackedBlocksHasNoLabelToCentre(t *testing.T) {
	part := func(text string) *ui.Node { return html.Div(ui.Text(text)) }
	column := html.Button(css.Style("display: flex; flex-direction: column; width: 120px; height: 120px"),
		part("Volley"), part("Lv.1"), part("A ring of arrows"))
	flow := html.Button(css.Style("display: block; width: 120px; height: 120px"), part("Longbow"), part("A heavy arrow"))
	pushed := html.Button(
		css.Style("display: flex; flex-direction: column; height: 50px; padding-top: 24px"),
		part("Pushed"),
	)
	row := html.Button(css.Style("display: flex; height: 50px; padding-top: 24px"),
		html.Span(ui.Text("★")), html.Span(ui.Text("Starred")))
	assert.ElementsMatch(t, []string{"centre pushed", "centre starred"},
		rules(align.Check(laid(column, flow, pushed, row))),
		"stacked blocks are a card; one label, or a row of parts, is still centred")
}

func TestBaselinesOfARowLineUp(t *testing.T) {
	row := html.Div(css.Style("display: flex; align-items: flex-start; gap: 8px"),
		html.Span(ui.ID("small"), css.Style("font-size: 12px"), ui.Text("small")),
		html.Span(ui.ID("big"), css.Style("font-size: 24px"), ui.Text("big")),
	)
	assert.Equal(t, []string{"baseline small"}, rules(align.Check(laid(row))), "reported at the row's first child")
}

func TestAWideButtonsLabelIsMeasuredNotItsLineBox(t *testing.T) {
	wide := html.Button(css.Style("height: 26px; width: 160px; padding: 0 0 0 40px; display: block"), ui.Text("Wide"))
	assert.Equal(t, []string{"centre wide"}, rules(align.Check(laid(wide))),
		"the block wrapping the label spans the box; the label doesn't")
}

func TestALabelCutByItsBoxIsMeasuredAsItShows(t *testing.T) {
	cut := html.Button(css.Style("height: 26px; width: 120px; padding: 0 10px"),
		html.Span(css.Style("display: block; overflow: hidden; white-space: nowrap; text-overflow: ellipsis"),
			ui.Text("a name far too long to show whole")))
	assert.Empty(t, align.Check(laid(cut)), "the text past the clip doesn't count")
}

func TestControlsInANestedRowCountForTheRowAround(t *testing.T) {
	bar := html.Div(css.Style("display: flex; align-items: center; gap: 8px"),
		html.Div(css.Style("display: flex; gap: 2px"),
			html.Button(css.Style("height: 24px; padding: 0 8px"), ui.Text("Back")),
			html.Button(css.Style("height: 24px; padding: 0 8px"), ui.Text("Forward")),
		),
		html.Button(css.Style("height: 30px; padding: 0 10px"), ui.Text("Folder")),
		html.Input(ui.Type("search"), ui.Placeholder("Search"), css.Style("height: 24px")),
	)
	assert.Equal(t, []string{"height folder"}, rules(align.Check(laid(bar))),
		"back and forward sit in a row of their own, inside the bar")
}

func TestAStartAlignedButtonIsCheckedAcrossButALeftOneIsNot(t *testing.T) {
	start := html.Button(css.Style("height: 26px; width: 120px; padding: 0 10px; text-align: start"), ui.Text("Start"))
	lights := html.Div(css.Style("display: flex; align-items: center; gap: 8px"),
		html.Span(ui.Class("own-height"), css.Style("display: flex; gap: 4px"),
			html.Button(css.Style("width: 12px; height: 12px; padding: 0")),
			html.Button(css.Style("width: 12px; height: 12px; padding: 0"))),
		html.Button(css.Style("height: 26px; padding: 0 10px"), ui.Text("One")),
		html.Button(css.Style("height: 26px; padding: 0 10px"), ui.Text("Two")),
	)
	assert.Equal(t, []string{"centre start"}, rules(align.Check(laid(start, lights))),
		"start is the default; an own-height group keeps its lights out of the row")
}

func TestALabelAndItsFieldOnAGridRowShareABaseline(t *testing.T) {
	form := func(align string) *ui.Node {
		return html.Div(css.Style("display: grid; grid-template-columns: max-content 200px; gap: 8px; align-items: "+align),
			html.Span(css.Style("font-size: 12px"), ui.Text("Name")),
			html.Input(ui.Type("text"), ui.ID("name"), ui.Value("Ayla"), css.Style("height: 30px")),
			html.Span(css.Style("font-size: 12px"), ui.Text("Seed")),
			html.Input(ui.Type("text"), ui.ID("seed"), ui.Value("7"), css.Style("height: 30px")),
		)
	}
	assert.Empty(t, align.Check(laid(form("baseline"))))
	fs := align.Check(laid(form("start")))
	assert.Len(t, fs, 2, "one fault per row")
	assert.Equal(t, "baseline", fs[0].Rule)
	assert.Greater(t, fs[0].Got-fs[0].Want, float32(1))
}

func TestWhatTheWindowCutsIsOutside(t *testing.T) {
	cut := html.Button(ui.ID("cut"), css.Style("position: absolute; left: -20px; top: 10px"), ui.Text("Cut"))
	below := html.Button(ui.ID("below"), css.Style("position: absolute; left: 10px; top: 390px"), ui.Text("Below"))
	scrolled := html.Div(css.Style("position: absolute; top: 300px; height: 60px; overflow: auto"),
		html.Button(ui.ID("scrolled"), css.Style("margin-top: 120px"), ui.Text("Down there")))
	fs := align.Check(laid(cut, below, scrolled))
	assert.ElementsMatch(t, []string{"outside cut", "outside below"}, rules(fs),
		"a scroller's content isn't cut by the window")
	assert.InDelta(t, 20, fs[0].Got, 0.01)
}

func TestACellSpanningRowsJoinsOnlyTheFirstAndIconsHaveNoBaseline(t *testing.T) {
	card := html.Div(css.Style("display: grid; grid-template-columns: 48px 1fr; align-items: center"),
		html.Div(css.Style("grid-row: span 2; height: 48px")),
		html.Strong(css.Style("font-size: 18px"), ui.Text("Ember Survivors")),
		html.Span(css.Style("font-size: 13px"), ui.Text("Area 2")),
	)
	row := html.Div(css.Style("display: flex; align-items: center"),
		html.Span(ui.Class("kit-icon"), css.Style("font-size: 30px"), ui.Text("◆")), html.Span(ui.Text("Save")))
	assert.Empty(t, align.Check(laid(card, row)))
}

func TestALabelBesideABlockOfLinesMeetsItsFirstLine(t *testing.T) {
	page := func(align string) *ui.Node {
		return html.Div(css.Style("display: grid; grid-template-columns: max-content 200px; align-items: "+align),
			html.Span(ui.Text("2 columns")),
			html.Div(css.Style("padding: 6px; border: 1px dashed gray"), html.P(ui.Text("name")), html.P(ui.Text("solid"))),
		)
	}
	assert.Empty(t, align.Check(laid(page("baseline"))))
	assert.Equal(t, []string{"baseline span"}, rules(align.Check(laid(page("start")))))
}

func TestTheSeparatorsOfARowStandInTheSameSpace(t *testing.T) {
	bar := func(second string) *ui.Node {
		return html.Div(css.Style("display: flex; align-items: center"),
			html.Span(css.Style("padding: 0 6px"), ui.Text("Copy")),
			html.Hr(css.Style("width: 1px; height: 12px; margin: 0 4px; border: 0")),
			html.Span(css.Style("padding: 0 6px"), ui.Text("Paste")),
			html.Hr(ui.ID("second"), css.Style("width: 1px; height: 12px; border: 0; margin: "+second)),
			html.Span(css.Style("padding: 0 6px"), ui.Text("Undo")),
		)
	}
	assert.Empty(t, align.Check(laid(bar("0 4px"))))
	fs := align.Check(laid(bar("0")))
	assert.Equal(t, []string{"separator second"}, rules(fs))
	assert.InDelta(t, 10, fs[0].Want, 0.01)
	assert.InDelta(t, 6, fs[0].Got, 0.01)
}

func TestABarThatResizesPanelsIsNoLineBetweenThem(t *testing.T) {
	separator := func(id string, args ...ui.Arg) *ui.Node {
		n := html.Div(
			ui.ID(id),
			ui.Attr("role", "separator"),
		)
		for _, arg := range args {
			arg.Apply(n)
		}

		return n
	}
	row := func(second *ui.Node) *ui.Node {
		return html.Div(css.Style("display: flex; align-items: center"),
			html.Span(ui.Text("Folders")),
			separator("first", css.Style("width: 1px; height: 12px; margin: 0 4px")),
			html.Span(ui.Text("Pictures")),
			second,
			html.Span(ui.Text("Details")),
		)
	}
	wide := css.Style("width: 1px; height: 12px; margin: 0 12px")

	line := align.Check(laid(row(separator("second", wide))))
	grip := align.Check(laid(row(separator("second", wide, ui.TabIndex(0)))))

	assert.Equal(t, []string{"separator second"}, rules(line))
	assert.Empty(t, grip)
}

func TestInkPastItsBoxIsAnOverflow(t *testing.T) {
	bar := html.Div(ui.ID("bar"), css.Style("display: flex; width: 60px; white-space: nowrap"),
		html.Span(ui.Text("Cut")), html.Span(ui.Text("Copy")), html.Span(ui.Text("Paste")))
	clipped := html.Div(css.Style("width: 60px; white-space: nowrap; overflow: hidden"),
		ui.Text("a long line that is clipped"))
	cut := html.Div(css.Style("width: 60px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis"),
		ui.Text("a long line cut short"))
	tip := html.Div(css.Style("position: relative; width: 60px"), ui.Text("Save"),
		html.Div(css.Style("position: absolute; left: 100%; top: 0; white-space: nowrap"),
			ui.Attr(align.OverflowOK, ""), ui.Text("a tip hanging out")))
	fs := align.Check(laid(bar, clipped, cut, tip))
	assert.Equal(t, []string{"overflow bar"}, rules(fs))
	assert.Greater(t, fs[0].Got, float32(1))
}

func TestInkOverflowingInsideAScrollerIsTheScrollers(t *testing.T) {
	scroller := html.Div(css.Style("width: 80px; overflow: auto"),
		html.Div(css.Style("width: 60px; white-space: nowrap"), ui.Text("a line wider than its column")))
	assert.Empty(t, align.Check(laid(scroller)))
}

func TestAHiddenRowBesideAShownOneHasNothingToLineUp(t *testing.T) {
	row := func(id string, style string) *ui.Node {
		return html.Div(ui.ID(id), css.Style("display: flex; gap: 8px; "+style),
			html.Button(css.Style("height: 26px; padding: 0 10px"), ui.Text("New game")),
			html.Button(css.Style("height: 26px; padding: 0 10px"), ui.Text("Quit")))
	}
	shown, hidden := row("shown", ""), row("hidden", "display: none")
	holder := html.Div(row("inner", ""))
	d := laid(shown, hidden, holder)
	holder.AddClass("gone")
	css.SetStyle(holder, "display: none")
	d.Layout(geom.V2(600, 400))
	assert.Empty(t, align.Check(d), "hidden from the start, and hidden after showing")
}

// card is a 200×60 card holding a row of three 30-point slots under a
// 40-point title, so the row runs 10 points past its fixed height.
func card(cardStyle string, rowArgs ...ui.Arg) *ui.Node {
	row := html.Div(append([]ui.Arg{ui.ID("slots"), css.Style("display: flex; gap: 4px")}, rowArgs...)...)
	for range 3 {
		row.Append(html.Div(css.Style("width: 30px; height: 30px; background-color: #333")))
	}
	return html.Div(ui.ID("gear"), css.Style("width: 200px; "+cardStyle), html.Div(css.Style("height: 40px")), row)
}

func TestARowSpillingPastAFixedHeightCardIsAFault(t *testing.T) {
	fs := align.Check(laid(card("height: 60px")))
	require.Equal(t, []string{"spill gear/slots"}, rules(fs), "the row, once, not each slot in it")
	assert.InDelta(t, 10, fs[0].Got, 0.5)
	assert.Contains(t, fs[0].Detail, "bottom of gear")
}

func TestAMarkedSpillIsMeant(t *testing.T) {
	assert.Empty(t, rules(align.Check(laid(card("height: 60px", ui.Attr(align.OverflowOK, ""))))), "on the box")
	marked := card("height: 60px")
	marked.Children()[1].SetAttr(align.OverflowOK, "")
	assert.Empty(t, rules(align.Check(laid(marked))), "or on a box between")
}

func TestAScrollingCardHoldsWhatRunsPastIt(t *testing.T) {
	assert.Empty(t, rules(align.Check(laid(card("height: 60px; overflow: auto")))))
}

func TestACardOfAutoHeightGrowsToFit(t *testing.T) {
	assert.Empty(t, rules(align.Check(laid(card("")))))
}

func TestACellSpanningRowsRunsPastItsRowAndIsNoOverflow(t *testing.T) {
	table := html.Table(
		html.Thead(html.Tr(html.Th(ui.Text("Player"), ui.Attr("rowspan", "2")), html.Th(ui.Text("Run"))),
			html.Tr(html.Th(ui.Text("Score")))),
		html.Tbody(html.Tr(html.Td(ui.Text("Ayla")), html.Td(ui.Text("4210")))))
	assert.Empty(t, align.Check(laid(table)), "its text stands in the middle of both rows: the table holds it")
}
