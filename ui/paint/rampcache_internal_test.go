package paint

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/caches"
)

func redToBlue(middle float32) []placed {
	return []placed{
		{at: 0, rgba: encoded(red)},
		{at: middle, rgba: encoded(blue)},
		{at: 1, rgba: encoded(red)},
	}
}

func TestTheRampsAreListedWithTheSharedCaches(t *testing.T) {
	assert.Contains(t, caches.Shared.List(), caches.Cache(ramps))
}

func TestARampCacheTellsWhatItHoldsAndEmptiedDrawsTheSame(t *testing.T) {
	c := &rampCache{}
	stops := redToBlue(0.5)

	first := c.ramp(stops, 1, 64)
	c.ramp(stops, 1, 64)
	c.ramp(stops, 1, 32)

	held := caches.Stats{
		Name:    "gradient ramps",
		Entries: 2,
		Bytes:   (64 + 32) * 2 * 4,
		Limit:   rampCap,
		Hits:    1,
		Misses:  2,
	}
	assert.Equal(t, held, c.Stats())

	c.Empty()

	nothing := caches.Stats{
		Name:  "gradient ramps",
		Limit: rampCap,
	}
	assert.Equal(t, nothing, c.Stats())

	again := c.ramp(stops, 1, 64)
	assert.NotSame(t, first, again, "drawn anew")
	assert.Equal(t, first.Image, again.Image, "to the same colours")
}

func TestARampCachePastItsLimitCountsWhatItLetGo(t *testing.T) {
	c := &rampCache{}

	for i := range rampCap + 1 {
		middle := float32(i) / (rampCap + 1)
		c.ramp(redToBlue(middle), 1, 2)
	}

	stats := c.Stats()
	assert.Equal(t, 1, stats.Entries)
	assert.Equal(t, 2*2*4, stats.Bytes)
	assert.Equal(t, uint64(rampCap), stats.Drops)
}
