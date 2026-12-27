package twod //nolint:testpackage // white-box: shares twod's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
)

type clickProbe struct {
	Item
	clicks int
	held   bool
}

func (p *clickProbe) Draw(c *Canvas) {
	did := c.Interact(geom.Rect{W: 100, H: 100}, "probe")
	p.held = did.Held
	if did.Clicked {
		p.clicks++
	}
}

func TestACancelledPressClicksNothingDrawnOnTheCanvas(t *testing.T) {
	w, win, _ := app()
	probe := &clickProbe{Item: Base()}
	win.Add(Build(probe, "probe"))
	in := win.Input()
	in.SetMouse(geom.V2(10, 10))
	w.RunFrames(1)

	in.SetMouseButton(input.MouseLeft, true)
	w.RunFrames(1)
	assert.True(t, probe.held)

	inputfeed.Of(in).CancelPress()
	w.RunFrames(2)

	assert.False(t, probe.held)
	assert.Zero(t, probe.clicks)
}
