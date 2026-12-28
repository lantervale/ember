package kit_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func slider(t *testing.T, s *shown) automation.Element {
	t.Helper()
	_, all := s.auto.Snapshot("", "")
	for _, e := range all {
		if e.Role == automation.RoleSlider {
			return e
		}
	}
	t.Fatal("no slider")
	return automation.Element{}
}

func TestASliderIsASliderForAutomationAtItsValue(t *testing.T) {
	s := show(t, html.Label(ui.Text("Volume"), kit.Slider(30)))
	e := slider(t, s)
	assert.Equal(t, "Volume", e.Label, "named by its label")
	assert.EqualValues(t, 30, e.Value)
	assert.True(t, e.Enabled)
}

func TestASliderStepsWithinItsRangeByTheArrows(t *testing.T) {
	sl := kit.Slider(5, kit.Range(0, 10), kit.Step(1))
	s := show(t, sl)
	changed := watch[ui.Changed](s)
	s.doc.Focus(sl)
	s.key(input.KeyRight)
	assert.Equal(t, "6", s.doc.Value(sl))
	require.NotEmpty(t, *changed)
	for range 10 {
		s.key(input.KeyRight)
	}
	assert.Equal(t, "10", s.doc.Value(sl), "never past its max")
}

func TestAClickPutsTheSliderThere(t *testing.T) {
	sl := kit.Slider(0, kit.Step(1))
	s := show(t, sl)
	r := s.doc.BorderBox(sl)
	s.clickAt(geom.V2(r.X+0.75*r.W, r.Y+r.H/2))
	v, err := strconv.ParseFloat(s.doc.Value(sl), 64)
	require.NoError(t, err)
	assert.InDelta(t, 75, v, 1)
}

func TestASliderIsEmberUIsSize(t *testing.T) {
	sl := kit.Slider(50)
	show(t, sl)
	assert.Equal(t, float32(160), dom.BorderBoxOf(sl).W)
	assert.Equal(t, float32(20), dom.BorderBoxOf(sl).H)
}

func TestDraggingASliderMovesItAndChangesItOnRelease(t *testing.T) {
	sl := kit.Slider(0, kit.Step(1))
	s := show(t, sl)
	changed := watch[ui.Changed](s)
	r := s.doc.BorderBox(sl)
	s.in.SetMouse(geom.V2(r.X+0.2*r.W, r.Y+r.H/2))
	s.frames(1)
	s.in.SetMouseButton(input.MouseLeft, true)
	s.frames(1)
	s.in.SetMouse(geom.V2(r.X+0.6*r.W, r.Y+r.H/2))
	s.frames(2)
	assert.Equal(t, "60", s.doc.Value(sl), "it follows the pointer")
	assert.Empty(t, *changed, "nothing committed while held")
	s.in.SetMouse(geom.V2(r.X+2*r.W, r.Y+3*r.H))
	s.frames(2)
	assert.Equal(t, "100", s.doc.Value(sl), "past its end, at its max")
	s.in.SetMouseButton(input.MouseLeft, false)
	s.frames(2)
	assert.Len(t, *changed, 1, "one change on release")
}

func TestADraggedSliderPaintsTheFrame(t *testing.T) {
	sl := kit.Slider(0, kit.Step(1))
	s := show(t, sl)
	r := s.doc.BorderBox(sl)
	s.in.SetMouse(geom.V2(r.X+0.2*r.W, r.Y+r.H/2))
	s.frames(1)
	s.in.SetMouseButton(input.MouseLeft, true)
	s.frames(1)
	before := paintsOf(s)

	s.in.SetMouse(geom.V2(r.X+0.6*r.W, r.Y+r.H/2))
	s.frames(1)

	assert.Equal(t, "60", s.doc.Value(sl), "it follows the pointer")
	assert.Equal(t, before+1, paintsOf(s), "the thumb moved: painted, not replayed")
}

// paintsOf counts the frames s's Document painted rather than replayed.
func paintsOf(s *shown) int {
	n := 0
	for _, c := range s.w.Stats().Counted() {
		if strings.HasPrefix(c.Name, "ui repaints") {
			n += c.N
		}
	}
	return n
}

func TestASliderIsNoInputYetLooksAsOne(t *testing.T) {
	sl := kit.Slider(50)
	s := show(t, sl)

	drawn := map[string]string{}
	for _, p := range css.ComputedStyle(s.doc, sl) {
		drawn[p.Name] = p.Value
	}

	assert.Equal(t, "kit-range", sl.TagName())
	assert.Equal(t, "auto", drawn["appearance"])
	assert.Equal(t, "2px", drawn["border-top-left-radius"], "its focus ring is round, as an input's")
}
