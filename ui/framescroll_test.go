package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// pageInPage is a page of a button over a text, in an iframe at the top of a page 3,000 points tall.
type pageInPage struct {
	inner, round *ui.Document
	button       *ui.Node
	frame        *ui.Node
	in           *input.State
	w            *world.World
}

func newPageInPage(sheet string, textHeight float32) *pageInPage {
	p := &pageInPage{button: html.Button(ui.Text("button"))}
	p.inner = usual.Document(ui.BrowserSheets(), ui.ScrollingViewport(), css.CSS(sheet))
	p.inner.Body().Append(
		p.button,
		html.Div(ui.Text("words"), css.Style(fmt.Sprintf("height: %gpx", textHeight))),
	)
	p.frame = html.Iframe(p.inner)
	p.round = usual.Document(ui.BrowserSheets(), ui.ScrollingViewport(), ui.InstantScrolls(), css.CSS(framedSheet))
	p.round.Body().Append(p.frame, html.Div(ui.Class("long")))

	win := platform.NewWindow(platform.Size(600, 300))
	win.Add(p.round)
	p.in = win.Input()
	p.w = ember.New().AddEntities(win)
	p.w.RunFrames(3)

	return p
}

// clickText clicks the words of the inner page, which leaves nothing focused in it.
func (p *pageInPage) clickText() {
	box := dom.BorderBoxOf(p.frame)
	p.in.SetMouse(geom.V2(box.X+100, box.Y+60))
	p.w.RunFrames(1)
	p.in.SetMouseButton(input.MouseLeft, true)
	p.w.RunFrames(1)
	p.in.SetMouseButton(input.MouseLeft, false)
	p.w.RunFrames(2)
}

func (p *pageInPage) press(k input.Key) {
	p.in.SetKey(k, true)
	p.w.RunFrames(1)
	p.in.SetKey(k, false)
	p.w.RunFrames(2)
}

// TestAKeyAtTheEndOfAFrameScrollsThePageRoundItAsInChrome holds what Chrome 158 does of each.
func TestAKeyAtTheEndOfAFrameScrollsThePageRoundItAsInChrome(t *testing.T) {
	for _, c := range []struct {
		name, sheet string
		textHeight  float32
		goesOn      bool
	}{
		{name: "plain", textHeight: 200, goesOn: true},
		{name: "contain", sheet: "html { overscroll-behavior: contain }", textHeight: 200},
		{name: "none", sheet: "html { overscroll-behavior: none }", textHeight: 200},
		{name: "contain on the body", sheet: "body { overscroll-behavior: contain }", textHeight: 200, goesOn: true},
		{name: "nothing to scroll", textHeight: 20, goesOn: true},
		{name: "contain, nothing to scroll", sheet: "html { overscroll-behavior: contain }", textHeight: 20},
	} {
		for _, clicked := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, clicked %v", c.name, clicked), func(t *testing.T) {
				p := newPageInPage(c.sheet, c.textHeight)
				if clicked {
					p.clickText()
				} else {
					p.round.Focus(p.frame)
					p.inner.Focus(p.button)
					p.w.RunFrames(2)
				}
				if c.textHeight > 100 {
					p.press(input.KeyEnd)
					assert.Positive(t, p.inner.Scroll(p.inner.HTML()).Y)
					assert.Zero(t, p.round.Scroll(p.round.HTML()).Y)
				}

				p.press(input.KeyDown)

				want := float32(0)
				if c.goesOn {
					want = 40
				}
				assert.InDelta(t, want, p.round.Scroll(p.round.HTML()).Y, 0.01)
			})
		}
	}
}

func TestTabOnAPageJustOpenedFocusesItsFirstControl(t *testing.T) {
	first := html.Button(ui.Text("first"))
	page := usual.Document(ui.BrowserSheets(), ui.ScrollingViewport())
	page.Body().Append(first, html.Button(ui.Text("second")))
	win := platform.NewWindow(platform.Size(600, 300))
	win.Add(page)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)

	win.Input().SetKey(input.KeyTab, true)
	w.RunFrames(2)

	assert.True(t, page.Focused(first), "as Chrome's; a program's Tab is its own until something has the focus")
}

func TestTabLeavesATextFieldOfAFrame(t *testing.T) {
	for name, options := range map[string][]ui.DocumentOption{
		"a browser's page":    {ui.BrowserSheets(), ui.ScrollingViewport()},
		"a pane of a program": nil,
	} {
		t.Run(name, func(t *testing.T) {
			field := html.Input()
			inner := usual.Document(options...)
			inner.Body().Append(field)
			before, after := html.Button(ui.Text("before")), html.Button(ui.Text("after"))
			screen := usual.Document()
			screen.Body().Append(before, html.Iframe(inner), after)
			win := platform.NewWindow(platform.Size(600, 300))
			win.Add(screen)
			w := ember.New().AddEntities(win)
			w.RunFrames(3)
			tab := func(back bool) {
				win.Input().SetKey(input.KeyLeftShift, back)
				win.Input().SetKey(input.KeyTab, true)
				w.RunFrames(1)
				win.Input().SetKey(input.KeyTab, false)
				win.Input().SetKey(input.KeyLeftShift, false)
				w.RunFrames(2)
			}
			screen.Focus(before)

			tab(false)
			require.True(t, inner.Focused(field))
			tab(false)
			assert.True(t, screen.Focused(after), "Tab goes on to what follows the frame")
			assert.False(t, inner.Focused(field))

			tab(true)
			require.True(t, inner.Focused(field))
			tab(true)
			assert.True(t, screen.Focused(before), "Shift and Tab to what stands before it")
		})
	}
}
