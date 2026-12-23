package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

func TestABasicShapeIsReadThenResolvedOnTheElement(t *testing.T) {
	x := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 10, rem: 16}

	s, err := readShape(items(componentsOf("xywh(1em 2em 50% 10px round 5px) padding-box")))
	require.NoError(t, err)
	c := x.resolveShape(s)
	assert.Equal(t, computed.ShapeInset, c.Shape)
	assert.Equal(t, computed.ShapePaddingBox, c.Box)
	assert.InDelta(t, 20, c.Inset.Top.Px, 1e-6, "y, the em on the element")
	assert.InDelta(t, -10, c.Inset.Right.Px, 1e-6, "100% less x and the width")
	assert.InDelta(t, 50, c.Inset.Right.Percent, 1e-6)
	assert.InDelta(t, -30, c.Inset.Bottom.Px, 1e-6, "100% less y and the height")
	assert.InDelta(t, 100, c.Inset.Bottom.Percent, 1e-6)
	assert.InDelta(t, 5, c.Round.TopLeft.Width.Px, 1e-6)

	s, err = readShape(items(componentsOf("circle(farthest-side at right 1em bottom 0)")))
	require.NoError(t, err)
	c = x.resolveShape(s)
	assert.Equal(t, computed.RadiusFarthest, c.Radius[0].Side)
	assert.True(t, c.AtSet)
	assert.InDelta(t, -10, c.At[0].Px, 1e-6, "from the right")
	assert.InDelta(t, 100, c.At[0].Percent, 1e-6)
	assert.InDelta(t, 100, c.At[1].Percent, 1e-6)

	s, err = readShape(items(componentsOf("polygon(evenodd, 0 0, 1em 100%)")))
	require.NoError(t, err)
	c = x.resolveShape(s)
	assert.True(t, c.EvenOdd)
	require.Len(t, c.Points, 2)
	assert.InDelta(t, 10, c.Points[1][0].Px, 1e-6)

	s, err = readShape(items(componentsOf("shape(from 1em 0, hline to right, arc by 1em 1em of 50% rotate 1turn)")))
	require.NoError(t, err)
	c = x.resolveShape(s)
	assert.InDelta(t, 10, c.Start[0].Px, 1e-6)
	require.Len(t, c.Commands, 2)
	assert.InDelta(t, 100, c.Commands[0].To[0].Percent, 1e-6, "an edge by its keyword")
	assert.InDelta(t, 360, c.Commands[1].Rotate, 1e-3, "the angle in degrees")
	assert.InDelta(t, 50, c.Commands[1].Radius[1].Percent, 1e-6, "one radius for both")

	_, err = readShape(items(componentsOf("inset(1px) url(#a)")))
	assert.Error(t, err)

	outside, err := readShapeOutside(items(componentsOf("path('M 0 0 H 10 V 10 Z') margin-box")))
	require.NoError(t, err, "shape-outside takes a path(), as Chrome does")
	assert.Equal(t, computed.ShapePath, outside.shape)
	assert.Equal(t, computed.ShapeBoxUnset, outside.box, "margin-box is its default")
	outside, err = readShapeOutside(items(componentsOf("shape(from 0 0, line to 100% 100%)")))
	require.NoError(t, err, "and a shape()")
	assert.Equal(t, computed.ShapeShape, outside.shape)
}

func TestTheOffsetsAndTheClipAreReadThenResolved(t *testing.T) {
	x := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 10, rem: 16}

	p, err := readOffsetPath(items(componentsOf("ray(0.5turn closest-side contain at 1em 50%) content-box")))
	require.NoError(t, err)
	path := x.resolveOffsetPath(p)
	assert.True(t, path.IsRay)
	assert.InDelta(t, 180, path.Ray.Deg, 1e-3)
	assert.Equal(t, computed.RayClosestSide, path.Ray.Size)
	assert.True(t, path.Ray.Contain)
	assert.InDelta(t, 10, path.Ray.At[0].Px, 1e-6)
	assert.Equal(t, computed.ShapeContentBox, path.Shape.Box)

	r, err := readOffsetRotate(items(componentsOf("reverse 90deg")))
	require.NoError(t, err)
	rot := x.resolveOffsetRotate(r)
	assert.True(t, rot.Auto)
	assert.InDelta(t, 270, rot.Deg, 1e-6, "reverse is auto 180 more")

	place, ok := readOffsetPlace(items(componentsOf("left 1em top 20%")))
	require.True(t, ok)
	assert.Equal(t, computed.PlaceAt, x.resolveOffsetPlace(place).Kind)
	assert.InDelta(t, 10, x.resolveOffsetPlace(place).At[0].Px, 1e-6)

	clip, err := readClipRect(items(componentsOf("rect(1em auto 3em 4px)")))
	require.NoError(t, err)
	rect := x.resolveClipRect(clip)
	assert.True(t, rect.Set)
	assert.InDelta(t, 10, rect.Edges.Top, 1e-6)
	assert.True(t, rect.Auto.Right)
	assert.InDelta(t, 30, rect.Edges.Bottom, 1e-6)

	box, err := readViewBox(items(componentsOf("rect(auto 1em auto 2em)")))
	require.NoError(t, err)
	view := x.resolveViewBox(box)
	assert.Equal(t, computed.ViewBoxRect, view.Kind)
	assert.True(t, view.Auto[0])
	assert.InDelta(t, 10, view.Values[1].Px, 1e-6)

	b, err := readBorderShape(items(componentsOf("inset(1em) inset(2em) content-box")))
	require.NoError(t, err)
	border := x.resolveBorderShape(b)
	assert.True(t, border.HasInner)
	assert.InDelta(t, 10, border.Outer.Inset.Top.Px, 1e-6)
	assert.Equal(t, computed.ShapeContentBox, border.Inner.Box)
}

func TestTheShapesReadOnceAtParse(t *testing.T) {
	texts := []string{"clip-path: circle(50%)", "clip-path: url(#c)", "shape-outside: inset(1px) margin-box",
		"border-shape: inset(1px)", "offset-path: ray(45deg)", "offset-position: auto", "offset-anchor: 10px 20px",
		"offset-rotate: auto", "clip: rect(1px auto auto 2px)", "object-view-box: xywh(0 0 10px 10px)"}
	for _, text := range texts {
		d := declaration(t, text)
		value, read := d.Specified()
		assert.True(t, read, text)
		assert.NotNil(t, value, text)
	}
}

// Placing what the shapes read computes as reading on the element did, a
// url() followed to the page's clipPath on the element still.
func TestPlacingTheShapesComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `font-size: 20px; clip-path: inset(1em round 10%); shape-outside: circle(1em at left 1em top 50%);
offset-path: shape(from 1em 1em, line to 100% 100%); offset-rotate: reverse 1rad; offset-anchor: right 1em bottom 2em;
clip: rect(1em 2em 3em 4em); object-view-box: inset(1em); border-shape: inset(1em) inset(2em)`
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

	rare := placed.OwnRare()
	assert.InDelta(t, 20, rare.ClipPath.Inset.Top.Px, 1e-6)
	assert.InDelta(t, 10, rare.ClipPath.Round.TopLeft.Width.Percent, 1e-6)
	assert.InDelta(t, 20, rare.ShapeOutside.At[0].Px, 1e-6)
	assert.InDelta(t, 20, rare.OffsetPath.Shape.Start[0].Px, 1e-6)
	assert.InDelta(t, 180+57.2958, rare.OffsetRotate.Deg, 1e-3)
	assert.InDelta(t, -20, rare.OffsetAnchor.At[0].Px, 1e-6)
	assert.InDelta(t, 40, rare.Clip.Edges.Right, 1e-6)
	assert.InDelta(t, 20, rare.ObjectViewBox.Values[0].Px, 1e-6)
	assert.InDelta(t, 40, rare.BorderShape.Inner.Inset.Top.Px, 1e-6)

	fresh2 := read.OwnRare()
	assert.True(t, fresh2.ClipPath.Equal(&rare.ClipPath))
	assert.True(t, fresh2.ShapeOutside.Equal(&rare.ShapeOutside))
	assert.True(t, fresh2.OffsetPath.Equal(&rare.OffsetPath))
	assert.Equal(t, fresh2.OffsetRotate, rare.OffsetRotate)
	assert.Equal(t, fresh2.OffsetAnchor, rare.OffsetAnchor)
	assert.Equal(t, fresh2.Clip, rare.Clip)
	assert.Equal(t, fresh2.ObjectViewBox, rare.ObjectViewBox)
	assert.True(t, fresh2.BorderShape.Outer.Equal(&rare.BorderShape.Outer))
	assert.True(t, fresh2.BorderShape.Inner.Equal(&rare.BorderShape.Inner))
}
