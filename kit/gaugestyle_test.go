package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestAProgramAlwaysChangesASliderOrAProgressBar(t *testing.T) {
	blue := style.RGB(0, 0, 255)
	paint := style.BackgroundColor(blue)
	rule := func(by selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(by, paint)))}
	}
	controls := map[string]func(args ...ui.Arg) (shown, track *ui.Node){
		"a slider": func(args ...ui.Arg) (*ui.Node, *ui.Node) {
			slider := kit.Slider(40, args...)

			return slider, slider
		},
		"a progress bar": func(args ...ui.Arg) (*ui.Node, *ui.Node) {
			progress := kit.Progress(40, args...)

			return progress, kit.ProgressBar(progress)
		},
	}

	for control, build := range controls {
		for name, c := range map[string]struct {
			args, above []ui.Arg
			options     []ui.DocumentOption
		}{
			"by a class":            {args: []ui.Arg{ui.Class("mine")}, options: rule(selector.Class("mine"))},
			"by the plainest rule":  {options: rule(selector.Any())},
			"by a style of its own": {args: []ui.Arg{ui.Styled(paint)}},
			"by a variable above":   {above: []ui.Arg{ui.Styled(style.Set(kit.TrackColor, blue))}},
		} {
			t.Run(control+" "+name, func(t *testing.T) {
				shown, track := build(c.args...)
				d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, c.options...)...)
				d.Body().Append(html.Div(append(c.above, shown)...))
				d.Layout(geom.V2(300, 300))

				value, _ := css.ComputedValue(d, track, "background-color")

				assert.Equal(t, "#0000ff", value)
			})
		}
	}
}

func TestADisabledSliderIsMuted(t *testing.T) {
	slider := kit.Slider(40, ui.Disabled())
	s := show(t, kit.Label("Volume"), slider)

	assert.Equal(t, "#b8b1a6", computed(s, slider, "accent-color"))
	assert.Equal(t, "default", computed(s, slider, "cursor"))
}
