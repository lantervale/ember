package kit_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

// laysAPress is the one rule the theme keeps for a button, on purpose: a hidden one is left to
// the rule that hides it.
const laysAPress = ":where(kit-press:not([hidden]))"

// A rule left in the theme would win over the control's own style without a word.
func TestTheThemeOnlyLaysAButtonOut(t *testing.T) {
	buttons := []*ui.Node{
		kit.Button("Save"),
		kit.Button("Save", kit.Primary()),
		kit.Button("Delete", kit.Destructive()),
		kit.Button("Save", ui.Disabled()),
	}
	d := usual.Document(kit.Theme())
	d.Body().Append(buttons...)

	for _, state := range []dom.State{0, dom.Hover | dom.Active | dom.Focus | dom.FocusVisible} {
		for _, button := range buttons {
			uitest.Pin(d, button, state)
		}
		d.Layout(geom.V2(600, 600))

		for _, button := range buttons {
			for _, match := range css.MatchedRules(d, button) {
				if match.Origin == css.Author {
					assert.Contains(t, match.Selector, laysAPress, "on %v", button.Classes())
				}
			}
		}
	}
}

func TestAProgramAlwaysChangesAKitButton(t *testing.T) {
	red := style.RGB(255, 0, 0)
	paint := style.BackgroundColor(red)
	background := func(options []ui.DocumentOption, parent []ui.Arg, args ...ui.Arg) string {
		button := kit.Button("Save", args...)
		d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, options...)...)
		d.Body().Append(html.Div(append(parent, button)...))
		d.Layout(geom.V2(300, 300))
		value, read := css.ComputedValue(d, button, "background-color")
		require.True(t, read)

		return value
	}
	rule := func(s selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(s, paint)))}
	}
	const want = "#ff0000"

	for name, variant := range map[string][]ui.Arg{
		"plain":       nil,
		"primary":     {kit.Primary()},
		"destructive": {kit.Destructive()},
		"disabled":    {ui.Disabled()},
	} {
		t.Run(name, func(t *testing.T) {
			classed := append([]ui.Arg{ui.Class("mine")}, variant...)
			styled := append([]ui.Arg{ui.Styled(paint)}, variant...)

			assert.Equal(t, want, background(rule(selector.Class("mine")), nil, classed...), "a class")
			assert.Equal(t, want, background(rule(selector.Tag("kit-press")), nil, variant...), "a rule on the element")
			assert.Equal(t, want, background(rule(selector.Any()), nil, variant...), "the plainest rule")
			assert.Equal(t, want, background(nil, nil, styled...), "a style of its own")
		})
	}

	above := []ui.Arg{ui.Styled(style.Set(kit.ButtonColor, red))}
	assert.Equal(t, want, background(nil, above), "a variable set on a parent")
}

func TestAButtonFollowsThePaletteUntilItsOwnColourIsSet(t *testing.T) {
	hovered := func(settings ...style.Given) string {
		button := kit.Button("Save")
		d := usual.Document(kit.Theme())
		d.Body().Append(html.Div(ui.Styled(settings...), button))
		uitest.Pin(d, button, dom.Hover)
		d.Layout(geom.V2(300, 300))
		value, _ := css.ComputedValue(d, button, "background-color")

		return value
	}
	palette := style.Set(kit.HoverColor, style.RGB(1, 2, 3))
	own := style.Set(kit.ButtonHoverColor, style.RGB(4, 5, 6))

	assert.Equal(t, "#010203", hovered(palette))
	assert.Equal(t, "#040506", hovered(palette, own))
}

func TestAClassOfTheProgramWinsUnderThePointerToo(t *testing.T) {
	blue := style.BackgroundColor(style.RGB(0, 0, 255))
	mine := style.Sheet("mine", style.Rule(selector.Class("mine"), blue))
	button := kit.Button("Save", kit.Primary(), ui.Class("mine"))
	d := usual.Document(kit.Theme(), ui.Styles(mine))
	d.Body().Append(button)
	uitest.Pin(d, button, dom.Hover)
	d.Layout(geom.V2(300, 300))

	value, _ := css.ComputedValue(d, button, "background-color")

	assert.Equal(t, "#0000ff", value)
}

func TestAButtonTakesAHoverColourOfItsOwn(t *testing.T) {
	blue := style.BackgroundColor(style.RGB(0, 0, 255))
	hovered := style.New(style.When(style.Hovered, blue))
	button := kit.Button("Save", ui.Styled(hovered))
	d := usual.Document(kit.Theme())
	d.Body().Append(button)
	d.Layout(geom.V2(300, 300))
	atRest, _ := css.ComputedValue(d, button, "background-color")

	uitest.Pin(d, button, dom.Hover)
	d.Layout(geom.V2(300, 300))
	underPointer, _ := css.ComputedValue(d, button, "background-color")

	assert.NotEqual(t, "#0000ff", atRest)
	assert.Equal(t, "#0000ff", underPointer)
}

func TestADisabledButtonStaysGreyUnderThePointer(t *testing.T) {
	for name, variant := range map[string]ui.Arg{
		"primary":     kit.Primary(),
		"destructive": kit.Destructive(),
	} {
		t.Run(name, func(t *testing.T) {
			button := kit.Button("Save", variant, ui.Disabled())
			d := usual.Document(kit.Theme())
			d.Body().Append(button)
			d.Layout(geom.V2(300, 300))
			atRest, _ := css.ComputedValue(d, button, "background-color")

			uitest.Pin(d, button, dom.Hover|dom.Active)
			d.Layout(geom.V2(300, 300))
			pressed, _ := css.ComputedValue(d, button, "background-color")

			assert.Equal(t, atRest, pressed)
		})
	}
}

func TestAHiddenButtonShowsNothing(t *testing.T) {
	button := kit.Button("Save", ui.Attr("hidden", ""))
	d := usual.Document(kit.Theme())
	d.Body().Append(button)
	d.Layout(geom.V2(300, 300))

	assert.Zero(t, d.BorderBox(button))
}

// The theme styles the kit's own controls: the program still has to choose what the elements
// of HTML look like.
func TestTheThemeAloneIsNoLookOfADocument(t *testing.T) {
	d := ui.NewDocument(kit.Theme())
	d.Body().Append(kit.Button("Save"))
	d.Layout(geom.V2(300, 300))

	var said []string
	for _, warning := range d.Warnings() {
		said = append(said, warning.Error())
	}

	assert.Contains(t, strings.Join(said, "\n"), "a Document with no look")
}
