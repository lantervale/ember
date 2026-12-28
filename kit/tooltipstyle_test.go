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

func TestAProgramAlwaysChangesATooltip(t *testing.T) {
	blue := style.RGB(0, 0, 255)
	paint := style.BackgroundColor(blue)
	rule := func(by selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(by, paint)))}
	}
	for name, c := range map[string]struct {
		args, above []ui.Arg
		options     []ui.DocumentOption
	}{
		"by a class":            {args: []ui.Arg{ui.Class("mine")}, options: rule(selector.Class("mine"))},
		"by the plainest rule":  {options: rule(selector.Any())},
		"by a style of its own": {args: []ui.Arg{ui.Styled(paint)}},
		"by a variable above":   {above: []ui.Arg{ui.Styled(style.Set(kit.PanelColor, blue))}},
	} {
		t.Run(name, func(t *testing.T) {
			tip := kit.Label("Undoes the last change", c.args...)
			d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, c.options...)...)
			d.Body().Append(html.Div(append(c.above, kit.Button("Undo", kit.Tooltip(tip)))...))
			d.Layout(geom.V2(300, 300))

			value, _ := css.ComputedValue(d, tip, "background-color")

			assert.Equal(t, "#0000ff", value)
		})
	}
}

func TestATipTakesTheLooksOfItsLabel(t *testing.T) {
	tip := func(look ui.Arg) *ui.Node { return kit.Label("Undoes the last change", look) }
	wrapped, centred, small := tip(kit.Wrap()), tip(kit.Center()), tip(kit.Caps())
	s := show(t,
		kit.Label("a", kit.Tooltip(wrapped)),
		kit.Label("b", kit.Tooltip(centred)),
		kit.Label("c", kit.Tooltip(small)),
	)

	assert.Equal(t, "normal", computed(s, wrapped, "white-space"))
	assert.Equal(t, "center", computed(s, centred, "text-align"))
	assert.Equal(t, "11px", computed(s, small, "font-size"))
}

func TestWhatHasATooltipKeepsItsLayout(t *testing.T) {
	tip := func() ui.Arg { return kit.Tooltip(kit.Label("more about it")) }
	for name, c := range map[string]struct {
		n       *ui.Node
		display string
	}{
		"a label":        {kit.Label("one", tip()), "inline-block"},
		"a button":       {kit.Button("one", tip()), "inline-block"},
		"a sidebar item": {kit.SidebarItem("one", tip()), "flex"},
		"a thumbnail":    {kit.Thumbnail("one", "", tip()), "flex"},
		"a menu item":    {kit.MenuItem("one", tip()), "flex"},
		"a hidden label": {kit.Label("one", tip(), ui.Attr("hidden", "")), "none"},
	} {
		t.Run(name, func(t *testing.T) {
			s := show(t, c.n)

			assert.Equal(t, c.display, computed(s, c.n, "display"))
			assert.Equal(t, "relative", computed(s, c.n, "position"), "the tip stands by it")
		})
	}
}

// What a row, a panel and a window do with a tooltip on them: their children stand as they do
// without one.
func TestWhatLaysOutItsChildrenDoesSoWithATooltip(t *testing.T) {
	builds := map[string]func(args ...ui.Arg) *ui.Node{
		"a row":    kit.Row,
		"a column": kit.Column,
		"a grid":   func(args ...ui.Arg) *ui.Node { return kit.Grid(2, args...) },
		"a panel":  kit.Panel,
		"a window": func(args ...ui.Arg) *ui.Node { return kit.Window("Notes", args...) },
	}
	for name, build := range builds {
		t.Run(name, func(t *testing.T) {
			between := func(args ...ui.Arg) (geom.Vec2, *ui.Node, *shown) {
				first, second := kit.Button("one"), kit.Button("two")
				made := build(append([]ui.Arg{first, second}, args...)...)
				s := show(t, made)
				if name == "a window" {
					s.doc.Show(made)
					s.frames(2)
				}

				return second.Box().Center().Sub(first.Box().Center()), made, s
			}
			plain, _, _ := between()
			held, made, s := between(kit.Tooltip(kit.Label("more about it")))

			assert.NotZero(t, plain)
			assert.InDelta(t, plain.X, held.X, 0.01)
			assert.InDelta(t, plain.Y, held.Y, 0.01)
			assert.NotEqual(t, "static", computed(s, made, "position"), "the tip stands by it")
			if name == "a window" {
				assert.Equal(t, "fixed", computed(s, made, "position"))
			}
		})
	}
}
