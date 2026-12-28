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

func TestAProgramAlwaysChangesAPanel(t *testing.T) {
	blue := style.RGB(0, 0, 255)
	paint := style.BackgroundColor(blue)
	rule := func(by selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(by, paint)))}
	}
	panels := map[string]struct {
		build func(args ...ui.Arg) *ui.Node
		blue  style.Declaration
	}{
		"a panel": {kit.Panel, style.Set(kit.PanelColor, blue)},
		"a chosen panel": {
			func(args ...ui.Arg) *ui.Node { return kit.Panel(append([]ui.Arg{kit.Checked()}, args...)...) },
			style.Set(kit.HoverColor, blue),
		},
		"a panel that folds": {
			func(args ...ui.Arg) *ui.Node { return kit.CollapsiblePanel("Lights", true, args...) },
			style.Set(kit.PanelColor, blue),
		},
		"a card": {kit.Card, style.Set(kit.WindowColor, blue)},
		"a panel that looks like a card": {
			func(args ...ui.Arg) *ui.Node { return kit.Panel(append([]ui.Arg{ui.Class("kit-card")}, args...)...) },
			style.Set(kit.WindowColor, blue),
		},
	}
	for panel, p := range panels {
		for name, c := range map[string]struct {
			args, above []ui.Arg
			options     []ui.DocumentOption
		}{
			"by a class":            {args: []ui.Arg{ui.Class("mine")}, options: rule(selector.Class("mine"))},
			"by the plainest rule":  {options: rule(selector.Any())},
			"by a style of its own": {args: []ui.Arg{ui.Styled(paint)}},
			"by a variable above":   {above: []ui.Arg{ui.Styled(p.blue)}},
		} {
			t.Run(panel+" "+name, func(t *testing.T) {
				made := p.build(c.args...)
				d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, c.options...)...)
				d.Body().Append(html.Div(append(c.above, made)...))
				d.Layout(geom.V2(300, 300))

				value, _ := css.ComputedValue(d, made, "background-color")

				assert.Equal(t, "#0000ff", value)
			})
		}
	}
}

func TestTheArrowOfAPanelTurnsAsItOpens(t *testing.T) {
	panel := kit.CollapsiblePanel("Lights", false)
	arrow := panel.Children()[0].Children()[0]
	s := show(t, panel)
	assert.NotEqual(t, "0px", computed(s, arrow, "border-bottom-width"), "to the right")

	s.doc.SetOpen(panel, true)
	s.frames(2)
	assert.Equal(t, "0px", computed(s, arrow, "border-bottom-width"), "down")

	s.doc.SetOpen(panel, false)
	s.frames(2)
	assert.NotEqual(t, "0px", computed(s, arrow, "border-bottom-width"), "to the right again")
}

func TestACardKeepsItsEdgeWhenChecked(t *testing.T) {
	plain, checked := kit.Card(kit.Label("New game")), kit.Card(kit.Checked(), kit.Label("New game"))
	s := show(t, plain, checked)

	assert.Equal(t, computed(s, plain, "border-top-color"), computed(s, checked, "border-top-color"))
	assert.Equal(t, computed(s, plain, "background-color"), computed(s, checked, "background-color"))
}

func TestAHiddenPanelDoesNotShow(t *testing.T) {
	for name, n := range map[string]*ui.Node{
		"a panel":            kit.Panel(),
		"a panel that folds": kit.CollapsiblePanel("Lights", true),
		"a card":             kit.Card(),
	} {
		t.Run(name, func(t *testing.T) {
			n.SetAttr("hidden", "")
			s := show(t, n)

			assert.Equal(t, "none", computed(s, n, "display"))
		})
	}
}
