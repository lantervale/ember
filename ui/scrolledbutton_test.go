package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember"
	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scrolledRows is a scroll container of rows wider and taller than it, so
// both its bars show, then a button.
type scrolledRows struct {
	t      *testing.T
	w      *world.World
	win    *platform.Window
	doc    *ui.Document
	box    *ui.Node
	button *ui.Node
	clicks int
}

func newScrolledRows(t *testing.T, css string) *scrolledRows {
	t.Helper()
	s := &scrolledRows{t: t}
	s.doc = usual.Document(embercss.CSS(`
		#rows { overflow: auto; width: 300px; height: 200px; }
		.row { width: 600px; height: 20px; }
		button { height: 20px; margin: 0; }
	` + css))
	s.box = html.Div(ui.ID("rows"))
	for i := range 25 {
		s.box.Append(html.Div(ui.Class("row"), ui.Text(fmt.Sprint("row ", i))))
	}
	s.button = html.Button(ui.Text("Load more"), ui.OnClick(func() { s.clicks++ }))
	s.box.Append(s.button)
	for i := range 25 {
		s.box.Append(html.Div(ui.Class("row"), ui.Text(fmt.Sprint("after ", i))))
	}
	s.doc.Body().Append(s.box)

	s.win = platform.NewWindow(platform.Size(800, 600))
	s.win.Add(s.doc)
	s.w = ember.New().AddEntities(s.win)
	s.w.RunFrames(2)

	return s
}

// click presses the middle of the button through the window's input.
func (s *scrolledRows) click() {
	s.t.Helper()
	r, ok := s.doc.BoxOf(s.button)
	require.True(s.t, ok)
	middle := geom.V2(r.X+r.W/2, r.Y+r.H/2)
	assert.Same(s.t, s.button, s.doc.ElementAt(middle), "at %v, the button at %v", middle, r)

	in := s.win.Input()
	in.SetMouse(middle)
	s.w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, true)
	s.w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, false)
	s.w.RunFrames(2)
	assert.Equal(s.t, 1, s.clicks)
}

func TestAButtonInAScrolledContainerTakesTheClick(t *testing.T) {
	for name, y := range map[string]float32{"by some rows": 400, "to the end": 1e6} {
		t.Run(name, func(t *testing.T) {
			s := newScrolledRows(t, "button ~ .row { display: none; }")
			ui.ScrollTo(s.doc, s.box, geom.V2(0, y))
			s.w.RunFrames(1)
			s.click()
		})
	}
}

// What is scrolled into view stops beside the scrollbars, not under them:
// a click there is the scroll container's (ember#809).
func TestWhatIsScrolledIntoViewIsClearOfTheScrollbars(t *testing.T) {
	for name, css := range map[string]string{
		"below":         "",
		"to the right":  "button { display: block; width: 80px; margin-left: 500px; }",
		"right to left": "#rows { direction: rtl; } button { display: block; width: 80px; margin-right: 500px; }",
	} {
		t.Run(name, func(t *testing.T) {
			s := newScrolledRows(t, css)
			s.doc.ScrollIntoView(s.button)
			s.w.RunFrames(2)

			view, _ := s.doc.BoxOf(s.box)
			r, _ := s.doc.BoxOf(s.button)
			assert.LessOrEqual(t, r.Y+r.H, view.Y+view.H-15, "the horizontal bar is 15 points")
			if name == "right to left" {
				assert.GreaterOrEqual(t, r.X, view.X+15)
			} else {
				assert.LessOrEqual(t, r.X+r.W, view.X+view.W-15)
			}
			s.click()
		})
	}
}
