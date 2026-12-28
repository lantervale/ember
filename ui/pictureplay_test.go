package ui_test

import (
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// reel is an animation of three frames of 100 ms, played twice.
const reel = "walk.flip"

func reelFiles() ui.DocumentOption {
	return ui.Images(fstest.MapFS{reel: {Data: []byte("FLIP\x10\x20\x30")}})
}

// reelPlaces are the places a picture shows, each showing the reel.
func reelPlaces() map[string]func() *ui.Node {
	styled := func(style string) func() *ui.Node {
		return func() *ui.Node {
			return html.Div(css.Style("width: 20px; height: 20px; " + style))
		}
	}

	return map[string]func() *ui.Node{
		"an element":     func() *ui.Node { return html.Img(ui.Attr("src", reel)) },
		"a background":   styled("background-image: url(walk.flip)"),
		"a border image": styled("border: 4px solid red; border-image: url(walk.flip) 1"),
		"a mask":         styled("background: red; mask-image: url(walk.flip)"),
	}
}

// framesShown are the frames of the reel d shows over at most the next n
// frames of o, each named once as it comes, o running no frame past the
// first that nothing asked for.
func framesShown(o *onDemand, d *ui.Document, n int) []int {
	shown := []int{ui.ShownFrame(d, reel)}
	for range n {
		asked, _ := o.frame()
		at := ui.ShownFrame(d, reel)
		if at != shown[len(shown)-1] {
			shown = append(shown, at)
		}
		if !asked {
			break
		}
	}

	return shown
}

func assertAtRest(t *testing.T, o *onDemand) {
	t.Helper()
	o.frame()
	now, at := o.frame()

	assert.False(t, now, "a frame asked at once")
	assert.True(t, at.IsZero(), "a frame asked for later")
}

func TestAnAnimatedPicturePlaysAsTheDocumentSaysWhereverItShows(t *testing.T) {
	plays := []struct {
		name string
		play ui.PicturePlay
		want []int
	}{
		{"normally", ui.PlayNormally, []int{0, 1, 2, 0, 1, 2}},
		{"once", ui.PlayOnce, []int{0, 1, 2}},
		{"never", ui.PlayNever, []int{0}},
	}
	for place, show := range reelPlaces() {
		for _, c := range plays {
			t.Run(place+" "+c.name, func(t *testing.T) {
				o := newOnDemand(t, []ui.DocumentOption{reelFiles(), ui.AnimatedPictures(c.play)}, show())

				assert.Equal(t, c.play, o.doc.AnimatedPictures())
				assert.Equal(t, c.want, framesShown(o, o.doc, 60))
				assertAtRest(t, o)
			})
		}
	}
}

func TestAPictureAsksForFramesOnlyWhileItPlays(t *testing.T) {
	o := newOnDemand(t, []ui.DocumentOption{reelFiles()}, html.Img(ui.Attr("src", reel)))
	now, _ := o.frame()
	require.True(t, now, "it plays")

	o.doc.SetAnimatedPictures(ui.PlayNever)
	now, _ = o.win.TakeFrameRequest()
	assert.True(t, now, "the frame that shows the change")
	o.frame()
	assertAtRest(t, o)

	o.doc.SetAnimatedPictures(ui.PlayNever)
	now, _ = o.win.TakeFrameRequest()
	assert.False(t, now, "nothing changed")
}

func TestAChangeOfPlayTakesEffectAtOnceOnThePicturesShown(t *testing.T) {
	o := newOnDemand(t, []ui.DocumentOption{reelFiles()}, html.Img(ui.Attr("src", reel)))
	shown := func() int { return ui.ShownFrame(o.doc, reel) }
	change := func(play ui.PicturePlay) {
		o.doc.SetAnimatedPictures(play)
		o.frame()
	}

	o.w.RunFrames(8)
	require.Equal(t, 1, shown())
	change(ui.PlayNever)
	assert.Equal(t, 0, shown(), "still shows the first frame")

	o.w.RunFrames(20)
	change(ui.PlayOnce)
	assert.Equal(t, []int{0, 1, 2}, framesShown(o, o.doc, 40), "from still, it plays from the first frame")
	assertAtRest(t, o)

	o.w.RunFrames(60)
	change(ui.PlayNormally)
	assert.Equal(t, []int{0, 1, 2}, framesShown(o, o.doc, 40), "the second of its two plays")
	assertAtRest(t, o)

	change(ui.PlayNever)
	change(ui.PlayNormally)
	o.w.RunFrames(20)
	require.Equal(t, 0, shown(), "in its second play")
	change(ui.PlayOnce)
	assert.Equal(t, 2, shown(), "played once already, it rests on the last frame")
	assertAtRest(t, o)
}

func TestThePlayOfTheOutermostDocumentHoldsInItsIframes(t *testing.T) {
	child := usual.Document(reelFiles(), ui.AnimatedPictures(ui.PlayNever))
	child.Body().Append(html.Img(ui.Attr("src", reel)))
	o := newOnDemand(t, nil, html.Iframe(child))
	assert.Equal(t, []int{0, 1, 2}, framesShown(o, child, 13), "the page's play, not the frame's own")

	o.doc.SetAnimatedPictures(ui.PlayNever)
	assert.Equal(t, []int{2, 0}, framesShown(o, child, 1), "at once")
	assert.Equal(t, []int{0}, framesShown(o, child, 30))
	assertAtRest(t, o)

	o.doc.SetAnimatedPictures(ui.PlayOnce)
	assert.Equal(t, []int{0, 1, 2}, framesShown(o, child, 40))
	assertAtRest(t, o)
}
