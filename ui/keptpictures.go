package ui

import (
	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/internal/memsize"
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
		case tex == nil:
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

// Empty lets go of nothing yet: that comes with a limit (ember#2103).
func (k keptPictures) Empty() {}
