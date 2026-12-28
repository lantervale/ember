package kit_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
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

// A tooltip makes of its element a box of its own, that places the tip, and changes nothing
// else of it.
func TestATooltipChangesOnlyTheBoxOfItsElement(t *testing.T) {
	const (
		inlineBlock = "inline-block"
		inlineFlex  = "inline-flex"
		inlineGrid  = "inline-grid"
		flex        = "flex"
		grid        = "grid"
	)
	given := func(n *ui.Node, args []ui.Arg) *ui.Node {
		for _, arg := range args {
			arg.Apply(n)
		}

		return n
	}
	patch := func(args ...ui.Arg) *ui.Node { return kit.NinePatch("x.png", 1, 1, 1, 1, args...) }
	choice := func(args ...ui.Arg) *ui.Node {
		items := []*ui.Node{kit.Label("one")}

		return kit.Choice(0, items, args...)
	}
	form := func(args ...ui.Arg) *ui.Node {
		field := kit.Field("one", kit.Check("two"))

		return given(kit.Form(field), args)
	}
	menu := func(args ...ui.Arg) *ui.Node {
		made := given(kit.Menu(kit.MenuItem("one")), args)
		made.SetAttr("open", "")

		return made
	}
	for name, c := range map[string]struct {
		display string
		build   func(args ...ui.Arg) *ui.Node
	}{
		"a label":     {inlineBlock, func(args ...ui.Arg) *ui.Node { return kit.Label("one", args...) }},
		"a button":    {inlineBlock, func(args ...ui.Arg) *ui.Node { return kit.Button("one", args...) }},
		"a field":     {inlineBlock, func(args ...ui.Arg) *ui.Node { return given(kit.SearchField("one"), args) }},
		"a pop-up":    {inlineBlock, func(args ...ui.Arg) *ui.Node { return kit.PopUp(0, []string{"one"}, args...) }},
		"a panel":     {inlineBlock, kit.Panel},
		"a card":      {inlineBlock, kit.Card},
		"a fold":      {inlineBlock, func(args ...ui.Arg) *ui.Node { return kit.CollapsiblePanel("one", true, args...) }},
		"a patch":     {inlineBlock, patch},
		"a row":       {inlineFlex, kit.Row},
		"a column":    {inlineFlex, kit.Column},
		"a toolbar":   {inlineFlex, kit.Toolbar},
		"a footer":    {inlineFlex, kit.Footer},
		"a choice":    {inlineFlex, choice},
		"a path":      {inlineFlex, func(args ...ui.Arg) *ui.Node { return kit.PathPopUp("/one", args...) }},
		"a grid":      {inlineGrid, func(args ...ui.Arg) *ui.Node { return kit.Grid(2, args...) }},
		"a form":      {grid, form},
		"a place":     {flex, func(args ...ui.Arg) *ui.Node { return kit.SidebarItem("one", args...) }},
		"a sidebar":   {flex, func(args ...ui.Arg) *ui.Node { return given(kit.Sidebar(kit.SidebarSection("one")), args) }},
		"a cell":      {flex, func(args ...ui.Arg) *ui.Node { return kit.Thumbnail("one", "", args...) }},
		"a menu item": {flex, func(args ...ui.Arg) *ui.Node { return kit.MenuItem("one", args...) }},
		"a menu":      {flex, menu},
		"a window":    {flex, func(args ...ui.Arg) *ui.Node { return kit.Window("one", args...) }},
		"an alert":    {flex, func(args ...ui.Arg) *ui.Node { return given(kit.Alert("one", "two"), args) }},
	} {
		t.Run(name, func(t *testing.T) {
			plain, held := c.build(), c.build(kit.Tooltip(kit.Label("more about it")))
			d := usual.Document(kit.Theme())
			d.Body().Append(html.Div(plain), html.Div(held))
			for _, n := range []*ui.Node{plain, held} {
				d.Show(n)
			}
			d.Layout(geom.V2(800, 600))

			before, after := styleOf(d, plain), styleOf(d, held)

			assert.Equal(t, c.display, after["display"])
			if before["position"] == "static" {
				before["position"] = "relative"
			}
			before["display"] = after["display"]
			assert.Equal(t, before, after)
		})
	}
}

// styleOf is every property of n's computed style that layout does not size.
func styleOf(d *ui.Document, n *ui.Node) map[string]string {
	sized := []string{
		"width", "height", "inline-size", "block-size", "top", "right", "bottom", "left",
		"transform-origin", "perspective-origin", "grid-template-columns", "grid-template-rows",
	}
	found := map[string]string{}
	for _, property := range css.ComputedStyle(d, n) {
		if !slices.Contains(sized, property.Name) {
			found[property.Name] = property.Value
		}
	}

	return found
}

func TestTheRingOfWhatHasATooltip(t *testing.T) {
	tip := func() ui.Arg { return kit.Tooltip(kit.Label("more about it")) }
	menuItem := func(args ...ui.Arg) *ui.Node { return kit.MenuItem("one", args...) }
	sidebar := func(args ...ui.Arg) *ui.Node {
		made := kit.Sidebar(kit.SidebarSection("one", kit.SidebarItem("two")))
		for _, arg := range args {
			arg.Apply(made)
		}

		return made
	}
	for name, c := range map[string]struct {
		n             *ui.Node
		width, offset string
	}{
		"a button":    {kit.Button("one", tip()), "2px", "2px"},
		"a card":      {kit.Card(kit.Label("one"), tip()), "2px", "0px"},
		"a menu item": {menuItem(tip()), "1px", "-1px"},
		"a sidebar":   {sidebar(tip()), "2px", "-2px"},
		"thumbnails":  {kit.Thumbnails(kit.Thumbnail("one", ""), tip()), "2px", "-2px"},
	} {
		t.Run(name, func(t *testing.T) {
			s := show(t, c.n)
			s.key(input.KeyTab)
			s.doc.Focus(c.n)
			s.frames(2)

			assert.Equal(t, "solid", computed(s, c.n, "outline-style"), "it has the focus from the keys")
			assert.Equal(t, c.width, computed(s, c.n, "outline-width"))
			assert.Equal(t, c.offset, computed(s, c.n, "outline-offset"))
		})
	}
}

func TestALabelsLookLeavesAControlItsColour(t *testing.T) {
	plain, small := kit.Button("Save"), kit.Button("Save", kit.Caps())
	label := kit.Label("Save", kit.Caps())
	s := show(t, kit.Label("first"), plain, small, label)

	assert.Equal(t, computed(s, plain, "color"), computed(s, small, "color"))
	assert.Equal(t, "11px", computed(s, small, "font-size"))
	assert.NotEqual(t, computed(s, plain, "color"), computed(s, label, "color"))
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

				return s.doc.BorderBox(second).Center().Sub(s.doc.BorderBox(first).Center()), made, s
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
