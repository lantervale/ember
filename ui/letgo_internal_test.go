package ui

import (
	"image"
	"runtime"
	"slices"
	"testing"
	"testing/fstest"
	"time"
	"weak"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/style"
)

// shownPage is a page of a photo at half of its size and a line of text, in a frame of a window's
// Document as a browser's tab is, drawn by it. show has the frame show another page, and draws.
func shownPage(t *testing.T) (*Document, func(page *Document)) {
	t.Helper()
	d := usualDocument(Images(fstest.MapFS{"photo.png": {Data: photo(t, 200, 100)}}))
	d.Body().Append(
		Img(Attr("src", "photo.png"), Styled(style.Width(style.Px(100)))),
		P(Text("a line of letters")),
	)
	shell := usualDocument()
	frame := Iframe(d)
	shell.Body().Append(frame)
	w := shownInWindow(t, shell, 1)
	settlePictures(d, w)

	return d, func(page *Document) {
		shell.SetFrame(frame, page)
		w.RunFrames(1)
	}
}

// fontsDrawn are the fonts the page's letters are drawn in, held weakly.
func fontsDrawn(d *Document) []weak.Pointer[draw.Font] {
	var held []weak.Pointer[draw.Font]
	for _, face := range (pageAtlases{d}).faces() {
		for _, font := range face.Fonts() {
			held = append(held, weak.Make(font))
		}
	}

	return held
}

func gone[T any](held weak.Pointer[T]) func() bool {
	return func() bool {
		runtime.GC()

		return held.Value() == nil
	}
}

func TestLettersAndPicturesOfAPageNotShownAreHeldByNothingOncePutAway(t *testing.T) {
	d, show := shownPage(t)
	fonts := fontsDrawn(d)
	require.NotEmpty(t, fonts)
	texture := weak.Make(d.images["photo.png"])
	other := usualDocument()
	other.Body().Append(P(Text("another page")))
	show(other)
	show(other)

	d.Caches().Empty("glyph atlases")
	d.Caches().Empty("pictures")

	for _, font := range fonts {
		assert.Eventually(t, gone(font), 5*time.Second, 10*time.Millisecond, "a font with its atlas")
	}
	assert.Eventually(t, gone(texture), 5*time.Second, 10*time.Millisecond, "the picture's texture")
	runtime.KeepAlive(d)
}

func TestAPageDrawsAgainWhatWasPutAway(t *testing.T) {
	d, show := shownPage(t)
	pixels := func() image.Image { return d.images["photo.png"].Image }
	before := pixels()
	letters := statsNamed(d.Caches(), "glyph atlases").Entries

	d.Caches().Empty("glyph atlases")
	d.Caches().Empty("pictures")
	assert.Nil(t, pixels())
	assert.Zero(t, statsNamed(d.Caches(), "pictures").Entries)

	show(d)

	assert.Equal(t, before, pixels(), "the same pixels, in the first frame")
	assert.Equal(t, letters, statsNamed(d.Caches(), "glyph atlases").Entries)
}

// TestAFetchedPictureOfShapesPutAwayIsDrawnInTheNextPaint has it drawn on the frame then, and off it
// at any other time.
func TestAFetchedPictureOfShapesPutAwayIsDrawnInTheNextPaint(t *testing.T) {
	d := usualDocument()
	v := &vector{d: d, pic: &shapesPicture{}, async: true}
	v.rasters = []*raster{{drawnAt: vectorFit(20, 20, 1), tex: twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 20, 20)))}}
	d.vectors = map[string]*vector{"shapes": v}
	d.painted = 7

	d.Caches().Empty("pictures")
	assert.Empty(t, v.rasters)

	d.painted++
	assert.NotNil(t, v.Texture(20, 20, 1))
}

// sizesDrawn are the widths the pictures of shapes of d are drawn at.
func sizesDrawn(d *Document) []int {
	var widths []int
	for _, v := range d.vectors {
		for _, r := range v.rasters {
			widths = append(widths, r.w)
		}
	}
	slices.Sort(widths)

	return widths
}

func TestAPictureOfShapesPutAwayComesBackInEachOfItsSizes(t *testing.T) {
	d := usualDocument(Images(fstest.MapFS{"icon.shapes": {Data: shapesFile("w=16 h=16")}}))
	for _, side := range []float64{16, 48} {
		d.Body().Append(Img(
			Attr("src", "icon.shapes"),
			Styled(
				style.Width(style.Px(side)),
				style.Height(style.Px(side)),
			),
		))
	}

	shell := usualDocument()
	frame := Iframe(d)
	shell.Body().Append(frame)
	w := shownInWindow(t, shell, 6)
	atRest := sizesDrawn(d)
	if len(atRest) != 2 {
		t.Fatalf("drawn at %v before it is put away, want two sizes", atRest)
	}

	shell.SetFrame(frame, usualDocument())
	w.RunFrames(3)
	d.Caches().Empty("pictures")
	if left := sizesDrawn(d); len(left) != 0 {
		t.Fatalf("%v are left of a picture put away", left)
	}

	shell.SetFrame(frame, d)
	w.RunFrames(1)
	if back := sizesDrawn(d); !slices.Equal(back, atRest) {
		t.Errorf("the first frame back has it at %v, want %v", back, atRest)
	}
}

func TestASizeUnderWayAsItsPictureIsPutAwayIsDrawnInTheNextPaint(t *testing.T) {
	small, asked := vectorFit(10, 10, 1), vectorFit(20, 20, 1)
	pixels := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for name, drawn := range map[string][]*raster{
		"beside another size": {{drawnAt: small, tex: twod.NewTexture(pixels)}},
		"as its first":        nil,
	} {
		t.Run(name, func(t *testing.T) {
			d := usualDocument()
			v := &vector{
				d:       d,
				pic:     &shapesPicture{},
				async:   true,
				rasters: drawn,
				drawing: map[drawnAt]bool{asked: true},
			}
			d.vectors = map[string]*vector{"shapes": v}
			d.painted = 7

			d.Caches().Empty("pictures")
			d.painted++
			tex := v.Texture(20, 20, 1)
			if tex == nil {
				t.Fatal("the paint after has no picture")
			}

			v.land(asked, image.NewRGBA(image.Rect(0, 0, 20, 20)), nil)
			if len(v.rasters) != 1 || v.rasters[0].tex != tex {
				t.Errorf("%d are kept once the one under way lands, want the one drawn", len(v.rasters))
			}
		})
	}
}
