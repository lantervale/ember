package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
)

// A colour that fades works no style out again where nothing reads it in an expression,
// currentcolor by its name among what does not; and one a frame for an element that has one.
func TestAFadeWorksOutAgainOnlyWhatMixesItsColour(t *testing.T) {
	const frames = 20
	for _, c := range []struct {
		name, sheet string
		each        int
	}{
		{"no use of it", "", 0},
		{"by its name", ".row { background-color: currentcolor; box-shadow: 0 0 2px; border: 1px solid; }", 0},
		{"a mix of others", ".row { background-color: color-mix(in srgb, red, blue); }", 0},
		{"a mix of a still colour", ".still { color: red; background: color-mix(in srgb, currentcolor, blue); }", 0},
		{"one element with two", `.one {
			background: linear-gradient(currentcolor, red);
			outline-color: rgb(from currentcolor r g b);
		}`, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := usualDocument(sheetText(`
				.list { animation: fades 10s linear; }
				@keyframes fades { from { color: blue; } to { color: green; } }
			` + c.sheet))
			list := Div(Class("list"))
			for range 30 {
				list.Append(Div(Class("row"), Text("row")))
			}
			list.Append(Div(Class("one"), Text("one")), Div(Class("still"), Text("still")))
			d.Body().Append(list)
			win := platform.NewWindow(platform.Size(200, 200))
			win.Add(d)
			w := ember.New().AddEntities(win)
			w.RunFrames(3)

			before := d.trans.Mixed()
			w.RunFrames(frames)

			assert.Equal(t, frames*c.each, d.trans.Mixed()-before)
		})
	}
}
