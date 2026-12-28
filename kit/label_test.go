package kit_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
)

func TestALabelStaysOnOneLineUnlessItWraps(t *testing.T) {
	d := usual.Document(kit.Theme())
	long := "The quick brown fox jumps over the lazy dog"
	one := kit.Label(long)
	wrapped := kit.Label(long, ui.Class("kit-wrap"))
	cut := kit.Label(long, ui.Class("kit-truncate"))
	d.Body().Append(html.Div(css.Style("width: 120px"), one), html.Div(css.Style("width: 120px"), wrapped),
		html.Div(css.Style("width: 120px"), cut))
	d.Layout(geom.V2(400, 300))

	assert.Greater(t, d.BorderBox(one).W, float32(120), "one line, past its box")
	assert.Equal(t, float32(120), d.BorderBox(wrapped).W)
	assert.Greater(t, d.BorderBox(wrapped).H, 2*d.BorderBox(one).H, "several lines")
	assert.Equal(t, float32(120), d.BorderBox(cut).W)
	assert.Equal(t, d.BorderBox(one).H, d.BorderBox(cut).H, "one line, cut")
	assert.Equal(t, long, cut.Text(), "the text is whole; only its drawing is cut")
	assert.Empty(t, d.Warnings())
}
