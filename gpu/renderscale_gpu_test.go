//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"image"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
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

// scaledPage draws a white page with a red box at render scale f in a
// 200×100 window.
func scaledPage(t *testing.T, f float32) *image.RGBA {
	t.Helper()
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(200, 100), platform.Background(color.Black))
	doc := usual.Document(ui.RenderScale(f), css.CSS(`body { margin: 0; background: #fff; }
div { margin: 21px 41px; width: 117px; height: 57px; background: #f00; }`))
	doc.Body().Append(html.Div())
	win.Add(doc)
	w.AddEntities(win)
	w.RunFrames(2)

	target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
	if err := wgpu.TakeError(); err != nil {
		t.Fatal(err)
	}
	img, err := d.Read(target)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// A page at half its pixels shows what it shows at all of them, in the
// same places: only the edges between colours soften.
func TestAPageAtHalfItsPixelsShowsTheSamePage(t *testing.T) {
	full, half := scaledPage(t, 1), scaledPage(t, 0.5)
	for _, p := range []image.Point{{100, 50}, {45, 25}, {155, 75}, {10, 10}, {190, 90}, {100, 5}} {
		if a, b := full.RGBAAt(p.X, p.Y), half.RGBAAt(p.X, p.Y); a != b {
			t.Errorf("at %v: %v at all its pixels, %v at half", p, a, b)
		}
	}
	differ := 0
	for y := range 100 {
		for x := range 200 {
			if full.RGBAAt(x, y) != half.RGBAAt(x, y) {
				differ++
			}
		}
	}
	if differ == 0 {
		t.Error("no pixel differs: the page was not drawn at half its pixels")
	}
	if differ > 2*(120+60)*2 {
		t.Errorf("%d pixels differ, more than the box's edges", differ)
	}
}
