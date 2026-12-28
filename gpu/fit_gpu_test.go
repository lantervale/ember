//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported frame

import (
	"image"
	"testing"
	"unsafe"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// drawn is a frame of front in a black window of 64 by 64, and the
// renderer that drew it.
func drawn(t *testing.T, front *draw.List) (*image.RGBA, *webgpu2D) {
	t.Helper()
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{})
	win := platform.NewWindow(platform.Size(64, 64), platform.Background(color.Black))
	w.AddEntities(win)
	w.RunFrames(1)

	target := d.CreateTexture(64, 64, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	r.window(w, win, target, d.NewTimers(), nil, nil, front)
	if err := wgpu.TakeError(); err != nil {
		t.Fatal(err)
	}

	img, err := d.Read(target)
	if err != nil {
		t.Fatal(err)
	}

	return img, r
}

// tooLong draws more vertices than the device's largest buffer holds: the
// window red first, then rects outside it, which cost a rasterizer their
// vertices and no pixel (a software one took minutes, or never ended, on
// as many full windows, #1337).
func tooLong(c *draw.List) {
	c.Rect(geom.Rect{W: 64, H: 64}, color.RGB(1, 0, 0))
	outside := geom.Rect{X: -10, Y: -10, W: 1, H: 1}
	for len(c.Vertices)*int(unsafe.Sizeof(draw.Vertex{})) <= maxBuffer {
		c.Rect(outside, color.RGB(1, 0, 0))
		c.Rect(outside, color.White)
	}
}

// recorded is what paint draws, kept to be drawn again.
func recorded(t *testing.T, paint func(*draw.List)) *draw.Recording {
	t.Helper()
	c := &draw.List{}
	c.Reset(0)
	from := c.Mark()
	paint(c)
	rec := &draw.Recording{}
	if !c.Record(from, rec) {
		t.Fatal("the drawing is not recorded")
	}

	return rec
}

func replay(t *testing.T, c *draw.List, rec *draw.Recording) {
	t.Helper()
	if !c.Replay(rec) {
		t.Fatal("the recording is not replayed")
	}
}

func wantCut(t *testing.T, img *image.RGBA, r *webgpu2D) {
	t.Helper()
	if r.err == nil {
		t.Error("the cut frame is not reported")
	}
	if c := img.RGBAAt(32, 32); c.R < 250 || c.G > 5 {
		t.Errorf("the middle is %v, want what fits drawn, red", c)
	}
}

// A frame of more vertices than the device's largest buffer holds draws
// what fits and says so: made whole, its buffer is refused and submitting
// aborts the process.
func TestAFramePastTheDevicesBuffersDrawsWhatFits(t *testing.T) {
	front := &draw.List{}
	front.Reset(0)
	tooLong(front)

	img, r := drawn(t, front)
	wantCut(t, img, r)
}

func TestAReplayedFramePastTheDevicesBuffersDrawsWhatFits(t *testing.T) {
	rec := recorded(t, tooLong)
	front := &draw.List{}
	front.Reset(0)
	replay(t, front, rec)
	front.Rect(geom.Rect{W: 8, H: 8}, color.RGB(0, 1, 0))

	img, r := drawn(t, front)
	wantCut(t, img, r)
	if c := img.RGBAAt(4, 4); c.G < 250 {
		t.Errorf("the corner is %v, want what is drawn after the recording, green", c)
	}
}

func TestReplaysOfMoreBatchesThanTheUniformsHoldDrawTheFirst(t *testing.T) {
	seen := recorded(t, func(c *draw.List) {
		c.Rect(geom.Rect{W: 64, H: 64}, color.RGB(1, 0, 0))
	})
	away := recorded(t, func(c *draw.List) {
		c.PushClip(geom.Rect{X: -20, Y: -20, W: 10, H: 10})
		c.Rect(geom.Rect{X: -20, Y: -20, W: 10, H: 10}, color.White)
		c.PopClip()
	})
	late := recorded(t, func(c *draw.List) {
		c.Rect(geom.Rect{W: 64, H: 64}, color.RGB(0, 1, 0))
	})
	front := &draw.List{}
	front.Reset(0)
	replay(t, front, seen)
	for range maxBuffer / uniformStride {
		replay(t, front, away)
	}
	replay(t, front, late)

	img, r := drawn(t, front)
	wantCut(t, img, r)
}
