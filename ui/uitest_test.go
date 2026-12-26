package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uitest"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/assets"
	"github.com/lantervale/ember/ui/internal/fonts"
)

func TestTheMediumHookGivesTheDocumentsMedium(t *testing.T) {
	d := usual.Document()
	d.Layout(geom.V2(640, 480))

	assert.Equal(t, assets.Medium(d), uitest.Medium(d))
}

func TestThePinHookHoldsAnElementInAState(t *testing.T) {
	d := usual.Document(css.CSS(`
div { width: 20px; height: 10px }
div:hover { width: 50px }
`))
	n := html.Div()
	d.Body().Append(n)

	uitest.Pin(d, n, dom.Hover)
	d.Layout(geom.V2(640, 480))

	box, ok := d.BoxOf(n)
	require.True(t, ok)
	assert.InDelta(t, 50, box.W, 0.01, "hovered by the pin")
}

func TestTheScaleHookSetsThePixelsAPoint(t *testing.T) {
	d := usual.Document()

	uitest.Scale(d, 2)

	assert.InDelta(t, 2, fonts.Of(d).Scale(), 0)
}

func TestThePartsHookGivesTheColumnsCutOfABlock(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 0 }
div { column-count: 2; column-gap: 0; width: 300px }
p { margin: 0; line-height: 20px }
`))
	p := html.P(
		ui.Text("one"), html.Br(),
		ui.Text("two"), html.Br(),
		ui.Text("three"), html.Br(),
		ui.Text("four"),
	)
	column := html.Div(p)
	d.Body().Append(column)
	d.Layout(geom.V2(640, 480))

	parts := uitest.Parts(d, p)

	require.Len(t, parts, 2, "the paragraph is cut between the columns")
	assert.InDelta(t, 150, parts[0].W, 0.01)
	assert.InDelta(t, 150, parts[1].X, 0.01, "the second part in the second column")
	assert.Nil(t, uitest.Parts(d, column), "the column box is whole")
}
