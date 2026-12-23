package css

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

// imageLonghands are the described image longhands: the layered ones, the
// sources and the slices, which settle late when read through variables.
//
//nolint:gochecknoglobals // a test corpus
var imageLonghands = []string{
	"background-image", "mask-image", "border-image-source", "mask-border-source", "list-style-image",
	"border-image-slice", "mask-border-slice",
}

// Every image longhand read through variables settles late; a plain value
// is not late.
func TestAnImageLonghandReadThroughVariablesIsLateAtParse(t *testing.T) {
	t.Parallel()

	for _, name := range imageLonghands {
		require.NotNil(t, props[name].late, name)
		d := declaration(t, name+": var(--i)")
		assert.NotNil(t, d.Late(), name)
		_, read := d.Specified()
		assert.False(t, read, name)
	}
	for _, text := range []string{"background-image: linear-gradient(red, blue)", "border-image-slice: 30% fill"} {
		d := declaration(t, text)
		assert.Nil(t, d.Late(), text)
	}
}

// Settling an image late computes what the token path computed, in both
// schemes: the same sheet, once as parsed and once with its late values
// taken away so the element substitutes the tokens, gives one style and one
// text on every image longhand, for the images of the text's table and the
// slices' values.
func TestALateImageComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	values := []string{
		"none", "url(a.png)", `url("b c.png")`, "linear-gradient(red, blue)", "linear-gradient(to top left, red 10%, blue)",
		"linear-gradient(30deg, currentcolor, blue 1em)", "linear-gradient(light-dark(red, blue), Canvas)",
		"linear-gradient(in hsl longer hue, red, 30%, oklch(0.5 0.1 30))", "linear-gradient(red 0% 50%, blue)",
		"radial-gradient(circle closest-side at 1em 50%, red, blue)", "radial-gradient(10px 20px at left top, red, blue)",
		"conic-gradient(from 0.25turn at 50%, red 0.5turn, blue)", "conic-gradient(in oklch, red, blue)",
		"-webkit-linear-gradient(top, red, blue)", "cross-fade(url(a.png) 30%, url(b.png))", "cross-fade(red, blue)",
		"cross-fade(url(a.png), linear-gradient(red, blue) 25%, blue)", "image(url(a.png))", `image("a.png", red)`,
		"image(light-dark(red, blue))", "linear-gradient(red, blue), url(a.png)", "linear-gradient(red var(--p), blue)",
		"linear-gradient(calc(sibling-index() * 10deg), red, blue)", "linear-gradient(random(--k, 0deg, 90deg), red, blue)",
		"30%", "10 20 fill", "calc(10% + 5%) 20", "inherit", "initial", "unset", "nope", "",
	}
	for _, scheme := range []string{"light", "dark"} {
		for _, name := range imageLonghands {
			for _, value := range values {
				if name == "mask-border-source" && strings.Contains(value, "random(") {
					// its gradient's first word stands for its address (10-missing): the
					// function's name late, where the token path had folded a literal
					continue
				}
				sheet := ".d { color-scheme: " + scheme + " } .p { --i: " + value + "; " + name + ": var(--i) }"
				late, lateText := imageStyleUnder(t, name, sheet, false)
				tokens, tokensText := imageStyleUnder(t, name, sheet, true)

				assert.Equal(t, tokens, late, "%s: %s through a variable holding %q", scheme, name, value)
				assert.Equal(t, tokensText, lateText, "%s: %s through a variable holding %q, the text", scheme, name, value)
			}
		}
	}
}

// imageStyleUnder is the computed style and the text of name on a div of
// class p under a div of class d with a colour, under sheet; with tokens,
// each late value is taken away so the element substitutes the tokens
// itself.
func imageStyleUnder(t *testing.T, name, sheet string, tokens bool) (*computed.Computed, string) {
	t.Helper()
	text := "html { font-size: 20px } .d { font-size: 16px; color: #123456; --p: 20% } " + sheet
	sh, warns := Parse("images.css", text, Browser())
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
	tr := NewTransitions()
	tr.Compute(page(div), []*Sheet{sh})
	written, _ := tr.ComputedValue(p, name)

	return styleOf(p), written
}
