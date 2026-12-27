package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

func TestTabMovesTheFocusOnceSomethingHasIt(t *testing.T) {
	f, _, win, w := game(t, automation.New())
	in := win.Input()
	tab := func() {
		in.SetKey(input.KeyTab, true)
		w.RunFrames(1)
		in.SetKey(input.KeyTab, false)
		w.RunFrames(1)
	}

	tab()
	assert.False(t, f.doc.Focused(f.name), "the key is the game's")

	f.doc.Focus(f.name)
	w.RunFrames(1)
	tab()
	assert.True(t, f.doc.Focused(f.volume))
}

func TestAPositiveWheelScrollsDown(t *testing.T) {
	list := html.Div(ui.Class("list"), html.Div(ui.Class("long")))
	doc, win, w := shown(list)
	in := win.Input()

	in.SetMouse(geom.V2(20, 20))
	w.RunFrames(2)
	in.AddWheel(geom.V2(0, 3))
	w.RunFrames(30)

	assert.Positive(t, doc.Scroll(list).Y)
}

func TestAWidthIsReadBackFromTheBorderBox(t *testing.T) {
	card := html.Div(ui.Class("card"))
	doc, _, _ := shown(card)

	content, ok := doc.BoxOf(card)
	require.True(t, ok)
	boxes, ok := doc.BoxesOf(card)
	require.True(t, ok)

	assert.InDelta(t, 220, content.W, 0.01)
	assert.InDelta(t, 260, boxes.Border.W, 0.01)
}

func TestAColourIsReadBackInHexadecimal(t *testing.T) {
	card, plain := html.Div(ui.Class("card")), html.Div()
	doc, _, _ := shown(card, plain)

	blue, _ := css.ComputedValue(doc, card, "background-color")
	clear, _ := css.ComputedValue(doc, plain, "background-color")
	shade, _ := css.ComputedValue(doc, card, "color")

	assert.Equal(t, "#3b6ea5", blue)
	assert.Equal(t, "#00000000", clear)
	assert.Equal(t, "#ffffff80", shade)
}

func TestLabelsRunOnInOneLineAndAColumnStacksThem(t *testing.T) {
	first, second := kit.Label("one"), kit.Label("two")
	above, below := kit.Label("one"), kit.Label("two")
	shown(html.Div(first, second), kit.Column(above, below))

	assert.InDelta(t, first.Box().Y, second.Box().Y, 0.01)
	assert.Greater(t, below.Box().Y, above.Box().Y)
}

// shown lays nodes out in a window that is never shown, over the kit's look.
func shown(nodes ...*ui.Node) (*ui.Document, *platform.Window, *world.World) {
	list := style.Rule(
		selector.Class("list"),
		style.Height(style.Px(100)),
		style.Overflow(style.OverflowAuto),
	)
	long := style.Rule(
		selector.Class("long"),
		style.Height(style.Px(1000)),
	)
	card := style.Rule(
		selector.Class("card"),
		style.Width(style.Px(260)),
		style.Padding(style.Px(20)),
		style.BackgroundColor(style.Hex("#3b6ea5")),
		style.Color(style.RGBA(255, 255, 255, 0.5)),
	)

	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(style.Sheet("driving", list, long, card)),
	)
	for _, node := range nodes {
		doc.Body().Append(node)
	}

	win := platform.NewWindow(platform.Size(520, 320))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	return doc, win, w
}
