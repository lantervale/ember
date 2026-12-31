//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/caches"
	embercolor "github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/world"
)

// cut draws a square cut by a mask, one cut by what is outside it, and the mask as a picture.
type cut struct {
	twod.Item

	mask *twod.Texture
}

func (c *cut) Draw(u *twod.Canvas) {
	shown := geom.Rect{X: 10, Y: 10, W: 50, H: 40}
	u.PushClipMask(shown, c.mask)
	u.Rect(geom.Rect{W: 100, H: 100}, embercolor.RGB(0.9, 0.3, 0.1))
	u.PopClip()

	u.Image(geom.Rect{X: 70, Y: 10, W: 50, H: 40}, c.mask, geom.Rect{W: 1, H: 1}, embercolor.White)
}

// slope is a mask that goes from clear to whole, as an alpha alone and as a picture.
func slope() (*image.Alpha, *image.RGBA) {
	size := image.Rect(0, 0, 33, 21)
	alone, picture := image.NewAlpha(size), image.NewRGBA(size)
	for y := range size.Dy() {
		for x := range size.Dx() {
			a := uint8((x*7 + y*5) % 256)
			alone.SetAlpha(x, y, color.Alpha{A: a})
			picture.SetRGBA(x, y, color.RGBA{R: a, G: a, B: a, A: a})
		}
	}

	return alone, picture
}

func TestAMaskOfOneChannelCutsAsAPictureDoes(t *testing.T) {
	alone, picture := slope()
	size := alone.Rect.Dx() * alone.Rect.Dy()
	drawn := func(mask image.Image) (*image.RGBA, *webgpu2D) {
		d := device(t)
		r := &webgpu2D{}
		r.listCaches(&caches.Registry{})
		require.NoError(t, r.init(d))
		w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
		win := platform.NewWindow(platform.Size(130, 60), platform.Background(embercolor.Black))
		win.Add(twod.Build(&cut{Item: twod.Base(), mask: twod.NewTexture(mask)}, "cut"))
		w.AddEntities(win)
		target := d.CreateTexture(130, 60, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
		w.RunFrames(1)
		r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
		require.NoError(t, wgpu.TakeError())
		shot, err := d.Read(target)
		require.NoError(t, err)

		return shot, r
	}

	asPicture, r := drawn(picture)
	assert.Zero(t, r.coverages.Stats().Entries)

	asAlone, r := drawn(alone)
	pictures, masks := r.pictures.Stats(), r.coverages.Stats()

	assert.NotEqual(t, asPicture.RGBAAt(20, 20), asPicture.RGBAAt(50, 40), "the slope shows")
	assert.LessOrEqual(t, widestGap(asPicture, asAlone), 1, "a GPU may round the two formats apart")
	assert.Equal(t, 1, masks.Entries)
	assert.Equal(t, size, masks.Bytes)
	assert.Equal(t, 4*size, pictures.Bytes, "what is drawn as a picture")
}

// widestGap is the most that one byte of a differs from the same of b.
func widestGap(a, b *image.RGBA) int {
	widest := 0
	for i, value := range a.Pix {
		gap := int(value) - int(b.Pix[i])
		widest = max(widest, gap, -gap)
	}

	return widest
}

// TestAMaskTouchedIsUploadedAgain changes a mask by a rectangle, as a program that draws in one does.
func TestAMaskTouchedIsUploadedAgain(t *testing.T) {
	r := &webgpu2D{}
	r.listCaches(&caches.Registry{})
	require.NoError(t, r.init(device(t)))
	alone, _ := slope()
	mask := twod.NewTexture(alone)
	first := r.mask(&mask.Texture)
	assert.Same(t, first, r.mask(&mask.Texture))

	mask.TouchRect(image.Rect(0, 0, 4, 4))
	require.NoError(t, wgpu.TakeError())

	assert.NotSame(t, first, r.mask(&mask.Texture))
	waiting, _ := mask.Changes()
	assert.Empty(t, waiting, "what was touched is on the GPU")
	assert.Equal(t, 1, r.masks.len())
}
