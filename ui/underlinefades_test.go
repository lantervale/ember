package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// The line under a text whose colour fades is drawn in that colour at each frame, under the
// elements in it too, whatever their own colour.
func TestALineFadesWithTheTextItIsUnder(t *testing.T) {
	const sheet = `
		.link { color: rgb(0, 0, 0); text-decoration: underline; transition: color 1s linear; }
		.on .link { color: rgb(200, 100, 0); }
		.red { color: rgb(200, 0, 0); }
		.over { text-decoration: overline; }
		.apart { display: inline-block; }
		.block { display: block; font-size: 20px; }
	`
	deep := html.B(ui.Text("deep"))
	red := html.Span(ui.Class("red"), deep)
	block := html.Span(ui.Class("block"), ui.Text("block"))
	over := html.Span(ui.Attr("class", "red over"), ui.Text("over"))
	apart := html.Span(ui.Class("apart"), ui.Text("apart"))
	link := html.Span(ui.Class("link"), ui.Text("link"), red, block, over, apart)
	page := html.Div(link)
	l := liveDocWith(t, []ui.DocumentOption{css.CSS(sheet)}, page)
	l.frames(3)
	page.AddClass("on")
	l.frames(2)

	lines := func(n *ui.Node) []color.Color {
		var drawn []color.Color
		for _, d := range dom.Data(n).Shown.Decorations {
			drawn = append(drawn, d.Color)
		}

		return drawn
	}
	seen := map[color.Color]bool{}
	for range 20 {
		l.frames(1)
		text := dom.Data(link).Shown.Color
		seen[text] = true
		for _, n := range []*ui.Node{link, red, deep, block} {
			assert.Equal(t, []color.Color{text}, lines(n))
		}
		assert.Equal(t, []color.Color{text, dom.Data(over).Style.Color}, lines(over), "its own line is red")
		assert.Empty(t, lines(apart), "an inline-block draws no line of the text round it")
	}
	assert.Greater(t, len(seen), 15, "it fades")

	l.frames(60)
	for _, n := range []*ui.Node{link, red, deep, block, over} {
		assert.Same(t, dom.Data(n).Style, dom.Data(n).Shown, "nothing moves on it any more")
	}
}

// A colour that stands still for some frames, by its steps, a pause or keyframes alike, is the
// line's at each of them, under the elements in the text as under the text.
func TestALineIsOfAColourThatStandsStillInItsFade(t *testing.T) {
	for _, fade := range []string{
		"transition: color 0.5s linear",
		"transition: color 0.5s steps(4)",
		"animation: fades 0.5s linear",
		"animation: fades 0.5s steps(3)",
		"animation: holds 0.5s linear",
		"animation: fades 10s linear -1s paused",
		"animation: fades 0.3s linear both",
	} {
		t.Run(fade, func(t *testing.T) {
			deep := html.B(ui.Text("deep"))
			red := html.Span(ui.Class("red"), deep)
			link := html.Span(ui.Class("link"), ui.Text("link"), red)
			page := html.Div(link)
			l := liveDocWith(t, []ui.DocumentOption{css.CSS(`
				.link { color: rgb(0, 0, 0); text-decoration: underline; }
				.on .link { color: rgb(200, 100, 0); ` + fade + `; }
				.red { color: rgb(200, 0, 0); }
				@keyframes fades { from { color: rgb(0, 0, 90); } to { color: rgb(0, 200, 90); } }
				@keyframes holds { 20%, 80% { color: rgb(0, 200, 90); } }
			`)}, page)
			l.frames(3)
			page.AddClass("on")

			for frame := range 40 {
				l.frames(1)
				text := dom.Data(link).Shown.Color
				for _, n := range []*ui.Node{link, red, deep} {
					assert.Equal(t, text, dom.Data(n).Shown.Decorations[0].Color, "frame %d", frame)
				}
			}
		})
	}
}
