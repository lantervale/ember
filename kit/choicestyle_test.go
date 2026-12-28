package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// choices are what is painted by a colour of the theme in a pop-up, a choice and tabs, each
// with that colour set to blue.
func choices() map[string]struct {
	build func(args ...ui.Arg) *ui.Node
	blue  style.Declaration
} {
	blue := style.RGB(0, 0, 255)
	type choice = struct {
		build func(args ...ui.Arg) *ui.Node
		blue  style.Declaration
	}

	return map[string]choice{
		"a pop-up": {
			func(args ...ui.Arg) *ui.Node { return kit.PopUp(0, []string{"one"}, args...) },
			style.Set(kit.ButtonColor, blue),
		},
		"a choice": {
			func(args ...ui.Arg) *ui.Node { return kit.Choice(0, []*ui.Node{kit.Label("one")}, args...) },
			style.Set(kit.ButtonColor, blue),
		},
		"a chosen item": {
			func(args ...ui.Arg) *ui.Node {
				item := kit.ChoiceItem(kit.Label("one"), args...)
				kit.Choice(0, []*ui.Node{item})

				return item
			},
			style.Set(kit.HoverColor, blue),
		},
		"a chosen view": {
			func(args ...ui.Arg) *ui.Node {
				item := kit.ChoiceItem(kit.Label("one"), args...)
				kit.Choice(0, []*ui.Node{item}, kit.Segmented(), ui.Class("kit-view-toggle"))

				return item
			},
			style.Set(kit.ButtonSelectedColor, blue),
		},
		"a chosen tab": {
			func(args ...ui.Arg) *ui.Node {
				return kit.TabOf(kit.Tabs(kit.Tab("One", kit.Label("one"), args...)), 0)
			},
			style.Set(kit.SelectedColor, blue),
		},
	}
}

func TestAProgramAlwaysChangesAChoice(t *testing.T) {
	blue := style.RGB(0, 0, 255)
	paint := style.BackgroundColor(blue)
	rule := func(by selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(by, paint)))}
	}
	for control, choice := range choices() {
		for name, c := range map[string]struct {
			args, above []ui.Arg
			options     []ui.DocumentOption
		}{
			"by a class":            {args: []ui.Arg{ui.Class("mine")}, options: rule(selector.Class("mine"))},
			"by the plainest rule":  {options: rule(selector.Any())},
			"by a style of its own": {args: []ui.Arg{ui.Styled(paint)}},
			"by a variable above":   {above: []ui.Arg{ui.Styled(choice.blue)}},
		} {
			t.Run(control+" "+name, func(t *testing.T) {
				made := choice.build(c.args...)
				d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, c.options...)...)
				d.Body().Append(html.Div(append(c.above, topOf(made))...))
				d.Layout(geom.V2(300, 300))

				value, _ := css.ComputedValue(d, made, "background-color")

				assert.Equal(t, "#0000ff", value)
			})
		}
	}
}

func TestAHiddenChoiceDoesNotShow(t *testing.T) {
	hidden := ui.Attr("hidden", "")
	items := func() []*ui.Node { return []*ui.Node{kit.Label("one")} }
	tabs := kit.Tabs(kit.Tab("One", kit.Label("one")))
	tabs.SetAttr("hidden", "")
	all := map[string]*ui.Node{
		"a pop-up":       kit.PopUp(0, []string{"one"}, hidden),
		"a choice":       kit.Choice(0, items(), hidden),
		"one that fills": kit.Choice(0, items(), kit.Fill(), hidden),
		"tabs":           tabs,
	}
	for name, n := range all {
		t.Run(name, func(t *testing.T) {
			s := show(t, n)

			assert.Equal(t, "none", computed(s, n, "display"))
		})
	}
}

func TestSegmentedItemsAreRingedOnlyWhenChosen(t *testing.T) {
	one, two := kit.ChoiceItem(kit.Label("one")), kit.ChoiceItem(kit.Label("two"))
	s := show(t, kit.Choice(0, []*ui.Node{one, two}, kit.Segmented()))

	assert.Equal(t, "#ffce76", computed(s, one, "border-top-color"))
	assert.Equal(t, "#00000000", computed(s, two, "border-top-color"))
	assert.Equal(t, "0px", computed(s, one.Parent(), "column-gap"))
}

func TestTheBarOfTabsIsCentredOverTheirPage(t *testing.T) {
	tabs := kit.Tabs(kit.Tab("One", kit.Label("one")), kit.Tab("Two", kit.Label("two")))
	show(t, tabs)

	bar := dom.BorderBoxOf(kit.TabBar(tabs))

	assert.Less(t, bar.W, dom.BorderBoxOf(tabs).W/2)
	assert.InDelta(t, dom.BorderBoxOf(tabs).Center().X, bar.Center().X, 0.5)
}
