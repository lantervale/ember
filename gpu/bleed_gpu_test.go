//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"fmt"
	"image"
	stdcolor "image/color"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/world"
)

// sheet is an 8×16 picture of two tiles: a white one above a clear one.
func sheet(opts ...twod.TextureOption) *twod.Texture {
	img := image.NewRGBA(image.Rect(0, 0, 8, 16))
	white := stdcolor.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

	for y := range 8 {
		for x := range 8 {
			img.SetRGBA(x, y, white)
		}
	}

	return twod.NewTexture(img, opts...)
}

// zoomed draws ents on a black 200×100 window whose camera, at 100, 50,
// shows zoom pixels a point.
func zoomed(t *testing.T, zoom float32, ents ...twod.Entity) *image.RGBA {
	t.Helper()
	d := device(t)
	r := &webgpu2D{}

	if err := r.init(d); err != nil {
		t.Fatal(err)
	}

	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(
		platform.Size(200, 100),
		platform.Background(color.Black),
	)
	win.Add(twod.NewCamera(
		twod.At(100, 50),
		twod.Zoom(zoom),
	))

	layer := twod.NewLayer(0)
	for _, e := range ents {
		layer.Add(e)
	}

	win.Add(layer)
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

// bled is the first pixel of img that isn't black, if any.
func bled(img *image.RGBA) (image.Point, bool) {
	b := img.Bounds()

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R != 0 || c.G != 0 || c.B != 0 {
				return image.Pt(x, y), true
			}
		}
	}

	return image.Point{}, false
}

// offsets are the sub-pixel shifts each case is drawn at, in pixels.
func offsets() []float32 { return []float32{0, 0.1, 0.25, 0.4, 0.5, 0.6, 0.75, 0.9} }

func TestAClearTileShowsNothingOfTheTileAboveIt(t *testing.T) {
	filters := map[string][]twod.TextureOption{
		"smooth":    nil,
		"pixelated": {twod.Pixelated()},
	}

	for name, opts := range filters {
		for _, zoom := range []float32{1, 3, 2.5} {
			for _, f := range offsets() {
				t.Run(fmt.Sprintf("%s/zoom %g/offset %g", name, zoom, f), func(t *testing.T) {
					tiles := twod.NewTileset(sheet(opts...), twod.Cell(8, 8))
					empty := twod.NewTileMap(
						tiles,
						twod.Cells([][]int{{2, 2}, {2, 2}}),
						twod.At(92+f/zoom, 42+f/zoom),
					)

					img := zoomed(t, zoom, empty)

					if at, ok := bled(img); ok {
						t.Errorf("pixel %v is %v: the white tile bled in", at, img.RGBAAt(at.X, at.Y))
					}
				})
			}
		}
	}
}

func TestAClearSheetSpriteShowsNothingOfTheFrameAboveIt(t *testing.T) {
	filters := map[string][]twod.TextureOption{
		"smooth":    nil,
		"pixelated": {twod.Pixelated()},
	}

	for name, opts := range filters {
		for _, zoom := range []float32{1, 3, 2.5} {
			for _, f := range offsets() {
				t.Run(fmt.Sprintf("%s/zoom %g/offset %g", name, zoom, f), func(t *testing.T) {
					frames := twod.Strip(sheet(opts...), twod.Cell(8, 8))
					empty := twod.NewSprite(
						nil,
						twod.Still(frames[1]),
						twod.At(100+f/zoom, 50+f/zoom),
					)

					img := zoomed(t, zoom, empty)

					if at, ok := bled(img); ok {
						t.Errorf("pixel %v is %v: the white frame bled in", at, img.RGBAAt(at.X, at.Y))
					}
				})
			}
		}
	}
}

func TestATileKeepsItsOwnEdgesAtAnyOffset(t *testing.T) {
	for _, f := range offsets() {
		t.Run(fmt.Sprintf("offset %g", f), func(t *testing.T) {
			tiles := twod.NewTileset(sheet(twod.Pixelated()), twod.Cell(8, 8))
			white := twod.NewTileMap(
				tiles,
				twod.Cells([][]int{{1}}),
				twod.At(96, 46+f/4),
			)

			img := zoomed(t, 4, white)

			top := img.RGBAAt(100, 35)
			bottom := img.RGBAAt(100, 65)
			if top.R != 0xff || bottom.R != 0xff {
				t.Errorf("the white tile's first and last rows are %v and %v, want white", top, bottom)
			}
		})
	}
}
