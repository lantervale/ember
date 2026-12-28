package ui_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/cull"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestAPointerFrameOfALongPageFindsTheRoomOfItsSlabs moves the pointer over a long page, each
// frame of which is painted whole: the slabs of its flow record in the room they had. One
// that did not find it again would take most of a megabyte a frame.
func TestAPointerFrameOfALongPageFindsTheRoomOfItsSlabs(t *testing.T) {
	// a check paints each frame more than once
	t.Cleanup(kept.Set(kept.On, nil))
	t.Cleanup(cull.Set(cull.On, nil))
	doc, w, win := longPage(t, 800)
	ui.ScrollTo(doc, doc.HTML(), geom.V2(0, ui.ScrollSize(doc, doc.HTML()).Y/2))
	move := func(frames int) {
		for i := range frames {
			win.Input().SetMouse(geom.V2(float32(40+i*13%900), float32(30+i*7%640)))
			w.RunFrames(1)
		}
	}
	move(20)

	const frames = 60
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	move(frames)
	runtime.ReadMemStats(&after)

	assert.Less(t, (after.TotalAlloc-before.TotalAlloc)/frames, uint64(200<<10), "bytes a frame")
}
