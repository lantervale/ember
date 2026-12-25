package usual_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestADocumentHasTheUsualLookAndItsOptions(t *testing.T) {
	d := usual.Document(ui.Language("fr-BE"))
	box := ui.Div()
	d.Body().Append(box)
	d.Layout(geom.V2(200, 100))

	require.Empty(t, d.Warnings())
	assert.NotEmpty(t, d.DefaultSheets(), "the sets are the Document's own, not the fallback")
	bounds, laid := d.BoxOf(box)
	require.True(t, laid)
	assert.Positive(t, bounds.W, "a div is a block")
}
