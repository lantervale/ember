package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// A legend's display is blockified, its ::before and ::after are not: an
// inline-block ::before stands on the legend's line before its text, as
// Chrome lays out a fieldset's legend.
func TestALegendsGeneratedInlineBlockStaysOnItsLine(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 0; font-size: 10px; line-height: 20px; }
legend::before { content: "+"; display: inline-block; width: 12px; height: 12px; }
`))
	legend := html.Legend(html.Span(ui.Text("legend")))
	d.Body().Append(html.Fieldset(legend))

	d.Layout(geom.V2(400, 300))

	before, _, ok := ui.Generated(d, legend, false)
	require.True(t, ok)
	text := d.BorderBox(legend.Children()[0])
	assert.InDelta(t, before.Y, text.Y+text.H-before.H, 4, "on the text's line")
	assert.InDelta(t, before.X+before.W, text.X, 0.01, "before the text")
	assert.Equal(t, float32(20), d.BorderBox(legend).H, "one line high")
}
