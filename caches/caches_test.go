package caches_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/caches"
)

// counted is a cache of a name that counts how often it was emptied.
type counted struct {
	name    string
	emptied int
}

func (c *counted) Stats() caches.Stats { return caches.Stats{Name: c.name, Entries: 3 - c.emptied} }

func (c *counted) Empty() { c.emptied++ }

func TestARegistryListsCachesInOrderAndEmptiesThemByName(t *testing.T) {
	var r caches.Registry
	sheets := &counted{name: "parsed sheets"}
	atlasA := &counted{name: "glyph atlas"}
	atlasB := &counted{name: "glyph atlas"}
	r.Add(sheets)
	removeA := r.Add(atlasA)
	r.Add(atlasB)

	assert.Equal(t, []caches.Cache{sheets, atlasA, atlasB}, r.List())
	assert.Equal(t, "glyph atlas", r.Stats()[1].Name)

	assert.Equal(t, 2, r.Empty("glyph atlas"), "every cache so named")
	assert.Equal(t, 0, r.Empty("nothing"))
	assert.Equal(t, [3]int{0, 1, 1}, [3]int{sheets.emptied, atlasA.emptied, atlasB.emptied})

	removeA()
	r.EmptyAll()

	assert.Equal(t, [3]int{1, 1, 2}, [3]int{sheets.emptied, atlasA.emptied, atlasB.emptied},
		"a cache removed is left alone")
	assert.Equal(t, 2, r.Stats()[0].Entries, "stats are the caches' own")
}

func TestRemovingACacheTwiceIsHarmless(t *testing.T) {
	var r caches.Registry
	remove := r.Add(&counted{name: "a"})

	remove()
	remove()

	assert.Empty(t, r.List())
}
