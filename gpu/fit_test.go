package gpu //nolint:testpackage // tests the unexported cut of a list to the device's limits

import (
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// squares is a list of batches of n squares each, a clip apart.
func squares(batches, n int) *draw.List {
	c := &draw.List{}
	c.Reset(0)
	for b := range batches {
		c.PushClip(geom.Rect{W: float32(100 + b), H: 100})
		for range n {
			c.Rect(geom.Rect{W: 10, H: 10}, color.White)
		}
		c.PopClip()
	}

	return c
}

func TestAListThatFitsIsDrawnWhole(t *testing.T) {
	c := squares(3, 10)
	p, err := wholeRoom().fit(len(c.Vertices), c.Indices, c.Batches)
	require.NoError(t, err)
	assert.Equal(t, len(c.Vertices), p.vertices)
	assert.Equal(t, len(c.Indices), p.indices)
	assert.Len(t, p.batches, 3)
}

func TestAListPastTheBuffersIsCutToWholeTriangles(t *testing.T) {
	c := squares(3, 10)
	whole := part{vertices: len(c.Vertices), indices: len(c.Indices), batches: c.Batches}
	for name, r := range map[string]room{
		"vertices": {whole.vertexBytes() / 2, maxBuffer, maxBuffer},
		"indices":  {maxBuffer, whole.indexBytes() / 2, maxBuffer},
		"batches":  {maxBuffer, maxBuffer, 2 * uniformStride},
		"nothing":  {},
	} {
		t.Run(name, func(t *testing.T) {
			p, err := r.fit(len(c.Vertices), c.Indices, c.Batches)
			require.Error(t, err)
			require.True(t, r.fits(p), "what is drawn fits")
			if name == "nothing" {
				assert.Zero(t, p.indices)
				return
			}
			assert.NotZero(t, p.indices)
			for _, b := range p.batches {
				assert.Zero(t, b.Count%3)
				for _, i := range c.Indices[b.First : b.First+b.Count] {
					assert.Less(t, int(i), p.vertices)
				}
			}
		})
	}
	assert.Equal(t, 60, c.Batches[2].Count, "the list itself is left as it was")
}

func TestRecordingsTakeTheUniformsThatAreLeft(t *testing.T) {
	r := room{uniforms: 3*uniformStride + 1}

	n, err := r.slots(3)
	require.NoError(t, err)
	assert.Equal(t, 3, n)

	n, err = r.slots(4)
	require.Error(t, err)
	assert.Equal(t, 3, n)
}
