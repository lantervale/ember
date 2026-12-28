package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

func selectionOf(d *ui.Document, n *ui.Node) [2]int {
	from, to := d.SelectionRange(n)

	return [2]int{from, to}
}

func TestTabIntoAFieldOfOneLineSelectsItsText(t *testing.T) {
	for _, page := range []bool{true, false} {
		before := html.Button(ui.Text("before"))
		field := html.Input(ui.Attr("value", "one two"))
		area := html.Textarea(ui.Text("one two"))
		d, press := focusedIn(page, before, field, area)

		press(input.KeyTab)
		assert.True(t, d.Focused(field))
		assert.Equal(t, [2]int{0, 7}, selectionOf(d, field), "in a browser's page: %v", page)

		press(input.KeyTab)
		assert.True(t, d.Focused(area))
		from, to := d.SelectionRange(area)
		assert.Equal(t, from, to, "an area keeps its caret")
	}
}

func TestAFocusGivenOtherwiseSelectsNothing(t *testing.T) {
	field := html.Input(ui.Attr("value", "one two"))
	below := html.Button(ui.Text("below"), css.Style("display: block"))

	d, _ := focusedIn(false, field, below)
	assert.Equal(t, [2]int{7, 7}, selectionOf(d, field), "a program's focus")

	d.Focus(below)
	d, press := focusedIn(false, html.Button(ui.Text("above"), css.Style("display: block")), html.Input(ui.ID("next")))
	press(input.KeyDown)
	next := d.FocusedElement()
	assert.Equal(t, "next", next.ID())
	assert.Equal(t, [2]int{0, 0}, selectionOf(d, next), "an arrow's")
}

func TestTheCaretOfAnUntouchedFieldOfAPageIsAtItsStart(t *testing.T) {
	field := html.Input(ui.Attr("value", "one two"))
	d, _ := focusedIn(true, field)
	assert.Equal(t, [2]int{0, 0}, selectionOf(d, field), "as Chrome's")

	d.SetValue(field, "three")
	assert.Equal(t, [2]int{5, 5}, selectionOf(d, field), "a value set puts it after")
}

func TestALongValueStaysShownFromItsStartWhenTabSelectsIt(t *testing.T) {
	field := html.Input(
		ui.Attr("value", "a very long value that does not fit in the field at all"),
		css.Style("width: 60px"),
	)
	d, press := focusedIn(true, html.Button(ui.Text("before")), field)

	press(input.KeyTab)
	assert.Zero(t, d.Scroll(field).X, "as Chrome's")

	press(input.KeyRight)
	assert.Positive(t, d.Scroll(field).X, "the caret after it")
}
