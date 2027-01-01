package ui_test

import (
	"iter"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// menusPage is a menu in a menu, both shown, and a button outside of them.
func menusPage(t *testing.T, opts ...ui.DocumentOption) (*live, *ui.Node, *ui.Node) {
	t.Helper()
	sheet := css.CSS(`
body { margin: 0 }
[popover], button { position: absolute; inset: auto; left: 0; width: 100px; margin: 0; padding: 0; border: 0 }
#menu { top: 100px; height: 40px }
#inner { top: 200px; height: 40px }
`)
	inner := html.Div(ui.ID("inner"), ui.Attr("popover", ""), ui.Text("inner"))
	menu := html.Div(ui.ID("menu"), ui.Attr("popover", ""), ui.Text("menu"), inner)
	l := liveDocWith(t, append(opts, sheet), html.Button(ui.Text("outside")), menu)
	l.doc.ShowPopover(menu, nil)
	l.doc.ShowPopover(inner, nil)
	l.frames(2)

	return l, menu, inner
}

// TestAPagesPopoverIsDismissedAsThePressComesUp presses at one height and lets go at another, as in
// Chrome 158: what is outside of both closes, and nothing does before.
func TestAPagesPopoverIsDismissedAsThePressComesUp(t *testing.T) {
	const outside, inMenu, inInner = 10, 120, 220
	for name, c := range map[string]struct {
		down, up    float32
		menu, inner bool
	}{
		"outside":                      {down: outside, up: outside},
		"in the menu":                  {down: inMenu, up: inMenu, menu: true},
		"in the menu within":           {down: inInner, up: inInner, menu: true, inner: true},
		"from outside into the menu":   {down: outside, up: inMenu, menu: true, inner: true},
		"from the menu within outside": {down: inInner, up: outside, menu: true, inner: true},
	} {
		t.Run(name, func(t *testing.T) {
			l, menu, inner := menusPage(t, ui.BrowserSheets(), ui.ScrollingViewport())

			l.down(geom.V2(50, c.down))
			l.frames(1)
			assert.True(t, l.doc.PopoverOpen(menu) && l.doc.PopoverOpen(inner), "while it is down")

			l.moveTo(geom.V2(50, c.up))
			l.up()
			l.frames(1)
			assert.Equal(t, c.menu, l.doc.PopoverOpen(menu))
			assert.Equal(t, c.inner, l.doc.PopoverOpen(inner))
		})
	}
}

func TestAGamesPopoverIsDismissedAsThePressGoesDown(t *testing.T) {
	l, menu, inner := menusPage(t)

	l.down(geom.V2(50, 10))
	l.frames(1)

	assert.False(t, l.doc.PopoverOpen(menu))
	assert.False(t, l.doc.PopoverOpen(inner))
}

// TestAPagesPopoverShownInTheClickStays has the page act on the click before the Document sees the
// release, as a browser's scripts do.
func TestAPagesPopoverShownInTheClickStays(t *testing.T) {
	l, menu, inner := menusPage(t, ui.BrowserSheets(), ui.ScrollingViewport())
	l.doc.HidePopover(inner)
	l.frames(1)
	l.down(geom.V2(50, 10))
	l.frames(1)

	l.doc.HidePopover(menu)
	l.doc.ShowPopover(menu, nil)
	l.doc.ShowPopover(inner, nil)
	l.up()
	l.frames(1)

	assert.True(t, l.doc.PopoverOpen(menu), "it was shown again")
	assert.True(t, l.doc.PopoverOpen(inner), "it was not open yet")
}

// TestAPressInAFrameDismissesNoPopoverOfThePageAround goes down and comes up in an iframe or on the
// page around it, as in Chrome 158.
func TestAPressInAFrameDismissesNoPopoverOfThePageAround(t *testing.T) {
	inFrame, onPage := geom.V2(50, 50), geom.V2(50, 150)
	for name, c := range map[string]struct {
		down, up geom.Vec2
		stays    bool
	}{
		"in the frame":            {inFrame, inFrame, true},
		"from the frame":          {inFrame, onPage, true},
		"into the frame":          {onPage, inFrame, true},
		"on the page around only": {onPage, onPage, false},
	} {
		t.Run(name, func(t *testing.T) {
			child := usual.Document(ui.ScrollingViewport())
			frame := html.Iframe(child, css.Style("position: absolute; top: 0; left: 0; width: 100px; height: 100px"))
			menu := html.Div(ui.Attr("popover", ""), ui.Text("menu"))
			l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(), ui.ScrollingViewport()}, frame, menu)
			l.doc.ShowPopover(menu, nil)
			l.frames(2)

			l.press(c.down)
			l.moveTo(c.up)
			l.up()

			assert.Equal(t, c.stays, l.doc.PopoverOpen(menu))
		})
	}
}

// TestWhatHoldsThePointerHasTheReleaseThatDismisses presses outside of the menus and lets go there or
// in a menu, with the pointer held by one or the other.
func TestWhatHoldsThePointerHasTheReleaseThatDismisses(t *testing.T) {
	outside, inMenu := geom.V2(50, 10), geom.V2(50, 120)
	for name, c := range map[string]struct {
		byMenu bool
		up     geom.Vec2
		stays  bool
	}{
		"by the menu, let go of outside":     {true, outside, true},
		"by the page, let go of in the menu": {false, inMenu, false},
	} {
		t.Run(name, func(t *testing.T) {
			l, menu, _ := menusPage(t, ui.BrowserSheets(), ui.ScrollingViewport())
			holder := l.doc.Body()
			if c.byMenu {
				holder = menu
			}

			l.press(outside)
			l.doc.SetPointerCapture(holder)
			l.moveTo(c.up)
			l.up()

			assert.Equal(t, c.stays, l.doc.PopoverOpen(menu))
		})
	}
}

// TestAPreventedClickDismissesNoPopover has the program answer for the release itself, as light does
// for a button that a script gave its popover.
func TestAPreventedClickDismissesNoPopover(t *testing.T) {
	l, menu, inner := menusPage(t, ui.BrowserSheets(), ui.ScrollingViewport())

	l.press(geom.V2(50, 10))
	l.doc.PreventClick()
	l.up()

	assert.True(t, l.doc.PopoverOpen(menu) && l.doc.PopoverOpen(inner))
}

func TestAPressTheSystemTakesDismissesNoPopover(t *testing.T) {
	l, menu, inner := menusPage(t, ui.BrowserSheets(), ui.ScrollingViewport())

	l.press(geom.V2(50, 10))
	l.cancel()
	l.frames(1)

	assert.True(t, l.doc.PopoverOpen(menu) && l.doc.PopoverOpen(inner))
}

// TestAPressOnWhatShowedAPagesPopoverDismissesIt has a button that shows it by a script, and names
// nothing.
func TestAPressOnWhatShowedAPagesPopoverDismissesIt(t *testing.T) {
	menu := html.Div(ui.ID("menu"), ui.Attr("popover", ""), ui.Text("menu"))
	button := html.Button(ui.Text("show"), css.Style("position: absolute; top: 0; left: 0; width: 100px; height: 30px"))
	l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(), ui.ScrollingViewport()}, button, menu)
	l.doc.ShowPopover(menu, button)
	l.frames(2)

	l.press(geom.V2(50, 10))
	l.up()

	assert.False(t, l.doc.PopoverOpen(menu))
}

// TestAButtonThatNamesAPopoverDoesNotDismissIt has the popover shown by the program, so that the
// button has not shown it. The answers are Chrome 158's to a press of the mouse. One that is
// dismissed may be shown again by the click, so what counts is that nothing was shown or hidden.
func TestAButtonThatNamesAPopoverDoesNotDismissIt(t *testing.T) {
	type attrs map[string]string
	type tag func(...ui.Arg) *ui.Node
	const target, command = "popovertarget", "commandfor"

	for _, c := range []struct {
		tag    tag
		attrs  attrs
		inForm bool
		stays  bool
	}{
		{html.Button, attrs{target: "menu"}, false, true},
		{html.Button, attrs{target: "menu", "disabled": ""}, false, false},
		{html.Button, attrs{target: "other"}, false, false},
		{html.Button, attrs{target: "menu"}, true, false},
		{html.Button, attrs{target: "menu", "type": "button"}, true, true},
		{html.Button, attrs{target: "menu", "type": "reset"}, true, true},
		{html.Input, attrs{target: "menu", "type": "button"}, false, true},
		{html.Input, attrs{target: "menu", "type": "submit"}, false, true},
		{html.Input, attrs{target: "menu", "type": "submit"}, true, false},
		{html.Input, attrs{target: "menu", "type": "image"}, true, false},
		{html.Input, attrs{target: "menu", "type": "checkbox"}, false, false},
		{html.Input, attrs{target: "menu"}, false, false},
		{html.Div, attrs{target: "menu"}, false, false},
		{html.A, attrs{target: "menu"}, false, false},

		{html.Button, attrs{command: "menu"}, false, true},
		{html.Button, attrs{command: "menu", "command": "--mine"}, false, true},
		{html.Button, attrs{command: "menu", "disabled": ""}, false, false},
		{html.Button, attrs{command: "menu"}, true, true},
		{html.Button, attrs{command: "menu", "type": "submit"}, true, false},
		{html.Button, attrs{command: "nobody", target: "menu"}, false, true},
		{html.Button, attrs{command: "other", target: "menu"}, false, false},
		{html.Input, attrs{command: "menu", "type": "button"}, false, false},
		{html.Div, attrs{command: "menu"}, false, false},
	} {
		pressed := c.tag(css.Style("position: absolute; top: 0; left: 0; width: 100px; height: 30px"))
		pressed.SetAttr("popovertargetaction", "show")
		for name, value := range c.attrs {
			pressed.SetAttr(name, value)
		}
		around := html.Div(pressed)
		if c.inForm {
			around = html.Form(pressed)
		}
		menu := html.Div(ui.ID("menu"), ui.Attr("popover", ""), ui.Text("menu"))
		other := html.Div(ui.ID("other"), ui.Attr("popover", ""), ui.Text("other"))
		l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(), ui.ScrollingViewport()}, around, menu, other)
		l.doc.ShowPopover(menu, nil)
		l.frames(2)

		var toggles world.Reader[ui.Toggled]
		drain(toggles.Read(l.w))

		l.press(geom.V2(50, 10))
		l.up()

		assert.Equal(t, c.stays, drain(toggles.Read(l.w)) == 0, "%s %v, in a form %v", pressed.TagName(), c.attrs, c.inForm)
	}
}

// drain counts what is left of events.
func drain[E any](events iter.Seq[E]) int {
	n := 0
	for range events {
		n++
	}

	return n
}
