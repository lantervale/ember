package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// What is larger than any window is drawn as far as it can be, and the box before it as ever.
func TestABoxOfVeryLargeValuesIsDrawn(t *testing.T) {
	for _, style := range []string{
		"box-shadow: 0 0 9px 1e30px red",
		"box-shadow: inset 0 0 1e30px red; border-radius: 9px",
		"font-size: 1e30px",
		"font-size: 16000px; font-weight: bold",
		"scale: 1e30",
		"-webkit-text-stroke: 1e30px red",
		"width: 1e30px; border: 1px dotted red",
		"width: 1e30px; border: 1px dashed red; border-radius: 9px",
		"height: 1e30px; outline: 3px dotted red",
	} {
		doc := usual.Document(css.CSS(`body { margin: 0; } p { margin: 0; height: 20px; }`))
		before := html.P(ui.Text("before"))
		doc.Body().Append(before, html.Div(css.Style(style), ui.Text("some words")))
		win := platform.NewWindow(platform.Size(320, 200))
		win.Add(doc)

		ember.New().AddEntities(win).RunFrames(2)

		assert.Equal(t, geom.Rect{W: 320, H: 20}, doc.BorderBox(before), style)
	}
}
