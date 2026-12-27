package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

func TestATabindexGivesTheFocusAndNoClick(t *testing.T) {
	plain := html.Div(ui.ID("plain"), ui.TabIndex(0), ui.Text("Plain"))
	l := liveDoc(t, plain)

	l.clickAt(plain)
	assert.True(t, l.doc.Focused(plain), "a click gives it the focus")

	l.key(input.KeyEnter)
	l.key(input.KeySpace)
	assert.Empty(t, l.clicks, "neither the pointer nor a key presses it")
}

func TestATabindexWithAnOnClickPresses(t *testing.T) {
	heard := 0
	card := html.Div(ui.ID("card"), ui.TabIndex(0), ui.Text("Card"), ui.OnClick(func() { heard++ }))
	l := liveDoc(t, card)

	l.clickAt(card)
	assert.Equal(t, 1, heard, "by the pointer")

	l.key(input.KeyEnter)
	assert.Equal(t, 2, heard, "by Enter")

	l.key(input.KeySpace)
	assert.Equal(t, 3, heard, "by Space")
}

func TestWhatIsInATabindexStillActs(t *testing.T) {
	followed := 0
	onSpan := html.Span(ui.TabIndex(0), ui.Text("There"))
	link := html.A(ui.Attr("href", "#there"), onSpan, ui.OnClick(func() { followed++ }))
	inLabel := html.Span(ui.TabIndex(0), ui.Text("Tick"))
	box := html.Input(ui.Type("checkbox"))
	l := liveDoc(t, html.Div(ui.TabIndex(-1), link, html.Label(inLabel, box)))

	l.clickAt(onSpan)
	assert.Equal(t, 1, followed, "the link round a tabindex is followed")

	l.clickAt(inLabel)
	assert.True(t, l.doc.Checked(box), "the label round one ticks its box")
}

func TestTheTextInATabindexIsSelected(t *testing.T) {
	plain := html.Main(ui.TabIndex(-1), html.P(ui.Text("The quick brown fox")))
	card := html.Main(ui.TabIndex(-1), html.P(ui.Text("The quick brown fox")), ui.OnClick(func() {}))
	l := selectableDoc(t, "", plain, card)
	text := func(n *ui.Node) *ui.Node { return n.Children()[0] }

	l.dragged(l.at(t, text(plain), 4), l.at(t, text(plain), 9))
	assert.Equal(t, "quick", l.doc.Selection().Text, "as in any other element")

	l.doc.ClearSelection()
	l.dragged(l.at(t, text(card), 4), l.at(t, text(card), 9))
	assert.Empty(t, l.doc.Selection().Text, "one that hears clicks is pressed, as a button")
}

func TestAutomationPressesATabindexThatHearsClicks(t *testing.T) {
	l := liveDoc(t,
		html.Div(ui.ID("plain"), ui.TabIndex(0), ui.Text("Plain")),
		html.Div(ui.ID("card"), ui.TabIndex(0), ui.Text("Card"), ui.OnClick(func() {})),
	)
	_, all := l.auto.Snapshot("", "")

	roles := map[string]string{}
	for _, e := range all {
		roles[e.Label] = e.Role
	}
	assert.Equal(t, automation.RoleLabel, roles["Plain"])
	assert.Equal(t, automation.RoleButton, roles["Card"])
}
