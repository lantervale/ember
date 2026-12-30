package ui

import (
	"image"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/internal/memsize"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/paint"
)

// keptPictures is what a Document keeps of the pictures it showed as one cache of its (caches.Cache):
// their pixels, each frame of one that moves and each size one of shapes was drawn at, and the files
// that are decoded again at another size. Their copies on the GPU are the renderer's.
type keptPictures struct {
	d *Document
}

func (k keptPictures) Stats() caches.Stats {
	stats := caches.Stats{Name: "pictures"}
	keep := func(bytes int) {
		stats.Entries++
		stats.Bytes += bytes
	}

	for url, tex := range k.d.images {
		switch moving := k.d.playing[url]; {
		case tex == nil || tex.Image == nil:
		case moving != nil:
			keep(moving.pic.Held())
		default:
			keep(memsize.Image(tex.Image))
		}
	}
	for _, v := range k.d.vectors {
		for _, drawn := range v.rasters {
			keep(memsize.Image(drawn.tex.Image))
		}
	}
	for _, pic := range k.d.pictures {
		stats.Bytes += memsize.Slice(pic.data)
	}

	return stats
}

// Empty lets go of the pixels that can be made again: of a picture whose file is kept, and of one of
// shapes. The next paint makes those in view again, at once, so that it draws the same.
func (k keptPictures) Empty() {
	d := k.d
	for url, pic := range d.pictures {
		if d.images[url] == pic.tex {
			pic.letGo()
			d.images[url] = pic.tex
		}
	}
	for _, v := range d.vectors {
		v.letGo()
	}
	d.dropPaint()
}

// letGo gives pic a texture without pixels for the one it has, whose copy on the GPU goes with it. One
// that is still on its way has none yet.
func (pic *pixelPicture) letGo() {
	if pic.pending || pic.decoding != (image.Point{}) {
		return
	}

	pic.tex = twod.NewTexture(nil, twod.Encoded(), twod.Natural(pic.natural.X, pic.natural.Y))
	pic.whole = false
}

// letGo drops the sizes v was drawn at. The next paint draws those it asks for on the frame, also of a
// picture that was fetched and of a size that is still being drawn off it.
func (v *vector) letGo() {
	if len(v.rasters) == 0 && len(v.drawing) == 0 {
		return
	}

	v.rasters, v.asked = nil, nil
	v.atOnce = v.d.painted + 1
}

// dropPaint lets go of what the last paint is replayed from, which holds the letters and the pictures
// it drew. The next frame paints whole.
func (d *Document) dropPaint() {
	d.replay.last, d.replay.recorded = twod.Recording{}, false
	d.replay.live = paint.LiveSet{}
	d.replay.chunk = scrollChunk{}
	d.replay.repaint = true
}
