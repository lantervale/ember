package ui_test

import (
	"fmt"
	"strings"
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

const hides = `
	@keyframes spin { to { rotate: 9deg } }
	@keyframes vanish { to { display: none } }
	.box { display: block; opacity: 1; color: black; }
	.slow { transition: display 0.1s allow-discrete, opacity 30s, color 0.1s; }
	.together { transition: display 0.1s allow-discrete, opacity 0.1s; }
	.atonce { transition: display 0s allow-discrete, opacity 30s; }
	.atonce.gone, .slow.gone, .together.gone { display: none; opacity: 0; }
	.slow.gone { color: red; }
	.child i { transition: opacity 30s; }
	.child.gone i { opacity: 0; }
	.spins { animation: spin 30s; }
	.vanishes { transition: opacity 30s; animation: vanish 0.1s forwards, spin 30s; }
	.vanishes.gone { opacity: 0; }
`

// ended are the transitions and the animations that ended or were cancelled, by their element.
type ended struct {
	ends       world.Reader[ui.TransitionEnded]
	cancels    world.Reader[ui.TransitionCanceled]
	animEnds   world.Reader[ui.AnimationEnded]
	animCancel world.Reader[ui.AnimationCanceled]
}

func (e *ended) read(w *world.World, name func(*ui.Node) string) []string {
	var told []string
	for at := range e.ends.Read(w) {
		told = append(told, fmt.Sprint(name(at.Node), at.Property, " ended"))
	}
	for at := range e.cancels.Read(w) {
		told = append(told, fmt.Sprint(name(at.Node), at.Property, " canceled"))
	}
	for at := range e.animEnds.Read(w) {
		told = append(told, fmt.Sprint(name(at.Node), at.Name, " ended"))
	}
	for at := range e.animCancel.Read(w) {
		told = append(told, fmt.Sprint(name(at.Node), at.Name, " canceled"))
	}

	return told
}

// What each tells is Chrome 159's.
func TestWhatAnElementHidByItsOwnDisplayDidIsCanceled(t *testing.T) {
	for classes, want := range map[string][]string{
		"box slow":       {"display ended", "color ended", "opacity canceled"},
		"box slow child": {"display ended", "color ended", "opacity canceled", "child's opacity canceled"},
		"box slow spins": {"display ended", "color ended", "opacity canceled", "spin canceled"},
		"box together":   {"display ended", "opacity ended"},
		"box atonce":     nil,
		"box vanishes":   {"vanish ended", "opacity canceled"},
	} {
		t.Run(classes, func(t *testing.T) {
			win := platform.NewWindow(platform.Size(320, 200))
			doc := usual.Document(css.CSS(hides))
			child := html.I(ui.Text("child"))
			box := html.Div(ui.Class(strings.Fields(classes)...), ui.Text("box"), child)
			doc.Body().Append(box)
			win.Add(doc)
			w := ember.New().AddEntities(win)
			w.RunFrames(2)
			name := func(n *ui.Node) string {
				if n == child {
					return "child's "
				}

				return ""
			}

			var events ended
			var told []string
			box.AddClass("gone")
			for range 30 {
				w.RunFrames(1)
				told = append(told, events.read(w, name)...)
			}

			assert.ElementsMatch(t, want, told)
			assert.Empty(t, doc.TransitionsOf(box))
		})
	}
}

// One that turns back before its display has gone keeps all it moves.
func TestAnElementShownAgainBeforeItsDisplayWentKeepsItsTransitions(t *testing.T) {
	win := platform.NewWindow(platform.Size(320, 200))
	doc := usual.Document(css.CSS(hides))
	box := html.Div(ui.Class("box", "slow"), ui.Text("box"))
	doc.Body().Append(box)
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	box.AddClass("gone")
	w.RunFrames(3)
	running := len(doc.TransitionsOf(box))
	box.RemoveClass("gone")
	w.RunFrames(20)
	display, _ := css.ComputedValue(doc, box, "display")

	assert.Equal(t, 3, running)
	assert.Equal(t, "block", display)
}
