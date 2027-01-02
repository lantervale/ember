package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

func TestASelectKeepsItsArrowOverABackgroundOfThePages(t *testing.T) {
	atTheEnd := geom.Rect{X: 83, Y: 9, W: 10, H: 6}
	atTheStart := geom.Rect{X: 7, Y: 9, W: 10, H: 6}
	for style, arrow := range map[string]geom.Rect{
		"":                                       atTheEnd,
		"border-radius: 8px":                     atTheEnd,
		"background: #ffe":                       atTheEnd,
		"background-image: none":                 atTheEnd,
		"background: linear-gradient(red, blue)": atTheEnd,
		"background: #ffe; direction: rtl":       atTheStart,
		"background: #ffe; appearance: none":     {},
		"background: #ffe; appearance: auto":     atTheEnd,
		"background: #ffe; visibility: hidden":   {},
		"background: #ffe; appearance: menulist": atTheEnd,
	} {
		t.Run(style, func(t *testing.T) {
			doc := usual.Document(css.CSS(`
				body { margin: 0 }
				select { display: block; margin: 0; width: 100px; height: 24px; border: 1px solid #767676 }
			`))
			doc.Body().Append(html.Select(css.Style(style), html.Option()))
			win := platform.NewWindow(platform.Size(300, 200))
			win.Add(doc)
			w := ember.New().AddEntities(win)
			w.RunFrames(3)

			corners := map[geom.Vec2]bool{}
			for _, vertex := range draw.FrontFor(w, win).Flat().Vertices {
				corners[vertex.Pos] = true
			}
			drawn := func(at geom.Rect) bool {
				return corners[geom.V2(at.X, at.Y)] && corners[geom.V2(at.X+at.W, at.Y+at.H)]
			}

			assert.Equal(t, arrow == atTheEnd, drawn(atTheEnd), "at the end of its line")
			assert.Equal(t, arrow == atTheStart, drawn(atTheStart), "at the start of its box")
		})
	}
}
