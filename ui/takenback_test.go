package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

const takenBack = `
	@keyframes vanish { to { display: none } }
	@keyframes blinks { 0%, 40% { display: none } 50%, 100% { display: block } }
	@keyframes stays { from, to { display: none } }
	.display { transition: display 0.4s linear allow-discrete }
	.display.gone { display: none }
	.visibility { transition: visibility 0.4s linear }
	.visibility.gone { visibility: hidden }
	.delayed { transition: opacity 0.4s 0.3s linear }
	.opacity { transition: opacity 0.4s linear }
	.both { transition: opacity 0.4s linear, display 0.4s linear allow-discrete }
	.delayed.gone, .opacity.gone { opacity: 0 }
	.both.gone { display: none; opacity: 0 }
	.vanishes { animation: vanish 0.05s forwards }
	.hidden { animation: stays 5s }
	.underway { animation: vanish 9s }
	.blinks { animation: blinks 1s infinite }
`

// What each tells is Chrome 159's: a change taken back while the element still shows as before it
// cancels, and starts nothing.
func TestAChangeTakenBackBeforeItShowsStartsNoTransition(t *testing.T) {
	for classes, want := range map[string][]string{
		"display":    {"display ran", "display canceled"},
		"visibility": {"visibility ran", "visibility canceled"},
		"delayed":    {"opacity ran", "opacity canceled"},
		"opacity":    {"opacity ran", "opacity canceled", "opacity ran", "opacity ended"},
		"both": {
			"opacity ran", "display ran", "opacity canceled", "display canceled", "opacity ran", "opacity ended",
		},
		"both vanishes": nil,
		"both hidden":   nil,
		"both underway": nil,
		"both blinks":   nil,
	} {
		t.Run(classes, func(t *testing.T) {
			win := platform.NewWindow(platform.Size(320, 200))
			doc := usual.Document(css.CSS(takenBack))
			box := html.Div(ui.Attr("class", classes), ui.Text("box"))
			doc.Body().Append(box)
			win.Add(doc)
			w := ember.New().AddEntities(win)
			w.RunFrames(10)

			var ran world.Reader[ui.TransitionRan]
			var ended world.Reader[ui.TransitionEnded]
			var canceled world.Reader[ui.TransitionCanceled]
			var told []string
			frames := func(count int) {
				for range count {
					w.RunFrames(1)
					for e := range canceled.Read(w) {
						told = append(told, e.Property+" canceled")
					}
					for e := range ran.Read(w) {
						told = append(told, e.Property+" ran")
					}
					for e := range ended.Read(w) {
						told = append(told, e.Property+" ended")
					}
				}
			}
			box.AddClass("gone")
			frames(7)
			box.RemoveClass("gone")
			frames(60)

			assert.ElementsMatch(t, want, told)
		})
	}
}
