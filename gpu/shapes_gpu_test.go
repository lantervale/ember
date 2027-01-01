//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"fmt"
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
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

func pageOfShapes() *ui.Document {
	d := usual.Document(css.CSS(`
		body {
			margin: 0;
		}

		svg {
			position: absolute;
			left: 0;
			top: 0;
			width: 320px;
			height: 200px;
		}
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
	d := pageOfShapes()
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
