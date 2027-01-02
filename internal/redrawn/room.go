package redrawn

import (
	"image"
	"sync"
)

// rooms are pixels that were spent, for the next picture as large. The collector takes those nobody asks
// for.
//
//nolint:gochecknoglobals // shared by every picture, safe for each goroutine
var rooms sync.Pool

// worthKeeping is the least room that is kept: asking for a small one costs nothing.
const worthKeeping = 1 << 20

// Room is a clear picture of w×h pixels, in room that another was done with where there is some.
func Room(w, h int) *image.RGBA {
	const pixel = 4
	size := pixel * w * h
	if size >= worthKeeping {
		if room, ok := rooms.Get().(*[]uint8); ok && cap(*room) >= size {
			pix := (*room)[:size]
			clear(pix)

			return &image.RGBA{Pix: pix, Stride: pixel * w, Rect: image.Rect(0, 0, w, h)}
		}
	}

	return image.NewRGBA(image.Rect(0, 0, w, h))
}

// giveBack keeps the room of pixels, which nobody holds any more.
func giveBack(pixels *image.RGBA) {
	if cap(pixels.Pix) < worthKeeping {
		return
	}
	room := pixels.Pix[:0]
	pixels.Pix = nil
	rooms.Put(&room)
}
