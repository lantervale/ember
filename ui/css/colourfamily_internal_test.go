package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

// A colour declaration reads once, at parse: a colour, currentcolor, auto
// where the longhand takes it, light-dark() and a system colour in both
// schemes; what the element alone can change is not read.
func TestAColourDeclarationReadsOnceAtParse(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		text string
		kind values.ColourKind
	}{
		{"color: red", values.ColourPlain},
		{"background-color: rgb(from red r g b / 50%)", values.ColourPlain},
		{"background-color: rgb(from currentcolor r g b / 50%)", values.ColourWritten},
		{"border-top-color: currentcolor", values.ColourCurrent},
		{"accent-color: auto", values.ColourAuto},
		{"caret-color: CurrentColor", values.ColourCurrent},
		{"outline-color: light-dark(red, blue)", values.ColourWritten},
		{"text-decoration-color: Canvas", values.ColourWritten},
	} {
		d := declaration(t, c.text)
		value, read := d.Specified()
		require.True(t, read, c.text)
		specified, ok := value.(values.ColourValue)
		require.True(t, ok, c.text)
		assert.Equal(t, c.kind, specified.Kind, c.text)
	}
	for _, text := range []string{"color: var(--c)", "color: inherit", "background-color: rgb(from var(--c) r g b)"} {
		d := declaration(t, text)
		_, read := d.Specified()
		assert.False(t, read, text)
	}
}

// A system colour read once at parse is worked out in the used scheme of
// each element it is placed on: dark where color-scheme on an inner
// element says so, light outside it.
func TestASystemColourReadOnceFollowsColorSchemeOfAnInnerElement(t *testing.T) {
	t.Parallel()

	src := `p { color: CanvasText; background-color: Canvas; border-top-color: light-dark(#100, #200) }
#d { color-scheme: dark }`
	l, d := el(dom.P, "l"), el(dom.P, "d")
	schemeOf(t, src, false, l, d)

	assert.Equal(t, hex("#000"), styleOf(l).Color)
	assert.Equal(t, hex("#fff"), styleOf(l).Background)
	assert.Equal(t, hex("#100"), styleOf(l).BorderColor.Top)
	assert.Equal(t, hex("#fff"), styleOf(d).Color)
	assert.Equal(t, hex("#121212"), styleOf(d).Background)
	assert.Equal(t, hex("#200"), styleOf(d).BorderColor.Top)
}

// A system colour under forced-colors is read once too, and worked out in
// each element's scheme: the forced-colors rules of a sheet apply as any
// rule, the scheme of the element deciding the colour.
func TestASystemColourUnderForcedColoursIsItsSchemes(t *testing.T) {
	t.Parallel()

	src := `p { color: red; background-color: blue }
@media (forced-colors: active) { p { color: CanvasText; background-color: Canvas } }
#d { color-scheme: dark }`
	l, d := el(dom.P, "l"), el(dom.P, "d")
	root := page(l, d)
	tr := cascade.NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300, ForcedColors: true})
	tr.Compute(root, []*Sheet{sheet(t, src)})

	assert.Equal(t, hex("#000"), styleOf(l).Color)
	assert.Equal(t, hex("#fff"), styleOf(l).Background)
	assert.Equal(t, hex("#fff"), styleOf(d).Color)
	assert.Equal(t, hex("#121212"), styleOf(d).Background)
}

// markedColour is a colour that keeps, on the style, whether it is the
// element's own: its field of CurrentColor.
type markedColour struct {
	mark   computed.CurrentColorFields
	stored func(*computed.Computed) color.Color
}

func markedColours() map[string]markedColour {
	return map[string]markedColour{
		"border-top-color": {
			mark:   computed.BorderTopCurrent,
			stored: func(c *computed.Computed) color.Color { return c.BorderColor.Top },
		},
		"border-right-color": {
			mark:   computed.BorderRightCurrent,
			stored: func(c *computed.Computed) color.Color { return c.BorderColor.Right },
		},
		"border-bottom-color": {
			mark:   computed.BorderBottomCurrent,
			stored: func(c *computed.Computed) color.Color { return c.BorderColor.Bottom },
		},
		"border-left-color": {
			mark:   computed.BorderLeftCurrent,
			stored: func(c *computed.Computed) color.Color { return c.BorderColor.Left },
		},
		"outline-color": {
			mark:   computed.OutlineCurrent,
			stored: func(c *computed.Computed) color.Color { return c.OutlineColor },
		},
		"text-decoration-color": {
			mark:   computed.DecorationCurrent,
			stored: func(c *computed.Computed) color.Color { return c.TextDecoration.Color },
		},
		"text-emphasis-color": {
			mark:   computed.EmphasisCurrent,
			stored: func(c *computed.Computed) color.Color { return c.EmphasisColor },
		},
		"column-rule-color": {
			mark:   computed.ColumnRuleCurrent,
			stored: func(c *computed.Computed) color.Color { return c.ColumnRuleColor },
		},
		"row-rule-color": {
			mark:   computed.RowRuleCurrent,
			stored: func(c *computed.Computed) color.Color { return c.RowRuleColor },
		},
		"-webkit-text-stroke-color": {
			mark:   computed.StrokeCurrent,
			stored: func(c *computed.Computed) color.Color { return c.TextStroke.Color },
		},
	}
}

func TestAColourKeepsWhetherItIsTheElements(t *testing.T) {
	t.Parallel()

	for name, colour := range markedColours() {
		style := resolvedOn(t, cascade.Element{}, "color: #abc; "+name+": red")
		assert.Equal(t, hex("red"), colour.stored(style), name)
		assert.Zero(t, style.CurrentColor&colour.mark, "%s: a colour of its own", name)
		assert.Equal(t, hex("red"), colour.stored(inheriting(t, style, name)), "%s, inherited", name)

		for _, value := range []string{"currentcolor", "light-dark(currentcolor, red)", "initial"} {
			own := resolvedOn(t, cascade.Element{Parent: style}, "color: #abc; "+name+": "+value)

			assert.Equal(t, hex("#abc"), colour.stored(own), "%s: %s", name, value)
			assert.NotZero(t, own.CurrentColor&colour.mark, "%s: %s", name, value)

			child := inheriting(t, own, name)
			assert.NotZero(t, child.CurrentColor&colour.mark, "%s: %s, inherited", name, value)
		}
	}
}

func TestAColourThatMayBeAutoKeepsItsFlag(t *testing.T) {
	t.Parallel()
	auto := resolvedOn(t, cascade.Element{}, "accent-color: auto; caret-color: auto")
	assert.True(t, auto.AccentAuto)
	assert.True(t, auto.CaretAuto)
	assert.True(t, inheriting(t, auto, "accent-color").AccentAuto)

	own := resolvedOn(t, cascade.Element{Parent: auto}, "color: #abc; accent-color: red; caret-color: currentcolor")
	assert.False(t, own.AccentAuto)
	assert.False(t, own.CaretAuto)
	assert.Equal(t, hex("red"), own.AccentColor)
	assert.Equal(t, hex("#abc"), own.CaretColor)
	assert.Zero(t, own.CurrentColor&computed.AccentCurrent)
	assert.NotZero(t, own.CurrentColor&computed.CaretCurrent)

	child := resolvedOn(t, cascade.Element{Parent: own}, "accent-color: auto; accent-color: inherit")
	assert.False(t, child.AccentAuto)
	assert.Equal(t, hex("red"), child.AccentColor)

	backToAuto := resolvedOn(t, cascade.Element{Parent: own}, "caret-color: auto")
	assert.True(t, backToAuto.CaretAuto)
	assert.Zero(t, backToAuto.CurrentColor&computed.CaretCurrent, "auto is no colour of the element")
}

func TestAWrittenColourIsWorkedOutOnTheElement(t *testing.T) {
	t.Parallel()
	style := resolvedOn(t, cascade.Element{},
		"color: rgb(from #663399 r g b / 0.5); background-color: light-dark(white, black)")
	half := hex("#639")
	half.A = 0.5
	assert.Equal(t, half, style.Color)
	assert.Equal(t, hex("white"), style.Background)

	dark := resolvedOn(t, cascade.Element{}, "color-scheme: dark; background-color: light-dark(white, black)")
	assert.Equal(t, hex("black"), dark.Background)
	assert.Equal(t, hex("black"), inheriting(t, dark, "background-color").Background)
}

// color's currentcolor is the parent's colour, and its initial value the
// scheme's.
func TestColorOfTheElementIsItsParents(t *testing.T) {
	t.Parallel()
	parent := resolvedOn(t, cascade.Element{}, "color: red")

	own := resolvedOn(t, cascade.Element{Parent: parent}, "color: currentcolor")
	assert.Equal(t, hex("red"), own.Color)
	assert.True(t, own.ColorInherited)

	light := resolvedOn(t, cascade.Element{Parent: parent}, "color: initial")
	assert.Equal(t, hex("black"), light.Color)
	assert.False(t, light.ColorInherited)

	dark := resolvedOn(t, cascade.Element{Parent: parent}, "color-scheme: dark; color: initial")
	assert.Equal(t, hex("white"), dark.Color)
}

// color placed from what it read notes whether it is the parent's colour,
// as it did when read on the element.
func TestAPlacedColorNotesWhetherItIsTheParents(t *testing.T) {
	t.Parallel()

	assert.True(t, computedOf(t, "color: currentcolor").ColorInherited)
	assert.False(t, computedOf(t, "color: red").ColorInherited)
	assert.True(t, computedOf(t, "color: inherit").ColorInherited)
	assert.False(t, computedOf(t, "color: initial").ColorInherited)
}

// currentcolor inside light-dark() keeps its mark, so a child inheriting the
// longhand draws its own colour, as it does for the bare keyword.
func TestCurrentColorInsideLightDarkKeepsItsMark(t *testing.T) {
	t.Parallel()

	for _, dark := range []bool{false, true} {
		src := "#o { color: #f00; border-top-color: light-dark(currentcolor, light-dark(currentcolor, currentcolor)) }\n" +
			"#i { color: #00f; border-top-color: inherit }"
		if dark {
			src = ":root { color-scheme: dark }\n" + src
		}
		inner := el(dom.P, "p")
		inner.SetAttr("id", "i")
		outer := el(dom.Div, "div")
		outer.SetAttr("id", "o")
		outer.Append(inner)
		root := page(outer)
		tr := cascade.NewTransitions()
		tr.SetMedia(Media{Width: 400, Height: 300})
		tr.Compute(root, []*Sheet{sheet(t, src)})

		assert.Equal(t, hex("#00f"), styleOf(inner).BorderColor.Top, "dark %v: the child's own colour", dark)
	}
}
