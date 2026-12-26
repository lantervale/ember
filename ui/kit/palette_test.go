package kit_test

import (
	"fmt"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestEachColourOfThePaletteIsSetFromGoUnderItsCSSName(t *testing.T) {
	colours := map[string]*style.Variable[style.AnyColor]{
		"--panel-color":    kit.PanelColor,
		"--border-color":   kit.BorderColor,
		"--light-text":     kit.LightTextColor,
		"--muted-color":    kit.MutedColor,
		"--accent-color":   kit.AccentColor,
		"--hover-color":    kit.HoverColor,
		"--active-color":   kit.ActiveColor,
		"--window-color":   kit.WindowColor,
		"--window-bar":     kit.WindowBarColor,
		"--window-edge":    kit.WindowEdgeColor,
		"--button-color":   kit.ButtonColor,
		"--disabled-color": kit.DisabledColor,
	}

	for name, colour := range colours {
		t.Run(name, func(t *testing.T) {
			reads := html.Div(css.Style("color: var(" + name + ")"))
			box := html.Div(ui.Styled(style.Set(colour, style.Hex("#010203"))), reads)
			s := show(t, box)

			got, known := css.ComputedValue(s.doc, reads, "color")

			require.True(t, known)
			assert.Equal(t, "#010203", got)
		})
	}
}

func TestAClassGivesTheKitAnotherLookFromGo(t *testing.T) {
	frost := style.Rule(
		selector.Class("frost"),
		style.Set(kit.ButtonColor, style.Hex("#336a9e")),
	)
	inside := kit.Button("Inside")
	outside := kit.Button("Outside")
	page := html.Div(
		html.Div(ui.Class("frost"), inside),
		outside,
	)
	doc := usual.Document(
		kit.Theme(),
		ui.Styles(style.Sheet("frost", frost)),
	)
	doc.Body().Append(page)
	doc.Layout(geom.V2(400, 300))

	insideColour, _ := css.ComputedValue(doc, inside, "background-color")
	outsideColour, _ := css.ComputedValue(doc, outside, "background-color")

	assert.Equal(t, "#336a9e", insideColour)
	assert.Equal(t, "#3f352cf2", outsideColour)
}

func TestThePagesTextSizeIsSetFromGo(t *testing.T) {
	larger := style.Rule(
		selector.Any().Root(),
		style.Set(kit.FontSize, style.Px(20)),
	)
	label := kit.Label("Health: 100")
	doc := usual.Document(
		kit.Theme(),
		ui.Styles(style.Sheet("larger", larger)),
	)
	doc.Body().Append(label)
	doc.Layout(geom.V2(400, 300))

	size, _ := css.ComputedValue(doc, label, "font-size")

	assert.Equal(t, "20px", size)
}

// The kit and style share three names. One taken for the other is refused as the
// program is built, not drawn wrong.
func TestAVariableOfTheKitIsNotTakenForStylesProperty(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "build", "-gcflags=-e", "./testdata/mixedup").CombinedOutput()

	require.Error(t, err)
	for line := 11; line <= 17; line++ {
		assert.Contains(t, string(out), fmt.Sprintf("mixedup.go:%d:", line))
	}
}
