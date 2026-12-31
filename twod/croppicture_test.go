package twod //nolint:testpackage // white-box: shares twod's test helpers, reaches unexported state

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/render"
)

// cutOut draws a large picture, then shows a part of it, cut to part,
// through an effect, as a backdrop filter shows the part under its box.
type cutOut struct {
	Item
	part       geom.Rect
	whole, cut *Picture
	fx         *render.Effect
}

func (p *cutOut) Draw(c *Canvas) {
	c.BeginPicture()
	c.Rect(geom.Rect{W: 600, H: 400}, color.White)
	p.whole = c.EndPicture(0)
	p.cut = c.CropPicture(p.whole, p.part)
	p.fx = c.Effect(tint)
	c.DrawPicture(p.cut, p.fx)
}

func TestAPictureCutToAPartShowsThatPartInPlaceAndItsEffectsRunOnItAlone(t *testing.T) {
	w, win, front := app()
	p := &cutOut{Item: Base(), part: geom.Rect{X: 100.5, Y: 50, W: 40, H: 1}}
	win.Add(Build(p, "cut"))
	w.RunFrames(1)

	whole, cut := p.whole.Rect(), p.cut.Rect()
	assert.True(t, cut.X <= p.part.X && cut.Y <= p.part.Y &&
		cut.X+cut.W >= p.part.X+p.part.W && cut.Y+cut.H >= p.part.Y+p.part.H, "%v holds %v", cut, p.part)
	assert.Less(t, cut.W*cut.H, whole.W*whole.H/20, "the cut is a sliver of the whole")

	passes := draw.PassesFor(w, win)
	require.Len(t, passes, 2)
	assert.Same(t, p.whole.pass, passes[0], "the whole drawn first")
	assert.Empty(t, passes[0].Effects, "the whole runs no effect")
	assert.Equal(t, []*render.Effect{p.fx}, passes[1].Effects, "the cut runs them")
	assert.Equal(t, geom.V2(cut.W, cut.H), passes[1].Screen)
	vs := passes[1].List.Unindexed()
	require.Len(t, vs, 6, "the whole shown in the cut")
	assert.Equal(t, geom.Rect{X: whole.X - cut.X, Y: whole.Y - cut.Y, W: whole.W, H: whole.H}, shownAt(vs),
		"where it lies, in the cut's own space")
	assert.Equal(t, cut, shownAt(front.Unindexed()), "the cut shown where it was cut")
}

func TestAPictureCutOutsideItselfIsNone(t *testing.T) {
	w, win, _ := app()
	p := &cutOut{Item: Base(), part: geom.Rect{X: 700, Y: 50, W: 40, H: 10}}
	win.Add(Build(p, "cut"))
	w.RunFrames(1)
	assert.Nil(t, p.cut)
}

func TestAPictureCutToMostOfItselfIsItself(t *testing.T) {
	w, win, _ := app()
	p := &cutOut{Item: Base(), part: geom.Rect{X: 10, Y: 10, W: 560, H: 360}}
	win.Add(Build(p, "cut"))
	w.RunFrames(1)
	assert.Same(t, p.whole, p.cut, "a copy of most of it costs more than the effects it spares")
	require.Len(t, draw.PassesFor(w, win), 1)
}

// rectPicture draws a rectangle at in a picture.
type rectPicture struct {
	Item
	at    geom.Rect
	shown *Picture
}

func (p *rectPicture) Draw(c *Canvas) {
	c.BeginPicture()
	c.Rect(p.at, color.White)
	p.shown = c.EndPicture(0)
	c.DrawPicture(p.shown)
}

func TestAPictureOfWhatIsOffItsSurfaceShowsNothing(t *testing.T) {
	above := geom.Rect{X: 10, Y: -50, W: 40, H: 50}
	below := geom.Rect{X: 10, Y: 5000, W: 40, H: 50}
	left := geom.Rect{X: -90, Y: 10, W: 40, H: 50}
	for _, at := range []geom.Rect{above, below, left} {
		w, win, front := app()
		p := &rectPicture{Item: Base(), at: at}
		win.Add(Build(p, "off"))
		w.RunFrames(1)

		assert.Equal(t, geom.Rect{}, p.shown.Rect(), "%v", at)
		assert.Empty(t, front.Unindexed())
		assert.Empty(t, draw.PassesFor(w, win), "and costs no pass")
	}
}

// shownTwice shows a part of what it drew, then all of it, as a page under a backdrop filter is.
type shownTwice struct {
	Item

	effects int
}

func (s *shownTwice) Draw(c *Canvas) {
	c.BeginPicture()
	c.Rect(geom.Rect{W: 600, H: 400}, color.White)
	whole := c.EndPicture(0)

	c.DrawPicture(c.CropPicture(whole, geom.Rect{X: 50, Y: 50, W: 40, H: 20}))
	var through []*render.Effect
	for range s.effects {
		through = append(through, c.Effect(tint))
	}
	c.DrawPicture(whole, through...)
}

func TestAPictureShownTwiceAsItIsIsDrawnOnce(t *testing.T) {
	for effects, passes := range map[int]int{0: 2, 1: 3} {
		w, win, front := app()
		win.Add(Build(&shownTwice{Item: Base(), effects: effects}, "twice"))
		w.RunFrames(1)

		drawn := draw.PassesFor(w, win)
		require.Len(t, drawn, passes, "%d effects: the whole and the part, and the whole again where it is another", effects)
		assert.Len(t, front.Unindexed(), 12, "both are shown")
		if effects == 0 {
			assert.Same(t, drawn[0].Target, front.Batches[len(front.Batches)-1].Image(), "from the one it was drawn in")
		}
	}
}
