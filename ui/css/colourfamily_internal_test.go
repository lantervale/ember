package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

// A colour declaration reads once, at parse: a colour, currentcolor, auto
// where the longhand takes it, light-dark() and a system colour in both
// schemes; what the element alone can change is not read.
func TestAColourDeclarationReadsOnceAtParse(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		text string
		kind colourKind
	}{
		{"color: red", colourPlain},
		{"background-color: rgb(from red r g b / 50%)", colourPlain},
		{"background-color: rgb(from currentcolor r g b / 50%)", colourWritten},
		{"border-top-color: currentcolor", colourCurrent},
		{"accent-color: auto", colourAuto},
		{"caret-color: CurrentColor", colourCurrent},
		{"outline-color: light-dark(red, blue)", colourWritten},
		{"text-decoration-color: Canvas", colourWritten},
	} {
		d := declaration(t, c.text)
		value, read := d.Specified()
		require.True(t, read, c.text)
		specified, ok := value.(specifiedColour)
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
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300, ForcedColors: true})
	tr.Compute(root, []*Sheet{sheet(t, src)})

	assert.Equal(t, hex("#000"), styleOf(l).Color)
	assert.Equal(t, hex("#fff"), styleOf(l).Background)
	assert.Equal(t, hex("#fff"), styleOf(d).Color)
	assert.Equal(t, hex("#121212"), styleOf(d).Background)
}

// Placing what a colour declaration read computes as reading it on the
// element did: the colour, its currentcolor bit and auto's flag.
func TestPlacingAColourReadComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `color: rgb(from #663399 r g b / 0.5); border-top-color: currentcolor; outline-color: #f00;
accent-color: auto; caret-color: currentcolor; background-color: light-dark(white, black)`
	placed := computedOf(t, decls)

	fresh := sheet(t, "p { "+decls+" }")
	for i := range fresh.Rules[0].Declarations() {
		d := &fresh.Rules[0].Declarations()[i]
		*d = rules.NewDeclaration(rules.Parts{Name: d.Name(), Source: d.Source()})
	}
	p := el(dom.P, "p")
	root := page(p)
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{fresh})
	read := styleOf(p)

	assert.Equal(t, read.Color, placed.Color)
	assert.Equal(t, read.BorderColor.Top, placed.BorderColor.Top)
	assert.Equal(t, read.OutlineColor, placed.OutlineColor)
	assert.Equal(t, read.CurrentColor, placed.CurrentColor)
	assert.Equal(t, read.AccentAuto, placed.AccentAuto)
	assert.Equal(t, read.CaretColor, placed.CaretColor)
	assert.Equal(t, read.Background, placed.Background)
	assert.True(t, placed.CurrentColor&computed.BorderTopCurrent != 0, "the border's currentcolor bit")
	assert.True(t, placed.CurrentColor&computed.CaretCurrent != 0, "the caret's currentcolor bit")
	assert.True(t, placed.CurrentColor&computed.OutlineCurrent == 0, "the outline is a colour")
	assert.True(t, placed.AccentAuto)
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
		tr := NewTransitions()
		tr.SetMedia(Media{Width: 400, Height: 300})
		tr.Compute(root, []*Sheet{sheet(t, src)})

		assert.Equal(t, hex("#00f"), styleOf(inner).BorderColor.Top, "dark %v: the child's own colour", dark)
	}
}

// An initial value the element decides, placed from what was read once, computes
// as its word does on the element: currentcolor, and color's canvastext.
func TestAnInitialValueOfTheElementComputesAsItsWordDoes(t *testing.T) {
	t.Parallel()
	placed := 0
	for i := range longhands {
		l := &longhands[i]
		if l.initial == nil {
			continue
		}
		initial := componentsOf(properties[l.name].initial)
		byWord := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 16, rem: 16}
		byValue := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 16, rem: 16}
		byWord.c.Color, byValue.c.Color = hex("#abc"), hex("#abc")

		l.prop.readAndPlace(byWord, initial)
		l.prop.place(byValue, l.initial)

		assert.Equal(t, byWord.c, byValue.c, l.name)
		placed++
	}
	assert.Greater(t, placed, 5, "the described colour longhands with a currentcolor initial")
}
