package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
)

func questEntry(args ...ui.Arg) (*ui.Node, *ui.Node, *ui.Node) {
	title := ui.Element("quest-title", ui.Discloser(), ui.Text("The old well"))
	text := ui.Element("quest-text", ui.Text("Bring three buckets."))
	all := []ui.Arg{ui.Disclose(), title, text}

	return ui.Element("quest-entry", append(all, args...)...), title, text
}

func TestADisclosureShowsOnlyItsDiscloserWhileClosed(t *testing.T) {
	quest, title, text := questEntry()
	s := stageOf(quest)

	assert.False(t, s.doc.Open(quest))
	assert.Greater(t, s.doc.BorderBox(title).W, float32(0))
	assert.Zero(t, s.doc.BorderBox(text).W)
}

func TestAClickOnTheDiscloserEnterAndSpaceOpenAndCloseIt(t *testing.T) {
	quest, title, text := questEntry()
	s := stageOf(quest)

	s.click(title)
	assert.True(t, s.doc.Open(quest), "a click")
	assert.Greater(t, s.doc.BorderBox(text).W, float32(0))

	s.key(input.KeyEnter)
	assert.False(t, s.doc.Open(quest), "Enter with the focus")

	s.key(input.KeySpace)
	assert.True(t, s.doc.Open(quest), "Space with the focus")
}

func TestTheDiscloserSendsClickedAndTheDisclosureToggled(t *testing.T) {
	var clicked, toggled counter
	quest, title, _ := questEntry(ui.OnToggle(toggled.call))
	ui.OnClick(clicked.call).Apply(title)
	s := stageOf(quest)

	s.click(title)

	assert.Equal(t, 1, clicked.n)
	assert.Equal(t, 1, toggled.n)
}

func TestUiOpenStartsItOpenAndSetsTheOpenAttribute(t *testing.T) {
	quest, _, _ := questEntry(ui.Open())
	s := stageOf(quest)

	_, attr := quest.Attr("open")
	assert.True(t, s.doc.Open(quest))
	assert.True(t, attr)
	assert.True(t, s.matches(selector.Any().Open(), quest))
}

func TestTheOpenAttributeSetOrRemovedByTheProgramOpensOrClosesItAndToggles(t *testing.T) {
	var toggled counter
	quest, _, _ := questEntry(ui.OnToggle(toggled.call))
	s := stageOf(quest)

	quest.SetAttr("open", "")
	s.frames(2)
	assert.True(t, s.doc.Open(quest))
	assert.Equal(t, 1, toggled.n)

	quest.RemoveAttr("open")
	s.frames(2)
	assert.False(t, s.doc.Open(quest))
	assert.Equal(t, 2, toggled.n)
}

func TestSetOpenSetsItWithoutEvents(t *testing.T) {
	var toggled counter
	quest, _, _ := questEntry(ui.OnToggle(toggled.call))
	s := stageOf(quest)

	s.doc.SetOpen(quest, true)
	s.frames(2)

	assert.True(t, s.doc.Open(quest))
	assert.Zero(t, toggled.n)
}

func TestOnlyTheFirstDiscloserChildOpensItAndADeeperOneOnlyClicks(t *testing.T) {
	deep := ui.Element("deep", ui.Discloser(), ui.Text("Deep"))
	inner := html.Div(deep)
	quest := ui.Element("quest-entry", ui.Disclose(), ui.Element("title", ui.Discloser(), ui.Text("Title")), inner)
	s := stageOf(quest)
	s.doc.SetOpen(quest, true)
	s.frames(2)

	s.click(deep)

	assert.True(t, s.doc.Open(quest))
}
