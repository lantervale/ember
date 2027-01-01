package ui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/lantervale/ember"
	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// linePage is a page of one unwrapped line of text styled by css, its
// first frame drawn.
func linePage(text, css string) (*world.World, *platform.Window, *ui.Document) {
	sheet := embercss.CSS("p { white-space: pre; " + css + " }")
	doc := usual.Document(ui.ScrollingViewport(), sheet)
	doc.Body().Append(html.P(ui.Text(text)))
	win := platform.NewWindow(platform.Size(800, 600))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)

	return w, win, doc
}

// A line of a million characters costs what shows of it, laid out in time
// its length grows straight with (ember#807): it took 45 seconds, then
// more vertices than a GPU's buffer holds.
func TestALineOfAMillionCharactersDrawsWhatShows(t *testing.T) {
	const length = 1_000_000
	const words, solid = "abcdefghi ", "abcdefghij"
	for name, c := range map[string]struct{ unit, css string }{
		"words":       {words, ""},
		"no space":    {solid, ""},
		"word gaps":   {words, "word-spacing: 3px"},
		"letter gaps": {words, "letter-spacing: 1px"},
		"underlined":  {words, "text-decoration: underline dotted"},
		"rtl":         {words, "direction: rtl"},
	} {
		t.Run(name, func(t *testing.T) {
			sw, swin, _ := linePage(strings.Repeat(c.unit, 15), c.css)
			short := len(draw.FrontFor(sw, swin).Flat().Vertices)

			start := time.Now()
			w, win, doc := linePage(strings.Repeat(c.unit, length/len(c.unit)), c.css)
			assert.Less(t, time.Since(start), 10*time.Second, "a loaded machine included")

			places := []float32{0}
			if name != "rtl" { // its overflow is left of the page's start, out of reach
				end := ui.ScrollSize(doc, doc.HTML()).X
				require.Greater(t, end, float32(length))
				places = append(places, end/2, end-800)
			}
			for _, x := range places {
				ui.ScrollTo(doc, doc.HTML(), geom.V2(x, 0))
				w.RunFrames(1)
				vertices := len(draw.FrontFor(w, win).Flat().Vertices)
				assert.Greater(t, vertices, short/4, "the text at %g shows", x)
				assert.Less(t, vertices, 20*short, "at %g", x)
			}
		})
	}
}
