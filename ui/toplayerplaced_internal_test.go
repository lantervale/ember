package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/kept"
)

// A modal dialog is painted in the top layer, free of its ancestors'
// transforms; a frame that places the kept chunks by the page's scroll
// leaves it where the whole paint draws it, whatever its parent's
// transform does: one of scale(0) has no inverse, one of translate moves
// with the scroll.
func TestAModalUnderATransformedParentIsPlacedWhereTheWholePaintDrawsIt(t *testing.T) {
	const page = `dialog { width: 100px; height: 40px; background: #333366 }
		dialog::backdrop { background: #00440088 }`
	for name, parent := range map[string]string{
		"scaled to nothing": `#parent { transform: scale(0) }`,
		"translated":        `#parent { transform: translate(40px, 20px) }`,
	} {
		t.Run(name, func(t *testing.T) {
			checked(t)
			doc, w := zoomedTallPage(t, 1, page+" "+parent)
			dialog := Dialog(P(Text("over the page")))
			doc.Body().Append(Div(ID("parent"), dialog))
			doc.ShowModal(dialog)
			w.RunFrames(3)
			held := kept.Held()

			doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, 37))
			w.RunFrames(2)

			require.True(t, doc.replay.replayedLast, "the scroll places the frame")
			assert.Greater(t, kept.Held(), held, "and the check held the placed frame to a whole paint")
		})
	}
}
