package ui

import "github.com/lantervale/ember/caches"

// keptLayout is what a Document keeps of its layout for the next one as one cache of its
// (caches.Cache): the nodes, and each paragraph taken apart for its lines. The boxes are the
// page's own, and not of it.
type keptLayout struct {
	d *Document
}

func (k keptLayout) Stats() caches.Stats {
	stats := caches.Stats{Name: "kept layout"}
	if tree := k.d.tree; tree != nil && tree.Kept != nil {
		held := tree.Kept.Held()
		stats.Entries, stats.Bytes = held.Elements, held.Bytes
	}

	return stats
}

// Empty lets go of nothing yet: that comes with a limit (ember#2100).
func (k keptLayout) Empty() {}
