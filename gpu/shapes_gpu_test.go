//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"fmt"
	"image"
	imagedraw "image/draw"
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/svg"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
	_ "github.com/lantervale/ember/ui/svg" // reads the pictures of the page
	"github.com/lantervale/ember/world"
)

// The page has as many pictures of shapes, each as large as the window, as github.com had icons on the day
// each was drawn so large (ember#2103).
const (
	shapesShown    = 27
	shapesW        = 320
	shapesH        = 200
	shapesInWindow = shapesW * shapesH * 4
)

func pageOfShapes(size string) *ui.Document {
	d := usual.Document(ui.ScrollingViewport(), css.CSS(`
		body {
			margin: 0;
		}

		svg {
			position: absolute;
			left: 0;
			top: 0;
		}

		html {
			scrollbar-width: none;
		}

		svg {`+size+`}
	`))
	for i := range shapesShown {
		bar := fmt.Sprintf(`<rect x="%d" y="0" width="2" height="45" fill="hsl(%d 90%% 40%%)"/>`, 3*i, 13*i)
		d.Body().Append(html.Svg(bar, ui.Attr("viewBox", "0 0 90 90"), ui.Attr("preserveAspectRatio", "none")))
	}

	return d
}

// rendererOf is a new renderer with what it draws of win, as after the device before it was lost.
func rendererOf(t *testing.T, w *world.World, win *platform.Window) (*webgpu2D, func() *image.RGBA) {
	t.Helper()
	d := device(t)
	r := &webgpu2D{}
	r.listCaches(&caches.Registry{})
	require.NoError(t, r.init(d))
	target := d.CreateTexture(shapesW, shapesH, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)

	return r, func() *image.RGBA {
		w.RunFrames(1)
		r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
		require.NoError(t, wgpu.TakeError())
		shot, err := d.Read(target)
		require.NoError(t, err)

		return shot
	}
}

func TestPicturesOfShapesAreHeldOnTheGPUAlone(t *testing.T) {
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(shapesW, shapesH))
	d := pageOfShapes("width: 320px; height: 200px")
	win.Add(d)
	w.AddEntities(win)
	inGo := func() caches.Stats {
		for _, held := range d.Caches().Stats() {
			if held.Name == "pictures" {
				return held
			}
		}

		return caches.Stats{}
	}

	r, frame := rendererOf(t, w, win)
	first := frame()
	assert.NotEqual(t, first.RGBAAt(3, 10), first.RGBAAt(3, 150), "a bar, and the page under it")
	require.Equal(t, shapesShown, inGo().Entries)
	assert.Less(t, inGo().Bytes, shapesInWindow, "less than one of them")
	assert.Equal(t, shapesShown*shapesInWindow, r.pictures.Stats().Bytes)

	again, frame := rendererOf(t, w, win)
	assert.Equal(t, first.Pix, frame().Pix, "another device has them drawn again")
	assert.Equal(t, shapesShown*shapesInWindow, again.pictures.Stats().Bytes)
	assert.Less(t, inGo().Bytes, shapesInWindow)
}

// TestPicturesOfShapesLargerThanTheWindowHaveThePixelsInViewAlone has a page a screen ahead of the window,
// and holds the GPU to what was seen of it.
func TestPicturesOfShapesLargerThanTheWindowHaveThePixelsInViewAlone(t *testing.T) {
	const (
		tileH = 128
		// inView is the rows of tiles the window shows, with the pixel round each
		inView = shapesShown * shapesW * (2*tileH + 4) * 4
	)
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(shapesW, shapesH))
	d := pageOfShapes("width: 320px; height: 12000px")
	win.Add(d)
	w.AddEntities(win)

	r, frame := rendererOf(t, w, win)
	top := frame()
	assert.NotEqual(t, top.RGBAAt(3, 10), top.RGBAAt(9, 199), "two bars")
	assert.LessOrEqual(t, r.pictures.Stats().Bytes, inView)

	d.SetScroll(d.HTML(), geom.V2(0, 100))
	frame()
	assert.LessOrEqual(t, r.pictures.Stats().Bytes, inView+inView/2, "one row of tiles more came into view")
	assert.Greater(t, r.pictures.Stats().Bytes, inView, "and was drawn")
}

// TestTilesScrolledPastLeaveTheGPUWithoutTheCollector goes down a tall page and back. The collector is off, as
// good as it is for a page that leaves little for it.
func TestTilesScrolledPastLeaveTheGPUWithoutTheCollector(t *testing.T) {
	percent := debug.SetGCPercent(-1)
	t.Cleanup(func() { debug.SetGCPercent(percent) })
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(shapesW, shapesH))
	d := pageOfShapes("width: 320px; height: 12000px")
	win.Add(d)
	w.AddEntities(win)
	r, frame := rendererOf(t, w, win)
	first := frame()
	const (
		steps, step = 20, 100
		// rows are those of the three windows' height a page is painted for, and one of the paint before
		rows = 7
	)

	most := 0
	for i := range 2 * steps {
		down := min(i+1, 2*steps-i-1)
		d.SetScroll(d.HTML(), geom.V2(0, float32(down*step)))
		frame()
		r.sweep()
		most = max(most, r.images.len())
	}

	assert.LessOrEqual(t, most, rows*shapesShown)
	assert.Equal(t, first.Pix, frame().Pix, "back at the top, those that left are drawn again")
}

// TestAPictureInTilesIsAsDrawnWhole scrolls a picture larger than the window and holds each frame to the
// picture drawn whole: no seam between two tiles, and none left out.
func TestAPictureInTilesIsAsDrawnWhole(t *testing.T) {
	const (
		side  = 900
		shape = `<path d="M5 5C90 5 5 75 95 95" fill="none" stroke="#036" stroke-width="7"/>` +
			`<circle cx="40" cy="60" r="30" fill="#c30" fill-opacity=".6"/>`
	)
	file := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">` + shape + `</svg>`
	picture, err := svg.NewPicture([]byte(file))
	require.NoError(t, err)
	whole := image.NewRGBA(image.Rect(0, 0, side, side))
	imagedraw.Draw(whole, whole.Rect, image.White, image.Point{}, imagedraw.Src)
	picture.Draw(whole, whole.Rect)

	d := usual.Document(ui.ScrollingViewport(), css.CSS(`
		html {
			background: white;
			scrollbar-width: none;
		}

		body {
			margin: 0;
		}

		svg {
			display: block;
			width: 900px;
			height: 900px;
		}
	`))
	d.Body().Append(html.Svg(shape, ui.Attr("viewBox", "0 0 100 100")))
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(shapesW, shapesH))
	win.Add(d)
	w.AddEntities(win)
	_, frame := rendererOf(t, w, win)
	frame()

	for _, at := range []image.Point{{}, {X: 60, Y: 70}, {X: 200, Y: 300}, {X: 580, Y: 700}, {Y: 10}} {
		d.SetScroll(d.HTML(), geom.V2(float32(at.X), float32(at.Y)))
		frame()
		shot := frame()

		apart := 0
		for y := range shapesH {
			for x := range shapesW {
				got, want := shot.RGBAAt(x, y), whole.RGBAAt(at.X+x, at.Y+y)
				apart = max(apart, off(got.R, want.R), off(got.G, want.G), off(got.B, want.B))
			}
		}
		assert.LessOrEqual(t, apart, 2, "scrolled to %v", at)
	}
}

func off(a, b uint8) int { return int(max(a, b) - min(a, b)) }
