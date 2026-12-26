package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
)

func quitPanel() (*ui.Node, *ui.Node, *ui.Node) {
	stay := ui.Element("stay", ui.Press(), ui.Attr("formmethod", "dialog"), ui.Value("stay"), ui.Text("Stay"))
	quit := ui.Element("quit", ui.Press(), ui.Attr("formmethod", "dialog"), ui.Value("quit"), ui.Text("Quit"))
	panel := ui.Element("quit-panel", ui.Modal(), html.Span(ui.Text("Put it out?")), stay, quit)

	return panel, stay, quit
}

func TestAModalIsClosedUntilTheProgramOpensIt(t *testing.T) {
	panel, _, _ := quitPanel()
	s := stageOf(panel)

	assert.False(t, s.doc.Open(panel))
}

func TestShowModalOpensItAboveTheRestAndTheFocusGoesToItsFirstControl(t *testing.T) {
	panel, stay, _ := quitPanel()
	s := stageOf(panel)

	s.doc.ShowModal(panel)
	s.frames(2)

	assert.True(t, s.doc.Open(panel))
	assert.True(t, s.doc.Focused(stay))
	assert.True(t, s.matches(selector.Any().Modal(), panel))
}

func TestThePageUnderAModalTakesNeitherThePointerNorTheFocus(t *testing.T) {
	var pressed counter
	under := ui.Element("under", ui.Press(), ui.Text("Under"), ui.OnClick(pressed.call))
	panel, _, _ := quitPanel()
	s := stageOf(under, panel)
	s.doc.ShowModal(panel)
	s.frames(2)

	s.click(under)

	assert.Zero(t, pressed.n)
	assert.False(t, s.doc.Focused(under))
}

func TestShowOpensItWithThePageLive(t *testing.T) {
	var pressed counter
	under := ui.Element("under", ui.Press(), ui.Text("Under"), ui.OnClick(pressed.call))
	panel, _, _ := quitPanel()
	s := stageOf(under, panel)

	s.doc.Show(panel)
	s.frames(2)
	s.click(under)

	assert.True(t, s.doc.Open(panel))
	assert.Equal(t, 1, pressed.n)
	assert.False(t, s.matches(selector.Any().Modal(), panel))
}

func TestEscapeClosesAModalAndTheFocusGoesBack(t *testing.T) {
	var closed counter
	panel, _, _ := quitPanel()
	opener := ui.Element("opener", ui.Press(), ui.Text("Open"))
	s := stageOf(opener, panel)
	ui.OnClose(closed.call).Apply(panel)
	s.click(opener)
	s.doc.ShowModal(panel)
	s.frames(2)

	s.key(input.KeyEscape)

	assert.False(t, s.doc.Open(panel))
	assert.Equal(t, 1, closed.n)
	assert.True(t, s.doc.Focused(opener))
}

func TestCloseClosesItAndAButtonWithFormmethodDialogSendsItsValue(t *testing.T) {
	panel, _, quit := quitPanel()
	s := stageOf(panel)
	s.doc.ShowModal(panel)
	s.frames(2)

	s.click(quit)
	assert.False(t, s.doc.Open(panel))

	s.doc.ShowModal(panel)
	s.frames(2)
	s.doc.Close(panel, "other")
	assert.False(t, s.doc.Open(panel))
}

func TestTheOpenAttributeIsSetWhileItIsOpen(t *testing.T) {
	panel, _, _ := quitPanel()
	s := stageOf(panel)

	s.doc.ShowModal(panel)
	_, open := panel.Attr("open")
	assert.True(t, open)

	s.doc.Close(panel, "")
	_, open = panel.Attr("open")
	assert.False(t, open)
}

func TestAClosedModalShowsWhereItStandsUntilTheSheetHidesIt(t *testing.T) {
	panel, _, _ := quitPanel()
	s := stageOf(panel)

	display, _ := css.ComputedValue(s.doc, panel, "display")

	assert.Equal(t, "inline", display, "closed, it shows where it stands: hiding it is the sheet's")
}
