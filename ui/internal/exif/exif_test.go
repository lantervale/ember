package exif_test

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/lantervale/ember/ui/internal/exif"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tiff is a TIFF of one directory holding the orientation tag alone, in
// the byte order given.
func tiff(order binary.ByteOrder, orientation uint16) []byte {
	var b bytes.Buffer
	if order == binary.BigEndian {
		b.WriteString("MM")
	} else {
		b.WriteString("II")
	}
	_ = binary.Write(&b, order, uint16(42))
	_ = binary.Write(&b, order, uint32(8))
	_ = binary.Write(&b, order, uint16(1))
	_ = binary.Write(&b, order, uint16(0x0112))
	_ = binary.Write(&b, order, uint16(3))
	_ = binary.Write(&b, order, uint32(1))
	_ = binary.Write(&b, order, orientation)
	_ = binary.Write(&b, order, uint16(0))
	_ = binary.Write(&b, order, uint32(0))

	return b.Bytes()
}

func quad() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.NRGBA{R: 255, A: 255})
	img.Set(1, 0, color.NRGBA{G: 255, A: 255})
	img.Set(0, 1, color.NRGBA{B: 255, A: 255})
	img.Set(1, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 255})

	return img
}

// jpegWith is a JPEG of a 2×2 picture, an APP1 EXIF segment of t after
// its start.
func jpegWith(t *testing.T, exifData []byte) []byte {
	t.Helper()
	var encoded bytes.Buffer
	require.NoError(t, jpeg.Encode(&encoded, quad(), nil))
	plain := encoded.Bytes()

	payload := append([]byte("Exif\x00\x00"), exifData...)
	var b bytes.Buffer
	b.Write(plain[:2])
	b.Write([]byte{0xff, 0xe1})
	_ = binary.Write(&b, binary.BigEndian, uint16(len(payload)+2))
	b.Write(payload)
	b.Write(plain[2:])

	return b.Bytes()
}

// pngWith is a PNG of a 2×2 picture with an eXIf chunk of exifData
// before its pixels, or after them when late.
func pngWith(t *testing.T, exifData []byte, late bool) []byte {
	t.Helper()
	var encoded bytes.Buffer
	require.NoError(t, png.Encode(&encoded, quad()))
	plain := encoded.Bytes()

	var chunk bytes.Buffer
	_ = binary.Write(&chunk, binary.BigEndian, uint32(len(exifData)))
	body := append([]byte("eXIf"), exifData...)
	chunk.Write(body)
	_ = binary.Write(&chunk, binary.BigEndian, crc32.ChecksumIEEE(body))

	at := 8 + 8 + 13 + 4 // after the signature and IHDR
	if late {
		at = len(plain) - 12 // before IEND
	}
	var b bytes.Buffer
	b.Write(plain[:at])
	b.Write(chunk.Bytes())
	b.Write(plain[at:])

	return b.Bytes()
}

// webpWith is the RIFF of a WebP holding an EXIF chunk of exifData alone.
func webpWith(exifData []byte) []byte {
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(4+8+len(exifData)))
	b.WriteString("WEBP")
	b.WriteString("EXIF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(len(exifData)))
	b.Write(exifData)

	return b.Bytes()
}

func TestAJPEGsOrientationIsReadInEitherByteOrder(t *testing.T) {
	assert.Equal(t, 6, exif.Orientation(jpegWith(t, tiff(binary.BigEndian, 6))))
	assert.Equal(t, 8, exif.Orientation(jpegWith(t, tiff(binary.LittleEndian, 8))))

	var plain bytes.Buffer
	require.NoError(t, jpeg.Encode(&plain, quad(), nil))
	assert.Equal(t, exif.Upright, exif.Orientation(plain.Bytes()), "no EXIF")
	assert.Equal(t, exif.Upright, exif.Orientation(jpegWith(t, tiff(binary.BigEndian, 9))), "out of range")
	assert.Equal(t, exif.Upright, exif.Orientation(jpegWith(t, []byte("MM"))), "cut short")

	still := jpegWith(t, tiff(binary.BigEndian, 6))
	_, err := jpeg.Decode(bytes.NewReader(still))
	require.NoError(t, err, "the segment leaves the picture readable")
}

func TestAPNGsOrientationIsReadBeforeItsPixelsAlone(t *testing.T) {
	early := pngWith(t, tiff(binary.LittleEndian, 3), false)
	assert.Equal(t, 3, exif.Orientation(early))
	_, err := png.Decode(bytes.NewReader(early))
	require.NoError(t, err, "the chunk leaves the picture readable")

	late := pngWith(t, tiff(binary.LittleEndian, 3), true)
	assert.Equal(t, exif.Upright, exif.Orientation(late), "late EXIF data is ignored")
}

func TestAWebPsOrientationIsReadWithOrWithoutTheExifHeader(t *testing.T) {
	assert.Equal(t, 5, exif.Orientation(webpWith(tiff(binary.LittleEndian, 5))))
	headed := append([]byte("Exif\x00\x00"), tiff(binary.BigEndian, 7)...)
	assert.Equal(t, 7, exif.Orientation(webpWith(headed)))
	assert.Equal(t, exif.Upright, exif.Orientation([]byte("not a picture")))
}

func TestTurnShowsEachOrientationUpright(t *testing.T) {
	img := quad()
	a, b, c, d := img.NRGBAAt(0, 0), img.NRGBAAt(1, 0), img.NRGBAAt(0, 1), img.NRGBAAt(1, 1)
	rows := func(o int) [2][2]color.NRGBA {
		out := exif.Turn(img, o)
		require.Equal(t, image.Rect(0, 0, 2, 2), out.Bounds())
		at := func(x, y int) color.NRGBA {
			r, g, bl, al := out.At(x, y).RGBA()
			return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(bl >> 8), A: uint8(al >> 8)}
		}
		return [2][2]color.NRGBA{{at(0, 0), at(1, 0)}, {at(0, 1), at(1, 1)}}
	}
	assert.Same(t, img, exif.Turn(img, exif.Upright), "upright is the picture itself")
	assert.Same(t, img, exif.Turn(img, 0), "unknown is the picture itself")
	assert.Same(t, img, exif.Turn(img, 9), "out of range is the picture itself")
	assert.Equal(t, [2][2]color.NRGBA{{b, a}, {d, c}}, rows(2), "mirrored")
	assert.Equal(t, [2][2]color.NRGBA{{d, c}, {b, a}}, rows(3), "upside down")
	assert.Equal(t, [2][2]color.NRGBA{{c, d}, {a, b}}, rows(4), "flipped")
	assert.Equal(t, [2][2]color.NRGBA{{a, c}, {b, d}}, rows(5), "transposed")
	assert.Equal(t, [2][2]color.NRGBA{{c, a}, {d, b}}, rows(6), "a quarter turn clockwise")
	assert.Equal(t, [2][2]color.NRGBA{{d, b}, {c, a}}, rows(7), "transversed")
	assert.Equal(t, [2][2]color.NRGBA{{b, d}, {a, c}}, rows(8), "a quarter turn anticlockwise")
}

func TestAQuarterTurnSwapsThePicturesSides(t *testing.T) {
	wide := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for o := 1; o <= 8; o++ {
		out := exif.Turn(wide, o)
		if exif.Swaps(o) {
			assert.Equal(t, image.Rect(0, 0, 2, 3), out.Bounds(), "orientation %d", o)
		} else {
			assert.Equal(t, image.Rect(0, 0, 3, 2), out.Bounds(), "orientation %d", o)
		}
	}
}

func TestStoredTurnsAnUprightPictureBack(t *testing.T) {
	img := quad()
	for o := 1; o <= 8; o++ {
		back := exif.Turn(exif.Turn(img, o), exif.Stored(o))
		assert.Equal(t, img.Bounds(), back.Bounds(), "orientation %d", o)
		for _, at := range []image.Point{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			r, g, b, a := back.At(at.X, at.Y).RGBA()
			want := img.NRGBAAt(at.X, at.Y)
			got := color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
			assert.Equal(t, want, got, "orientation %d at %v", o, at)
		}
	}
}
