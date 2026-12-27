//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/render"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/world"
)

// keptTint draws a picture through a tint once, keeps the drawing and
// replays it from then on, as a page does its last frame.
type keptTint struct {
	twod.Item
	rec   twod.Recording
	tint  *render.Effect
	drawn int
}

func (p *keptTint) Draw(c *twod.Canvas) {
	if p.drawn > 0 && c.Replay(&p.rec) {
		return
	}
	m := c.Mark()
	c.BeginPicture()
	c.Rect(geom.Rect{W: 50, H: 50}, color.White)
	pic := c.EndPicture(0)
	p.tint = c.Effect(`fn effect(vUV: vec2f) -> vec4f { return color(vUV) * uK; }`)
	p.tint.SetFloat("uK", 1)
	c.DrawPicture(pic, p.tint)
	c.Keep(m, &p.rec)
	p.drawn++
}

// frames draws a world of one keptTint onto a target, frame by frame: each
// call gives the pixels drawn, the passes drawn and the passes kept.
func frames(t *testing.T) (*keptTint, func() (*image.RGBA, int, int)) {
	t.Helper()
	d := device(t)
	r := &webgpu2D{}
	require.NoError(t, r.init(d))
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	item := &keptTint{Item: twod.Base()}
	win := platform.NewWindow(platform.Size(200, 100))
	win.Add(twod.NewCamera(), twod.Build(item, "tinted"))
	w.AddEntities(win)
	target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	timers := d.NewTimers()

	frame := func() (*image.RGBA, int, int) {
		w.RunFrames(1)
		r.count(w)
		timers.Frame(func(wgpu.SpanTime) {})
		r.window(w, win, target, timers, draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
		img, err := d.Read(target)
		require.NoError(t, err)

		return img, w.Stats().Passes2D, w.Stats().PassesKept2D
	}

	return item, frame
}

func TestAReplayedPicturesPassIsKeptUntilItsEffectChanges(t *testing.T) {
	item, frame := frames(t)

	first, drawn, kept := frame()
	assert.Equal(t, 1, drawn, "the first frame draws the picture")
	assert.Equal(t, 0, kept)

	second, drawn, kept := frame()
	assert.Equal(t, 0, drawn, "the replayed frame draws it again from its texture")
	assert.Equal(t, 1, kept)
	assert.Equal(t, first.Pix, second.Pix, "and shows the same")

	item.tint.SetFloat("uK", 0.5)
	third, drawn, kept := frame()
	assert.Equal(t, 1, drawn, "an effect changed under the replay: the picture is drawn again")
	assert.Equal(t, 0, kept)
	assert.NotEqual(t, first.Pix, third.Pix)
}
