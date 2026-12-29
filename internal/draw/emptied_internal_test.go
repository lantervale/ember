package draw

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
)

// TestNothingDrawnStaysPastTheEndOfWhatIsEmptied looks past the end of the lists that are cut short
// and kept for their room: a batch there holds its letters and its pictures.
func TestNothingDrawnStaysPastTheEndOfWhatIsEmptied(t *testing.T) {
	font := &Font{}
	drawn := func(c *List) {
		c.PushClip(geom.Rect{W: 5, H: 5})
		c.Rect(geom.Rect{W: 9, H: 9}, color.White)
		c.Batches[len(c.Batches)-1].Atlas = font
		c.PopClip()
	}
	empty := func(t *testing.T, batches []Batch) {
		t.Helper()
		all := batches[:cap(batches)]
		require.NotEmpty(t, all)
		for i := range all {
			assert.Nil(t, all[i].Atlas, "batch %d of %d", i, len(all))
		}
	}

	t.Run("a list for the next frame", func(t *testing.T) {
		var c List
		drawn(&c)
		c.Reset(0)
		empty(t, c.Batches)
	})
	t.Run("a list cut back", func(t *testing.T) {
		var c List
		start := c.Mark()
		drawn(&c)
		c.Truncate(start)
		empty(t, c.Batches)
	})
	t.Run("a recording forgotten", func(t *testing.T) {
		var c List
		var r Recording
		start := c.Mark()
		drawn(&c)
		require.True(t, c.Record(start, &r))
		r.Forget()
		empty(t, r.batches)
	})
}
