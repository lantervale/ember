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

func TestAProgramAlwaysChangesAListOrALabel(t *testing.T) {
	blue := style.RGB(0, 0, 255)
	paint := style.Color(blue)
	rule := func(by selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(by, paint)))}
	}
	chosen := ui.Attr("aria-selected", "true")
	painted := map[string]struct {
		build func(args ...ui.Arg) *ui.Node
		blue  style.Declaration
	}{
		"a chosen place": {
			func(args ...ui.Arg) *ui.Node {
				item := kit.SidebarItem("Maps", append(args, chosen)...)
				kit.Sidebar(kit.SidebarSection("Places", item))

				return item
			},
			style.Set(kit.SelectedTextColor, blue),
		},
		"thumbnails": {
			kit.Thumbnails,
			style.Set(kit.LightTextColor, blue),
		},
		"a label in capitals": {
			func(args ...ui.Arg) *ui.Node { return kit.Label("one", append([]ui.Arg{kit.Caps()}, args...)...) },
			style.Set(kit.MutedColor, blue),
		},
	}
	for control, p := range painted {
		for name, c := range map[string]struct {
			args, above []ui.Arg
			options     []ui.DocumentOption
		}{
			"by a class":            {args: []ui.Arg{ui.Class("mine")}, options: rule(selector.Class("mine"))},
			"by the plainest rule":  {options: rule(selector.Any())},
			"by a style of its own": {args: []ui.Arg{ui.Styled(paint)}},
			"by a variable above":   {above: []ui.Arg{ui.Styled(p.blue)}},
		} {
			t.Run(control+" "+name, func(t *testing.T) {
				made := p.build(c.args...)
				d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, c.options...)...)
				d.Body().Append(html.Div(append(c.above, topOf(made))...))
				d.Layout(geom.V2(300, 300))

				value, _ := css.ComputedValue(d, made, "color")

				assert.Equal(t, "#0000ff", value)
			})
		}
	}
}

func TestTheFirstTitleOfASidebarIsNearerTheTop(t *testing.T) {
	first, second := kit.SidebarSection("One"), kit.SidebarSection("Two")
	s := show(t, kit.Sidebar(first, second))

	assert.Equal(t, "8px", computed(s, first.Children()[0], "padding-top"))
	assert.Equal(t, "14px", computed(s, second.Children()[0], "padding-top"))
}

func TestAThumbnailShowsItsState(t *testing.T) {
	plain := kit.Thumbnail("one", "")
	chosen := kit.Thumbnail("two", "", ui.Attr("aria-selected", "true"))
	dimmed := kit.Thumbnail("three", "", ui.Attr("aria-disabled", "true"))
	s := show(t, kit.Thumbnails(plain, chosen, dimmed))
	picture := func(n *ui.Node) *ui.Node { return n.Children()[0] }
	name := func(n *ui.Node) *ui.Node { return n.Children()[1] }

	assert.Equal(t, "normal", computed(s, name(plain), "font-weight"))
	assert.Equal(t, "bold", computed(s, name(chosen), "font-weight"))
	assert.Equal(t, "1", computed(s, picture(plain), "opacity"))
	assert.Equal(t, "0.35", computed(s, picture(dimmed), "opacity"))
	assert.NotEqual(t, computed(s, name(plain), "color"), computed(s, name(dimmed), "color"))
}

func TestAHiddenListOrLabelDoesNotShow(t *testing.T) {
	sidebar := kit.Sidebar(kit.SidebarSection("One"))
	item := kit.SidebarItem("Maps")
	for name, n := range map[string]*ui.Node{
		"a sidebar":          sidebar,
		"an item":            item,
		"thumbnails":         kit.Thumbnails(),
		"a thumbnail":        kit.Thumbnail("one", ""),
		"a label that wraps": kit.Label("one", kit.Wrap()),
	} {
		t.Run(name, func(t *testing.T) {
			n.SetAttr("hidden", "")
			s := show(t, n)

			assert.Equal(t, "none", computed(s, n, "display"))
		})
	}
}
