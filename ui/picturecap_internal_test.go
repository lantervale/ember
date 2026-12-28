package ui

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// declaredPNG is a PNG whose header declares w×h pixels and whose data
// holds next to nothing: a few bytes that would decode to gigabytes.
func declaredPNG(w, h uint32) []byte {
	var out bytes.Buffer
	out.WriteString("\x89PNG\r\n\x1a\n")
	header := make([]byte, 13)
	binary.BigEndian.PutUint32(header[0:], w)
	binary.BigEndian.PutUint32(header[4:], h)
	header[8] = 8
	header[9] = 6
	chunk(&out, "IHDR", header)
	chunk(&out, "IDAT", []byte{0x78, 0x9c, 0x03, 0x00, 0x00, 0x00, 0x00, 0x01})
	chunk(&out, "IEND", nil)
	return out.Bytes()
}

func chunk(out *bytes.Buffer, kind string, data []byte) {
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(data)))
	out.Write(length)
	sum := crc32.NewIEEE()
	sum.Write([]byte(kind))
	sum.Write(data)
	out.WriteString(kind)
	out.Write(data)
	check := make([]byte, 4)
	binary.BigEndian.PutUint32(check, sum.Sum32())
	out.Write(check)
}

// declaredGIF is a GIF whose screen is w×h pixels and that holds no
// frame.
func declaredGIF(w, h uint16) []byte {
	var out bytes.Buffer
	out.WriteString("GIF89a")
	size := make([]byte, 4)
	binary.LittleEndian.PutUint16(size[0:], w)
	binary.LittleEndian.PutUint16(size[2:], h)
	out.Write(size)
	out.Write([]byte{0, 0, 0, 0x3b})
	return out.Bytes()
}

func servedOnly(data []byte) ImageFetcher {
	return func(string, RequestModifiers) ([]byte, error) { return data, nil }
}

func TestAPictureDeclaringMorePixelsThanTheCapIsRefusedUndecoded(t *testing.T) {
	for name, data := range map[string][]byte{
		"a PNG past the side":   declaredPNG(30000, 30000),
		"a PNG past the pixels": declaredPNG(8000, 8000),
		"a GIF past the side":   declaredGIF(65535, 65535),
	} {
		t.Run(name, func(t *testing.T) {
			got := fetched("huge", servedOnly(data), false)
			require.Error(t, got.err)
			assert.True(t, errors.Is(got.err, errTooLarge), "%v", got.err)
			assert.Nil(t, got.img)
			assert.Nil(t, got.anim)

			d := usualDocument()
			assert.Nil(t, d.decoded("huge", data))
			assert.NotEmpty(t, d.Warnings(), "the page is told")
		})
	}
}

func TestAPictureAtTheCapIsDecoded(t *testing.T) {
	var out bytes.Buffer
	img := image.NewNRGBA(image.Rect(0, 0, 16384, 1))
	img.Set(0, 0, color.White)
	require.NoError(t, png.Encode(&out, img))
	got := fetched("long", servedOnly(out.Bytes()), true)
	require.NoError(t, got.err)
	assert.Equal(t, 16384, got.img.Bounds().Dx())
}
