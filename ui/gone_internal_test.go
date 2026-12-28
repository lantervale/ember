package ui

import (
	"runtime"
	"testing"
	"weak"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/world"
)

// fieldsUsed are elements a person or a program did something to, each with what was done.
func fieldsUsed() map[string]struct {
	made *Node
	use  func(d *Document, n *Node)
} {
	type used = struct {
		made *Node
		use  func(d *Document, n *Node)
	}
	typed := func(d *Document, n *Node) {
		textOf(d.machine(n)).SetValue("typed")
		d.fire(n, control.Input)
	}
	open := func(d *Document, n *Node) {
		chosen, ok := d.machine(n).(*control.Select)
		if ok {
			chosen.Open = true
		}
	}

	return map[string]used{
		"a text input": {Input(), typed},
		"a textarea":   {Textarea(), typed},
		"a number":     {Input(Type("number")), typed},
		"a check":      {Input(Type("checkbox")), func(d *Document, n *Node) { d.SetValue(n, "on") }},
		"a radio":      {Input(Type("radio"), Attr("name", "one")), func(d *Document, n *Node) { d.SetValue(n, "on") }},
		"a range":      {Input(Type("range")), func(d *Document, n *Node) { d.SetValue(n, "7") }},
		"a select":     {element(dom.Select, element(dom.Option, Text("one"))), open},
		"a details":    {element(dom.Details, element(dom.Summary, Text("more"))), func(*Document, *Node) {}},
		"a focused field": {
			Input(Attr("autofocus", "")),
			func(d *Document, n *Node) { d.autofocus([]control.Target[*Node]{{Key: n}}) },
		},
		"a grid": {
			Div(Attr("role", "grid")),
			func(d *Document, n *Node) { d.SortBy(n, func(_, _ *Node, _ int, _ bool) int { return 0 }) },
		},
		"an item with keys": {
			Div(Attr("role", "menuitem"), Attr("aria-keyshortcuts", "Control+K")),
			func(d *Document, n *Node) { d.keysOf(n) },
		},
		"a scroller": {
			Div(Attr("style", "overflow: scroll"), Text("scrolled")),
			func(d *Document, n *Node) { d.scrolling(n) },
		},
		"a field with offers": {Input(), func(d *Document, n *Node) { d.suggestOf(n) }},
	}
}

// A page that makes and drops fields does not keep them, nor what was typed in them. The
// last one may stay: a Document knows the last element it had to do with.
func TestAPageDoesNotKeepTheFieldsItDrops(t *testing.T) {
	const dropped, last = 20, 1
	for name := range fieldsUsed() {
		t.Run(name, func(t *testing.T) {
			d := usualDocument()
			d.Body().Append(Div(Text("it stays")))
			win := platform.NewWindow(platform.Size(400, 300))
			win.Add(d)
			app := ember.New().AddEntities(win)
			var gone []weak.Pointer[Node]
			for range dropped {
				gone = append(gone, useAndDrop(d, name, app))
				app.RunFrames(2)
			}
			runtime.GC()

			assert.LessOrEqual(t, stillHeld(gone), last)
			runtime.KeepAlive(d)
		})
	}
}

// A page of fields dropped at once is let go of too, once the page changes again: one that
// stayed would hold all it was dropped with, as it knows its parent.
func TestAPageDoesNotKeepFieldsDroppedTogether(t *testing.T) {
	const dropped = 20
	for name := range fieldsUsed() {
		t.Run(name, func(t *testing.T) {
			d := usualDocument()
			d.Body().Append(Div(Text("it stays")))
			win := platform.NewWindow(platform.Size(400, 300))
			win.Add(d)
			app := ember.New().AddEntities(win)

			gone := dropTogether(d, name, dropped, app)
			for range 2 {
				d.Body().Append(Div(Text("more")))
				app.RunFrames(2)
			}
			runtime.GC()

			assert.Zero(t, stillHeld(gone))
			runtime.KeepAlive(d)
		})
	}
}

func stillHeld(gone []weak.Pointer[Node]) int {
	held := 0
	for _, field := range gone {
		if field.Value() != nil {
			held++
		}
	}

	return held
}

//go:noinline
func dropTogether(d *Document, name string, count int, app *world.World) []weak.Pointer[Node] {
	var gone []weak.Pointer[Node]
	list := Div()
	for range count {
		field := fieldsUsed()[name].made
		list.Append(field)
		gone = append(gone, weak.Make(field))
	}
	d.Body().Append(list)
	app.RunFrames(3)
	for _, field := range list.Children() {
		fieldsUsed()[name].use(d, field)
	}
	app.RunFrames(2)
	d.Body().Remove(list)

	return gone
}

func TestAModalDialogThatLeavesThePageHoldsItNoLonger(t *testing.T) {
	size := geom.V2(400, 300)
	first, second := usualDocument(), usualDocument()
	dialog, button := element(dom.Dialog, Text("Quit?")), element(dom.Button, Text("under it"))
	first.Body().Append(button, dialog)
	first.ShowModal(dialog)
	first.Layout(size)
	require.Equal(t, 0, first.scopeOf(button))
	require.Len(t, first.modals, 1)

	first.Body().Remove(dialog)
	first.Layout(size)
	assert.Empty(t, first.modals, "the page answers again")

	second.Body().Append(dialog)
	second.Layout(size)
	assert.True(t, second.Open(dialog))
	assert.Empty(t, second.modals)
	shown, ok := second.machine(dialog).(*control.Dialog)
	require.True(t, ok)
	assert.False(t, shown.Modal, "open there, and not modal")
}

//go:noinline
func useAndDrop(d *Document, name string, app *world.World) weak.Pointer[Node] {
	field := fieldsUsed()[name]
	d.Body().Append(field.made)
	app.RunFrames(2)
	field.use(d, field.made)
	app.RunFrames(2)
	d.Body().Remove(field.made)

	return weak.Make(field.made)
}

func TestAFieldKeepsWhatWasTypedOutOfThePageAndInAnother(t *testing.T) {
	size := geom.V2(400, 300)
	first, second := usualDocument(), usualDocument()
	field, check := Input(), Input(Type("checkbox"))
	form := Div(field, check)
	first.Body().Append(form)
	first.Layout(size)
	first.SetValue(field, "typed")
	first.SetValue(check, "on")

	first.Body().Remove(form)
	first.Layout(size)
	first.Body().Append(form)
	first.Layout(size)
	assert.Equal(t, "typed", first.Value(field), "taken out and put back")

	second.Body().Append(form)
	second.Layout(size)
	first.Layout(size)
	assert.Equal(t, "typed", second.Value(field), "in another page")
	assert.Equal(t, "on", second.Value(check))
}

// A field out of the page while a font lands is measured in it once it is back.
func TestAFieldBackInThePageIsMeasuredInTheFacesOfNow(t *testing.T) {
	size := geom.V2(400, 300)
	d := usualDocument()
	field := Input(Attr("value", "some text"))
	d.Body().Append(field)
	d.Layout(size)
	d.layText()
	before, ok := textOf(d.machine(field)).Layout.(*line)
	require.True(t, ok)

	d.Body().Remove(field)
	d.Layout(size)
	d.remeasureFields()
	d.Body().Append(field)
	d.Layout(size)
	d.layText()

	after, ok := textOf(d.machine(field)).Layout.(*line)
	require.True(t, ok)
	assert.NotSame(t, before, after)
}
