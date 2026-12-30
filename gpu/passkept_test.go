package gpu //nolint:testpackage // tests the unexported stamp of a pass

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/render"
)

// stamper is a renderer with no device, enough to stamp passes.
func stamper() *webgpu2D {
	return &webgpu2D{targets: map[*render.Texture]*passTarget{}}
}

// squarePass is a pass drawing one square, through effects.
func squarePass(effects ...*render.Effect) *draw.Pass {
	p := draw.NewPass()
	p.Width, p.Height, p.Screen = 100, 100, geom.V2(100, 100)
	p.List.Reset(0)
	p.List.Rect(geom.Rect{W: 10, H: 10}, color.White)
	p.Effects = effects

	return p
}

// stamps is p's stamp, which must be stampable.
func stamps(t *testing.T, r *webgpu2D, p *draw.Pass) passStamp {
	t.Helper()
	var s passStamp
	require.True(t, r.stampOf(p, &s))

	return s
}

func TestAPassDrawnAgainUnchangedHasTheStampItWasDrawnWith(t *testing.T) {
	r := stamper()
	p := squarePass()

	first := stamps(t, r, p)
	again := stamps(t, r, p)

	assert.True(t, first.same(&again))
}

func TestAPassDrawnAgainIsStampedAfreshWhenItsListWasEmptied(t *testing.T) {
	r := stamper()
	p := squarePass()
	first := stamps(t, r, p)

	p.List.Reset(0)
	p.List.Rect(geom.Rect{W: 10, H: 10}, color.White)
	again := stamps(t, r, p)

	assert.False(t, first.same(&again), "the same drawing, emptied and drawn again, is another")
}

func TestAPassIsStampedAfreshWhenAnEffectOfItChanged(t *testing.T) {
	r := stamper()
	blur := render.NewEffect("fn effect(vUV: vec2f) -> vec4f { return color(vUV); }")
	blur.SetFloat("amount", 2)
	p := squarePass(blur)
	first := stamps(t, r, p)

	blur.SetFloat("amount", 3)
	again := stamps(t, r, p)

	assert.False(t, first.same(&again))
}

func TestAPassIsStampedAfreshWhenAPictureItShowsWasDrawnAgain(t *testing.T) {
	r := stamper()
	inner := squarePass()
	r.targets[inner.Target] = &passTarget{result: 1}
	outer := draw.NewPass()
	outer.Width, outer.Height, outer.Screen = 100, 100, geom.V2(100, 100)
	outer.List.Reset(0)
	outer.List.Picture(geom.Rect{W: 100, H: 100}, inner, draw.Alpha, nil)
	first := stamps(t, r, outer)

	r.targets[inner.Target].result++
	again := stamps(t, r, outer)

	assert.False(t, first.same(&again))
}

func TestAPassIsStampedAfreshWhenAnImageItShowsWasWritten(t *testing.T) {
	r := stamper()
	tex := &render.Texture{}
	p := draw.NewPass()
	p.Width, p.Height, p.Screen = 100, 100, geom.V2(100, 100)
	p.List.Reset(0)
	p.List.Image(geom.Rect{W: 10, H: 10}, tex, geom.Rect{W: 1, H: 1}, color.White)
	first := stamps(t, r, p)

	tex.Touch()
	again := stamps(t, r, p)

	assert.False(t, first.same(&again))
}

func TestAPassDrawingRecordingsIsNotStamped(t *testing.T) {
	r := stamper()
	p := squarePass()
	c := &draw.List{}
	c.Reset(0)
	m := c.Mark()
	c.Rect(geom.Rect{W: 5, H: 5}, color.White)
	var rec draw.Recording
	require.True(t, c.Record(m, &rec))
	p.List.Refer(&rec, draw.Placement{})

	var s passStamp
	assert.False(t, r.stampOf(p, &s))
}

func TestAHeldTargetKeepsItsStampAndCountsItsDrawings(t *testing.T) {
	r := stamper()
	p := squarePass()
	s := stamps(t, r, p)
	held := &passTarget{}

	held.hold(&s, true, 7)
	again := stamps(t, r, p)

	assert.True(t, held.held)
	assert.True(t, held.drawn.same(&again))
	assert.Equal(t, uint64(7), held.result)

	held.hold(&s, false, 8)

	assert.False(t, held.held, "a pass that cannot be stamped is drawn each frame")
	assert.Equal(t, uint64(8), held.result)
}

func TestATargetMadeAgainDoesNotRepeatAnOldDrawingNumber(t *testing.T) {
	r := stamper()
	inner := squarePass()
	outer := draw.NewPass()
	outer.Width, outer.Height, outer.Screen = 100, 100, geom.V2(100, 100)
	outer.List.Reset(0)
	outer.List.Picture(geom.Rect{W: 100, H: 100}, inner, draw.Alpha, nil)
	first := &passTarget{}
	r.drawings++
	first.hold(&passStamp{}, true, r.drawings)
	r.targets[inner.Target] = first
	before := stamps(t, r, outer)

	// the inner pass's target is made again, at another size, and drawn once
	again := &passTarget{}
	r.drawings++
	again.hold(&passStamp{}, true, r.drawings)
	r.targets[inner.Target] = again
	after := stamps(t, r, outer)

	assert.False(t, before.same(&after), "what read the old target does not match the new one's first drawing")
}

// TestTheRoomOfAStampHoldsNoPictureOfThePassBefore stamps a pass of two pictures, then one of none, in the
// same room.
func TestTheRoomOfAStampHoldsNoPictureOfThePassBefore(t *testing.T) {
	r := stamper()
	pictured := squarePass()
	for range 2 {
		pictured.List.Image(geom.Rect{W: 5, H: 5}, &render.Texture{}, geom.Rect{W: 1, H: 1}, color.White)
	}
	plain := squarePass()

	var room, held passStamp
	require.True(t, r.stampOf(pictured, &room))
	require.NotEmpty(t, room.inputs)
	held.take(&room)
	require.True(t, r.stampOf(plain, &room))
	held.take(&room)

	for name, stamp := range map[string]*passStamp{"the room": &room, "the pass's own": &held} {
		for i, input := range stamp.inputs[:cap(stamp.inputs)] {
			assert.Nil(t, input.texture, "%s, input %d", name, i)
		}
	}
}
