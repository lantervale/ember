package gpu

import (
	"runtime"
	"weak"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/internal/draw"
)

// keptLetters is what a renderer holds on the GPU of the fonts' atlases as one cache
// (caches.Cache): each is a copy of the atlas the font has in Go, whose own bytes the cache
// of its face tells. The list of the program's caches holds the renderer weakly, so one whose
// World is gone goes.
type keptLetters struct {
	r weak.Pointer[webgpu2D]
}

func (k keptLetters) Stats() caches.Stats {
	stats := caches.Stats{Name: "glyph atlases on the GPU"}
	if r := k.r.Value(); r != nil && r.atlases != nil {
		stats.Entries, stats.Bytes = r.atlases.len(), atlasBytes(r.atlases)
	}

	return stats
}

// Empty lets go of nothing yet: that comes with a limit (ember#2101).
func (k keptLetters) Empty() {}

// atlasBytes is the bytes of atlases, whose texels are a byte each.
func atlasBytes(atlases *kept[draw.Font, gpuTexture]) int {
	bytes := 0
	for _, held := range atlases.live {
		bytes += held.gpu.Width * held.gpu.Height
	}

	return bytes
}

// list has r's caches in registry for as long as r lives.
func (r *webgpu2D) list(registry *caches.Registry) {
	unlist := registry.Add(keptLetters{r: weak.Make(r)})
	runtime.AddCleanup(r, func(unlist func()) { unlist() }, unlist)
}
