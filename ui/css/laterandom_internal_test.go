package css

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// A width holding random() settles late, where the token path worked it out
// before: the term keeps the key, the element gives its number.
func TestAWidthHoldingARandomIsLateAtParse(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"width: random(--k, 1px, 2px)",
		"width: random(1em, 2em)",
		"width: var(--w) random(--k, 1px, 2px)",
		"width: calc(random(1px, 2px) * sibling-index())",
	} {
		d := declaration(t, text)
		assert.NotNil(t, d.Late(), text)
		_, read := d.Specified()
		assert.False(t, read, text)
	}
}

// A late random() draws the number the token path draws for the same key:
// a width settled late and a height worked out on the tokens agree, and a
// named key is shared by the elements, as before.
func TestALateRandomDrawsTheNumberTheTokenPathDraws(t *testing.T) {
	t.Parallel()

	widths := widthsAndHeightsUnder(t, `
		#a, #b { width: random(--k, 10px, 100px); height: random(--k, 10px, 100px) }
		#c { width: random(property-scoped, 10px, 100px) }
		#d { width: random(property-scoped, 10px, 100px) }
	`, "a", "b", "c", "d")

	assert.Equal(t, widths["a"].height, widths["a"].width, "the late width and the token path's height agree")
	assert.Equal(t, widths["a"].width, widths["b"].width, "a name alone: shared everywhere")
	assert.Equal(t, widths["c"].width, widths["d"].width, "property-scoped: shared by the elements")
	assert.InDelta(t, 55, widths["a"].width.Px, 45, "between the bounds")
}

// A random() keyed to the element differs from one element to the next, and
// from one property to the next unless element-scoped.
func TestALateRandomKeyedToTheElementIsTheElementsOwn(t *testing.T) {
	t.Parallel()

	sizes := widthsAndHeightsUnder(t, `
		#a, #b { width: random(1px, 100px); height: random(1px, 100px) }
		#c, #d { width: random(element-scoped, 1px, 100px); height: random(element-scoped, 1px, 100px) }
	`, "a", "b", "c", "d")

	assert.NotEqual(t, sizes["a"].width, sizes["b"].width, "no key: one element's differs from another's")
	assert.NotEqual(t, sizes["a"].width, sizes["a"].height, "no key: one property's from another's")
	assert.Equal(t, sizes["c"].width, sizes["c"].height, "element-scoped: shared by the element's properties")
	assert.NotEqual(t, sizes["c"].width, sizes["d"].width, "element-scoped: not by another element")
}

// A random() without a key draws the same number written in the declaration and
// brought in by a variable, under the property's name as written, and it is the
// number the computed value says.
func TestALateRandomWithoutAKeyIsKeyedAsOneWrittenInPlace(t *testing.T) {
	t.Parallel()

	for _, property := range []string{
		"width", "inline-size", "text-indent", "padding", "margin-inline", "grid-template-columns", "column-rule-width",
	} {
		t.Run(property, func(t *testing.T) {
			t.Parallel()
			written := randomUnder(t, property, property+": random(1px, 500px)")
			brought := randomUnder(t, property, "--v: random(1px, 500px); "+property+": var(--v)")
			fallenBack := randomUnder(t, property, property+": var(--none, random(1px, 500px))")

			assert.Equal(t, written, brought, "through a variable")
			assert.Equal(t, written, fallenBack, "through a fallback")
		})
	}
}

// A longhand that keeps no maths reads the number a random() draws on the element:
// a time, a count, an easing, a colour, lines and a track's repetitions.
func TestALateRandomIsDrawnWhereNoMathsAreKept(t *testing.T) {
	t.Parallel()
	sheet, warns := Parse("random.css", `
		@keyframes go { to { left: 9px } }
		#a, #b {
			--count: random(1, 500);
			animation: go;
			animation-duration: random(1s, 500s);
			animation-iteration-count: var(--count);
			animation-timing-function: steps(random(2, 5, 1));
			column-rule-color: rgb(random(100, 200) 0 0);
			line-clamp: random(2, 5, 1);
			grid-template-columns: repeat(random(2, 5, 1), 10px);
		}
	`)
	require.Empty(t, warns)
	a, b := el(dom.Div, "a"), el(dom.Div, "b")
	cascade.Compute(page(a, b), []*Sheet{sheet})

	style, other := styleOf(a), styleOf(b)
	require.Len(t, style.Animations, 1)
	require.Len(t, other.Animations, 1)
	animation := style.Animations[0]
	assert.InDelta(t, 250, animation.Duration, 249)
	assert.InDelta(t, 250, animation.Iterations, 249)
	assert.InDelta(t, 3.5, animation.Easing.Steps, 1.5)
	assert.NotZero(t, style.ColumnRuleColor.R)
	assert.InDelta(t, 3.5, style.LineClamp, 1.5)
	assert.InDelta(t, 3.5, style.Columns[0].Count*len(style.Columns), 1.5)
	assert.NotEqual(t, animation.Duration, other.Animations[0].Duration, "each element draws its own")
}

// The number a random() draws is written with its unit once.
func TestADrawnDimensionIsWrittenWithOneUnit(t *testing.T) {
	t.Parallel()

	for declaration, want := range map[string]string{
		"width: round(random(fixed 0.5, 1px, 4px), 1px)": "round(2.5px, 1px)",
		"animation-delay: random(fixed 0.5, 1s, 4s)":     "2.5s",
	} {
		property, _, _ := strings.Cut(declaration, ":")
		assert.Equal(t, want, randomUnder(t, property, declaration).said, declaration)
	}
}

// randomDrawn is what a declaration of a random() gives an element: its styles,
// and what the inspector says of the property.
type randomDrawn struct {
	size    computed.Size[computed.Length]
	indent  computed.Length
	padding computed.Sides[computed.Length]
	margin  computed.Sides[computed.Length]
	grid    *computed.Grid
	rule    float32
	said    string
}

func randomUnder(t *testing.T, property, declarations string) randomDrawn {
	t.Helper()
	sheet, warns := Parse("random.css", "#x { "+declarations+" }")
	require.Empty(t, warns)
	n := el(dom.Div, "x")
	transitions := cascade.NewTransitions()
	transitions.Compute(page(n), []*Sheet{sheet})

	style := styleOf(n)
	said, _ := Inspect(transitions.Element(n)).ComputedValue(property)

	return randomDrawn{
		size:    style.Size,
		indent:  style.TextIndent,
		padding: style.Padding,
		margin:  style.Margin,
		grid:    style.Grid,
		rule:    style.ColumnRuleWidth,
		said:    said,
	}
}

// The bounds of a late random() are worked out in the element's units
// before their order is known: 2em to 1em is 2em, the minimum.
func TestALateRandomOfRelativeBoundsIsDrawnInTheElementsUnits(t *testing.T) {
	t.Parallel()

	widths := widthsUnder(t, `
		#a { font-size: 16px; width: random(2em, 1em) }
		#b { font-size: 10px; width: random(--k, 1em, 2em) }
		#c { font-size: 20px; width: random(--k, 1em, 2em) }
	`, "a", "b", "c")

	assert.Equal(t, float32(32), widths["a"].Px)
	assert.InDelta(t, widths["b"].Px*2, widths["c"].Px, 1e-3, "one number, each element's font")
}

// A late random() of percentages is a percentage; mixed with lengths it is
// the minimum plus the number of the way to the maximum, a sum layout
// finishes, as the token path had it (randomBetween).
func TestALateRandomOfPercentagesWaitsForWhatTheyStandFor(t *testing.T) {
	t.Parallel()

	widths := widthsUnder(t, `
		#a { width: random(fixed 0.5, 10%, 50%) }
		#b { width: random(fixed 0.5, 10px, 50%) }
		#c { width: random(--k, 10px, 50%); height: random(--k, 10px, 50%) }
	`, "a", "b", "c")

	a := widths["a"]
	assert.True(t, a.IsPercent)
	assert.Equal(t, float32(30), a.Percent)

	b := widths["b"]
	assert.True(t, b.IsPercent)
	assert.Equal(t, float32(5), b.Px, "half of 10px")
	assert.Equal(t, float32(25), b.Percent, "half of 50%")

	c := widths["c"]
	assert.True(t, c.IsPercent, "a key answered by the element, then the same sum")
	assert.InDelta(t, 10*(1-c.Percent/50), c.Px, 1e-3, "n of the way from 10px to 50%: (1 - n) 10px + n 50%")
}

// A step over a range only layout knows, a length to a percentage, is
// refused as the token path refused it (randomBetween), keyed or not: the
// declaration is invalid and the width stays auto. A step over a range in
// the element's units counts once they are known.
func TestALateRandomsStepOverARangeOnlyLayoutKnowsIsRefused(t *testing.T) {
	t.Parallel()

	widths := widthsUnder(t, `
		#a { width: random(10px, 50%, 5px) }
		#b { width: random(--k, 10px, 50%, 5px) }
		#c { width: random(element-scoped, 10px, 50%, 5px) }
		#d { font-size: 16px; width: random(fixed 0.5, 1em, 3em, 1em) }
		#e { font-size: 16px; width: random(--k, 1em, 3em, 1em) }
	`, "a", "b", "c", "d", "e")

	for _, id := range []string{"a", "b", "c"} {
		assert.Equal(t, computed.Auto, widths[id].Kind, id)
	}
	assert.Equal(t, float32(32), widths["d"].Px, "16px to 48px in steps of 16px, halfway: 32px")
	assert.Contains(t, []float32{16, 32, 48}, widths["e"].Px, "one of the three steps")
}

type widthAndHeight struct {
	width, height computed.Length
}

// widthsAndHeightsUnder are the widths and heights of the divs with the
// given ids under sheet.
func widthsAndHeightsUnder(t *testing.T, sheet string, ids ...string) map[string]widthAndHeight {
	t.Helper()
	sh, warns := Parse("late.css", sheet, Browser())
	require.Empty(t, warns)
	divs := make([]*dom.Node, len(ids))
	for i, id := range ids {
		divs[i] = el(dom.Div, id)
	}
	cascade.Compute(page(divs...), []*Sheet{sh})

	sizes := map[string]widthAndHeight{}
	for i, id := range ids {
		size := styleOf(divs[i]).Size
		sizes[id] = widthAndHeight{width: size.Width, height: size.Height}
	}

	return sizes
}
