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
	"github.com/lantervale/ember/world"
)

// A gradient pixel's colour goes out as its ramp holds it, encoded; the
// same ramp drawn as a picture goes through the decode and the encode
// every picture does. Read at the same places, the two draw the same
// pixels, a level apart at most where the round trip rounds.
func TestAGradientDrawsWhatItsRampDrawnAsAPictureDraws(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	pixels := image.NewRGBA(image.Rect(0, 0, 64, 1))
	for x := range 64 {
		pixels.SetRGBA(x, 0, stdcolor.RGBA{R: uint8(x * 4), G: uint8(255 - x*4), B: 128, A: 255})
	}
	ramp := twod.NewTexture(pixels, twod.Encoded())
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(256, 64), platform.Background(color.White))
	canvas := html.Canvas(func(c *twod.Canvas) {
		c.GradientRamp(
			geom.Rect{W: 256, H: 32},
			[4]float32{0, 0, 256, 32},
			ramp,
			draw.KindGradientLinear,
			geom.V3(1.0/256, 0, 0),
			64,
			color.White,
		)
		// the picture read where the ramp reads: its first texel's centre
		// at the left edge, its last's at the right
		c.Image(geom.Rect{Y: 32, W: 256, H: 32}, ramp, geom.Rect{X: 0.5 / 64, W: 63.0 / 64, H: 1}, color.White)
	})
	doc := usual.Document(css.CSS(`
html { background: #fff }
body { margin: 0 }
canvas { display: block; width: 256px; height: 64px }
`))
	doc.Body().Append(canvas)
	win.Add(doc)
	w.AddEntities(win)
	w.RunFrames(2)

	target := d.CreateTexture(256, 64, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
	img, err := d.Read(target)
	if err != nil {
		t.Fatal(err)
	}
	for x := range 256 {
		gradient, picture := img.RGBAAt(x, 16), img.RGBAAt(x, 48)
		if levelApart(gradient.R, picture.R) || levelApart(gradient.G, picture.G) ||
			levelApart(gradient.B, picture.B) || gradient.A != picture.A {
			t.Errorf("at %d: the gradient %v, the picture %v", x, gradient, picture)
		}
	}
}

// levelApart reports whether a and b differ by more than one level.
func levelApart(a, b uint8) bool {
	d := int(a) - int(b)

	return d > 1 || d < -1
}
