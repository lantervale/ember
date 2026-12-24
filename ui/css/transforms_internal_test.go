package css

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

func TestATransformListIsReadThenResolvedOnTheElement(t *testing.T) {
	list := readTransformsOf(t, `translate(1em, 10%) rotate(0.5turn) matrix(1, 0, 0, 1, 2, 3) perspective(none)`)
	require.Len(t, list, 4)
	assert.Equal(t, fnTranslate, list[0].Name)
	assert.InDelta(t, 1, list[0].Args[0].Em, 1e-9, "its em waiting for the element")
	assert.InDelta(t, 10, list[0].Args[1].Pct, 1e-9)
	assert.Equal(t, []float32{1, 0, 0, 1, 2, 3}, list[2].Raw, "a matrix's plain numbers")
	assert.True(t, list[3].None, "perspective(none)")

	none, ok := readTransforms(items(componentsOf("none")))
	assert.True(t, ok)
	assert.Nil(t, none)

	style := resolvedOn(t, cascade.Element{},
		"font-size: 10px; transform: translate(1em, 10%) rotate(0.5turn) perspective(none) scaleZ(3)")
	out := style.Transform
	require.Len(t, out, 4)
	assert.Equal(t, computed.Translate, out[0].Kind)
	assert.InDelta(t, 10, out[0].X.Px, 1e-6, "1em of 10px")
	assert.InDelta(t, 10, out[0].Y.Percent, 1e-6)
	assert.InDelta(t, math.Pi, out[1].A[0], 1e-6, "half a turn in radians")
	assert.Equal(t, computed.TransformOp{Kind: computed.Perspective, X: computed.Px(0), Y: computed.Px(0)}, out[2])
	assert.InDelta(t, 2, out[3].Depth, 1e-6, "scaleZ(3) is a depth of 2")
}

func readTransformsOf(t *testing.T, text string) []values.TransformOp {
	t.Helper()

	list, ok := readTransforms(items(componentsOf(text)))
	require.True(t, ok)

	return list
}

func TestTheIndividualTransformsAreReadThenResolved(t *testing.T) {
	_, ok := readTranslation(items(componentsOf("1em 2px 3px")))
	require.True(t, ok)
	got := resolvedOn(t, cascade.Element{}, "font-size: 10px; translate: 1em 2px 3px").Translate
	assert.True(t, got.Set)
	assert.InDelta(t, 10, got.X.Px, 1e-6)
	assert.InDelta(t, 2, got.Y.Px, 1e-6)
	assert.InDelta(t, 3, got.Z, 1e-6)
	assert.Equal(t, computed.Translation{}, resolvedOn(t, cascade.Element{}, "translate: none").Translate)

	_, ok = readRotation(items(componentsOf("y 90deg")))
	require.True(t, ok)
	turned := resolvedOn(t, cascade.Element{}, "rotate: y 90deg").Rotate
	assert.Equal(t, computed.Rotation{Deg: 90, Axis: [3]float32{0, 1, 0}, Set: true}, turned)
	assert.Equal(t, computed.Rotation{}, resolvedOn(t, cascade.Element{}, "rotate: none").Rotate)

	_, ok = readScaling(items(componentsOf("2")))
	require.True(t, ok)
	both := resolvedOn(t, cascade.Element{}, "scale: 2").Scale
	assert.Equal(t, computed.Scaling{X: 2, Y: 2, Z: 1, Set: true}, both, "one number for both axes")
	each := resolvedOn(t, cascade.Element{}, "scale: calc(1 + 1) 3 4").Scale
	assert.Equal(t, computed.Scaling{X: 2, Y: 3, Z: 4, Set: true}, each)
}

func TestTheTransformSetReadsOnceAtParse(t *testing.T) {
	texts := []string{"transform: rotate(45deg) translateX(1em)", "translate: 1px 2px", "rotate: 1turn", "scale: 2 3"}
	for _, text := range texts {
		d := declaration(t, text)
		value, read := d.Specified()
		assert.True(t, read, text)
		assert.NotNil(t, value, text)
	}
}

// Placing what the transform set read computes as reading it on the
// element did.
func TestPlacingTheTransformSetComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `font-size: 20px;
transform: translate(1em, 10%) rotateX(90deg) scale(2) skew(45deg) matrix3d(1,0,0,0,0,1,0,0,0,0,1,0,0,0,0,1);
translate: 1em 2px 3px; rotate: 1 0 0 45deg; scale: 2 3`
	placed := resolvedOn(t, cascade.Element{}, decls)

	fresh := sheet(t, "p { "+decls+" }")
	for i := range fresh.Rules[0].Declarations() {
		decl := &fresh.Rules[0].Declarations()[i]
		*decl = readOnTheElement(decl)
	}
	p := el(dom.P, "p")
	root := page(p)
	tr := cascade.NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{fresh})
	read := styleOf(p)

	require.Len(t, placed.Transform, 5)
	assert.InDelta(t, 20, placed.Transform[0].X.Px, 1e-6, "1em of 20px")
	assert.Equal(t, [3]float32{1, 0, 0}, placed.Transform[1].Axis)
	assert.InDelta(t, math.Pi/2, placed.Transform[1].A[0], 1e-6)
	assert.Equal(t, computed.Matrix3D, placed.Transform[4].Kind)
	assert.InDelta(t, 20, placed.Translate.X.Px, 1e-6)
	assert.Equal(t, computed.Rotation{Deg: 45, Axis: [3]float32{1, 0, 0}, Set: true}, placed.Rotate)
	assert.Equal(t, computed.Scaling{X: 2, Y: 3, Z: 1, Set: true}, placed.Scale)

	assert.Equal(t, read.Transform, placed.Transform)
	assert.Equal(t, read.Translate, placed.Translate)
	assert.Equal(t, read.Rotate, placed.Rotate)
	assert.Equal(t, read.Scale, placed.Scale)
}
