//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"image"
	stdcolor "image/color"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// redRamp is a ramp of one row from black to red.
func redRamp() *twod.Texture {
	pixels := image.NewRGBA(image.Rect(0, 0, 64, 1))
	for x := range 64 {
		pixels.SetRGBA(x, 0, stdcolor.RGBA{R: uint8(x * 4), A: 255})
	}

	return twod.NewTexture(pixels, twod.Encoded())
}

// A gradient drawn over a fill in a faded group clipped by overflow is a
// cropped pass, shifted and inlined when the frame is replayed: its batch
// keeps its own shader there too, and the pixels of every frame are the
// first's (css-values' finding on #1284).
func TestAGradientInAFadedGroupDrawsTheSameOnEveryReplayedFrame(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	ramp := redRamp()
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(200, 100), platform.Background(color.White))
	canvas := html.Canvas(func(c *twod.Canvas) {
		c.GradientRamp(
			geom.Rect{W: 200, H: 100},
			[4]float32{0, 0, 200, 100},
			ramp,
			draw.KindGradientLinear,
			geom.V3(1.0/200, 0, 0),
			64,
			color.White,
		)
	})
	doc := usual.Document(css.CSS(`
html { background: #fff }
body { margin: 0 }
.g { position: relative; width: 200px; height: 100px; overflow: hidden; opacity: 0.999 }
.fill { position: absolute; width: 200px; height: 100px; background: #00f }
canvas { position: absolute; display: block; width: 200px; height: 100px }
`))
	fill := html.Div(ui.Class("fill"))
	doc.Body().Append(html.Div(ui.Class("g"), fill, canvas))
	win.Add(doc)
	w.AddEntities(win)

	var first *image.RGBA
	for frame := range 4 {
		css.SetStyle(fill, []string{"background: #00f", "background: #00e"}[frame%2])
		w.RunFrames(1)
		target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
		r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
		img, err := d.Read(target)
		if err != nil {
			t.Fatal(err)
		}
		if frame == 0 {
			first = img
			redNear(t, img, 5, 50, 6, "the gradient's start, over the fill")
			redNear(t, img, 195, 50, 250, "its end")
			continue
		}
		for _, x := range []int{5, 100, 195} {
			if got, want := img.RGBAAt(x, 50), first.RGBAAt(x, 50); got != want {
				t.Errorf("frame %d: %v at (%d, 50), the first frame's %v wanted", frame, got, x, want)
			}
		}
	}
}
