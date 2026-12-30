//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"image"
	"testing"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/world"
)

// glyphFrame draws "A" in a size of its own, then, when more is set, a
// run of new glyphs added only in the frame drawn, after the A: enough to
// grow the size's atlas while that frame is being drawn.
func glyphFrame(t *testing.T, more bool) *image.RGBA {
	t.Helper()
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(200, 100), platform.Background(color.Black))
	win.Add(twod.NewCamera(twod.At(100, 50)))
	layer := twod.NewLayer(0).Add(twod.NewText("A", twod.FontSize(23), twod.At(20, 30), twod.Z(0)))
	win.Add(layer)
	w.AddEntities(win)
	w.RunFrames(1)
	if more {
		var run []rune
		for c := rune('!'); c <= 0x17f; c++ {
			if c != 'A' && (c < 0x7f || c > 0xa0) {
				run = append(run, c)
			}
		}
		layer.Add(twod.NewText(string(run), twod.FontSize(23), twod.At(1.3, 80), twod.Z(1)))
	}
	w.RunFrames(1)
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

func TestGlyphsDrawnBeforeTheAtlasGrowsInTheSameFrameStayRight(t *testing.T) {
	alone := glyphFrame(t, false)
	grown := glyphFrame(t, true)
	differ := 0
	for y := 0; y < 60; y++ {
		for x := 0; x < 60; x++ {
			if alone.RGBAAt(x, y) != grown.RGBAAt(x, y) {
				differ++
			}
		}
	}
	if differ > 0 {
		t.Fatalf("the A drawn before its atlas grew differs in %d pixels from the A alone", differ)
	}
}

// A glyph drawn for the first time goes up as its rectangle of the
// atlas, into the texture the GPU holds, which stays the same one.
func TestANewGlyphIsUploadedAsItsRectangleOfTheAtlas(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	r.listCaches(&caches.Registry{})
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(200, 100), platform.Background(color.Black))
	win.Add(twod.NewCamera(twod.At(100, 50)))
	layer := twod.NewLayer(0).Add(twod.NewText("A", twod.FontSize(23), twod.At(20, 30), twod.Z(0)))
	win.Add(layer)
	w.AddEntities(win)
	target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	frame := func() *image.RGBA {
		w.RunFrames(1)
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
	frame()
	before := map[*wgpu.Texture]bool{}
	for _, c := range r.atlases.live {
		before[c.gpu] = true
	}
	if len(before) == 0 {
		t.Fatal("the A's atlas is on the GPU")
	}
	inGo := 0
	for font := range r.atlases.live {
		inGo += len(font.Value().Atlas.Pix)
	}
	if onGPU := r.letters.Stats().Bytes; onGPU != inGo {
		t.Fatalf("the atlases are told as %d bytes on the GPU, and are %d in Go", onGPU, inGo)
	}
	layer.Add(twod.NewText("\u0416", twod.FontSize(23), twod.At(120, 30), twod.Z(1)))
	img := frame()
	lit := 0
	for y := 20; y < 60; y++ {
		for x := 110; x < 150; x++ {
			if img.RGBAAt(x, y).R > 0 {
				lit++
			}
		}
	}
	if lit == 0 {
		t.Fatal("the new glyph shows")
	}
	for _, c := range r.atlases.live {
		if !before[c.gpu] {
			t.Fatal("the atlas was patched, not made again")
		}
	}
}

func TestAHugeFontsAtlasIsATextureTheDeviceTakes(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	f := draw.Regular.Size(400)
	f.Measure("Garments")
	g := r.atlas(f)
	if g.Width > maxTextureSide || g.Height > maxTextureSide {
		t.Fatalf("uploaded at %d×%d", g.Width, g.Height)
	}
}
