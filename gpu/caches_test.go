package gpu //nolint:testpackage // tests the unexported caches of what the GPU holds

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wgpu"
)

// atlasesOf are the atlases a renderer holds, told in registry, and an atlas of a size to put in them.
func atlasesOf(registry *caches.Registry) (*webgpu2D, func(side int) gpuTexture) {
	r := &webgpu2D{}
	r.listCaches(registry)
	r.atlases = newKept[draw.Font, gpuTexture]()
	r.atlases.told, r.atlases.size = r.letters, atlasSize

	return r, func(side int) gpuTexture { return gpuTexture{gpu: &wgpu.Texture{Width: side, Height: side}} }
}

func TestTheLettersOnTheGPUAreToldAsTheyComeAndGo(t *testing.T) {
	var registry caches.Registry
	r, atlas := atlasesOf(&registry)
	empty := []caches.Stats{
		{Name: "glyph atlases on the GPU"},
		{Name: "pictures on the GPU"},
		{Name: "masks on the GPU"},
	}
	assert.Equal(t, empty, registry.Stats())

	kept, gone := &draw.Font{}, &draw.Font{}
	r.atlases.set(kept, atlas(128))
	r.atlases.set(gone, atlas(512))
	filled := registry.Stats()[0]
	assert.Equal(t, 2, filled.Entries)
	assert.Equal(t, 128*128+512*512, filled.Bytes)

	r.atlases.set(kept, atlas(256))
	assert.Equal(t, 256*256+512*512, registry.Stats()[0].Bytes, "an atlas that grew is counted once")

	runtime.KeepAlive(gone)
	require.Eventually(t, func() bool {
		runtime.GC()

		return r.atlases.sweep(func(gpuTexture) {})
	}, 5*time.Second, 10*time.Millisecond)
	left := registry.Stats()[0]
	assert.Equal(t, 1, left.Entries)
	assert.Equal(t, 256*256, left.Bytes)
	runtime.KeepAlive(kept)
}

// TestTheFigureIsAskedForWhileAnotherWorldDraws reads the program's list off the frame that draws,
// for the race detector, and for Go, which ends a program that goes through a map being written.
func TestTheFigureIsAskedForWhileAnotherWorldDraws(t *testing.T) {
	var registry caches.Registry
	r, atlas := atlasesOf(&registry)
	fonts := make([]draw.Font, 200)

	drawn := make(chan struct{})
	go func() {
		defer close(drawn)
		for i := range fonts {
			r.atlases.set(&fonts[i], atlas(16))
		}
	}()
	for range 2000 {
		registry.Stats()
	}
	<-drawn

	assert.Equal(t, len(fonts), registry.Stats()[0].Entries)
	runtime.KeepAlive(fonts)
}

func TestARendererThatIsGoneIsNoLongerListed(t *testing.T) {
	var registry caches.Registry
	func() { atlasesOf(&registry) }()

	assert.Eventually(t, func() bool {
		runtime.GC()

		return len(registry.List()) == 0
	}, 5*time.Second, 10*time.Millisecond)
}
