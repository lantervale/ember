package ui_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

// animated is a page with one element, card, that a sheet animates.
type animated struct {
	t     *testing.T
	world *world.World
	doc   *ui.Document
	card  *ui.Node
}

func animate(t *testing.T, animation string) animated {
	t.Helper()

	win := platform.NewWindow(platform.Size(320, 200))
	doc := usual.Document(css.CSS(`
		@keyframes grow { from { width: 0px } to { width: 100px } }
		@keyframes fade { to { opacity: 0 } }
		.card { width: 10px; animation: ` + animation + ` }`))
	card := html.Div(ui.Class("card"))
	doc.Body().Append(card)
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)

	return animated{t: t, world: w, doc: doc, card: card}
}

func (a animated) width() string {
	width, _ := css.ComputedValue(a.doc, a.card, "width")

	return width
}

func TestAProgramListsAnElementsAnimations(t *testing.T) {
	a := animate(t, "grow 10s 2s linear 3 alternate both, missing 5s, fade 4s infinite paused")
	before := a.doc.AnimationsOf(a.card)
	a.world.RunFrames(60)
	running := a.doc.AnimationsOf(a.card)

	require.Len(t, running, 2, "a name without keyframes runs nothing")
	assert.InDelta(t, before[0].Elapsed+1, running[0].Elapsed, 0.05)
	running[0].Elapsed = 0
	grow := ui.RunningAnimation{
		Name:       "grow",
		Delay:      2,
		Duration:   10,
		Iterations: 3,
		Direction:  style.AnimateAlternate,
		Fill:       style.FillBoth,
	}
	assert.Equal(t, grow, running[0])
	fade := ui.RunningAnimation{
		Name:       "fade",
		Duration:   4,
		Iterations: float32(math.Inf(1)),
		Paused:     true,
	}
	assert.Equal(t, fade, running[1])
	assert.Empty(t, a.doc.AnimationsOf(a.doc.Body()))
}

func TestATakenAnimationMovesByItsProgramAlone(t *testing.T) {
	a := animate(t, "grow 10s linear")
	taken := a.doc.TakeAnimation(a.card, 0)
	require.NotNil(t, taken)

	taken.Seek(5, true)
	assert.Equal(t, "50px", a.width())

	a.world.RunFrames(60)
	assert.Equal(t, "50px", a.width(), "time does not move it")

	css.SetStyle(a.card, "animation-duration: 20s")
	a.world.RunFrames(1)
	assert.Equal(t, "25px", a.width(), "its style still says how long it is")

	taken.Seek(5, false)
	assert.Equal(t, "10px", a.width(), "it has no effect while it is off")

	taken.Seek(5, true)
	taken.Remove()
	assert.Equal(t, "10px", a.width(), "nor once it is removed")
}

// heardAnimations reads the animation events of frames frames, in the order of their kinds.
type heardAnimations struct {
	starts  world.Reader[ui.AnimationStarted]
	turns   world.Reader[ui.AnimationIterated]
	ends    world.Reader[ui.AnimationEnded]
	cancels world.Reader[ui.AnimationCanceled]
}

func (r *heardAnimations) after(w *world.World, frames int) []string {
	var said []string
	say := func(kind string, elapsed float32) { said = append(said, fmt.Sprintf("%s %v", kind, elapsed)) }
	for range frames {
		w.RunFrames(1)
		for e := range r.starts.Read(w) {
			say("start", e.Elapsed)
		}
		for e := range r.turns.Read(w) {
			say("iteration", e.Elapsed)
		}
		for e := range r.ends.Read(w) {
			say("end", e.Elapsed)
		}
		for e := range r.cancels.Read(w) {
			say("cancel", e.Elapsed)
		}
	}

	return said
}

// What each tells is Chrome 158's, of an animation paused and moved by its currentTime.
func TestATakenAnimationTellsWhereItsProgramPutsIt(t *testing.T) {
	const off = math.MaxFloat64

	for name, c := range map[string]struct {
		animation string
		to        []float64
		want      []string
	}{
		"to its end":          {"grow 10s linear", []float64{5, 10}, []string{"end 10"}},
		"back into it":        {"grow 10s linear", []float64{5, 40, 5}, []string{"end 10", "start 10"}},
		"back before it":      {"grow 10s 2s linear both", []float64{5, 1}, []string{"start 0", "end 0"}},
		"from over to before": {"grow 10s linear", []float64{40, -1}, []string{"end 10", "start 10", "end 0"}},
		"an iteration on":     {"grow 10s linear 3", []float64{5, 15}, []string{"iteration 10"}},
		"an iteration back":   {"grow 10s linear 3", []float64{25, 5}, []string{"iteration 20", "iteration 10"}},
		"off":                 {"grow 10s linear", []float64{5, off}, []string{"cancel 5"}},
		"off, with a delay":   {"grow 10s 2s linear", []float64{5, off}, []string{"start 0", "cancel 5"}},
		"off when over":       {"grow 10s linear", []float64{40, off}, []string{"end 10"}},
	} {
		t.Run(name, func(t *testing.T) {
			a := animate(t, c.animation)
			taken := a.doc.TakeAnimation(a.card, 0)
			var events heardAnimations
			events.after(a.world, 2)

			var said []string
			for _, at := range c.to {
				taken.Seek(at, at != off)
				said = append(said, events.after(a.world, 3)...)
			}

			assert.Equal(t, c.want, said)
		})
	}
}

func TestAnAnimationWhoseNameLeavesTellsItsTimeWithItsDelay(t *testing.T) {
	a := animate(t, "grow 10s 2s linear")
	a.doc.TakeAnimation(a.card, 0).Seek(5, true)
	var events heardAnimations
	events.after(a.world, 2)

	css.SetStyle(a.card, "animation: none")

	assert.Equal(t, []string{"cancel 5"}, events.after(a.world, 3))
}

func TestATimeBeforeATakenAnimationShowsNothingOfIt(t *testing.T) {
	a := animate(t, "grow 10s -5s linear 2")
	taken := a.doc.TakeAnimation(a.card, 0)

	taken.Seek(-1, true)
	assert.Equal(t, "10px", a.width())

	css.SetStyle(a.card, "animation-fill-mode: both")
	a.world.RunFrames(1)
	assert.Equal(t, "40px", a.width(), "but where it fills backwards")
}

func TestARemovedAnimationIsNotListed(t *testing.T) {
	a := animate(t, "grow 10s linear, fade 10s")
	a.doc.TakeAnimation(a.card, 0).Remove()

	running := a.doc.AnimationsOf(a.card)

	require.Len(t, running, 1)
	assert.Equal(t, "fade", running[0].Name)
}

func TestAnAnimationThatIsNotThereIsNotTaken(t *testing.T) {
	a := animate(t, "grow 10s linear")

	assert.Nil(t, a.doc.TakeAnimation(a.card, 1))
	assert.Nil(t, a.doc.TakeAnimation(a.card, -1))
	assert.Nil(t, a.doc.TakeAnimation(a.doc.Body(), 0))
}

func TestATakenAnimationWhoseNameLeftShowsNothing(t *testing.T) {
	a := animate(t, "grow 10s linear")
	taken := a.doc.TakeAnimation(a.card, 0)

	css.SetStyle(a.card, "animation: none")
	a.world.RunFrames(1)
	taken.Seek(8, true)

	assert.Equal(t, "10px", a.width())
	assert.Empty(t, a.doc.AnimationsOf(a.card))
}
