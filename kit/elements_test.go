package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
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

func TestAFieldAskedForAllOfARowShrinksToItsRoom(t *testing.T) {
	const beside = 100
	fields := map[string]func(args ...ui.Arg) *ui.Node{
		"text input": func(args ...ui.Arg) *ui.Node { return kit.TextInput("", args...) },
		"text area":  func(args ...ui.Arg) *ui.Node { return kit.TextArea("", args...) },
		"pop-up":     func(args ...ui.Arg) *ui.Node { return kit.PopUp(0, []string{"Pictures and sounds"}, args...) },
	}
	for name, field := range fields {
		t.Run(name, func(t *testing.T) {
			wide := field(ui.Styled(style.Width(style.Percent(100))))
			other := html.Div(ui.Styled(style.Width(style.Px(beside))))
			row := html.Div(
				ui.Styled(
					style.Display(style.DisplayFlex),
					style.Width(style.Px(150)),
				),
				html.Div(wide),
				other,
			)

			show(t, row)

			assert.Less(t, dom.BorderBoxOf(wide).W, float32(125))
			assert.Less(t, dom.BorderBoxOf(other).W, float32(beside+1))
		})
	}
}

func TestAKitControlDoesNotIndentItsTextAsTheTextRoundIt(t *testing.T) {
	controls := map[string]*ui.Node{
		"button":     kit.Button("Open"),
		"text input": kit.TextInput("Heron"),
		"text area":  kit.TextArea("Heron"),
		"pop-up":     kit.PopUp(0, []string{"Heron"}),
	}
	for name, control := range controls {
		t.Run(name, func(t *testing.T) {
			round := html.Div(ui.Styled(style.TextIndent(style.Px(30))), control)
			s := show(t, round)

			indent, _ := css.ComputedValue(s.doc, control, "text-indent")

			assert.Equal(t, "0px", indent)
		})
	}
}
