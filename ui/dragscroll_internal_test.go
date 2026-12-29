package ui

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui/style"
	"github.com/stretchr/testify/assert"
)

func TestADragScrollsByHowFarThePointerIsIntoTheBelt(t *testing.T) {
	cases := map[string]struct {
		pointer, size float32
		want          float32
	}{
		"in the middle":                     {150, 200, 0},
		"20 before the end":                 {280, 200, 0},
		"19 before the end":                 {281, 200, 2},
		"10 past the end":                   {310, 200, 31},
		"half a point less, as a whole one": {309.5, 200, 31},
		"20 after the start":                {120, 200, 0},
		"19 after the start":                {119, 200, -1},
		"10 before the start":               {90, 200, -30},
		"in both belts of a short box":      {116, 30, -4},
		"past the end of a short box":       {160, 30, 51},
	}
	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			assert.InDelta(t, tt.want, intoBelt(tt.pointer, 100, tt.size), 0.001)
		})
	}
}

func TestAFieldScrollsUnderADragAloneNotUnderAPress(t *testing.T) {
	field := Input(Value(strings.Repeat("wide ", 100)))
	SetStyled(
		field,
		style.Width(style.Px(200)),
		style.Padding(style.Px(0)),
		style.BorderWidth(style.Px(0)),
	)
	d, w, in := typed(t, field)
	hit(w, in, lineStart()...)
	box := d.BorderBox(field)
	scrolled := func() float32 { return d.tree.Of[field].Scroll.X }

	near := geom.V2(box.X+box.W-10, box.Y+box.H/2)
	in.SetMouse(near)
	in.SetMouseButton(input.MouseLeft, true)
	w.RunFrames(10)
	assert.Zero(t, scrolled(), "held where it was pressed")

	in.SetMouse(near.Add(geom.V2(1, 0)))
	w.RunFrames(1)
	before := scrolled()
	w.RunFrames(10)
	assert.InDelta(t, 120, scrolled()-before, 0.1, "12 points a frame, 9 before the edge")

	in.SetMouseButton(input.MouseLeft, false)
	w.RunFrames(1)
	stopped := scrolled()
	w.RunFrames(10)
	assert.InDelta(t, stopped, scrolled(), 0.001, "let go, it stays")
}
