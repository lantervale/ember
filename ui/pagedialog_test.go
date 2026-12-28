package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// A page's script setting a dialog's open attribute opens it, not modal,
// as dialog.show() does: it is drawn and takes presses.
func TestTheOpenAttributeSetByThePageOpensADialog(t *testing.T) {
	inside := html.Button(ui.Text("Inside"))
	dlg := html.Dialog(inside)
	outside := html.Button(ui.Text("Outside"))
	l := liveDoc(t, outside, dlg)
	require.False(t, l.doc.Open(dlg))

	dlg.SetAttr("open", "")
	l.frames(2)

	assert.True(t, l.doc.Open(dlg))
	_, kept := dlg.Attr("open")
	assert.True(t, kept, "ui keeps the page's attribute")
	assert.Greater(t, l.doc.BorderBox(inside).W, float32(0), "drawn")
	l.clickAt(inside)
	assert.Contains(t, l.clicks, inside, "a press inside lands inside")
	l.clickAt(outside)
	assert.Contains(t, l.clicks, outside, "the page stays live: not modal")
}

// Removing the attribute closes the dialog, modal or not, without Closed,
// and the page behind a modal one is live again.
func TestTheOpenAttributeRemovedByThePageClosesADialog(t *testing.T) {
	dlg := html.Dialog(html.Button(ui.Text("OK")))
	outside := html.Button(ui.Text("Outside"))
	l := liveDoc(t, outside, dlg)
	l.doc.ShowModal(dlg)
	l.frames(2)
	require.True(t, l.doc.Open(dlg))

	dlg.RemoveAttr("open")
	l.frames(2)

	assert.False(t, l.doc.Open(dlg))
	assert.Empty(t, l.closed, "no Closed: the page closed it")
	assert.Zero(t, l.doc.BorderBox(dlg).W)
	l.clickAt(outside)
	assert.Contains(t, l.clicks, outside, "the page is no longer inert")
}

// A modal dialog its caller closes keeps the top layer, the inert page and
// the focus trap, but Escape reaches the page, as BackPressed on the
// focused element, and closes nothing.
func TestAModalTheCallerClosesHearsEscapeAsBack(t *testing.T) {
	ok := html.Button(ui.Text("OK"))
	dlg := html.Dialog(ok)
	outside := html.Button(ui.Text("Outside"))
	l := liveDoc(t, outside, dlg)
	var backs world.Reader[ui.BackPressed]
	backs.Read(l.w)
	l.doc.ShowModal(dlg, ui.CallerCloses())
	l.frames(2)
	require.True(t, l.doc.Focused(ok), "the focus goes in as ever")
	l.clickAt(outside)
	assert.NotContains(t, l.clicks, outside, "the page behind is inert")

	in := l.win.Input()
	in.SetKey(input.KeyEscape, true)
	l.w.RunFrames(1)
	var escapes []*ui.Node
	for e := range backs.Read(l.w) {
		escapes = append(escapes, e.Node)
	}
	in.SetKey(input.KeyEscape, false)
	l.frames(2)

	assert.Equal(t, []*ui.Node{ok}, escapes, "Escape reaches the page")
	assert.True(t, l.doc.Open(dlg), "and closes nothing")
	assert.Empty(t, l.closed)

	l.doc.Close(dlg, "done")
	l.frames(2)
	assert.False(t, l.doc.Open(dlg))
	require.Len(t, l.closed, 1)
	l.clickAt(outside)
	assert.Contains(t, l.clicks, outside, "closed by its caller, the page is live again")
}

// CallerCloses holds for that showing only: shown again without it, the
// dialog closes on Escape.
func TestCallerClosesHoldsForOneShowing(t *testing.T) {
	dlg := html.Dialog(html.Button(ui.Text("OK")))
	l := liveDoc(t, dlg)
	l.doc.ShowModal(dlg, ui.CallerCloses())
	l.frames(2)
	l.doc.Close(dlg, "")
	l.frames(1)

	l.doc.ShowModal(dlg)
	l.frames(2)
	l.key(input.KeyEscape)

	assert.False(t, l.doc.Open(dlg))
}

// A modal its caller closes leaves the window's keys to the program,
// which reads them to hand them to the page's scripts; a modal of ui's
// own captures them.
func TestAModalTheCallerClosesLeavesTheKeysToTheProgram(t *testing.T) {
	dlg := html.Dialog(html.Button(ui.Text("OK")))
	l := liveDoc(t, dlg)
	in := l.win.Input()
	l.doc.ShowModal(dlg, ui.CallerCloses())
	l.frames(2)

	in.SetKey(input.KeyA, true)
	l.w.RunFrames(1)
	heard := in.Pressed(input.KeyA)
	captured := in.KeyboardCaptured()
	in.SetKey(input.KeyA, false)
	l.frames(1)

	assert.True(t, heard, "the program reads the key")
	assert.False(t, captured)
	assert.True(t, in.PointerCaptured(), "the dialog still owns the pointer")

	l.doc.Close(dlg, "")
	l.doc.ShowModal(dlg)
	l.frames(2)

	assert.True(t, in.KeyboardCaptured(), "shown for ui to close, it takes the keys")
}
