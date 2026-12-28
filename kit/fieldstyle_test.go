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

// fields are the kit's text fields, each empty.
func fields() map[string]func(args ...ui.Arg) *ui.Node {
	return map[string]func(args ...ui.Arg) *ui.Node{
		"a text input":   func(args ...ui.Arg) *ui.Node { return kit.TextInput("", args...) },
		"a text area":    func(args ...ui.Arg) *ui.Node { return kit.TextArea("", args...) },
		"a number field": func(args ...ui.Arg) *ui.Node { return kit.NumberField(4, args...) },
		"a search":       func(args ...ui.Arg) *ui.Node { return kit.SearchInput(kit.SearchField("", args...)) },
	}
}

func TestAProgramAlwaysChangesATextField(t *testing.T) {
	blue := style.RGB(0, 0, 255)
	paint := style.BackgroundColor(blue)
	rule := func(by selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(by, paint)))}
	}
	for field, build := range fields() {
		for name, c := range map[string]struct {
			args, above []ui.Arg
			options     []ui.DocumentOption
		}{
			"by a class":            {args: []ui.Arg{ui.Class("mine")}, options: rule(selector.Class("mine"))},
			"by the plainest rule":  {options: rule(selector.Any())},
			"by a style of its own": {args: []ui.Arg{ui.Styled(paint)}},
			"by a variable above":   {above: []ui.Arg{ui.Styled(style.Set(kit.FieldColor, blue))}},
		} {
			t.Run(field+" "+name, func(t *testing.T) {
				made := build(c.args...)
				d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, c.options...)...)
				d.Body().Append(html.Div(append(c.above, topOf(made))...))
				d.Layout(geom.V2(300, 300))

				value, _ := css.ComputedValue(d, made, "background-color")

				assert.Equal(t, "#0000ff", value)
			})
		}
	}
}

// topOf is n, or what holds it above.
func topOf(n *ui.Node) *ui.Node {
	for n.Parent() != nil {
		n = n.Parent()
	}

	return n
}

func TestAFieldLooksAsItsState(t *testing.T) {
	const border, caret = "border-top-color", "caret-color"
	for field, build := range fields() {
		t.Run(field, func(t *testing.T) {
			plain, readOnly, disabled := build(), build(kit.ReadOnly()), build(ui.Disabled())
			s := show(t, kit.Button("first"), topOf(plain), topOf(readOnly), topOf(disabled))
			dimmed := computed(s, disabled, border)

			assert.NotEqual(t, dimmed, computed(s, plain, border))
			assert.Equal(t, dimmed, computed(s, readOnly, border))
			assert.Equal(t, "#00000000", computed(s, readOnly, caret))
			assert.NotEqual(t, computed(s, plain, "color"), computed(s, disabled, "color"))
			assert.Equal(t, "text", computed(s, plain, "cursor"))

			s.doc.Focus(plain)
			s.w.RunFrames(2)
			assert.Equal(t, "#ffce76", computed(s, plain, border))
		})
	}
}

func TestAProgramsPlaceholderWins(t *testing.T) {
	blue := style.New(style.Placeholder(style.Color(style.RGB(0, 0, 255))))
	for field, build := range fields() {
		t.Run(field, func(t *testing.T) {
			theirs, plain := build(ui.Placeholder("Name"), ui.Styled(blue)), build(ui.Placeholder("Name"))
			d := usual.Document(kit.Theme())
			d.Body().Append(topOf(theirs), topOf(plain))
			d.Layout(geom.V2(300, 300))

			changed, _ := css.ComputedPseudoValue(d, theirs, "placeholder", "color")
			muted, _ := css.ComputedPseudoValue(d, plain, "placeholder", "color")

			assert.Equal(t, "#0000ff", changed)
			assert.Equal(t, "#b8b1a6", muted)
		})
	}
}

func TestATextAreaKeepsItsLinesWholeOrWrapsThem(t *testing.T) {
	area := kit.TextArea("a line", kit.NoWrap())
	s := show(t, area)
	assert.Equal(t, "pre", computed(s, area, "white-space"))

	kit.SetNoWrap(area, false)
	s.w.RunFrames(2)
	assert.Equal(t, "pre-wrap", computed(s, area, "white-space"))

	kit.SetNoWrap(area, true)
	s.w.RunFrames(2)
	assert.Equal(t, "pre", computed(s, area, "white-space"))
}
