package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestAPositionedElementIsAlignedInItsLine puts an element without insets at the start of a
// line 40 points tall: across, its place is a point, and down it is the line.
func TestAPositionedElementIsAlignedInItsLine(t *testing.T) {
	for style, want := range map[string]geom.Vec2{
		"":                                   geom.V2(0, 0),
		"justify-self: center":               geom.V2(-10, 0),
		"justify-self: end; left: 5px":       geom.V2(5, 0),
		"justify-self: end":                  geom.V2(-20, 0),
		"align-self: center":                 geom.V2(0, 15),
		"align-self: end":                    geom.V2(0, 30),
		"justify-self: end; align-self: end": geom.V2(-20, 30),
		"justify-self: safe end; align-self: end": geom.V2(0, 30),
	} {
		tip := Div(Attr("style", "position: absolute; width: 20px; height: 10px; "+style))
		line := Div(Attr("style", "position: relative; line-height: 40px"), tip, Text("text"))
		d := usualDocument()
		d.Body().Append(line)

		d.Layout(geom.V2(400, 300))

		assert.InDelta(t, want.X, tip.Box().X-line.Box().X, 0.01, style)
		assert.InDelta(t, want.Y, tip.Box().Y-line.Box().Y, 0.01, style)
	}
}
