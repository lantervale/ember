//go:build chrome

package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
	"github.com/lantervale/ember/ui/style"
)

// The kit's controls are of no HTML tag: an exported page writes each under the tag that does
// the same, which must take no more room in Chrome than the control does here.
func TestTheKitsControlsTakeInChromeTheRoomTheyTakeHere(t *testing.T) {
	controls := map[string]func() *ui.Node{
		"pop-up": func() *ui.Node { return kit.PopUp(0, []string{"Pictures (.png, .jpg)", "All"}) },
		"tall pop-up": func() *ui.Node {
			return kit.PopUp(0, []string{"One", "Two"}, ui.Styled(style.Height(style.Px(40.5))))
		},
		"text input":   func() *ui.Node { return kit.TextInput("Heron") },
		"text area":    func() *ui.Node { return kit.TextArea("Once\nupon") },
		"check":        func() *ui.Node { return kit.Check("Snap", ui.Checked(true)) },
		"switch":       func() *ui.Node { return kit.Switch("Snap", ui.Checked(true)) },
		"number field": func() *ui.Node { return kit.NumberField(3) },
		"slider":       func() *ui.Node { return kit.Slider(30) },
	}
	for name, control := range controls {
		for _, scale := range []float32{1, 2} {
			t.Run(name, func(t *testing.T) {
				d := usual.Document(kit.Theme())
				d.Body().Append(
					kit.Row(kit.Label("Show"), control(), kit.Button("Open")),
					kit.Row(
						ui.Styled(style.AlignItems(style.AlignBaseline)),
						kit.Label("Show"),
						control(),
						kit.Button("Open"),
					),
					kit.Label("Under it"),
				)

				report := uichrome.MatchScaled(t, d, geom.V2(500, 300), scale)

				assert.Positive(t, report.Boxes)
			})
		}
	}
}
