package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/agent"
	"github.com/lantervale/ember/internal/styletext"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// Without the language a set given to Defaults styles as it does with it, and what
// it gets wrong is dropped and told; the value alone has no words. Not parallel: it
// takes the language out and puts it back.
func TestWithoutTheLanguageDefaultsStyleAndWarn(t *testing.T) {
	plugged := styletext.Current()
	t.Cleanup(func() { styletext.Plug(plugged) })

	built := func() (float32, []error) {
		item := Div(Class("item"))
		set := style.Sheet("set", style.Rule(
			selector.Class("item"),
			style.Width(style.Px(20)),
			style.FlexGrow(-1),
		))
		d := NewDocument(Defaults(agent.Defaults(), set))
		d.Body().Append(item)
		d.Layout(geom.V2(400, 300))

		box, laid := d.BoxOf(item)
		require.True(t, laid)

		return box.W, d.Warnings()
	}

	width, warnings := built()
	assert.Equal(t, float32(20), width)
	require.Len(t, warnings, 1)
	assert.ErrorContains(t, warnings[0], "flex-grow does not take -1")

	styletext.Plug(nil)
	width, warnings = built()
	assert.Equal(t, float32(20), width)
	require.Len(t, warnings, 1)
	assert.ErrorContains(t, warnings[0], "flex-grow does not take the value it is given")
}
