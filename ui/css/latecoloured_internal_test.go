package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

// colouredLonghands are the longhands of the colour family (colourfamily.go),
// which the late path kept off until now with every coloured longhand
// (colored): each resolves light-dark() and the system colours in the
// element's scheme itself, so a late value settles as the token path did.
//
//nolint:gochecknoglobals // a test corpus
var colouredLonghands = []string{
	"color", "background-color", "border-top-color", "border-right-color", "border-bottom-color", "border-left-color",
	"outline-color", "text-decoration-color", "accent-color", "text-emphasis-color", "caret-color",
	"-webkit-text-stroke-color",
}

// Every longhand of the colour family read through variables settles late;
// the coloured longhands not described (the rule colours, the text fill)
// have no late form and keep the token path.
func TestAColourLonghandReadThroughVariablesIsLateAtParse(t *testing.T) {
	t.Parallel()

	for _, name := range colouredLonghands {
		require.NotNil(t, props[name].late, name)
		d := declaration(t, name+": var(--c)")
		assert.NotNil(t, d.Late(), name)
		_, read := d.Specified()
		assert.False(t, read, name)
	}
	for _, name := range []string{"-webkit-text-fill-color", "column-rule-color", "row-rule-color"} {
		assert.Nil(t, props[name].late, name)
		d := declaration(t, name+": var(--c)")
		assert.Nil(t, d.Late(), name)
	}
	plain := declaration(t, "color: red")
	assert.Nil(t, plain.Late())
}

// Settling a colour late computes what the token path computed, in both
// schemes: the same sheet, once as parsed and once with its late values
// taken away so the element substitutes the tokens, gives one style on
// every colour longhand and the values a colour takes through a variable,
// and those it does not; light-dark() and the system colours follow the
// element's scheme either way.
func TestALateColourComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	values := []string{
		"red", "#1234", "rgb(1 2 3 / 50%)", "currentcolor", "transparent", "light-dark(red, blue)", "Canvas",
		"color-mix(in srgb, red, blue)", "rgb(from red r g calc(b + sign(1em) * 20))", "oklch(0.5 none 30)",
		"1px 1px 2px red", "0 0 2px light-dark(red, blue)", "inset 1px 1px Canvas", "1px 1px red, 2px 2px blue",
		"blur(2px)", "drop-shadow(1px 1px red)", "drop-shadow(0 0 2px light-dark(red, blue))",
		"linear-gradient(light-dark(red, blue), Canvas)", "url(a.png)", "image(light-dark(red, blue))",
		"none", "auto", "inherit", "initial", "unset", "nope", "", "calc(sibling-index() * 1px) 0 red",
		"random(--k, 1px, 3px) 0 red", "rgb(calc(sibling-index() * 50) 0 0)",
	}
	for _, scheme := range []string{"light", "dark"} {
		for _, name := range colouredLonghands {
			for _, value := range values {
				sheet := ".d { color-scheme: " + scheme + " } .p { --c: " + value + "; " + name + ": var(--c) }"
				late := colouredStyleUnder(t, sheet, false)
				tokens := colouredStyleUnder(t, sheet, true)

				assert.Equal(t, tokens, late, "%s: %s through a variable holding %q", scheme, name, value)
			}
		}
	}
}

// Settling a coloured longhand of the element late (the shadows and the
// filters, colouredElementLonghands) computes what the token path computed,
// in both schemes, as a colour does.
func TestALateColouredLonghandOfTheElementComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	values := []string{
		"none", "1px 1px 2px red", "0 0 2px light-dark(red, blue)", "inset 1px 1px Canvas", "1px 1px red, 2px 2px blue",
		"1px 1px currentcolor", "1px 1px", "1em 1em 0.5em rgb(1 2 3 / 50%)", "calc(sibling-index() * 1px) 0 red",
		"random(--k, 1px, 3px) 0 red", "1px 1px color-mix(in srgb, red, blue)", "blur(2px)", "drop-shadow(1px 1px red)",
		"drop-shadow(0 0 2px light-dark(red, blue))", "drop-shadow(1px 1px)", "blur(2px) brightness(50%)",
		"url(#f)", "opacity(calc(sibling-count() * 10%))", "inherit", "nope",
	}
	for _, scheme := range []string{"light", "dark"} {
		for _, name := range colouredElementLonghands {
			for _, value := range values {
				sheet := ".d { color-scheme: " + scheme + " } .p { --c: " + value + "; " + name + ": var(--c) }"
				late := colouredStyleUnder(t, sheet, false)
				tokens := colouredStyleUnder(t, sheet, true)

				assert.Equal(t, tokens, late, "%s: %s through a variable holding %q", scheme, name, value)
			}
		}
	}
}

// A colour keyword of the cascade through a variable notes whether the
// colour is inherited, as a keyword written plain does (applyValue):
// inherit and unset inherit it; initial and revert on the custom property
// make it the guaranteed-invalid value, so the colour, unset, inherits too.
func TestAColourKeywordThroughAVariableNotesInheritance(t *testing.T) {
	t.Parallel()

	for _, keyword := range []string{"inherit", "unset", "initial", "revert"} {
		sheet := ".p { --k: " + keyword + "; color: var(--k) }"
		late := colouredStyleUnder(t, sheet, false)
		tokens := colouredStyleUnder(t, sheet, true)

		assert.Equal(t, tokens.ColorInherited, late.ColorInherited, keyword)
		assert.True(t, late.ColorInherited, keyword)
		assert.Equal(t, tokens.Color, late.Color, keyword)
	}
	plain := colouredStyleUnder(t, ".p { --k: red; color: var(--k) }", false)
	assert.False(t, plain.ColorInherited)
}

// colouredStyleUnder is the computed style of a div of class p, the second
// of three in a div of class d with a colour, under sheet; with tokens, each
// late value is taken away so the element substitutes the tokens itself.
func colouredStyleUnder(t *testing.T, sheet string, tokens bool) *computed.Computed {
	t.Helper()
	text := "html { font-size: 20px } .d { font-size: 16px; color: #123456 } " + sheet
	sh, warns := Parse("coloured.css", text, Browser())
	require.Empty(t, warns)
	if tokens {
		for r := range sh.Rules {
			for i := range sh.Rules[r].Declarations() {
				d := &sh.Rules[r].Declarations()[i]
				if d.Late() == nil {
					continue
				}
				*d = rules.NewDeclaration(rules.Parts{Name: d.Name(), Source: d.Source(), Origin: d.Origin()})
			}
		}
	}
	p := el(dom.Div, "p", "p")
	div := el(dom.Div, "d", "d")
	div.Append(el(dom.Div, "a"), p, el(dom.Div, "b"))
	Compute(page(div), []*Sheet{sh})

	return styleOf(p)
}
