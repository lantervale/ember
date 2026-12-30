package fonts

import (
	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/internal/memsize"
)

// coverages is the coverage kept of the machine's fonts as one cache of the program's (caches.Cache):
// which characters each of them has.
type coverages struct{}

func (coverages) Stats() caches.Stats {
	coveredMu.Lock()
	defer coveredMu.Unlock()

	bytes := memsize.Map(covered)
	for _, c := range covered {
		bytes += memsize.Struct(c) + memsize.Slice(c.ranges)
	}

	return caches.Stats{
		Name:    "characters of the machine's fonts",
		Entries: len(covered),
		Bytes:   bytes,
	}
}

// Empty lets go of nothing yet: that comes with a limit (ember#2102).
func (coverages) Empty() {}

var _ = caches.Shared.Add(coverages{})
