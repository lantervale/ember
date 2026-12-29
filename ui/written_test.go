package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// writesBelow is what a callback on the element heard of the attributes written below it.
func writesBelow(n *ui.Node) *[]string {
	heard := &[]string{}
	ui.OnAttributeWritten(func(e ui.Event) {
		now, has := e.Node.Attr(e.Attribute)
		line := fmt.Sprintf("%s.%s %q,%v > %q,%v", e.Node.ID(), e.Attribute, e.Value, e.Had, now, has)
		*heard = append(*heard, line)
	}).Apply(n)

	return heard
}

func heardOnce(heard *[]string) []string {
	lines := *heard
	*heard = nil

	return lines
}

func TestAPersonsPressOnASummaryTellsOfOpen(t *testing.T) {
	summary := html.Summary(ui.Text("more"))
	details := html.Details(ui.ID("d"), ui.Attr("open", "yes"), summary, html.P(ui.Text("inside")))
	around := html.Div(details)
	heard := writesBelow(around)
	l := liveDoc(t, around)

	value, _ := details.Attr("open")
	assert.Equal(t, "yes", value, "open keeps the value it was written with")
	assert.Empty(t, heardOnce(heard), "nobody did anything")

	l.clickAt(summary)
	assert.Equal(t, []string{`d.open "yes",true > "",false`}, heardOnce(heard))

	l.clickAt(summary)
	assert.Equal(t, []string{`d.open "",false > "",true`}, heardOnce(heard))

	details.RemoveAttr("open")
	l.frames(2)
	details.SetAttr("open", "again")
	l.frames(2)
	assert.Empty(t, heardOnce(heard), "the program wrote it itself")
	value, _ = details.Attr("open")
	assert.Equal(t, "again", value)
}

func TestADialogKeepsTheValueOfItsOpen(t *testing.T) {
	dialog := html.Dialog(ui.ID("d"), ui.Attr("open", "open"), ui.Text("words"))
	around := html.Div(dialog)
	heard := writesBelow(around)
	l := liveDoc(t, around)

	value, _ := dialog.Attr("open")
	assert.Equal(t, "open", value)

	l.doc.Close(dialog, "")
	l.frames(2)
	assert.Equal(t, []string{`d.open "open",true > "",false`}, heardOnce(heard))
}

// TestAResizeByHandTellsOfEachProperty drags a corner in two moves, as Chrome tells of it: a line
// for each property a move changes, with the style before it.
func TestAResizeByHandTellsOfEachProperty(t *testing.T) {
	box := html.Div(ui.ID("b"), css.Style("color: red"), ui.Class("sized"))
	around := html.Div(box)
	heard := writesBelow(around)
	l := liveDocWith(t, []ui.DocumentOption{css.CSS(`
		body { margin: 0; }
		.sized { width: 100px; height: 60px; overflow: hidden; resize: both; }`)}, around)
	in := l.win.Input()

	in.SetMouse(geom.V2(96, 56))
	l.frames(1)
	in.SetMouseButton(input.MouseLeft, true)
	l.frames(1)
	in.SetMouse(geom.V2(106, 56))
	l.frames(1)
	assert.Equal(t, []string{`b.style "color: red",true > "color: red; width: 110px;",true`}, heardOnce(heard))

	in.SetMouse(geom.V2(116, 76))
	l.frames(1)
	in.SetMouseButton(input.MouseLeft, false)
	l.frames(2)

	const both = `"color: red; width: 120px; height: 80px;",true`
	assert.Equal(t, []string{
		`b.style "color: red; width: 110px;",true > ` + both,
		`b.style "color: red; width: 120px;",true > ` + both,
	}, heardOnce(heard))
}

func TestNothingIsSentOfAnAttributeNobodyListensFor(t *testing.T) {
	summary := html.Summary(ui.Text("more"))
	details := html.Details(summary)
	l := liveDoc(t, details)
	var written world.Reader[ui.AttributeWritten]

	l.clickAt(summary)

	assert.True(t, l.doc.Open(details))
	for e := range written.Read(l.w) {
		t.Errorf("%s was told", e.Name)
	}
}
