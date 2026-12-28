package ui

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/kept"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A chunk under a transform that turns or scales is placed by its box's
// move on the surface: a scroll of the page places it, nothing repaints,
// and the kept check holds the placed frame to a whole paint, at a zoom too.
func TestAScrolledPagePlacesATurnedOrScaledChunkByTheScrollAlone(t *testing.T) {
	for _, zoom := range []float32{1, 1.25} {
		for _, transform := range []string{"rotate(20deg)", "scale(1.4)", "rotate(20deg) scale(1.4)"} {
			t.Run(fmt.Sprintf("%s at zoom %v", transform, zoom), func(t *testing.T) {
				checked(t)
				sheet := `.turned { transform: ` + transform + `; width: 120px; height: 30px; background: #662222 }`
				doc, w := zoomedTallPage(t, zoom, sheet)
				turned := Div(Class("turned"), P(Text("turned")))
				doc.Body().Append(turned)
				doc.ScrollIntoView(turned)
				w.RunFrames(3)
				before := repaintsIn(w)

				at := doc.Scroll(doc.HTML())
				doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, at.Y-37))
				w.RunFrames(1)

				assert.Equal(t, before, repaintsIn(w), "the chunk under the transform is placed, nothing repaints")
				assert.True(t, doc.replay.replayedLast)
			})
		}
	}
}

// A chunk under a turned ancestor moves with the page's scroll as the page
// does, its clip too: the placed frame draws it where a whole paint does,
// at a zoom too. A scroll inside the turn paints the frame whole (refresh's
// rule for a scroller other than the viewport), so there is nothing to
// place.
func TestAChunkUnderATurnedAncestorIsPlacedWhereItsScrollTakesIt(t *testing.T) {
	const sheet = `.turned { transform: rotate(20deg); width: 200px; height: 120px; background: #222233 }
		.scroller { overflow: auto; height: 100px; width: 180px }
		.tall { height: 400px }
		.chunk { position: relative; z-index: 1; height: 30px; background: #663333 }`
	for _, zoom := range []float32{1, 1.25} {
		page := func(t *testing.T) (*Document, *Node, func(int)) {
			doc, w := zoomedTallPage(t, zoom, sheet)
			scroller := Div(Class("scroller"), Div(Class("tall"), Div(Class("chunk"), P(Text("under the turn")))))
			turned := Div(Class("turned"), scroller)
			doc.Body().Append(turned)
			doc.ScrollIntoView(turned)
			w.RunFrames(3)

			return doc, scroller, w.RunFrames
		}
		t.Run(fmt.Sprintf("the page scrolls at zoom %v", zoom), func(t *testing.T) {
			checked(t)
			doc, _, frames := page(t)
			held := kept.Held()

			at := doc.Scroll(doc.HTML())
			doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, at.Y-37))
			frames(1)

			require.True(t, doc.replay.replayedLast, "the scroll places the frame")
			assert.Greater(t, kept.Held(), held, "and the check held it")
		})
		t.Run(fmt.Sprintf("the scroller inside the turn scrolls at zoom %v", zoom), func(t *testing.T) {
			checked(t)
			doc, scroller, frames := page(t)

			doc.setScroll(doc.scroller(scroller), geom.V2(0, 37))
			frames(1)

			assert.False(t, doc.replay.replayedLast, "a scroll inside the turn paints the frame whole")
		})
	}
}

// A chunk of a zoomed page is placed by the scroll's move on the surface:
// the zoom's share of the page's.
func TestAZoomedPagePlacesItsChunksByTheScrollOnTheSurface(t *testing.T) {
	for _, zoom := range []float32{0.75, 1.25} {
		t.Run(fmt.Sprintf("zoom %v", zoom), func(t *testing.T) {
			checked(t)
			doc, w := zoomedTallPage(t, zoom, `p:nth-child(50) { position: relative; z-index: 1; background: #336633 }`)
			doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, 1400))
			w.RunFrames(2)
			held := kept.Held()

			doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, 1488))
			w.RunFrames(1)

			require.True(t, doc.replay.replayedLast, "the scroll places the frame")
			assert.Greater(t, kept.Held(), held, "and the check held it")
		})
	}
}

// The caret of a field drawn again in a placed frame lands on the device
// pixel a whole paint puts it on.
func TestAScrolledPageDrawsItsCaretOnThePixelAsAWholePaintDoes(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprintf("zoom %v", zoom), func(t *testing.T) {
			checked(t)
			doc, w := zoomedTallPage(t, zoom, ``)
			field := Input(Value("typed"))
			choice := Select(optionElement(Text("one")), optionElement(Text("two")))
			row := Div(choice, field, Progress(), Input(Type("checkbox")))
			doc.Body().Append(row)
			doc.ScrollIntoView(field)
			w.RunFrames(2)
			doc.Focus(field)
			w.RunFrames(2)
			held := kept.Held()

			at := doc.Scroll(doc.HTML())
			doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, at.Y-37))
			w.RunFrames(1)

			require.True(t, doc.replay.replayedLast, "the scroll places the frame, the caret drawn again in its gap")
			assert.Greater(t, kept.Held(), held, "and the check held it")
		})
	}
}
