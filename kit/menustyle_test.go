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

func partOfClass(n *ui.Node, class string) *ui.Node {
	for _, c := range n.Children() {
		if !c.IsText() && c.HasClass(class) {
			return c
		}
	}

	return nil
}

func TestACheckShowsWhileItsItemIsChecked(t *testing.T) {
	item := kit.CheckMenuItem("Grid", false)
	menu := kit.Menu(item)
	menu.SetAttr("open", "")
	s := show(t, menu)
	check := partOfClass(item, "kit-menu-check")
	assert.Equal(t, "hidden", computed(s, check, "visibility"))

	item.SetAttr("aria-checked", "true")
	s.frames(1)

	assert.Equal(t, "visible", computed(s, check, "visibility"))
}

func TestAPlainItemLinesUpWithTheItemsThatHaveACheck(t *testing.T) {
	const pastTheCheck, atTheEdge = "46px", "8px"
	check, plain, late := kit.CheckMenuItem("Grid", true), kit.MenuItem("Copy"), kit.MenuItem("Paste")
	within := kit.MenuItem("Walls")
	sub := kit.SubMenu("Move to", within)
	menu := kit.Menu(check, plain, sub)
	menu.SetAttr("open", "")
	partOfClass(sub, "kit-menu").SetAttr("open", "")
	menu.Append(late)
	s := show(t, menu)

	assert.Equal(t, atTheEdge, computed(s, check, "padding-left"), "the check stands there")
	assert.Equal(t, pastTheCheck, computed(s, plain, "padding-left"))
	assert.Equal(t, pastTheCheck, computed(s, late, "padding-left"), "added later")
	assert.Equal(t, atTheEdge, computed(s, within, "padding-left"), "in a menu without checks")
}

func TestASubmenuStandsBesideItsItem(t *testing.T) {
	sub := kit.SubMenu("Move to", kit.MenuItem("Walls"))
	menu := kit.Menu(sub)
	inner := partOfClass(sub, "kit-menu")
	menu.SetAttr("open", "")
	inner.SetAttr("open", "")
	show(t, menu)

	assert.InDelta(t, dom.BorderBoxOf(sub).X+dom.BorderBoxOf(sub).W, dom.BorderBoxOf(inner).X, 2)
	assert.Less(t, dom.BorderBoxOf(inner).Y, dom.BorderBoxOf(sub).Y)
}

func TestAClosedOrHiddenPartOfAMenuShowsNothing(t *testing.T) {
	flex := style.Sheet("mine", style.Rule(selector.Class("mine"), style.Display(style.DisplayFlex)))
	closed := kit.Menu(kit.MenuItem("Copy"))
	closed.AddClass("mine")
	hidden := kit.MenuItem("Paste", ui.Attr("hidden", ""))
	open := kit.Menu(kit.MenuItem("Cut"), hidden)
	open.SetAttr("open", "")
	d := usual.Document(kit.Theme(), ui.Styles(flex))
	d.Body().Append(closed, open)
	d.Layout(geom.V2(300, 300))

	assert.Zero(t, d.BorderBox(closed), "closed, given a display by the program")
	assert.Zero(t, d.BorderBox(hidden), "hidden")
	assert.NotZero(t, d.BorderBox(open))
}

func TestAProgramAlwaysChangesAMenuItemUnderThePointer(t *testing.T) {
	blue := style.RGB(0, 0, 255)
	paint := style.BackgroundColor(blue)
	rule := func(s selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(s, paint)))}
	}

	for name, c := range map[string]struct {
		item, above []ui.Arg
		options     []ui.DocumentOption
	}{
		"by a class":            {item: []ui.Arg{ui.Class("mine")}, options: rule(selector.Class("mine"))},
		"by the plainest rule":  {options: rule(selector.Any())},
		"by a style of its own": {item: []ui.Arg{ui.Styled(paint)}},
		"by a variable above":   {above: []ui.Arg{ui.Styled(style.Set(kit.MenuItemHoverColor, blue))}},
		"by the kit's own":      {above: []ui.Arg{ui.Styled(style.Set(kit.HoverColor, blue))}},
	} {
		t.Run(name, func(t *testing.T) {
			item := kit.MenuItem("Copy", c.item...)
			menu := kit.Menu(item)
			menu.SetAttr("open", "")
			d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, c.options...)...)
			d.Body().Append(html.Div(append(c.above, menu)...))
			uitest.Pin(d, item, dom.Hover)
			d.Layout(geom.V2(300, 300))

			value, _ := css.ComputedValue(d, item, "background-color")

			assert.Equal(t, "#0000ff", value)
		})
	}
}
