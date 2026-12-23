package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

func TestABorderWidthIsAWordOrALengthReadThenResolved(t *testing.T) {
	x := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 10, rem: 16}

	w, ok := readBorderWidth(component(t, "border-top-width: Thin"))
	require.True(t, ok)
	assert.Equal(t, specifiedBorderWidth{word: lineWidthThin}, w, "a word, no length")
	assert.InDelta(t, 1, x.resolveBorderWidth(w), 1e-6)
	w, _ = readBorderWidth(component(t, "border-top-width: medium"))
	assert.InDelta(t, 3, x.resolveBorderWidth(w), 1e-6)
	w, _ = readBorderWidth(component(t, "border-top-width: thick"))
	assert.InDelta(t, 5, x.resolveBorderWidth(w), 1e-6)

	w, ok = readBorderWidth(component(t, "border-top-width: 0.5em"))
	require.True(t, ok)
	assert.Equal(t, lineWidthLength, w.word)
	assert.InDelta(t, 5, x.resolveBorderWidth(w), 1e-6, "an em on the element")
	w, _ = readBorderWidth(component(t, "border-top-width: calc(1px + 2px)"))
	assert.InDelta(t, 3, x.resolveBorderWidth(w), 1e-6)

	_, ok = readBorderWidth(items(componentsOf("wide"))[0])
	assert.False(t, ok, "a word that is no line width")
}

func TestABorderStyleReadsItsWordAndTheHiddenMark(t *testing.T) {
	s, ok := readBorderStyle(component(t, "border-top-style: Hidden"))
	require.True(t, ok)
	assert.Equal(t, specifiedBorderStyle{style: computed.BorderNone, hidden: true}, s)
	s, ok = readBorderStyle(component(t, "border-top-style: solid"))
	require.True(t, ok)
	assert.Equal(t, specifiedBorderStyle{style: computed.BorderSolid}, s)
	_, ok = readBorderStyle(items(componentsOf("wavy"))[0])
	assert.False(t, ok)

	x := &ctx{c: computed.Blank(), parent: computed.Blank()}
	bottom := describedBorderStyle(2)
	bottom.store(x.c, bottom.resolve(x, specifiedBorderStyle{hidden: true}))
	assert.Equal(t, computed.BorderNone, x.c.BorderStyle.Bottom)
	assert.True(t, x.c.BorderHidden.Bottom, "the side's mark stored beside the style")
	assert.False(t, x.c.BorderHidden.Top)
	bottom.store(x.c, bottom.resolve(x, specifiedBorderStyle{style: computed.BorderDouble}))
	assert.Equal(t, computed.BorderDouble, x.c.BorderStyle.Bottom)
	assert.False(t, x.c.BorderHidden.Bottom, "cleared by a later style")
}

func TestTheBorderSidesReadOnceAtParse(t *testing.T) {
	texts := []string{"border-top-width: thin", "border-right-width: 2px", "border-bottom-width: 0.5em",
		"border-left-width: calc(1px + 1px)", "border-top-style: hidden", "border-right-style: solid",
		"border-bottom-style: double", "border-left-style: none"}
	for _, text := range texts {
		d := declaration(t, text)
		value, read := d.Specified()
		assert.True(t, read, text)
		assert.NotNil(t, value, text)
	}
}

// Placing what the border sides read computes as reading on the element did:
// the words in pixels, the lengths on the element, the hidden mark beside the
// style.
func TestPlacingTheBorderSidesComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `font-size: 20px; border-top-width: thick; border-right-width: 0.5em; border-bottom-width: calc(1px + 2px);
border-left-width: thin; border-top-style: hidden; border-right-style: solid; border-bottom-style: double;
border-left-style: dashed`
	placed := computedOf(t, decls)

	fresh := sheet(t, "p { "+decls+" }")
	for i := range fresh.Rules[0].Declarations() {
		decl := &fresh.Rules[0].Declarations()[i]
		*decl = rules.NewDeclaration(rules.Parts{Name: decl.Name(), Source: decl.Source()})
	}
	p := el(dom.P, "p")
	root := page(p)
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{fresh})
	read := styleOf(p)

	assert.Equal(t, computed.Sides[float32]{Top: 5, Right: 10, Bottom: 3, Left: 1}, placed.BorderWidth)
	assert.Equal(t, computed.Sides[computed.BorderStyle]{Top: computed.BorderNone, Right: computed.BorderSolid,
		Bottom: computed.BorderDouble, Left: computed.BorderDashed}, placed.BorderStyle)
	assert.Equal(t, computed.Sides[bool]{Top: true}, placed.BorderHidden)

	assert.Equal(t, read.BorderWidth, placed.BorderWidth)
	assert.Equal(t, read.BorderStyle, placed.BorderStyle)
	assert.Equal(t, read.BorderHidden, placed.BorderHidden)
}

// A border style inherited by the keyword brings its hidden mark along.
func TestABorderStyleInheritedKeepsItsHiddenMark(t *testing.T) {
	t.Parallel()

	src := "#o { border-top-style: hidden; border-left-style: dotted }\n" +
		"#i { border-top-style: inherit; border-left-style: inherit }"
	inner := el(dom.P, "p")
	inner.SetAttr("id", "i")
	outer := el(dom.Div, "div")
	outer.SetAttr("id", "o")
	outer.Append(inner)
	root := page(outer)
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{sheet(t, src)})

	style := styleOf(inner)
	assert.Equal(t, computed.Sides[bool]{Top: true}, style.BorderHidden)
	assert.Equal(t, computed.BorderNone, style.BorderStyle.Top)
	assert.Equal(t, computed.BorderDotted, style.BorderStyle.Left)
}
