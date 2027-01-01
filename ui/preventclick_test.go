package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

// releaseAt presses n and lets go of it, prevent run once in between.
func (l *live) releaseAt(n *ui.Node, prevent func()) {
	in := l.win.Input()
	in.SetMouse(l.doc.BorderBox(n).Center())
	l.frames(1)
	in.SetMouseButton(input.MouseLeft, true)
	l.frames(1)
	prevent()
	in.SetMouseButton(input.MouseLeft, false)
	l.frames(2)
}

func TestAClickPreventedLeavesEachControlAsItWas(t *testing.T) {
	for _, c := range []struct {
		name string
		make func() (page, press *ui.Node)
		is   func(d *ui.Document, page *ui.Node) bool
	}{
		{
			"a checkbox",
			func() (*ui.Node, *ui.Node) {
				box := html.Input(ui.Type("checkbox"))
				return html.Div(box), box
			},
			func(d *ui.Document, page *ui.Node) bool { return d.Checked(page.Children()[0]) },
		},
		{
			"a radio",
			func() (*ui.Node, *ui.Node) {
				radio := html.Input(ui.Type("radio"), ui.Attr("name", "r"))
				return html.Div(radio), radio
			},
			func(d *ui.Document, page *ui.Node) bool { return d.Checked(page.Children()[0]) },
		},
		{
			"the label of a checkbox",
			func() (*ui.Node, *ui.Node) {
				label := html.Label(ui.Attr("for", "box"), ui.Text("words"))
				return html.Div(html.Input(ui.Type("checkbox"), ui.ID("box")), label), label
			},
			func(d *ui.Document, page *ui.Node) bool { return d.Checked(page.Children()[0]) },
		},
		{
			"a summary",
			func() (*ui.Node, *ui.Node) {
				summary := html.Summary(ui.Text("more"))
				return html.Div(html.Details(summary, html.P(ui.Text("inside")))), summary
			},
			func(d *ui.Document, page *ui.Node) bool { return d.Open(page.Children()[0]) },
		},
		{
			"a button that opens a popover",
			func() (*ui.Node, *ui.Node) {
				button := html.Button(ui.Attr("popovertarget", "pop"), ui.Text("show"))
				return html.Div(html.Div(ui.ID("pop"), ui.Attr("popover", ""), ui.Text("words")), button), button
			},
			func(d *ui.Document, page *ui.Node) bool { return d.PopoverOpen(page.Children()[0]) },
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			page, press := c.make()
			l := liveDoc(t, page)

			l.releaseAt(press, l.doc.PreventClick)
			assert.False(t, c.is(l.doc, page))
			assert.Empty(t, l.clicks)
			assert.Empty(t, l.changes)

			l.releaseAt(press, func() {})
			assert.True(t, c.is(l.doc, page), "the next click stands")
		})
	}
}

func TestAClickPreventedIsTheNextFramesAlone(t *testing.T) {
	button := html.Button(ui.Text("go"))
	l := liveDoc(t, button)

	l.doc.PreventClick()
	l.frames(1)
	l.clickAt(button)

	assert.Equal(t, []*ui.Node{button}, l.clicks)
}

func TestAClickPreventedLeavesTheFocusWhereThePressPutIt(t *testing.T) {
	button := html.Button(ui.Text("go"))
	l := liveDoc(t, button)

	l.releaseAt(button, l.doc.PreventClick)

	assert.True(t, l.doc.Focused(button))
}

func TestAKeyTurnsADisclosureFromWhatItsHandlerMadeOfIt(t *testing.T) {
	summary := html.Summary(ui.Text("more"))
	details := html.Details(summary, html.P(ui.Text("inside")))
	ui.OnKey(func() { details.SetAttr("open", "") }).Apply(summary)
	l := liveDocWith(t, []ui.DocumentOption{ui.KeysFirst()}, details)
	l.doc.Focus(summary)
	l.frames(1)

	l.key(input.KeyEnter)

	assert.False(t, l.doc.Open(details), "its handler opened it before the key acted, which closes it")
}

func TestAControlMarkedChangedSaysWhetherItsPersonLeftItValid(t *testing.T) {
	box := html.Input(ui.Type("checkbox"), ui.Attr("required", ""), ui.Attr("checked", ""))
	l := liveDocWith(t, []ui.DocumentOption{css.CSS(":user-invalid { outline: 9px solid red }")}, box)
	outline := func() string {
		l.frames(1)
		width, _ := css.ComputedValue(l.doc, box, "outline-width")

		return width
	}

	l.doc.SetChecked(box, false)
	assert.NotEqual(t, "9px", outline(), "its program unticked it")

	l.doc.MarkChanged(box)
	assert.Equal(t, "9px", outline(), "for its person")
}
