//go:build chrome

package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
	"github.com/lantervale/ember/ui/style"
)

// Chrome is given the halo with var() where its colour stands, and settles it by itself.
func TestAGlowInAVariablesColourIsChromes(t *testing.T) {
	for name, c := range map[string]struct {
		screen  []style.Setting
		ember   string
		chromes string
	}{
		"the theme's accent": {
			ember:   "#ffce76 0px 0px 12px 4px",
			chromes: "rgb(255, 206, 118) 0px 0px 12px 4px",
		},
		"set above": {
			screen:  []style.Setting{style.Set(kit.AccentColor, style.Hex("#8cc7f2"))},
			ember:   "#8cc7f2 0px 0px 12px 4px",
			chromes: "rgb(140, 199, 242) 0px 0px 12px 4px",
		},
		"the colour of the text": {
			screen: []style.Setting{
				style.Color(style.RGB(1, 2, 3)),
				style.Set(kit.AccentColor, style.CurrentColor),
			},
			ember:   "#010203 0px 0px 12px 4px",
			chromes: "rgb(1, 2, 3) 0px 0px 12px 4px",
		},
	} {
		t.Run(name, func(t *testing.T) {
			lit := html.Div(kit.Glow(style.Var(kit.AccentColor), 18))
			shown := show(t, html.Div(ui.Styled(c.screen...), lit))

			styles, err := uichrome.Styles(shown.doc, geom.V2(640, 400), []string{"box-shadow"})

			require.NoError(t, err)
			require.Len(t, styles, 4, "html, body, the screen and the lit box")
			assert.Equal(t, c.chromes, styles[3]["box-shadow"])
			assert.Equal(t, c.ember, computed(shown, lit, "box-shadow"))
		})
	}
}
