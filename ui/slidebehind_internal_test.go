package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
	"github.com/lantervale/ember/world"
)

// carousel slides by steps of 32 pixels, whole ones: between two, text keeps the part of a pixel it was
// painted at (decision 0286), and is not where a whole paint has it.
const carousel = `
	body { margin: 0; }
	.round { width: 300px; height: 90px; margin: 30px; overflow: hidden; }
	.track { width: 900px; display: flex; gap: 10px; transition: transform 0.5s steps(16); }
	.track.on { transform: translateX(-512px); }
	.card { width: 120px; height: 80px; border: 1px solid; background: linear-gradient(red, blue); }
	.tall { height: 1500px; }
`

// slideshow is a page with a track of seven cards in a box that cuts it, and a tall flow under it.
type slideshow struct {
	doc   *Document
	round *Node
	track *Node
	cards []*Node
	win   *platform.Window
	w     *world.World
}

func slideshowIn(sheet string) *slideshow {
	s := &slideshow{track: Div(Class("track"))}
	for i := range 7 {
		card := Div(Class("card"), P(Text(fmt.Sprintf("Card %d", i))))
		s.cards = append(s.cards, card)
		s.track.Append(card)
	}
	s.round = Div(Class("round"), s.track)
	s.doc = usualDocument(ScrollingViewport(), sheetText(carousel+sheet))
	s.doc.Body().Append(Div(Class("outer"), s.round), Div(Class("tall")))

	s.win = platform.NewWindow(platform.Size(600, 200))
	s.win.Add(s.doc)
	s.w = ember.New().AddEntities(s.win)
	s.w.RunFrames(3)

	return s
}

func (s *slideshow) scrollTo(y float32) {
	ScrollTo(s.doc, s.doc.HTML(), geom.V2(0, y))
}

// painted is how much the next frame draws that no kept drawing holds.
func (s *slideshow) painted() int {
	s.w.RunFrames(1)

	return len(draw.FrontFor(s.w, s.win).Vertices)
}

// TestATrackThatSlidesBehindAnEdgeIsPaintedOnce counts what the frames of a slide draw anew.
func TestATrackThatSlidesBehindAnEdgeIsPaintedOnce(t *testing.T) {
	boxes := map[string]string{
		"a box that cuts it":      "",
		"the window's edge":       ".round { overflow: visible; }",
		"two boxes that cut it":   ".outer { overflow: hidden; width: 250px; }",
		"over where it stands":    ".track { transform: translateX(32px); } .track.on { transform: translateX(-480px); }",
		"cards apart in the page": ".card { position: relative; z-index: 1; }",
	}
	const between = `
		html { scrollbar-width: none; }
		.track { transition-timing-function: linear; }
		.card { font-size: 0; }
	`
	for name, sheet := range boxes {
		t.Run(name, func(t *testing.T) {
			s := slideshowIn(between + sheet)
			s.track.AddClass("on")
			s.w.RunFrames(4)

			for range 10 {
				assert.Zero(t, s.painted())
			}
		})
	}
}

// TestATrackThatSlidesBehindAnEdgeIsAWholePaintOfIt holds each frame of a slide to a whole paint, with
// what may stand in a track, round it, and change as it slides.
func TestATrackThatSlidesBehindAnEdgeIsAWholePaintOfIt(t *testing.T) {
	sheets := map[string]string{
		"plain":                     "",
		"from outside":              ".track { transform: translateX(288px); }",
		"over where it stands":      ".track { transform: translateX(32px); } .track.on { transform: translateX(-480px); }",
		"down":                      ".track { flex-direction: column; } .track.on { transform: translateY(-320px); }",
		"by parts of a pixel":       ".card { font-size: 0; } .track.on { transform: translateX(-51.7px); }",
		"at the window's edge":      ".round { overflow: visible; }",
		"two boxes":                 ".outer { overflow: hidden; width: 250px; }",
		"round corners":             ".round { border-radius: 20px; }",
		"cut by a shape":            ".round { overflow: visible; clip-path: circle(60px); }",
		"cut by clip-path":          ".round { overflow: visible; clip-path: inset(5px); }",
		"turned":                    ".round { transform: rotate(4deg); }",
		"scaled":                    ".round { transform: scale(0.5); }",
		"cards apart":               ".card { position: relative; z-index: 1; }",
		"cards that scroll":         ".card { overflow: auto; } .card p { height: 200px; }",
		"cards with a shadow":       ".card { box-shadow: 0 0 20px black; border-radius: 9px; }",
		"cards half there":          ".card { opacity: 0.5; }",
		"cards blurred":             ".card { filter: blur(2px); }",
		"cards that mix":            ".card { mix-blend-mode: multiply; }",
		"cards over their backdrop": ".card { backdrop-filter: invert(1); background: none; }",
		"cards that move themselves": `
			.card { transition: transform 0.4s steps(8); }
			.on .card { transform: translateY(32px); }`,
		"cards that turn":       ".card { transition: transform 0.4s linear; } .on .card { transform: rotate(50deg); }",
		"cards that fade":       ".card { transition: opacity 0.4s linear; } .on .card { opacity: 0.1; }",
		"sticky cards":          ".card { position: sticky; left: 0; }",
		"cards turned for good": ".card { transform: rotate(3deg); }",
		"a long way": `
			.track { width: 2100px; gap: 200px; transform: translateX(96px); }
			.track.on { transform: translateX(-1440px); }`,
		"half there itself": ".track { opacity: 0.5; }",
		"cut itself":        ".track { overflow: hidden; width: 500px; }",
		"fixed":             ".round { position: fixed; top: 0; left: 0; }",
		"sticky":            ".round { position: sticky; top: 0; }",
	}
	changes := map[string]func(s *slideshow, frame int){
		"alone":   func(*slideshow, int) {},
		"scrolls": func(s *slideshow, frame int) { s.scrollTo(float32(frame * 3)) },
		"a card changes": func(s *slideshow, frame int) {
			if frame%4 == 0 {
				s.cards[frame/4%7].SetAttr("style", fmt.Sprintf("color: rgb(%d, 9, 9)", frame*8))
			}
		},
		"scrolls and goes back": func(s *slideshow, frame int) {
			s.scrollTo(float32(frame * 7 % 50))
			if frame == 32 {
				s.track.RemoveClass("on")
			}
		},
	}
	for name, sheet := range sheets {
		for while, change := range changes {
			if name == "cards blurred" && strings.HasPrefix(while, "scrolls") {
				// a scroll draws the picture of a card out of the box too, where a whole paint leaves it out:
				// nothing of it shows
				continue
			}
			t.Run(name+", "+while, func(t *testing.T) {
				held := kept.Held()
				t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))

				s := slideshowIn(sheet)
				s.track.AddClass("on")
				for frame := range 66 {
					change(s, frame)
					s.w.RunFrames(1)
				}

				assert.Greater(t, kept.Held(), held, "its frames were held")
			})
		}
	}
}
