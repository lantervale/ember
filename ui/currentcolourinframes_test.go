package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// TestCurrentcolorIsTheColourShownInEachFrame has the color above move from frame to frame, by an
// animation or a transition: a registered colour that is currentcolor is that of the same frame,
// whichever element is worked out first.
func TestCurrentcolorIsTheColourShownInEachFrame(t *testing.T) {
	const page = `
		@property --c {
			syntax: "<color>";
			inherits: false;
			initial-value: black;
		}

		@keyframes red {
			to {
				color: rgb(200, 0, 0);
			}
		}

		@keyframes own {
			from, to {
				--c: currentcolor;
			}
		}

		.above {
			color: rgb(0, 90, 40);
		}

		.animated {
			animation: red 1s linear;
		}

		.changes {
			transition: color 1s linear;
		}

		.changes.on {
			color: rgb(200, 0, 0);
		}

		.moving {
			animation: own 10s linear;
		}
	`
	for _, moves := range []string{"animated", "changes"} {
		t.Run(moves, func(t *testing.T) {
			d := usual.Document(css.CSS(page))
			inner := html.Div(ui.Class("moving"))
			above := html.Div(ui.Class("above", moves), html.Div(inner))
			d.Body().Append(above)
			win := platform.NewWindow(platform.Size(300, 200))
			win.Add(d)
			app := ember.New().AddEntities(win)
			app.RunFrames(2)
			above.AddClass("on")
			app.RunFrames(1)

			for frame := range 40 {
				app.RunFrames(1)

				moved, _ := dom.Data(inner).Style.Customs.Get("--c")
				var red, green, blue float32
				_, err := fmt.Sscanf(fmt.Sprint(moved.Value), "rgb(%f, %f, %f)", &red, &green, &blue)
				assert.NoError(t, err)
				shown := dom.Data(above).Shown.Color.SRGB()
				want := []float32{shown[0] * 255, shown[1] * 255, shown[2] * 255}
				assert.InDeltaSlice(t, want, []float32{red, green, blue}, 0.51, "frame %d", frame)
			}
		})
	}
}
