package ui

import (
	"image"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/animated"
	"github.com/lantervale/ember/ui/style"
)

// TestThePicturesKeptAreToldByTheirPixelsAndTheirFile shows one at half of its size, as which it is
// decoded: its file is kept to decode it larger.
func TestThePicturesKeptAreToldByTheirPixelsAndTheirFile(t *testing.T) {
	file := photo(t, 200, 100)
	d := usualDocument(Images(fstest.MapFS{"photo.png": {Data: file}}))
	assert.Zero(t, statsNamed(d.Caches(), "pictures").Bytes)

	d.Body().Append(Img(Attr("src", "photo.png"), Styled(style.Width(style.Px(100)))))
	shownInWindow(t, d, 1)
	kept := statsNamed(d.Caches(), "pictures")

	assert.Equal(t, 1, kept.Entries)
	assert.InDelta(t, 100*50*4+len(file), kept.Bytes, 600, "the file's array may have some room more")
}

func TestThePicturesKeptHaveEachFrameAndEachSizeDrawn(t *testing.T) {
	frame := func() *image.NRGBA { return image.NewNRGBA(image.Rect(0, 0, 10, 10)) }
	drawn := func(side int) *raster {
		return &raster{tex: twod.NewTexture(image.NewRGBA(image.Rect(0, 0, side, side)))}
	}
	d := usualDocument()
	d.images = map[string]*twod.Texture{
		"moving": d.play("moving", &animated.Picture{Frames: []*image.NRGBA{frame(), frame(), frame()}}),
		"broken": nil,
	}
	d.vectors = map[string]*vector{"shapes": {rasters: []*raster{drawn(20), drawn(30)}}}

	kept := statsNamed(d.Caches(), "pictures")

	assert.Equal(t, 3, kept.Entries, "one that moves, and two sizes of one of shapes")
	assert.Equal(t, 3*10*10*4+20*20*4+30*30*4, kept.Bytes)
}
