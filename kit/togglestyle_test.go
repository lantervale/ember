package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uitest"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

const accent = "#ffce76"

func TestACheckIsFilledWhileItIsOnAndRingedUnderThePointer(t *testing.T) {
	check := kit.Check("Grid")
	box := kit.CheckBox(check)
	d := usual.Document(kit.Theme())
	d.Body().Append(check)
	value := func(n *ui.Node, property string) string {
		d.Layout(geom.V2(300, 300))
		got, _ := css.ComputedValue(d, n, property)

		return got
	}
	assert.Equal(t, "#3f352cf2", value(box, "background-color"))
	assert.Equal(t, "#ad9773", value(box, "border-top-color"))

	d.SetChecked(box, true)
	assert.Equal(t, accent, value(box, "background-color"))

	uitest.Pin(d, check, dom.Hover)
	assert.Equal(t, accent, value(box, "border-top-color"), "the pointer over its label")
	assert.Equal(t, accent, value(check, "color"))
	assert.Equal(t, "pointer", value(box, "cursor"))
}

func TestADisabledCheckOrSwitchStaysGreyUnderThePointer(t *testing.T) {
	check, toggle := kit.Check("Grid", ui.Disabled()), kit.Switch("Music", ui.Disabled())
	d := usual.Document(kit.Theme())
	d.Body().Append(check, toggle)
	uitest.Pin(d, check, dom.Hover)
	uitest.Pin(d, toggle, dom.Hover)
	d.Layout(geom.V2(300, 300))

	for n, want := range map[*ui.Node][2]string{
		check:                   {"color", "#b8b1a6"},
		toggle:                  {"color", "#b8b1a6"},
		kit.CheckBox(check):     {"border-top-color", "#ad9773"},
		kit.SwitchTrack(toggle): {"cursor", "default"},
	} {
		value, _ := css.ComputedValue(d, n, want[0])
		assert.Equal(t, want[1], value, "%v", n.Classes())
	}
}

func TestAProgramAlwaysChangesASwitch(t *testing.T) {
	blue := style.RGB(0, 0, 255)
	paint := style.BackgroundColor(blue)
	rule := func(by selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(by, paint)))}
	}

	for name, c := range map[string]struct {
		track, above []ui.Arg
		options      []ui.DocumentOption
	}{
		"by a class":            {track: []ui.Arg{ui.Class("mine")}, options: rule(selector.Class("mine"))},
		"by the plainest rule":  {options: rule(selector.Any())},
		"by a style of its own": {track: []ui.Arg{ui.Styled(paint)}},
		"by a variable above":   {above: []ui.Arg{ui.Styled(style.Set(kit.SwitchColor, blue))}},
	} {
		t.Run(name, func(t *testing.T) {
			toggle := kit.Switch("Music", c.track...)
			d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, c.options...)...)
			d.Body().Append(html.Div(append(c.above, toggle)...))
			d.Layout(geom.V2(300, 300))

			value, _ := css.ComputedValue(d, kit.SwitchTrack(toggle), "background-color")

			assert.Equal(t, "#0000ff", value)
		})
	}
}
