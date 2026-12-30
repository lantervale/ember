package gpu //nolint:testpackage // tests the unexported caches of what the GPU holds

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wgpu"
)

func TestTheLettersOnTheGPUAreCountedAsTheyFillIt(t *testing.T) {
	var registry caches.Registry
	r := &webgpu2D{}
	r.list(&registry)
	assert.Equal(t, []caches.Stats{{Name: "glyph atlases on the GPU"}}, registry.Stats(), "before a device is there")

	r.atlases = newKept[draw.Font, gpuTexture]()
	small, large := &draw.Font{}, &draw.Font{}
	r.atlases.set(small, gpuTexture{gpu: &wgpu.Texture{Width: 256, Height: 128}})
	r.atlases.set(large, gpuTexture{gpu: &wgpu.Texture{Width: 512, Height: 512}})
	filled := registry.Stats()[0]

	assert.Equal(t, 2, filled.Entries)
	assert.Equal(t, 256*128+512*512, filled.Bytes)

	r.atlases.set(small, gpuTexture{gpu: &wgpu.Texture{Width: 256, Height: 256}})
	assert.Equal(t, 256*256+512*512, registry.Stats()[0].Bytes, "an atlas that grew is counted once")
	runtime.KeepAlive(small)
	runtime.KeepAlive(large)
	runtime.KeepAlive(r)
}

func TestARendererThatIsGoneIsNoLongerListed(t *testing.T) {
	var registry caches.Registry
	func() { (&webgpu2D{}).list(&registry) }()

	assert.Eventually(t, func() bool {
		runtime.GC()

		return len(registry.List()) == 0
	}, 5*time.Second, 10*time.Millisecond)
}
