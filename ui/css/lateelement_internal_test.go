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

// elementLonghands are the longhands of the element built with onElement
// that settle late: every one but the coloured ones (text-shadow,
// box-shadow, filter, backdrop-filter), which keep the token path.
//
//nolint:gochecknoglobals // a test corpus
var elementLonghands = []string{
	"float", "clear", "flex-line-count", "flex-grow", "flex-shrink", "order", "column-count", "-webkit-box-flex",
	"orphans", "widows", "grid-auto-columns", "grid-auto-rows", "fit-tolerance",
	"grid-column-start", "grid-column-end", "grid-row-start", "grid-row-end",
	"font-weight", "font-stretch", "line-height", "font-size-adjust", "hyphenate-limit-chars", "hyphenate-limit-lines",
	"letter-spacing", "word-spacing", "baseline-shift", "tab-size",
	"clip-path", "border-shape", "shape-outside", "offset-path", "offset-position", "offset-anchor", "offset-rotate",
	"shape-image-threshold", "clip", "-webkit-text-stroke-width", "text-emphasis-style", "text-decoration-thickness",
	"object-position", "object-view-box",
	"border-image-width", "border-image-outset", "-webkit-mask-box-image-width", "-webkit-mask-box-image-outset",
	"mask-border-width", "mask-border-outset",
	"outline-width", "outline-offset", "opacity", "transform", "perspective-origin", "translate", "rotate", "scale",
	"border-top-left-radius", "border-top-right-radius", "border-bottom-right-radius", "border-bottom-left-radius",
}

// colouredElementLonghands are the longhands of onElement that take
// colours: the token path rewrites their value in the element's scheme, so
// they are not late until that is done as the images do it.
//
//nolint:gochecknoglobals // a test corpus
var colouredElementLonghands = []string{"text-shadow", "box-shadow", "filter", "backdrop-filter"}

// Every longhand of the element read through variables settles late, as
// width does, but the coloured ones; a plain value is not late.
func TestALonghandOfTheElementReadThroughVariablesIsLateAtParse(t *testing.T) {
	t.Parallel()

	for _, name := range elementLonghands {
		require.NotNil(t, props[name].late, name)
		d := declaration(t, name+": var(--v)")
		assert.NotNil(t, d.Late(), name)
		_, read := d.Specified()
		assert.False(t, read, name)
	}
	for _, name := range colouredElementLonghands {
		require.NotNil(t, props[name].late, name)
		d := declaration(t, name+": var(--v)")
		assert.Nil(t, d.Late(), "%s: a coloured longhand keeps the token path", name)
	}
	for _, text := range []string{
		"opacity: 0.5",
		"transform: rotate(10deg)",
		"line-height: calc(attr(data-l type(<number>)) * 2)",
		"opacity: --half(var(--v))",
		"rotate: if(style(--x): 10deg; else: var(--v))",
	} {
		d := declaration(t, text)
		assert.Nil(t, d.Late(), text)
	}
}

// Settling a longhand of the element late computes what the token path
// computed: the same sheet, once as parsed and once with its late values
// taken away so the element substitutes the tokens, gives one style, on
// every longhand and the values it may take through a variable.
func TestALateLonghandOfTheElementComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	values := []string{
		"0", "1", "0.5", "3", "-1", "2em", "10%", "10deg", "normal", "none", "auto", "bold", "left", "both",
		"1 2", "left top", "rotate(10deg) scale(2)", "circle(50%)", "underline", "calc(1 + 2)",
		"calc(sibling-index() * 2)", "calc(sibling-index() * 1px)", "random(--k, 1, 10)", "random(--k, 1px, 10px)",
		"inherit", "initial", "nope", "", "env(nope, 7px)", "1px 2px 3px 4px", "span 2", "path('M 0 0 L 10 10')",
	}
	for _, name := range elementLonghands {
		for _, value := range values {
			if randomNumberQuirk[name] && strings.HasPrefix(value, "random(--k, 1,") {
				continue
			}
			sheet := ".p { --v: " + value + "; " + name + ": var(--v) }"
			late := elementStyleUnder(t, sheet, false)
			tokens := elementStyleUnder(t, sheet, true)

			assert.Equal(t, tokens, late, "%s through a variable holding %q", name, value)
		}
	}
}

// randomNumberQuirk are the longhands where the token path read a random()
// number otherwise than the maths do: it folded the function to a literal,
// which the weight reader rounds (TestARandomNumberOnTheElementIsTheMaths).
//
//nolint:gochecknoglobals // a test corpus
var randomNumberQuirk = map[string]bool{"font-weight": true}

// A random() number settled late is the maths' number: a font weight keeps
// its fraction, where the token path's literal was rounded; a border
// image's width is that many border widths on both paths, the maths of
// numbers read as a number is (numberMaths), calc(2) too.
func TestARandomNumberOnTheElementIsTheMaths(t *testing.T) {
	t.Parallel()

	sheet := `.p { --v: random(fixed 0.5, 1, 10); font-weight: var(--v); border-image-width: var(--v);
		mask-border-outset: calc(1 + 1) }`
	late := elementStyleUnder(t, sheet, false)
	tokens := elementStyleUnder(t, sheet, true)

	assert.Equal(t, float32(5.5), late.Font.Weight)
	assert.Equal(t, float32(6), tokens.Font.Weight, "the token path's literal, rounded")
	times := computed.ImageWidth{Kind: computed.WidthTimes, V: 5.5}
	assert.Equal(t, times, late.OwnRare().BorderImageWidth.Top)
	assert.Equal(t, times, tokens.OwnRare().BorderImageWidth.Top)
	twice := computed.ImageWidth{Kind: computed.WidthTimes, V: 2}
	assert.Equal(t, twice, late.OwnRare().MaskBorder.Outset.Top, "calc(2) is two border widths")

	bounded := elementStyleUnder(t, `.p { --i: calc(infinity); --n: calc(-1);
		border-image-width: var(--i); border-image-outset: var(--n) }`, false)
	capped := computed.ImageWidth{Kind: computed.WidthTimes, V: computed.MaxLength}
	assert.Equal(t, capped, bounded.OwnRare().BorderImageWidth.Top, "infinity border widths: the cap of lengths")
	none := computed.ImageWidth{Kind: computed.WidthTimes, V: 0}
	assert.Equal(t, none, bounded.OwnRare().BorderImageOutset.Top, "a negative count is none")
}

// elementStyleUnder is the computed style of a div of class p, the second
// of three in a parent with a font size, under sheet; with tokens, each
// late value is taken away so the element substitutes the tokens itself.
func elementStyleUnder(t *testing.T, sheet string, tokens bool) *computed.Computed {
	t.Helper()
	text := "html { font-size: 20px } .d { font-size: 16px; line-height: 1.5 } " + sheet
	sh, warns := Parse("element.css", text, Browser())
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
	p.SetAttr("data-l", "2")
	div := el(dom.Div, "d", "d")
	div.Append(el(dom.Div, "a"), p, el(dom.Div, "b"))
	Compute(page(div), []*Sheet{sh})

	return styleOf(p)
}
