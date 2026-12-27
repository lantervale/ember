package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

func TestALabelNamingItselfClicksNothing(t *testing.T) {
	label := html.Label(ui.ID("self"), ui.For("self"), ui.Text("Self"))
	l := liveDoc(t, label)

	l.clickAt(label)

	assert.Empty(t, l.clicks)
}

func TestALoopOfLabelsClicksNothing(t *testing.T) {
	first := html.Label(ui.ID("first"), ui.For("second"), ui.Text("First"))
	second := html.Label(ui.ID("second"), ui.For("first"), ui.Text("Second"))
	l := liveDoc(t, first, second)

	l.clickAt(first)
	l.clickAt(second)

	assert.Empty(t, l.clicks)
}

func TestALabelNamingALabelDoesNotReachItsControl(t *testing.T) {
	box := html.Input(ui.ID("box"), ui.Type("checkbox"))
	naming := html.Label(ui.ID("naming"), ui.For("box"), ui.Text("Names the box"))
	outer := html.Label(ui.For("naming"), ui.Text("Names the label"))
	l := liveDoc(t, outer, naming, box)

	l.clickAt(outer)
	assert.False(t, l.doc.Checked(box), "a label is nothing a label can name")

	l.clickAt(naming)
	assert.True(t, l.doc.Checked(box))
}

func TestALabelInsideWhatItNamesClicksItOnce(t *testing.T) {
	inButton := html.Label(ui.For("send"), ui.Text("Send"))
	button := html.Button(ui.ID("send"), inButton)
	inBlock := html.Label(ui.For("card"), ui.Text("Card"))
	block := html.Div(ui.ID("card"), ui.TabIndex(0), ui.OnClick(func() {}), inBlock)
	l := liveDoc(t, button, block)

	l.clickAt(inButton)
	assert.Equal(t, []*ui.Node{button}, l.clicks)

	l.clicks = nil
	l.clickAt(inBlock)
	assert.Equal(t, []*ui.Node{block}, l.clicks)
}
