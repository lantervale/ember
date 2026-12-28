package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

func TestADocumentListsWhatScrolledInTheOrderItFirstDid(t *testing.T) {
	s := newScroller(t, ui.InstantScrolls())
	assert.Empty(t, s.doc.Scrolled(), "nothing scrolled yet")

	s.wheel(s.doc.BorderBox(s.list).Center(), geom.V2(0, 1))
	assert.Equal(t, []*ui.Node{s.list}, s.doc.Scrolled())

	s.doc.SetScroll(s.outer, geom.V2(0, 5))
	s.doc.SetScroll(s.list, geom.V2(0, 0))
	s.w.RunFrames(1)
	assert.Equal(t, []*ui.Node{s.list, s.outer}, s.doc.Scrolled(), "each once, one back at its start too")

	s.list.Remove()
	s.w.RunFrames(1)
	assert.Equal(t, []*ui.Node{s.outer}, s.doc.Scrolled(), "one that left the Document is forgotten")
}

func TestAScrollIsUnderWayUntilItsGlideEnds(t *testing.T) {
	s := newScroller(t)
	assert.False(t, s.doc.ScrollUnderWay(s.list))

	s.in.SetMouse(s.doc.BorderBox(s.list).Center())
	s.w.RunFrames(1)
	s.in.AddWheel(geom.V2(0, 1))
	s.w.RunFrames(1)
	assert.True(t, s.doc.ScrollUnderWay(s.list), "the notch glides")
	assert.False(t, s.doc.ScrollUnderWay(s.outer), "and no other")

	s.w.RunFrames(16)
	assert.False(t, s.doc.ScrollUnderWay(s.list), "it came to rest")
}

func TestAScrollIsUnderWayUntilATrackpadsGestureEnds(t *testing.T) {
	s := newScroller(t)
	s.in.SetMouse(s.doc.BorderBox(s.list).Center())
	s.w.RunFrames(1)
	s.in.AddPreciseWheel(geom.V2(0, 2.5))
	s.w.RunFrames(1)
	assert.True(t, s.doc.ScrollUnderWay(s.list), "the fingers may go on")
	s.w.RunFrames(4)
	assert.False(t, s.doc.ScrollUnderWay(s.list))
}

func TestAScrollIsUnderWayWhileItsThumbIsHeldStill(t *testing.T) {
	s := newScroller(t)
	list := s.doc.BorderBox(s.list)
	grab := geom.V2(list.X+list.W-5, list.Y+9)
	s.in.SetMouse(grab)
	s.w.RunFrames(1)
	s.in.SetMouseButton(input.MouseLeft, true)
	s.w.RunFrames(1)
	s.in.SetMouse(grab.Add(geom.V2(0, 30)))
	s.w.RunFrames(20)
	assert.True(t, s.doc.ScrollUnderWay(s.list), "the thumb is held, however still")

	s.in.SetMouseButton(input.MouseLeft, false)
	s.w.RunFrames(2)
	assert.False(t, s.doc.ScrollUnderWay(s.list))
}
