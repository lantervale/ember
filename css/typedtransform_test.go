package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// transformDeclarations are turns, by the text of each.
func transformDeclarations() map[string]style.Declaration {
	quarter := style.RotateZ(style.Deg(90))
	back := style.RotateZ(style.Deg(-22.5))

	return map[string]style.Declaration{
		"transform: rotate(90deg)":                  style.Transform(quarter),
		"transform: rotate(90deg) rotate(-22.5deg)": style.Transform([]style.TransformFunction{quarter, back}),
		"transform: none":                           style.Transform([]style.TransformFunction{}),
		"transform: inherit":                        style.Transform(style.Inherit),
	}
}

func TestATransformWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, transformDeclarations())
}

// positionsDeclarations are where a background's pictures stand, by the text of the
// shorthand.
func positionsDeclarations() map[string]style.Group {
	corner := style.PlaceOf(style.FromStart(style.Px(0)), style.FromStart(style.Px(0)))
	nudged := style.PlaceOf(style.FromStart(style.Px(8)), style.FromStart(style.Px(6)))
	far := style.PlaceOf(style.FromEnd(style.Px(4)), style.AtStart)

	return map[string]style.Group{
		"0 0, 8px 6px":     style.BackgroundPositions(corner, nudged),
		"8px 6px":          style.BackgroundPositions(nudged),
		"right 4px top 0%": style.BackgroundPositions(far),
		"0% 0%":            style.BackgroundPositions(),
	}
}

func TestBackgroundPositionsWrittenInGoAreThoseOfTheirText(t *testing.T) {
	t.Parallel()

	for text, group := range positionsDeclarations() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			inText, warns := css.Parse("item", "p { background-position: "+text+" }")
			require.Empty(t, warns)

			inGo, refused := cascade.SheetOf("item", style.Rule(selector.Tag("p"), group))

			require.Empty(t, refused)
			for _, name := range []string{"background-position-x", "background-position-y"} {
				assert.Equal(t, computedUnder(inText, name), computedUnder(inGo, name), name)
			}
		})
	}
}
