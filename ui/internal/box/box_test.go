package box_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/stretchr/testify/assert"
)

func TestRectAddsTheParentsAndTheirScroll(t *testing.T) {
	root := &box.Box{Size: geom.V2(800, 600)}
	panel := &box.Box{Pos: geom.V2(10, 20), Size: geom.V2(200, 100), Scroll: geom.V2(0, 30)}
	row := &box.Box{Pos: geom.V2(5, 50), Size: geom.V2(190, 20)}
	root.Append(panel)
	panel.Append(row)
	assert.Equal(t, geom.Rect{X: 15, Y: 40, W: 190, H: 20}, row.Rect())
	assert.Same(t, root, panel.Parent)
}

func TestShownMirrorsRightToLeftText(t *testing.T) {
	f := box.Fragment{Text: "a ≤ (b) « c » é", RTL: true}
	assert.Equal(t, "é « c » (b) ≥ a", f.Shown())
	f.RTL = false
	assert.Equal(t, f.Text, f.Shown())
}

func TestContentRectInsetsBorderAndPadding(t *testing.T) {
	b := &box.Box{Size: geom.V2(100, 50), Border: box.Edges{1, 2, 3, 4}, Padding: box.Edges{10, 10, 10, 10}}
	assert.Equal(t, geom.Rect{X: 14, Y: 11, W: 74, H: 26}, b.ContentRect())
}

// What Chrome 158 answers for boxes of these widths and content wider by 64ths of a px.
func TestContentOverflowsByWholePixels(t *testing.T) {
	const step = 1.0 / 64
	for port, first := range map[float32]float32{100: 32, 100.25: 16, 100.45: 4, 100.5: 64, 100.75: 48} {
		fits, over := port+(first-1)*step, port+first*step
		size := geom.V2(port, port)

		assert.False(t, box.Overflows(fits, port), "%v in %v", fits, port)
		assert.True(t, box.Overflows(over, port), "%v in %v", over, port)

		far := geom.V2(1000, 1000)
		assert.Zero(t, box.ClampScroll(far, geom.Vec2{}, geom.V2(fits, fits), size), "%v in %v scrolls", fits, port)
		assert.NotZero(t, box.ClampScroll(far, geom.Vec2{}, geom.V2(over, over), size), "%v in %v", over, port)
	}
}
