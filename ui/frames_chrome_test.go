//go:build chrome

package ui_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
)

func TestAnIframeWithOnlyARatioFillsItsLineAsInChrome(t *testing.T) {
	d := usual.Document()
	d.Body().Append(html.Div(css.Style("width: 400px"),
		html.Iframe(nil, css.Style("aspect-ratio: 2 / 1")),
		html.Iframe(nil, css.Style("aspect-ratio: 2 / 1; border: 0")),
		html.Iframe(nil, css.Style("aspect-ratio: 3 / 1; border: 10px solid red; padding: 5px; box-sizing: content-box")),
		html.Iframe(nil, css.Style("aspect-ratio: 2 / 1; max-width: 120px")),
		html.Iframe(nil, css.Style("aspect-ratio: 2 / 1; margin: 0 30px")),
		html.Span(ui.Text("after"))),
		html.Div(css.Style("width: 400px"), html.Iframe(nil, css.Style("display: block; aspect-ratio: 4 / 1"))))
	uichrome.Match(t, d, geom.V2(640, 400))
}

func TestAnIframeWithOnlyARatioAsAFlexItemTakesItsContainersWidthAsInChrome(t *testing.T) {
	d := usual.Document()
	d.Body().Append(
		html.Div(css.Style("display: flex; flex-direction: column; width: 400px"),
			html.Iframe(nil, css.Style("aspect-ratio: 2 / 1")),
			html.Iframe(nil, css.Style("aspect-ratio: 4 / 1; border: 0; margin: 0 20px"))),
		html.Div(css.Style("display: flex; width: 400px"),
			html.Iframe(nil, css.Style("aspect-ratio: 2 / 1"))),
		html.Div(css.Style("display: flex; width: 400px; height: 100px"),
			html.Iframe(nil, css.Style("aspect-ratio: 2 / 1; border: 0"))),
		html.Div(css.Style("display: flex; flex-direction: column; align-items: center; width: 400px"),
			html.Iframe(nil, css.Style("aspect-ratio: 2 / 1"))),
		html.Div(css.Style("display: grid; width: 400px"),
			html.Iframe(nil, css.Style("aspect-ratio: 2 / 1"))))
	uichrome.Match(t, d, geom.V2(640, 1200))
}

func TestAPercentHeightOfAnInlineReplacedBoxIsItsContainersShareAsInChrome(t *testing.T) {
	d := usual.Document()
	d.Body().Append(
		html.Div(css.Style("width: 400px; height: 300px"),
			html.Iframe(nil, css.Style("height: 40%")),
			html.Iframe(nil, css.Style("height: 50%; border: 0")),
			html.Canvas(func(*twod.Canvas) {}, css.Style("height: 40%")),
			html.Img(css.Style("height: 40%; width: 20px"))),
		html.Div(css.Style("width: 400px"),
			html.Iframe(nil, css.Style("height: 40%")),
			html.Canvas(func(*twod.Canvas) {}, css.Style("height: 40%"))))
	uichrome.Match(t, d, geom.V2(640, 800))
}
