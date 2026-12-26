package usual_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestADocumentHasTheUsualLookAndItsOptions(t *testing.T) {
	d := usual.Document(ui.Language("fr-BE"))
	box := html.Div()
	d.Body().Append(box)
	d.Layout(geom.V2(200, 100))

	require.Empty(t, d.Warnings())
	assert.NotEmpty(t, d.DefaultSheets(), "the look is given by sets")
	bounds, laid := d.BoxOf(box)
	require.True(t, laid)
	assert.Positive(t, bounds.W, "a div is a block")
}

func TestASetOfTheTestsOwnWinsOverTheUsualLook(t *testing.T) {
	mine := style.Sheet("mine",
		style.Rule(selector.Tag("p"),
			style.Margin(style.Px(7)),
		),
	)
	d := usual.Document(ui.Defaults(mine))
	line := html.P(ui.Text("a line"))
	d.Body().Append(line)
	d.Layout(geom.V2(200, 100))

	bounds, laid := d.BoxOf(line)
	require.True(t, laid)
	assert.InDelta(t, 15, bounds.X, 0, "the margin of the body, 8, then that of the set")
}
