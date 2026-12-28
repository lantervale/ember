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

// containers are what lines its children up in the kit.
func containers() map[string]func(args ...ui.Arg) *ui.Node {
	return map[string]func(args ...ui.Arg) *ui.Node{
		"a row":     kit.Row,
		"a column":  kit.Column,
		"a grid":    func(args ...ui.Arg) *ui.Node { return kit.Grid(2, args...) },
		"a toolbar": kit.Toolbar,
		"a footer":  kit.Footer,
	}
}

func TestAProgramAlwaysChangesARowOrAColumn(t *testing.T) {
	apart := style.Gap(style.Px(30))
	rule := func(by selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(by, apart)))}
	}
	for container, build := range containers() {
		for name, c := range map[string]struct {
			args    []ui.Arg
			options []ui.DocumentOption
		}{
			"by a class":            {args: []ui.Arg{ui.Class("mine")}, options: rule(selector.Class("mine"))},
			"by the plainest rule":  {options: rule(selector.Any())},
			"by a style of its own": {args: []ui.Arg{ui.Styled(apart)}},
			"by its gap":            {args: []ui.Arg{kit.Gap(30)}},
		} {
			t.Run(container+" "+name, func(t *testing.T) {
				made := build(c.args...)
				d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, c.options...)...)
				d.Body().Append(made)
				d.Layout(geom.V2(300, 300))

				value, _ := css.ComputedValue(d, made, "column-gap")

				assert.Equal(t, "30px", value)
			})
		}
	}
}

func TestARowTakesWhereItsChildrenGo(t *testing.T) {
	for container, build := range containers() {
		t.Run(container, func(t *testing.T) {
			made := build(kit.AlignEnd(), kit.JustifyBetween())
			atTheEnd := html.Div(ui.Styled(style.AlignItems(style.AlignFlexEnd)))
			s := show(t, made, atTheEnd)

			assert.Equal(t, computed(s, atTheEnd, "align-items"), computed(s, made, "align-items"))
			assert.Equal(t, "space-between", computed(s, made, "justify-content"))
		})
	}
}

func TestAHiddenRowOrColumnDoesNotShow(t *testing.T) {
	for container, build := range containers() {
		t.Run(container, func(t *testing.T) {
			made := build(ui.Attr("hidden", ""), kit.Label("one"))
			s := show(t, made)

			assert.Equal(t, "none", computed(s, made, "display"))
		})
	}
}
