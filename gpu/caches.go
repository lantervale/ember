package gpu

import (
	"runtime"
	"sync/atomic"

	"github.com/lantervale/ember/caches"
)

// heldCache is a cache (caches.Cache) of what a renderer holds on the GPU, told by two numbers that
// the renderer keeps up: the list it is in is the whole program's, and may be read while another World
// draws.
type heldCache struct {
	name           string
	entries, bytes atomic.Int64
}

// changed notes that so many more are held, and of so many more bytes.
func (h *heldCache) changed(entries, bytes int) {
	h.entries.Add(int64(entries))
	h.bytes.Add(int64(bytes))
}

func (h *heldCache) Stats() caches.Stats {
	return caches.Stats{
		Name:    h.name,
		Entries: int(h.entries.Load()),
		Bytes:   int(h.bytes.Load()),
	}
}

// Empty lets go of nothing yet: that comes with a limit (ember#2101 for letters, ember#2103 for
// pictures).
func (h *heldCache) Empty() {}

// listCaches has what r holds in registry for as long as r lives. All are copies: of the fonts'
// atlases, whose own bytes in Go the cache of their face tells, of the pictures that were drawn, a
// Document's among them, which lists those itself, and of the masks of one channel (coverageOf).
func (r *webgpu2D) listCaches(registry *caches.Registry) {
	r.letters = &heldCache{name: "glyph atlases on the GPU"}
	r.pictures = &heldCache{name: "pictures on the GPU"}
	r.coverages = &heldCache{name: "masks on the GPU"}

	for _, held := range []*heldCache{r.letters, r.pictures, r.coverages} {
		unlist := registry.Add(held)
		runtime.AddCleanup(r, func(unlist func()) { unlist() }, unlist)
	}
}
