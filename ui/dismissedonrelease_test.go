package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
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

// TestAButtonThatNamesAPopoverDoesNotDismissIt has the popover shown by the program, so that the
// button has not shown it.
func TestAButtonThatNamesAPopoverDoesNotDismissIt(t *testing.T) {
	names := map[string][]ui.Arg{
		"popovertarget": {ui.Attr("popovertarget", "menu"), ui.Attr("popovertargetaction", "show")},
		"commandfor":    {ui.Attr("commandfor", "menu"), ui.Attr("command", "Show-Popover")},
	}
	for name, args := range names {
		for _, disabled := range []bool{false, true} {
			menu := html.Div(ui.ID("menu"), ui.Attr("popover", ""), ui.Text("menu"))
			given := append([]ui.Arg{ui.Text("show")}, args...)
			if disabled {
				given = append(given, ui.Attr("disabled", ""))
			}
			button := html.Button(given...)
			sheet := css.CSS(`body { margin: 0 } button { position: absolute; top: 0; left: 0; width: 100px; height: 30px }`)
			l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(), ui.ScrollingViewport(), sheet}, button, menu)
			l.doc.ShowPopover(menu, nil)
			l.frames(2)

			l.down(geom.V2(50, 10))
			l.frames(1)
			l.up()
			l.frames(1)

			assert.Equal(t, !disabled, l.doc.PopoverOpen(menu), "%s, disabled %v", name, disabled)
		}
	}
}
