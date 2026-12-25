package ui

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const pictured = `
body {
	margin: 0;
	background-color: #def;
}
p {
	margin: 4px;
}
.lit {
	background: linear-gradient(90deg, #c33, #33c);
	height: 40px;
}
.over {
	position: absolute;
	left: 20px;
	top: 10px;
	width: 120px;
	height: 40px;
	border-radius: 8px;
}
`

// picturedCases are the styles of .over that draw it, or the page round
// it, as a picture of its own.
//
//nolint:gochecknoglobals // a read-only table
var picturedCases = map[string]string{
	"backdrop-filter": ".over { backdrop-filter: blur(6px); }",
	"filter":          ".over { background-color: #3c3; filter: blur(2px); }",
	"mask":            ".over { background-color: #3c3; mask-image: linear-gradient(#000, transparent); }",
	"mix-blend":       ".over { background-color: #3c3; mix-blend-mode: multiply; }",
}

// picturing is a page of lines and a gradient under a box .over, its
// style css added, run until it settles.
func picturing(t testing.TB, css string) (*Document, *platform.Window, *world.World) {
	t.Helper()
	doc := usualDocument(sheetText(pictured + css))
	for i := range 4 {
		doc.Body().Append(P(Text(fmt.Sprintf("line %d under the box", i))))
	}
	doc.Body().Append(
		Div(Class("lit")),
		Div(Class("over")),
	)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(390, 290))
	w.RunFrames(6)
	return doc, win, w
}

func TestAStillPageDrawingPicturesReplaysThem(t *testing.T) {
	for name, css := range picturedCases {
		t.Run(name, func(t *testing.T) {
			_, win, w := picturing(t, css)
			require.NotEmpty(t, drawing(w, win)[1:], "the page draws a picture")
			repaints := repaintsIn(w)

			w.RunFrames(10)

			assert.Equal(t, repaints, repaintsIn(w), "no frame repaints the page")
		})
	}
}

func TestAReplayedPageDrawsItsPicturesAsAWholePaint(t *testing.T) {
	for name, css := range picturedCases {
		t.Run(name, func(t *testing.T) {
			_, win, w := picturing(t, css)
			whole, wholeWin, wholeWorld := picturing(t, css)
			for range 5 {
				w.RunFrames(1)
				whole.replay.repaint = true
				wholeWorld.RunFrames(1)

				assert.Equal(t, drawing(wholeWorld, wholeWin), drawing(w, win))
			}
		})
	}
}

func BenchmarkAStillPageUnderABackdropFilter(b *testing.B) {
	_, _, w := picturing(b, picturedCases["backdrop-filter"])
	b.ReportAllocs()
	for b.Loop() {
		w.RunFrames(1)
	}
}
