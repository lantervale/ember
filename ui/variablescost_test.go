package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

// shownPage is a page of twenty boxes given arg, in a World that draws it.
func shownPage(arg func() ui.Arg, opts ...ui.DocumentOption) (*world.World, *ui.Document, *ui.Node) {
	list := html.Div()
	for range 20 {
		list.Append(html.Div(arg()))
	}
	doc := usual.Document(opts...)
	doc.Body().Append(list)

	win := platform.NewWindow(platform.Size(640, 400))
	win.Add(doc)

	return ember.New().AddEntities(win), doc, list
}

func TestAVariableOnlyElementsNameStylesAFirstPageOnce(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	own := func() ui.Arg { return ui.Styled(style.Width(style.Var(gap))) }

	known, knownDoc, _ := shownPage(own, sheetOf(style.Rule(outer(), style.Width(style.Var(gap)))))
	known.RunFrames(1)
	w, doc, _ := shownPage(own)
	w.RunFrames(1)

	assert.Positive(t, doc.Costs().Restyled)
	assert.Equal(t, knownDoc.Costs().Restyled, doc.Costs().Restyled, "as many as where a sheet names it")
}

func TestAVariableFirstSeenOnAShownPageRestylesItOnce(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	later := func() *ui.Node { return html.Div(ui.Styled(style.Set(gap, style.Px(30)))) }
	w, doc, list := shownPage(func() ui.Arg { return ui.Class("box") })
	w.RunFrames(1)
	const elements = 24 // html, body, the list and its boxes, the one added among them

	list.Append(later())
	w.RunFrames(1)

	assert.Equal(t, []string{cascade.WholeProperty}, doc.Costs().WholeRestyles)
	assert.Equal(t, elements, doc.Costs().Restyled, "each element once")

	list.Append(later())
	w.RunFrames(1)

	assert.Nil(t, doc.Costs().WholeRestyles, "the variable is known")
}

func TestTheVariablesOfAnElementFollowItToAnotherDocument(t *testing.T) {
	t.Parallel()
	gap := style.Custom("moved-gap", style.Px(12))
	box := html.Div(ui.Class("reader"), ui.Styled(style.Width(style.Var(gap))))
	held := html.Div(html.Div(box))
	from, to := usual.Document(), usual.Document()
	for _, doc := range []*ui.Document{from, to} {
		css.AddSheet(doc, ".reader { height: var(--moved-gap) }")
	}
	from.Body().Append(held)
	from.Layout(geom.V2(640, 400))
	to.Layout(geom.V2(640, 400))
	require.InDelta(t, 12, dom.BorderBoxOf(box).H, 0.01)

	held.Remove()
	to.Body().Append(held)
	to.Layout(geom.V2(640, 400))

	assert.InDelta(t, 12, dom.BorderBoxOf(box).W, 0.01)
	assert.InDelta(t, 12, dom.BorderBoxOf(box).H, 0.01, "read by a sheet of the document it came to")
}
