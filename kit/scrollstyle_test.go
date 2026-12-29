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

func TestAProgramAlwaysChangesAScrollOrSuggestions(t *testing.T) {
	wide := style.MinWidth(style.Px(77))
	parts := map[string]func(arg ui.Arg) (made, asked *ui.Node){
		"a scroll": func(arg ui.Arg) (*ui.Node, *ui.Node) {
			scroll := kit.Scroll(arg)

			return scroll, scroll
		},
		"suggestions": func(arg ui.Arg) (*ui.Node, *ui.Node) {
			field := kit.ShortcodeField(kit.TextInput(""))
			list := kit.SuggestionList(field)
			arg.Apply(list)

			return field, list
		},
	}
	for part, build := range parts {
		for name, c := range map[string]struct {
			arg ui.Arg
			by  selector.Subject
		}{
			"by a class":            {ui.Class("mine"), selector.Class("mine")},
			"by the plainest rule":  {ui.Class("mine"), selector.Any()},
			"by a style of its own": {ui.Styled(wide), selector.Class("none")},
		} {
			t.Run(part+" "+name, func(t *testing.T) {
				made, asked := build(c.arg)
				d := usual.Document(kit.Theme(), ui.Styles(style.Sheet("mine", style.Rule(c.by, wide))))
				d.Body().Append(made)
				d.Layout(geom.V2(300, 300))

				value, _ := css.ComputedValue(d, asked, "min-width")

				assert.Equal(t, "77px", value)
			})
		}
	}
}

func TestWhatScrollsHasDarkBars(t *testing.T) {
	for name, n := range map[string]*ui.Node{
		"a scroll":    kit.Scroll(),
		"a text area": kit.TextArea(""),
		"a table":     kit.Table(nil, nil),
		"a sidebar":   kit.Sidebar(),
		"thumbnails":  kit.Thumbnails(),
	} {
		t.Run(name, func(t *testing.T) {
			s := show(t, n)

			assert.Equal(t, "dark", computed(s, n, "color-scheme"))
		})
	}
}

func TestSuggestionsShowOnlyWhenUIOffersSome(t *testing.T) {
	field := kit.ShortcodeField(kit.TextInput(""))
	list := kit.SuggestionList(field)
	s := show(t, html.Div(field))
	assert.Equal(t, "none", computed(s, list, "display"))

	list.RemoveAttr("hidden")
	s.frames(1)
	assert.Equal(t, "flex", computed(s, list, "display"))
	assert.InDelta(t, s.doc.BorderBox(field).Y+s.doc.BorderBox(field).H+4, s.doc.BorderBox(list).Y, 0.01,
		"under the field")

	list.SetAttr("data-side", "above")
	s.frames(1)
	assert.InDelta(t, s.doc.BorderBox(field).Y-4, s.doc.BorderBox(list).Y+s.doc.BorderBox(list).H, 0.01, "over it")
}
