// Package caches lists the caches of the engine, what each holds and did, and empties
// them: a cache adds itself to a Registry as it is made, so the list needs no touching for
// a later one. Shared holds what every Document and window share; a Document's own are its
// Caches() (decision 0295).
package caches

import (
	"slices"
	"sync"
)

// Stats is what a cache tells of itself.
type Stats struct {
	// Name says what the cache keeps: "parsed sheets", "measured text", "shaped runs",
	// "glyph atlas", "computed styles"…
	Name string
	// Owner says whose it is where one name has several: a glyph atlas's face.
	Owner string
	// Entries and Bytes are what it holds now, Bytes as the cache counts them, 0 where it
	// counts none.
	Entries, Bytes int
	// Limit is its bound, 0 for none: of Bytes when LimitBytes, else of Entries. Each
	// cache has its own: a Document's caches share none with another Document's.
	Limit      int
	LimitBytes bool
	// Hits and Misses are its reads since it was last emptied, found and not; Drops is
	// what left it meanwhile, full or stale.
	Hits, Misses, Drops uint64
}

// Cache is a cache of the engine: what it holds, and emptied at any time, the next frame
// drawing the same pixels.
type Cache interface {
	Stats() Stats
	Empty()
}

// Registry lists caches, in the order added.
type Registry struct {
	mu     sync.Mutex
	caches []Cache
}

// Shared holds the caches every Document and window share: the parsed sheets, the
// gradients' ramps, the engine faces' glyph atlases.
//
//nolint:gochecknoglobals // the one list of what the whole program shares, see the package doc
var Shared = &Registry{}

// Add lists c; what it returns takes c off the list again, for a cache that goes.
func (r *Registry) Add(c Cache) func() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.caches = append(r.caches, c)

	return func() { r.remove(c) }
}

func (r *Registry) remove(c Cache) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.Index(r.caches, c)
	if i < 0 {
		return
	}

	r.caches = slices.Delete(r.caches, i, i+1)
}

// List is the caches, in the order added.
func (r *Registry) List() []Cache {
	r.mu.Lock()
	defer r.mu.Unlock()

	return slices.Clone(r.caches)
}

// Stats is what each cache tells of itself, in the order added.
func (r *Registry) Stats() []Stats {
	list := r.List()
	out := make([]Stats, len(list))
	for i, c := range list {
		out[i] = c.Stats()
	}

	return out
}

// Empty empties every cache named name, and reports how many.
func (r *Registry) Empty(name string) int {
	emptied := 0
	for _, c := range r.List() {
		if c.Stats().Name != name {
			continue
		}
		c.Empty()
		emptied++
	}

	return emptied
}

// EmptyAll empties every cache listed.
func (r *Registry) EmptyAll() {
	for _, c := range r.List() {
		c.Empty()
	}
}
