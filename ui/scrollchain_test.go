package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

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

// covered is a list with a menu over it, its scroll bar too.
type covered struct {
	doc        *ui.Document
	w          *world.World
	in         *input.State
	list, menu *ui.Node
	clicks     int
}

func newCovered(list, menu string, inside bool) *covered {
	c := &covered{}
	c.menu = html.Button(
		css.Style("top: 0; left: 0; width: 200px; height: 100px; z-index: 1; "+menu),
		ui.OnClick(func() { c.clicks++ }),
	)
	c.list = html.Div(
		css.Style("width: 200px; height: 100px; overflow: scroll; "+list),
		html.Div(css.Style("height: 400px")),
	)
	c.doc = usual.Document()
	c.doc.Body().Append(html.Div(css.Style("position: absolute; top: 0; left: 0"), c.list))
	if inside {
		c.list.Append(c.menu)
	} else {
		c.doc.Body().Append(c.menu)
	}

	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(c.doc)
	c.w = ember.New().AddEntities(win)
	c.in = win.Input()
	c.w.RunFrames(2)

	return c
}

func (c *covered) scrolled() float32 { return c.doc.Scroll(c.list).Y }

// What Chrome 158 does with each: a list scrolls by a box it holds only where it moves it.
func TestAListScrollsByWhatItMovesAlone(t *testing.T) {
	const relative = "position: relative"
	tests := map[string]struct {
		list, menu string
		inside     bool
		moves      bool
	}{
		"a menu beside it":                   {"", "position: absolute", false, false},
		"an absolute menu it does not place": {"", "position: absolute", true, false},
		"an absolute menu it places":         {relative, "position: absolute", true, true},
		"a fixed menu":                       {relative, "position: fixed", true, false},
		"a fixed menu, the list transformed": {"transform: translateX(0)", "position: fixed", true, true},
		"an absolute menu, list transformed": {"transform: translateX(0)", "position: absolute", true, true},
		"a menu in the flow":                 {"", "position: relative; margin-top: -400px; display: block", true, true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Run("the wheel", func(t *testing.T) {
				c := newCovered(test.list, test.menu, test.inside)
				c.in.SetMouse(geom.V2(50, 50))
				c.w.RunFrames(1)
				c.in.AddWheel(geom.V2(0, 1))
				c.w.RunFrames(settle)
				assert.Equal(t, test.moves, c.scrolled() > 0)
			})
			t.Run("a key", func(t *testing.T) {
				c := newCovered(test.list, test.menu, test.inside)
				c.doc.Focus(c.menu)
				c.w.RunFrames(2)
				c.in.SetKey(input.KeyPageDown, true)
				c.w.RunFrames(1)
				c.in.SetKey(input.KeyPageDown, false)
				c.w.RunFrames(settle)
				assert.Equal(t, test.moves, c.scrolled() > 0)
			})
			t.Run("into view", func(t *testing.T) {
				c := newCovered(test.list, test.menu, test.inside)
				c.doc.SetScroll(c.list, geom.V2(0, 300))
				c.w.RunFrames(2)
				c.doc.ScrollToStart(c.menu)
				c.w.RunFrames(settle)
				assert.Equal(t, test.moves, c.scrolled() < 300)
			})
		})
	}
}

func TestAMenuOverAScrollBarTakesThePress(t *testing.T) {
	for name, inside := range map[string]bool{"beside the list": false, "in the list": true} {
		t.Run(name, func(t *testing.T) {
			c := newCovered("", "position: absolute", inside)
			c.in.SetMouse(geom.V2(192, 70))
			c.w.RunFrames(1)
			c.in.SetMouseButton(input.MouseLeft, true)
			c.w.RunFrames(1)
			c.in.SetMouseButton(input.MouseLeft, false)
			c.w.RunFrames(settle)
			assert.Equal(t, 1, c.clicks)
			assert.Zero(t, c.scrolled())
		})
	}
}

func TestAPopoverScrollsNoListItIsIn(t *testing.T) {
	c := newCovered("transform: translateX(0)", "", true)
	c.menu.SetAttr("popover", "")
	c.doc.ShowPopover(c.menu, nil)
	c.w.RunFrames(2)

	c.in.SetMouse(c.doc.BorderBox(c.menu).Center())
	c.w.RunFrames(1)
	c.in.AddWheel(geom.V2(0, 1))
	c.w.RunFrames(settle)
	assert.Zero(t, c.scrolled())
}
