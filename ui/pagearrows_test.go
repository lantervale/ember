package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// twoButtonsApart is a button at the top of a page and one 3,000 points down it, the first focused,
// and what presses a key there.
func twoButtonsApart(options ...ui.DocumentOption) (*ui.Document, *ui.Node, func(k input.Key)) {
	options = append(options, ui.InstantScrolls(), css.CSS("body { margin: 0 } .long { height: 3000px }"))
	d := usual.Document(options...)
	top := html.Button(ui.Text("top"))
	d.Body().Append(
		top,
		html.Div(ui.Class("long")),
		html.Button(ui.Text("bottom")),
	)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(d)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(390, 290))
	w.RunFrames(3)
	d.Focus(top)
	w.RunFrames(2)

	return d, top, func(k input.Key) {
		win.Input().SetKey(k, true)
		w.RunFrames(1)
		win.Input().SetKey(k, false)
		w.RunFrames(2)
	}
}

func TestTheArrowsScrollAPageWhateverHasTheFocus(t *testing.T) {
	d, top, press := twoButtonsApart(ui.BrowserSheets(), ui.ScrollingViewport())

	press(input.KeyDown)
	assert.InDelta(t, 40, d.Scroll(d.HTML()).Y, 0.01, "as Chrome's")
	assert.True(t, d.Focused(top))

	press(input.KeyUp)
	assert.Zero(t, d.Scroll(d.HTML()).Y)

	for _, k := range []input.Key{input.KeyUp, input.KeyLeft, input.KeyRight} {
		press(k)
		assert.True(t, d.Focused(top), "a page with nowhere to scroll keeps the focus too")
	}
}

func TestTheArrowsMoveTheFocusInAProgram(t *testing.T) {
	for name, options := range map[string][]ui.DocumentOption{
		"a screen":            nil,
		"a pane that scrolls": {ui.ScrollingViewport()},
	} {
		t.Run(name, func(t *testing.T) {
			d, top, press := twoButtonsApart(options...)
			require.True(t, d.Focused(top))

			press(input.KeyDown)

			assert.False(t, d.Focused(top))
		})
	}
}

func TestTheArrowsWalkOutOfAPageThatAProgramFrames(t *testing.T) {
	page := usual.Document(ui.BrowserSheets(), ui.ScrollingViewport())
	inPage := html.Button(ui.Text("in the page"))
	page.Body().Append(inPage)
	before, beside := html.Button(ui.Text("before")), html.Button(ui.Text("beside"))
	screen := usual.Document(css.CSS("iframe { width: 200px; height: 100px }"))
	screen.Body().Append(
		before,
		html.Iframe(page),
		beside,
	)
	win := platform.NewWindow(platform.Size(600, 300))
	win.Add(screen)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)
	press := func(k input.Key) {
		win.Input().SetKey(k, true)
		w.RunFrames(1)
		win.Input().SetKey(k, false)
		w.RunFrames(2)
	}
	screen.Focus(before)
	press(input.KeyTab)
	require.True(t, page.Focused(inPage))

	press(input.KeyRight)

	assert.True(t, screen.Focused(beside), "no pane of a screen traps the focus")
}
