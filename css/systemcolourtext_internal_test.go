package css

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/values"
)

func TestASystemColourIsDeclaredUnderItsOwnName(t *testing.T) {
	t.Parallel()

	names := strings.Fields(`
		canvas canvastext field fieldtext buttonface buttontext buttonborder linktext visitedtext
		activetext graytext highlight highlighttext mark marktext selecteditem selecteditemtext
		accentcolor accentcolortext activeborder activecaption appworkspace background
		buttonhighlight buttonshadow captiontext inactiveborder inactivecaption inactivecaptiontext
		infobackground infotext menu menutext scrollbar threeddarkshadow threedface threedhighlight
		threedlightshadow threedshadow window windowframe windowtext
	`)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			inGo, known := values.SystemColour(name)
			require.True(t, known)

			read, err := exprOf(componentsOf(name)[0], false)

			require.NoError(t, err)
			assert.Equal(t, name, colourExprText(inGo))
			assert.Equal(t, inGo, read)
		})
	}
}
