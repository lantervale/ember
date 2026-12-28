package ui

import (
	"bytes"
	"image"
	"image/png"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// photo is a PNG of w×h pixels, a gradient so no two rows are alike.
func photo(t testing.TB, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = uint8(x), uint8(y), uint8(x+y), 255
		}
	}
	var b bytes.Buffer
	require.NoError(t, png.Encode(&b, img))
	return b.Bytes()
}

// shownInWindow runs d in a 400×300 window of scale pixels a point for a few
// frames, until the pictures it asked for are in.
func shownInWindow(t testing.TB, d *Document, scale float32) *world.World {
	t.Helper()
	win := platform.NewWindow(platform.Size(400, 300))
	win.Sync(geom.V2(400, 300), geom.V2(400*scale, 300*scale), true)
	win.Add(d)
	w := ember.New().AddEntities(win)
	settlePictures(d, w)
	return w
}

// settlePictures runs frames until d has no picture on its way.
func settlePictures(d *Document, w *world.World) {
	for range 10 {
		w.RunFrames(2)
		d.fetching.Wait()
		if d.ImagesLoading() == 0 {
			w.RunFrames(2)
			if d.ImagesLoading() == 0 {
				return
			}
		}
	}
}

// texturePixels is how many pixels the texture of url holds.
func texturePixels(t testing.TB, d *Document, url string) image.Point {
	t.Helper()
	tex := d.images[url]
	require.NotNil(t, tex, url)
	require.NotNil(t, tex.Image, url)
	return tex.Image.Bounds().Size()
}

func TestAPictureIsDecodedAtTheSizeItIsShownAt(t *testing.T) {
	files := fstest.MapFS{"view.png": {Data: photo(t, 400, 300)}}
	for _, c := range []struct {
		scale float32
		want  image.Point
	}{{1, image.Pt(40, 30)}, {2, image.Pt(80, 60)}} {
		d := usualDocument(Images(files), sheetText(`body { margin: 0 } img { width: 40px }`))
		view := Img(Attr("src", "view.png"))
		d.Body().Append(view)
		shownInWindow(t, d, c.scale)

		assert.Equal(t, c.want, texturePixels(t, d, "view.png"), "at %v pixels a point", c.scale)
		size, ok := d.ImageSize("view.png")
		require.True(t, ok)
		assert.Equal(t, geom.V2(400, 300), size, "its natural size is the file's")
		assert.Equal(t, geom.V2(400, 300), d.images["view.png"].Size())
		assert.Equal(t, geom.V2(40, 30), geom.V2(d.BorderBox(view).W, d.BorderBox(view).H), "laid out by its natural ratio")
		assert.Empty(t, d.Warnings())
	}
}

func TestAPictureShownLargerIsDecodedAgainNeverPastItsSize(t *testing.T) {
	files := fstest.MapFS{"view.png": {Data: photo(t, 400, 300)}}
	d := usualDocument(Images(files), sheetText(`body { margin: 0 }`))
	view := Img(Attr("src", "view.png"), styleText("width: 40px"))
	d.Body().Append(view)
	w := shownInWindow(t, d, 1)
	require.Equal(t, image.Pt(40, 30), texturePixels(t, d, "view.png"))

	view.SetAttr("style", "width: 100px")
	settlePictures(d, w)
	assert.Equal(t, image.Pt(100, 75), texturePixels(t, d, "view.png"), "drawn wider")

	d.SetZoom(2)
	settlePictures(d, w)
	assert.Equal(t, image.Pt(200, 150), texturePixels(t, d, "view.png"), "zoomed in")

	view.SetAttr("style", "width: 40px")
	settlePictures(d, w)
	assert.Equal(t, image.Pt(200, 150), texturePixels(t, d, "view.png"), "shown smaller, it keeps what it has")

	view.SetAttr("style", "width: 1000px")
	settlePictures(d, w)
	assert.Equal(t, image.Pt(400, 300), texturePixels(t, d, "view.png"), "never more than the file holds")
	assert.Equal(t, geom.V2(400, 300), d.images["view.png"].Size())
	assert.Empty(t, d.Warnings())
}

func TestBackgroundAndBorderPicturesAreDecodedAtTheSizeTheyAreDrawn(t *testing.T) {
	files := fstest.MapFS{"wall.png": {Data: photo(t, 200, 100)}, "frame.png": {Data: photo(t, 90, 90)}}
	d := usualDocument(Images(files), sheetText(`body { margin: 0 }
.wall { width: 100px; height: 100px; background: url(wall.png) 0 0 / 20px 10px; }
.frame { width: 10px; height: 10px; border: 10px solid; border-image: url(frame.png) 30; }`))
	d.Body().Append(Div(Class("wall")), Div(Class("frame")))
	shownInWindow(t, d, 1)

	assert.Equal(t, image.Pt(20, 10), texturePixels(t, d, "wall.png"), "a tile's size")
	assert.Equal(t, image.Pt(30, 30), texturePixels(t, d, "frame.png"), "its 30-pixel slices and middle drawn 10 points")
	assert.Empty(t, d.Warnings())
}

func TestSomePicturesKeepAllTheirPixels(t *testing.T) {
	files := fstest.MapFS{
		"view.png":  {Data: photo(t, 400, 300)},
		"sharp.png": {Data: photo(t, 40, 30)},
		"walk.flip": {Data: []byte("FLIP\x10\x20\x30")},
	}
	full := usualDocument(Images(files), FullSizePictures(), sheetText(`img { width: 40px }`))
	full.Body().Append(Img(Attr("src", "view.png")))
	shownInWindow(t, full, 1)
	assert.Equal(t, image.Pt(400, 300), texturePixels(t, full, "view.png"), "decoded whole as a dev setting")
	assert.True(t, full.FullSizePictures())

	d := usualDocument(Images(files), sheetText(`img { width: 4px } .sharp { image-rendering: pixelated }`))
	d.Body().Append(Img(Class("sharp"), Attr("src", "sharp.png")), Img(Attr("src", "walk.flip"), styleText("width: 2px")))
	shownInWindow(t, d, 1)
	assert.Equal(t, image.Pt(40, 30), texturePixels(t, d, "sharp.png"), "pixelated, it needs its texels")
	assert.Equal(t, image.Pt(4, 2), texturePixels(t, d, "walk.flip"), "an animation plays its frames whole")
	assert.False(t, d.FullSizePictures())
	d.SetFullSizePictures(true)
	assert.True(t, d.FullSizePictures())
}

func TestAFetchedPictureLandsAtTheSizeItIsShownAt(t *testing.T) {
	a := &asked{pictures: map[string][]byte{"https://art.test/view.png": photo(t, 400, 300)}}
	d := usualDocument(FetchImages(a.fetch), sheetText(`body { margin: 0 } img { width: 40px }`))
	view := Img(Attr("src", "https://art.test/view.png"))
	d.Body().Append(view)
	w := shownInWindow(t, d, 1)

	assert.Equal(t, image.Pt(40, 30), texturePixels(t, d, "https://art.test/view.png"))
	assert.Equal(t, geom.V2(40, 30), geom.V2(d.BorderBox(view).W, d.BorderBox(view).H))
	assert.Equal(t, ImageReady, d.ImageState("https://art.test/view.png"))

	view.SetAttr("style", "width: 200px")
	settlePictures(d, w)
	assert.Equal(t, image.Pt(200, 150), texturePixels(t, d, "https://art.test/view.png"), "decoded again off the frame")
	assert.Equal(t, []string{"https://art.test/view.png"}, a.urls, "fetched once")
	assert.Empty(t, d.Warnings())
}
