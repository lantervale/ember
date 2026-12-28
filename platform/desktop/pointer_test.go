package desktop //nolint:testpackage // tests the unexported way GLFW's places reach the input

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/platform"
)

func TestAPlaceOutOfTheWindowIsTheDragsAlone(t *testing.T) {
	tests := map[string]struct {
		x, y   float64
		locked bool
		inside bool
	}{
		"in the window":           {x: 20, y: 30, inside: true},
		"past its right edge":     {x: 201, y: 30},
		"above it":                {x: 20, y: -1},
		"locked, past every edge": {x: -4000, y: 30, locked: true, inside: true},
		"locked, still over it":   {x: 20, y: 30, locked: true, inside: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			win := platform.NewWindow()
			size := geom.V2(200, 100)
			win.Sync(size, size, true)
			feed := inputfeed.Of(win.Input())
			feed.SetPointerLocked(tt.locked)

			placePointer(win, tt.x, tt.y)
			feed.BeginFrame()

			assert.Equal(t, geom.V2(float32(tt.x), float32(tt.y)), win.Input().Mouse())
			assert.Equal(t, tt.inside, win.Input().PointerInside())
		})
	}
}
