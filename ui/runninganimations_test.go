package ui_test

import (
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

func TestATakenAnimationTellsWhereItsProgramPutsIt(t *testing.T) {
	a := animate(t, "grow 10s linear")
	var ended world.Reader[ui.AnimationEnded]
	taken := a.doc.TakeAnimation(a.card, 0)

	taken.Seek(10, true)
	ends := 0
	for range 3 {
		a.world.RunFrames(1)
		for range ended.Read(a.world) {
			ends++
		}
	}

	assert.Equal(t, 1, ends)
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
