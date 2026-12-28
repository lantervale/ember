package ui_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// stickyTab is a browser's window in small: a page of a window's size
// showing another, a tab's page, in an iframe, whose sticky header comes
// after a lead of 40 points above 2000 of filler.
type stickyTab struct {
	child  *ui.Document
	header *ui.Node
	w      *world.World
	in     *input.State
}

func newStickyTab(t *testing.T, bars ...ui.DocumentOption) *stickyTab {
	t.Helper()
	s := &stickyTab{header: html.Div(ui.ID("header"))}
	s.child = usual.Document(append([]ui.DocumentOption{ui.ScrollingViewport(), css.CSS(`body { margin: 0 }
#lead { height: 40px } #header { position: sticky; top: 0; height: 20px } #filler { height: 2000px }`)}, bars...)...)
	s.child.Body().Append(html.Div(ui.ID("lead")), s.header, html.Div(ui.ID("filler")))
	host := usual.Document(css.CSS(`html, body { margin: 0; height: 100% }
#tab { display: block; width: 400px; height: 300px; border: 0 }`))
	host.Body().Append(html.Iframe(s.child, ui.ID("tab")))
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(host)
	s.w = ember.New().AddEntities(win)
	s.in = win.Input()
	s.w.RunFrames(2)
	return s
}

// scrolled is how far the tab's page has moved up; stuck where its
// header lies in the tab, in the frame drawn.
func (s *stickyTab) scrolled() float32 { return -s.child.BorderBox(s.child.HTML()).Y }
func (s *stickyTab) stuck() float32    { return s.child.BorderBox(s.header).Y }

func (s *stickyTab) check(t *testing.T, how string) {
	t.Helper()
	if s.scrolled() > 40 {
		require.InDelta(t, 0, s.stuck(), 1e-3, "%s, at %g", how, s.scrolled())
	}
}

func TestATabsStickyHeaderIsAtItsPlaceInEachFrameItsWheelNotchesGlideThrough(t *testing.T) {
	s := newStickyTab(t)
	s.in.SetMouse(geom.V2(200, 150))
	s.w.RunFrames(1)
	for _, lines := range []float32{2, 1, 3, -1, -2} {
		s.in.AddWheel(geom.V2(0, lines))
		for range 30 {
			s.w.RunFrames(1)
			s.check(t, "a notch")
		}
	}
}

func TestATabsStickyHeaderIsAtItsPlaceInEachFrameTheTrackpadScrollsIn(t *testing.T) {
	s := newStickyTab(t)
	s.in.SetMouse(geom.V2(200, 150))
	s.w.RunFrames(1)
	for _, by := range []float32{30, 6, 4, -6, -9} {
		s.in.AddPreciseWheel(geom.V2(0, by))
		s.w.RunFrames(1)
		s.check(t, "the trackpad")
	}
}

func TestATabsStickyHeaderIsAtItsPlaceInEachFrameItsScrollbarIsDraggedThrough(t *testing.T) {
	s := newStickyTab(t)
	grab := geom.V2(400-10+2+3, 4+5)
	s.in.SetMouse(grab)
	s.w.RunFrames(1)
	s.in.SetMouseButton(input.MouseLeft, true)
	s.w.RunFrames(1)
	moved := false
	for _, y := range []float32{20, 45, 80, 60, 30, 50} {
		before := s.scrolled()
		s.in.SetMouse(grab.Add(geom.V2(0, y)))
		s.w.RunFrames(1)
		moved = moved || s.scrolled() != before
		s.check(t, "the drag")
	}
	s.in.SetMouseButton(input.MouseLeft, false)
	s.w.RunFrames(1)
	require.True(t, moved, "the drag moved the tab's page")
}
