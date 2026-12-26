package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestTheKitsBoxesTextsAndButtonsAreItsOwnElements(t *testing.T) {
	names := map[string]*ui.Node{
		"kit-box":   kit.Row(),
		"kit-text":  kit.Label("Gold"),
		"kit-press": kit.Button("Buy"),
	}
	for name, made := range names {
		assert.Equal(t, name, made.TagName())
	}
}

func TestAHiddenKitBoxTakesNoRoom(t *testing.T) {
	page := kit.Column(ui.Attr("hidden", ""), kit.Label("Gold"))
	d := ui.NewDocument(ui.Defaults(html.Defaults(), kit.Base(), html.Controls()), kit.Theme())
	plain := kit.TileImage("coin.png", ui.Attr("hidden", ""))
	d.Body().Append(page, plain)
	d.Layout(geom.V2(200, 200))

	_, shown := d.BoxOf(plain)

	assert.False(t, shown)
}

func TestAProgramsPlainestRuleStillWinsOverTheKitsElements(t *testing.T) {
	left := style.Sheet("mine", style.Rule(selector.Any(), style.Display(style.DisplayBlock)))
	d := ui.NewDocument(ui.Defaults(html.Defaults(), kit.Base(), html.Controls()), kit.Theme(), ui.Styles(left))
	button := kit.Button("Buy", ui.Class("mine"))
	room := kit.TileImage("coin.png", button)
	d.Body().Append(room)
	d.Layout(geom.V2(200, 200))

	inside, ok := d.BoxOf(button)
	require.True(t, ok)
	outside, ok := d.BoxOf(room)
	require.True(t, ok)

	assert.Greater(t, inside.W, outside.W*0.8, "a block fills its container")
}

func TestAKitButtonSubmitsItsForm(t *testing.T) {
	sent := 0
	send := kit.Button("Send")
	form := html.Form(ui.OnSubmit(func() { sent++ }), send)
	s := show(t, form)

	s.click(send)

	assert.Equal(t, 1, sent)
}
