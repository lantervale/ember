package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestATextThatReachesIntoTheNextSlabIsDrawnOverItsBoxes has a line taller than its block at
// the end of each band of 256 points: the background of the block below is drawn before it,
// as in a flow painted whole.
func TestATextThatReachesIntoTheNextSlabIsDrawnOverItsBoxes(t *testing.T) {
	d := usualDocument(sheetText(`
		body { margin: 0; }
		div { height: 32px; background: #ddd; line-height: 60px; color: #a00; }
	`))
	for range 24 {
		d.Body().Append(Div(Text("text")))
	}
	win := platform.NewWindow(platform.Size(300, 700))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	lastBox, firstText := -1, -1
	for i, v := range draw.FrontFor(w, win).Flat().Vertices {
		switch text := draw.Kind(v.Shape.X) == draw.KindText; {
		case text && firstText < 0:
			firstText = i
		case !text:
			lastBox = i
		}
	}

	assert.Positive(t, firstText)
	assert.Less(t, lastBox, firstText, "every background, then every text")
}

// TestAnOutlineThatComesToABoxOfAFlowIsDrawn hovers a link that has an outline then, a pass
// its band had nothing in.
func TestAnOutlineThatComesToABoxOfAFlowIsDrawn(t *testing.T) {
	t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
	d := usualDocument(sheetText(`
		body { margin: 0; }
		p { margin: 0; height: 50px; }
		a:hover { outline: 2px solid red; }
	`))
	var links []*Node
	for range 20 {
		link := A(Text("a link"))
		links = append(links, link)
		d.Body().Append(P(link))
	}
	win := platform.NewWindow(platform.Size(300, 700))
	win.Add(d)
	w := ember.New().AddEntities(win)
	away := geom.V2(290, 690)
	win.Input().SetMouse(away)
	w.RunFrames(3)
	drawn := func() int { return len(draw.FrontFor(w, win).Flat().Vertices) }
	still := drawn()

	for _, link := range []*Node{links[2], links[9], links[2]} {
		hoverOver(win, link)
		w.RunFrames(2)
		assert.Greater(t, drawn(), still, "its outline")
		win.Input().SetMouse(away)
		w.RunFrames(2)
		assert.Equal(t, still, drawn(), "none any more")
	}
}

// TestASlabKeepsTheOrderOfTheDocument has a block further down than the one after it, which
// lies over its end: the later one is drawn over it, a slab apart or not.
func TestASlabKeepsTheOrderOfTheDocument(t *testing.T) {
	t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
	d := usualDocument(sheetText(`
		body { margin: 0; }
		div { height: 40px; }
		.room { height: 300px; }
		.first { background: red; }
		.second { background: lime; margin-top: -80px; height: 60px; }
		div:hover { background: blue; }
	`))
	first, second := Div(Class("first")), Div(Class("second"))
	d.Body().Append(Div(Class("room")), first, second, Div(Class("room")), Div(Class("room")))
	win := platform.NewWindow(platform.Size(300, 700))
	win.Add(d)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(290, 690))
	w.RunFrames(3)

	b := second.Box()
	assert.True(t, d.ElementAt(geom.V2(b.X+9, b.Y+b.H-5)) == second, "over the first, whose place it reaches")
	for _, n := range []*Node{second, first, second} {
		hoverOver(win, n)
		w.RunFrames(2)
	}
}
