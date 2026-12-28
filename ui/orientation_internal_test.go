package ui

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// turnedPNG is a PNG of w by h pixels whose eXIf chunk says it is shown
// a quarter turn clockwise (orientation 6).
func turnedPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var encoded bytes.Buffer
	require.NoError(t, png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, w, h))))
	plain := encoded.Bytes()

	var tiff bytes.Buffer
	tiff.WriteString("MM")
	for _, v := range []any{uint16(42), uint32(8), uint16(1), uint16(0x0112), uint16(3), uint32(1), uint16(6),
		uint16(0), uint32(0)} {
		_ = binary.Write(&tiff, binary.BigEndian, v)
	}
	body := append([]byte("eXIf"), tiff.Bytes()...)
	var chunk bytes.Buffer
	_ = binary.Write(&chunk, binary.BigEndian, uint32(tiff.Len()))
	chunk.Write(body)
	_ = binary.Write(&chunk, binary.BigEndian, crc32.ChecksumIEEE(body))

	afterHeader := 8 + 8 + 13 + 4
	var b bytes.Buffer
	b.Write(plain[:afterHeader])
	b.Write(chunk.Bytes())
	b.Write(plain[afterHeader:])

	return b.Bytes()
}

func TestAPictureIsTurnedByItsExifOrientation(t *testing.T) {
	files := fstest.MapFS{"s.css": {Data: []byte("")}, "photo.png": {Data: turnedPNG(t, 40, 30)}}
	photo := Img(Attr("src", "photo.png"))
	d := usualDocument(sheetFile(files, "s.css"))
	d.Body().Append(photo)
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	assert.Equal(t, geom.V2(30, 40), geom.V2(d.BorderBox(photo).W, d.BorderBox(photo).H),
		"laid out upright, its sides swapped")
	tex := d.image("photo.png")
	require.NotNil(t, tex)
	assert.Equal(t, geom.V2(30, 40), tex.Size(), "drawn upright")
}

func TestAFetchedPictureIsTurnedByItsExifOrientation(t *testing.T) {
	a := &asked{pictures: map[string][]byte{"https://art.test/photo.png": turnedPNG(t, 40, 30)}}
	photo := Img(Attr("src", "https://art.test/photo.png"))
	d := usualDocument(FetchImages(a.fetch))
	d.Body().Append(photo)

	d.Layout(geom.V2(200, 100))
	d.fetching.Wait()
	d.Layout(geom.V2(200, 100))

	assert.Equal(t, geom.V2(30, 40), geom.V2(d.BorderBox(photo).W, d.BorderBox(photo).H), "laid out upright once it lands")
}

func TestImageOrientationNoneShowsAPictureAsStored(t *testing.T) {
	files := fstest.MapFS{
		"s.css":     {Data: []byte("img.stored { image-orientation: none }")},
		"photo.png": {Data: turnedPNG(t, 40, 30)},
	}
	upright := Img(Attr("src", "photo.png"))
	stored := Img(Attr("src", "photo.png"), Class("stored"))
	d := usualDocument(sheetFile(files, "s.css"))
	d.Body().Append(upright, stored)
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	assert.Equal(t, geom.V2(30, 40), geom.V2(d.BorderBox(upright).W, d.BorderBox(upright).H), "from-image, the default")
	assert.Equal(t, geom.V2(40, 30), geom.V2(d.BorderBox(stored).W, d.BorderBox(stored).H),
		"none: as its pixels are stored")
	assert.Equal(t, 6, d.ImageOrientation("photo.png"))
	assert.Equal(t, 1, d.ImageOrientation("missing.png"))
}
