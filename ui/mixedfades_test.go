package ui_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// mixedDeclarations read the element's colour in an expression, each its own way.
//
//nolint:gochecknoglobals // the cases of two tests
var mixedDeclarations = []string{
	"background-color: color-mix(in srgb, currentcolor 50%, white)",
	"background-color: rgb(from currentcolor g r b)",
	"background-image: linear-gradient(currentcolor, white)",
	"background-image: radial-gradient(color-mix(in srgb, currentcolor, red) 1em, currentcolor 3em)",
	"border-top-color: color-mix(in oklab, currentcolor, transparent)",
	"border-image-source: linear-gradient(currentcolor, red)",
	"outline-color: color-mix(in srgb, currentcolor, blue)",
	"box-shadow: 1px 2px 3px color-mix(in srgb, currentcolor, blue), 0 0 1em currentcolor",
	"text-shadow: 1px 1px color-mix(in srgb, currentcolor, blue)",
	"filter: drop-shadow(1px 1px color-mix(in srgb, currentcolor, blue))",
	"mask-image: linear-gradient(currentcolor, transparent)",
	"list-style-image: linear-gradient(currentcolor, red)",
	"caret-color: color-mix(in srgb, currentcolor, blue)",
	"text-decoration: underline color-mix(in srgb, currentcolor, blue)",
	"text-emphasis-color: color-mix(in srgb, currentcolor, blue)",
	"-webkit-text-fill-color: color-mix(in srgb, currentcolor, blue)",
	"-webkit-text-stroke-color: color-mix(in srgb, currentcolor, blue)",
	"column-rule-color: color-mix(in srgb, currentcolor, blue)",
	"scrollbar-color: color-mix(in srgb, currentcolor, blue) color-mix(in srgb, currentcolor, red)",
}

// What an element has of its colour in an expression is, at each moment of a fade, what it
// would have if that were its colour: on the element that fades, on one that inherits it, in a
// keyframe, and where the value itself is inherited.
func TestAMixOfCurrentColourFollowsAFade(t *testing.T) {
	ways := []string{
		"#n { D; animation: FADE; }",
		"#up { animation: FADE; } #n { D; }",
		"#up { animation: FADE; } #n { animation: kept 1s -0.5s paused; }",
		"#n { animation: FADE, kept 1s -0.5s paused; }",
		"#up { D; animation: FADE; } #n { font-style: italic; }",
		"#up { D; animation: FADE; } #n { all: inherit; animation: none; }",
		"#up { --d: currentcolor; animation: FADE; } #n { D; font-size: 20px; }",
		"#up { animation: FADE; } #n { D; animation: grows 1s -0.5s paused; }",
		"#up { animation: FADE; } #n { color: color-mix(in srgb, currentcolor, red); D; }",
	}
	shown := func(declaration, way, from, to string) *computed.Computed {
		sheet := strings.NewReplacer("D;", declaration+";", "FADE", "fades 1s linear -0.5s paused").Replace(way) + `
			#up { color: rgb(9, 9, 9); }
			@keyframes fades { from { color: ` + from + `; } to { color: ` + to + `; } }
			@keyframes kept { from, to { ` + declaration + `; } }
			@keyframes grows { from { font-size: 10px; } to { font-size: 30px; } }
		`
		n := html.P(ui.ID("n"), ui.Text("text"))
		l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(), css.CSS(sheet)}, html.Div(ui.ID("up"), n))
		l.frames(3)
		style := dom.Data(n).Shown.Clone()
		style.Animations = nil

		return style
	}

	for _, declaration := range mixedDeclarations {
		for _, way := range ways {
			t.Run(fmt.Sprint(declaration, " | ", way), func(t *testing.T) {
				want := shown(declaration, way, "rgb(50, 100, 30)", "rgb(50, 100, 30)")
				still := shown(declaration, way, "rgb(9, 9, 9)", "rgb(9, 9, 9)")
				got := shown(declaration, way, "rgb(0, 0, 0)", "rgb(100, 200, 60)")

				require.False(t, want.Equal(still), "the colour is seen")
				assert.Equal(t, *want.Look, *got.Look)
				assert.Equal(t, *want.Text, *got.Text)
				assert.True(t, want.Equal(got))
			})
		}
	}
}
