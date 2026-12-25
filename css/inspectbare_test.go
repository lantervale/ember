package css_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// A control of appearance: none is drawn from its CSS, the rules of the native look
// left out; what the inspector answers for it is the same (#1289).
func TestTheInspectorLeavesTheNativeLookOutOfAControlOfAppearanceNone(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		sheet, want string
	}{
		"the control's edges":   {"button { appearance: none }", "#efefef"},
		"the author's colour":   {"button { appearance: none; background-color: #0000ff }", "#0000ff"},
		"a native one, hovered": {"button { }", "#e5e5e5"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			button := ui.Button(ui.Text("go"))
			d := ui.NewDocument(
				ui.Defaults(html.Defaults(), kit.Base(), html.Controls()),
				css.CSS(c.sheet),
			)
			d.Body().Append(button)
			d.Layout(geom.V2(200, 100))
			button.SetState(dom.Hover, true)
			d.Layout(geom.V2(200, 100))

			got, known := css.ComputedValue(d, button, "background-color")
			require.True(t, known)
			assert.Equal(t, c.want, got)
			assert.Equal(t, c.want, propertyOf(css.ComputedStyle(d, button), "background-color"))
			assert.Equal(t, strings.HasPrefix(name, "a native"), nativeHoverMatched(css.MatchedRules(d, button)),
				"the native look's hover rule among the matched")
		})
	}
}

// A pseudo-element of such a control keeps the native look's rules, as the restyler
// draws it (engine-core's case on #1291).
func TestAPseudoElementOfAControlOfAppearanceNoneKeepsTheNativeLook(t *testing.T) {
	t.Parallel()
	native := style.Sheet("native",
		style.Rule(selector.Tag("button").Before(),
			style.Color(style.Hex("#ff0000")),
		).While(style.NativeLook),
	)
	button := ui.Button(ui.Text("go"))
	d := ui.NewDocument(
		ui.Defaults(html.Defaults(), native),
		css.CSS("button { appearance: none; color: #0000ff } button::before { content: 'x' }"),
	)
	d.Body().Append(button)
	d.Layout(geom.V2(200, 100))

	got, known := css.ComputedPseudoValue(d, button, "before", "color")

	require.True(t, known)
	assert.Equal(t, "#ff0000", got)
}

// propertyOf is the value of name among properties, "" for none.
func propertyOf(properties []css.Property, name string) string {
	for _, p := range properties {
		if p.Name == name {
			return p.Value
		}
	}

	return ""
}

// nativeHoverMatched reports whether the native look's rule for a hovered button is
// among matched.
func nativeHoverMatched(matched []css.Match) bool {
	for _, m := range matched {
		if m.Origin == css.Agent && m.Selector == "button:hover" {
			return true
		}
	}

	return false
}
