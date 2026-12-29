package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// hiding is a page of a button between two others, whose style changes.
func hiding(page bool, style string) (*listedPage, *ui.Node) {
	button := html.Button(ui.ID("list"), css.Style(style), ui.Text("b"))

	return listed(page, html.Div(ui.ID("around"), button)), button
}

func TestTabPassesWhatIsNotVisible(t *testing.T) {
	for _, page := range []bool{true, false} {
		for style, want := range map[string]string{
			"":                     "list, after",
			"visibility: hidden":   "after, before",
			"visibility: collapse": "after, before",
			"opacity: 0":           "list, after",
		} {
			l, _ := hiding(page, style)

			assert.Equal(t, want, l.pressed("Tab Tab"), "%q, page %v", style, page)
		}
	}
}

func TestOneThatIsVisibleInAHiddenBoxTakesTheFocus(t *testing.T) {
	l, button := hiding(true, "visibility: visible")
	css.SetStyle(button.Parent(), "visibility: hidden")
	l.w.RunFrames(2)

	assert.Equal(t, "list, after", l.pressed("Tab Tab"))
}

func TestWhatHasTheFocusLosesItOnceItIsHidden(t *testing.T) {
	for _, around := range []bool{false, true} {
		l, button := hiding(true, "")
		l.doc.Focus(button)
		l.w.RunFrames(2)
		assert.Equal(t, "list", l.state())

		hidden := button
		if around {
			hidden = button.Parent()
		}
		css.SetStyle(hidden, "visibility: hidden")
		l.w.RunFrames(3)
		assert.Equal(t, "-", l.state(), "its parent hidden: %v", around)

		css.SetStyle(hidden, "")
		l.w.RunFrames(3)
		assert.Equal(t, "-", l.state(), "it is not given back")
		assert.Contains(t, l.pressed("Tab Tab Tab"), "list", "and Tab stops at it again")
	}
}

func TestOneShownAndGivenTheFocusTogetherHasIt(t *testing.T) {
	l, button := hiding(true, "visibility: hidden")

	css.SetStyle(button, "")
	l.doc.Focus(button)
	l.w.RunFrames(2)

	assert.Equal(t, "list", l.state())
}

func TestAModalDialogPassesAHiddenButton(t *testing.T) {
	hidden := html.Button(ui.ID("hidden"), css.Style("visibility: hidden"), ui.Text("1"))
	seen := html.Button(ui.ID("list"), ui.Text("2"))
	dialog := html.Dialog(hidden, seen)
	l := listed(true, dialog)

	l.doc.ShowModal(dialog)
	l.w.RunFrames(3)

	assert.Equal(t, "list", l.state())
}

func TestOneThatFadesKeepsTheFocusUntilItIsHidden(t *testing.T) {
	l, button := hiding(true, "transition: visibility 100ms")
	l.doc.Focus(button)
	l.w.RunFrames(2)

	css.SetStyle(button, "transition: visibility 100ms; visibility: hidden")
	l.w.RunFrames(2)
	assert.Equal(t, "list", l.state(), "on its way")

	l.w.RunFrames(20)
	assert.Equal(t, "-", l.state(), "at its end")
}

func TestAListThatScrollsLosesTheFocusOnceItIsHidden(t *testing.T) {
	for _, fade := range []string{"", "transition: visibility 100ms; "} {
		list := aList(css.Style(fade), tallText())
		l := listed(true, list)
		assert.Equal(t, "list", l.pressed("Tab"))

		css.SetStyle(list, fade+"visibility: hidden")
		l.w.RunFrames(20)

		assert.Equal(t, "-", l.state(), "%q", fade)
		assert.Equal(t, "before, after", l.pressed("Tab Tab"), "%q", fade)
	}
}
