package kit_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

// items are ten 20-point labels, more than a 60-point scroll shows.
func items() []ui.Arg {
	const n = 10
	args := make([]ui.Arg, n)
	for i := range n {
		args[i] = kit.Label(fmt.Sprint("item ", i), css.Style("display: block; height: 20px"))
	}
	return args
}

func TestAScrollTurnsByTheWheel(t *testing.T) {
	sc := kit.Scroll(append([]ui.Arg{css.Style("height: 60px")}, items()...)...)
	s := show(t, sc)
	first := sc.Children()[0]
	top := s.doc.BorderBox(first).Y
	s.in.SetMouse(s.doc.BorderBox(sc).Center())
	s.frames(1)
	s.in.AddWheel(geom.V2(0, 1))
	s.frames(14)
	assert.Less(t, s.doc.BorderBox(first).Y, top, "the content moved up")
}

func TestAScrollFillsTheWidthAndClipsItsContent(t *testing.T) {
	sc := kit.Scroll(append([]ui.Arg{css.Style("height: 60px")}, items()...)...)
	show(t, sc)
	assert.Equal(t, float32(60), dom.BorderBoxOf(sc).H)
	assert.Equal(t, float32(400), dom.BorderBoxOf(sc).W)
}

func TestBarModesAreOverflows(t *testing.T) {
	modes := map[string]struct {
		mode           kit.BarMode
		overflow, bars string
	}{
		"auto":   {mode: kit.BarAuto, overflow: "auto", bars: "auto"},
		"always": {mode: kit.BarAlways, overflow: "scroll", bars: "auto"},
		"never":  {mode: kit.BarNever, overflow: "auto", bars: "none"},
	}

	for name, want := range modes {
		t.Run(name, func(t *testing.T) {
			down := kit.Scroll(kit.VerticalBar(want.mode))
			across := kit.Scroll(kit.HorizontalBar(want.mode))
			s := show(t, down, across)

			assert.Equal(t, want.overflow, computed(s, down, "overflow-y"))
			assert.Equal(t, want.bars, computed(s, down, "scrollbar-width"))
			assert.Equal(t, want.overflow, computed(s, across, "overflow-x"))
			assert.Equal(t, want.bars, computed(s, across, "scrollbar-width"))
		})
	}
}

// computed is what a page's script reads of the property name on n.
func computed(s *shown, n *ui.Node, name string) string {
	value, _ := css.ComputedValue(s.doc, n, name)

	return value
}

func TestBarNeverStillTurnsByTheWheel(t *testing.T) {
	sc := kit.Scroll(append([]ui.Arg{css.Style("height: 60px"), kit.VerticalBar(kit.BarNever)}, items()...)...)
	s := show(t, sc)
	first := sc.Children()[0]
	top := s.doc.BorderBox(first).Y
	assert.Equal(t, float32(400), s.doc.BorderBox(first).W, "no gutter")
	s.in.SetMouse(s.doc.BorderBox(sc).Center())
	s.frames(1)
	s.in.AddWheel(geom.V2(0, 1))
	s.frames(14)
	assert.Less(t, s.doc.BorderBox(first).Y, top)
}

func TestAScrollInAColumnShrinksBelowItsContent(t *testing.T) {
	sc := kit.Scroll(append([]ui.Arg{ui.Class("kit-expand")}, items()...)...)
	col := kit.Column(css.Style("height: 100px"), kit.Label("title"), sc)
	show(t, col)
	assert.LessOrEqual(t, dom.BorderBoxOf(sc).Y+dom.BorderBoxOf(sc).H, dom.BorderBoxOf(col).Y+100,
		"min-height 0, as the old ember/ui's Scroll")
}
