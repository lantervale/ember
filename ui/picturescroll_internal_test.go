package ui

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestAPictureScrolledIntoViewIsWhole scrolls elements drawn through a picture, a texture as
// large as the window, that start below the window or across its edge: each frame shows them
// whole, as a page painted there does.
func TestAPictureScrolledIntoViewIsWhole(t *testing.T) {
	looks := map[string]string{
		"blurred":                 ".look { filter: blur(2px); }",
		"dimmed":                  ".look { filter: brightness(0.5); }",
		"masked":                  ".look { mask-image: linear-gradient(red, blue); }",
		"mixed":                   ".look { mix-blend-mode: multiply; }",
		"seen through":            ".look { backdrop-filter: blur(2px); opacity: 0.8; }",
		"clipped to text":         ".look { background: linear-gradient(red, blue) text; }",
		"layers that mix":         ".look { background: linear-gradient(red, blue), #0ff; background-blend-mode: screen; }",
		"filtered pictures":       ".look { background: filter(linear-gradient(red, blue), blur(2px)); }",
		"before":                  ".look::before { content: 'before'; display: block; filter: blur(2px); }",
		"blurred in a dimmed one": ".look { filter: brightness(0.5); } .look div { filter: blur(2px); }",
	}
	for name, look := range looks {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
			d := usualDocument(ScrollingViewport(), sheetText(`
				body { margin: 0; }
				p { margin: 0; height: 30px; }
				p:hover { color: red; }
				.look { background: #0ff; }
			`+look))
			for i := range 60 {
				row := P(Text(fmt.Sprintf("row %d", i)))
				if i%7 == 3 {
					row.AddClass("look")
					row.Append(Div(Text("more of it")), Div(Text("and more")))
				}
				d.Body().Append(row)
			}
			win := platform.NewWindow(platform.Size(200, 200))
			win.Add(d)
			w := ember.New().AddEntities(win)
			win.Input().SetMouse(geom.V2(190, 190))
			w.RunFrames(3)

			for i, y := range []float32{0, 37, 60, 20.5, 120, 300, 280, 0} {
				ScrollTo(d, d.HTML(), geom.V2(0, y))
				w.RunFrames(2)
				win.Input().SetMouse(geom.V2(50, float32(20+i*11)))
				w.RunFrames(2)
			}
		})
	}
}

// TestAPageThatIsOnePictureIsDrawnNoFurtherThanItsWindow scrolls a page with a blended
// element, which makes it one picture: a paint a screen ahead would be thrown away.
func TestAPageThatIsOnePictureIsDrawnNoFurtherThanItsWindow(t *testing.T) {
	doc, _, w := tallPageStyled(t, `p:nth-child(7) { mix-blend-mode: multiply; }`)

	for y := range 5 {
		doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, float32(y+1)*9))
		w.RunFrames(1)
		assert.False(t, doc.replay.chunk.built)
		assert.Zero(t, doc.replay.frame.Ahead, "scroll %d", y)
	}
}

// TestAPageIsNotDrawnAheadAgainAndAgainForNothing scrolls a page with a text below the
// window that its background is clipped to, a picture in the page itself, which only a paint
// ahead meets: it is thrown away once, not at every other frame.
func TestAPageIsNotDrawnAheadAgainAndAgainForNothing(t *testing.T) {
	doc, _, w := tallPageStyled(t, `p:nth-child(12) { background: linear-gradient(red, blue) text; }`)

	ahead := 0
	for y := range 8 {
		doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, float32(y+1)*9))
		w.RunFrames(1)
		if doc.replay.frame.Ahead != (geom.Vec2{}) {
			ahead++
		}
	}

	assert.LessOrEqual(t, ahead, 1)
}

// TestThePageRoundACutPictureIsMovedByAScroll counts the paints of a page with a blurred
// element across the edge of the window: none for a scroll.
func TestThePageRoundACutPictureIsMovedByAScroll(t *testing.T) {
	doc, _, w := tallPageStyled(t, `p:nth-child(7) { filter: blur(2px); }`)
	w.RunFrames(2)
	before := repaintsIn(w)

	for y := range 5 {
		doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, float32(y+1)*9))
		w.RunFrames(1)
	}

	assert.Equal(t, before, repaintsIn(w), "the element is drawn again alone")
}
