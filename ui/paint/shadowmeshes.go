package paint

import (
	"sync"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/internal/memsize"
	"github.com/lantervale/ember/ui/internal/shadowroom"
)

// maxMeshes is how many meshes of shadows are kept at most.
const maxMeshes = 256

// shadowMeshes keeps the meshes made, up to maxMeshes and, all told, the points shadowroom
// allows, then starts over with the last; shadowPoints are theirs.
//
//nolint:gochecknoglobals // a cache every paint shares, under its mutex
var (
	shadowMeshes   = map[shadowKey]*mesh{}
	shadowPoints   int
	shadowMeshesMu sync.Mutex
	// shadowHits and shadowMisses count the meshes asked for that were held and were not,
	// shadowDrops those that left.
	shadowHits, shadowMisses, shadowDrops uint64
)

// shadowMesh is the mesh of k's shadow in its box's own space, made once.
func shadowMesh(k shadowKey) *mesh {
	shadowMeshesMu.Lock()
	defer shadowMeshesMu.Unlock()
	if m, ok := shadowMeshes[k]; ok {
		shadowHits++
		return m
	}
	shadowMisses++

	build := buildInsetMesh
	if k.outer {
		build = buildOuterMesh
	}
	m := build(k)
	if len(shadowMeshes) >= maxMeshes || shadowPoints+len(m.points) > shadowroom.Limit() {
		dropShadowMeshes()
	}
	shadowMeshes[k] = m
	shadowPoints += len(m.points)

	return m
}

// dropShadowMeshes lets go of every mesh kept, under the mutex.
func dropShadowMeshes() {
	shadowDrops += uint64(len(shadowMeshes))
	clear(shadowMeshes)
	shadowPoints = 0
}

// shadowMeshCache is the meshes as one cache of the program's (caches.Cache).
type shadowMeshCache struct{}

//nolint:gochecknoglobals // listed once, and bounded through ui
var _ = listShadowMeshes()

func listShadowMeshes() func() {
	c := shadowMeshCache{}
	shadowroom.Cut = c.cut
	shadowroom.Held = c.points

	return caches.Shared.Add(c)
}

func (shadowMeshCache) Stats() caches.Stats {
	shadowMeshesMu.Lock()
	defer shadowMeshesMu.Unlock()

	bytes := memsize.Map(shadowMeshes)
	for _, m := range shadowMeshes {
		bytes += memsize.Struct(m) + memsize.Slice(m.points) + memsize.Slice(m.colors) + memsize.Slice(m.indices)
	}

	return caches.Stats{
		Name:    "shadows",
		Entries: len(shadowMeshes),
		Bytes:   bytes,
		Limit:   maxMeshes,
		Hits:    shadowHits,
		Misses:  shadowMisses,
		Drops:   shadowDrops,
	}
}

func (shadowMeshCache) Empty() {
	shadowMeshesMu.Lock()
	defer shadowMeshesMu.Unlock()

	clear(shadowMeshes)
	shadowPoints = 0
	shadowHits, shadowMisses, shadowDrops = 0, 0, 0
}

// cut lets go of the meshes where they have more points than the limit.
func (shadowMeshCache) cut() {
	shadowMeshesMu.Lock()
	defer shadowMeshesMu.Unlock()
	if shadowPoints > shadowroom.Limit() {
		dropShadowMeshes()
	}
}

func (shadowMeshCache) points() int {
	shadowMeshesMu.Lock()
	defer shadowMeshesMu.Unlock()

	return shadowPoints
}
