package css

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/internal/values"
)

func TestACornerShapeIsAKeywordOrASuperellipseReadThenResolved(t *testing.T) {
	x := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 10, rem: 16}

	s, ok := readCornerShape(component(t, "corner-top-left-shape: Squircle"))
	require.True(t, ok)
	assert.Equal(t, values.CornerShape{Exponent: 2, Plain: true}, s)
	assert.InDelta(t, 2, x.resolveCornerShape(s), 1e-6)
	s, _ = readCornerShape(component(t, "corner-top-left-shape: notch"))
	assert.True(t, math.IsInf(float64(x.resolveCornerShape(s)), -1))

	s, ok = readCornerShape(component(t, "corner-top-left-shape: superellipse(infinity)"))
	require.True(t, ok)
	assert.True(t, math.IsInf(float64(x.resolveCornerShape(s)), 1))
	s, _ = readCornerShape(component(t, "corner-top-left-shape: superellipse(-infinity)"))
	assert.True(t, math.IsInf(float64(x.resolveCornerShape(s)), -1))

	s, ok = readCornerShape(component(t, "corner-top-left-shape: superellipse(calc(1 + 0.5))"))
	require.True(t, ok)
	assert.False(t, s.Plain, "math waits for the element")
	assert.InDelta(t, 1.5, x.resolveCornerShape(s), 1e-6)
	s, _ = readCornerShape(component(t, "corner-top-left-shape: superellipse(-3)"))
	assert.InDelta(t, -3, x.resolveCornerShape(s), 1e-6)

	_, ok = readCornerShape(items(componentsOf("circle"))[0])
	assert.False(t, ok, "a word that is no corner shape")
}

func TestTheCornerShapesReadOnceAtParse(t *testing.T) {
	texts := []string{"corner-top-left-shape: round", "corner-top-right-shape: superellipse(2)",
		"corner-bottom-right-shape: superellipse(-infinity)", "corner-bottom-left-shape: superellipse(calc(2 * 2))"}
	for _, text := range texts {
		d := declaration(t, text)
		value, read := d.Specified()
		assert.True(t, read, text)
		assert.NotNil(t, value, text)
	}
}

// Placing what the corner shapes read computes as reading on the element
// did: the keywords' exponents, the infinities, the math worked out.
func TestPlacingTheCornerShapesComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `corner-top-left-shape: bevel; corner-top-right-shape: superellipse(calc(1 + 2));
corner-bottom-right-shape: superellipse(infinity); corner-bottom-left-shape: scoop`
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

	assert.InDelta(t, 0, placed.CornerShapes.TopLeft, 1e-6)
	assert.InDelta(t, 3, placed.CornerShapes.TopRight, 1e-6)
	assert.True(t, math.IsInf(float64(placed.CornerShapes.BottomRight), 1))
	assert.InDelta(t, -1, placed.CornerShapes.BottomLeft, 1e-6)

	assert.Equal(t, read.CornerShapes, placed.CornerShapes)
}
