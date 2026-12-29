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

		assert.InDelta(t, want.X, d.BorderBox(tip).X-d.BorderBox(line).X, 0.01, style)
		assert.InDelta(t, want.Y, d.BorderBox(tip).Y-d.BorderBox(line).Y, 0.01, style)
	}
}

// TestAnElementsOwnSidesInAVerticalLineAreTheLines aligns an element, first in a vertical line,
// by its own start and end: they are the line's, turned round where its direction is another.
func TestAnElementsOwnSidesInAVerticalLineAreTheLines(t *testing.T) {
	for _, c := range []struct {
		style string
		want  float32
	}{
		{"justify-self: self-start", 0},
		{"justify-self: self-end", -10},
		{"justify-self: self-start; direction: rtl", -10},
		{"justify-self: self-end; direction: rtl", 0},
	} {
		tip := Div(Attr("style", "position: absolute; width: 20px; height: 10px; "+c.style))
		line := Div(Attr("style", "position: relative; writing-mode: vertical-rl"), tip, Text("text"))
		d := usualDocument()
		d.Body().Append(line)

		d.Layout(geom.V2(400, 300))

		assert.InDelta(t, c.want, d.BorderBox(tip).Y-d.BorderBox(line).Y, 0.01, c.style)
	}
}
