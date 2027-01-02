package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// TestAPictureThatWaitsToBeNearHasNoRoom holds what Chrome 159 answers for an img far below the viewport:
// its alt takes room for a picture that is missing, and not for one that is not asked for yet.
func TestAPictureThatWaitsToBeNearHasNoRoom(t *testing.T) {
	lazy := ui.Attr("loading", "lazy")
	alt := ui.Attr("alt", "People at a conference")
	for name, c := range map[string]struct {
		picture *ui.Node
		waits   bool
	}{
		"with a src": {
			picture: html.Img(lazy, alt, ui.Attr("src", "gone.png")),
			waits:   true,
		},
		"with a srcset": {
			picture: html.Img(lazy, alt, ui.Attr("srcset", "gone.png 2x")),
			waits:   true,
		},
		"with the source of a picture": {
			picture: html.Picture(
				html.Source(ui.Attr("srcset", "gone.png")),
				html.Img(lazy, alt),
			),
			waits: true,
		},
		"with no picture named": {
			picture: html.Img(lazy, alt),
		},
		"with an empty src": {
			picture: html.Img(lazy, alt, ui.Attr("src", "")),
		},
	} {
		t.Run(name, func(t *testing.T) {
			room := html.Div(css.Style("width: fit-content"), c.picture)
			l := liveDocWith(t, []ui.DocumentOption{gallery(), ui.ScrollingViewport()},
				html.Div(css.Style("height: 9000px")),
				room,
			)
			if !c.waits {
				assert.Greater(t, l.doc.BorderBox(room).W, float32(60), "its alt")
				return
			}
			assert.Zero(t, l.doc.BorderBox(room).W)

			l.doc.ScrollIntoView(room)
			l.frames(3)
			assert.Greater(t, l.doc.BorderBox(room).W, float32(60), "its alt once it is near, and not found")
		})
	}
}
