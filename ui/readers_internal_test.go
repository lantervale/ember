package ui

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/kept"
	"github.com/lantervale/ember/world"
)

// readerPage is a page in a window of 300 by 200, straight in it or in a frame, as light shows one, and what
// was drawn otherwise than a whole paint draws it.
type readerPage struct {
	doc   *Document
	win   *platform.Window
	w     *world.World
	wrong []string
}

func newReaderPage(t *testing.T, framed bool, sheet string, nodes ...*Node) *readerPage {
	t.Helper()
	p := &readerPage{doc: usualDocument(ScrollingViewport(), sheetText(`
		body {
			margin: 0;
		}

		.end {
			height: 2000px;
		}
	`+sheet))}
	t.Cleanup(kept.Set(kept.Check, func(what string) { p.wrong = append(p.wrong, what) }))
	p.doc.Body().Append(nodes...)
	p.doc.Body().Append(Div(Class("end")))

	shown := p.doc
	if framed {
		shown = usualDocument(sheetText(`
			body {
				margin: 0;
			}

			iframe {
				display: block;
				border: 0;
				width: 300px;
				height: 200px;
			}
		`))
		shown.Body().Append(Iframe(p.doc))
	}
	p.win = platform.NewWindow(platform.Size(300, 200))
	p.win.Add(shown)
	p.w = ember.New().AddEntities(p.win)
	// on the page, under what the tests hover: its root changes no more then
	p.win.Input().SetMouse(geom.V2(200, 190))
	p.w.RunFrames(4)

	return p
}

// pictures is how many pictures the last frame drew the page through.
func (p *readerPage) pictures() int { return len(draw.PassesFor(p.w, p.win)) }

func (p *readerPage) scrollTo(y float32) {
	p.doc.SetScroll(p.doc.HTML(), geom.V2(0, y))
	p.w.RunFrames(3)
}

func eachWay(t *testing.T, do func(t *testing.T, framed bool)) {
	t.Helper()
	for _, framed := range []bool{false, true} {
		t.Run(fmt.Sprintf("in a frame: %v", framed), func(t *testing.T) { do(t, framed) })
	}
}

// TestAPageScrolledPastItsReaderIsDrawnStraight has a header like github.com's, whose buttons filter what is
// behind them: past it a hover draws what it changes alone.
func TestAPageScrolledPastItsReaderIsDrawnStraight(t *testing.T) {
	eachWay(t, func(t *testing.T, framed bool) {
		link := A(Class("link"), Text("a link"))
		p := newReaderPage(t, framed, `
			.header {
				height: 60px;
				background: linear-gradient(red, blue);
			}

			.button {
				width: 40px;
				height: 20px;
				backdrop-filter: blur(4px);
			}

			.part {
				position: relative;
				z-index: 0;
				margin-top: 500px;
			}

			.link:hover {
				color: red;
			}
		`, Div(Class("header"), Div(Class("button"))), Div(Class("part"), link))
		assert.Positive(t, p.pictures(), "the button is in view")

		p.scrollTo(480)
		assert.Zero(t, p.pictures(), "it is not")
		painted := repaintsIn(p.w)
		hoverOver(p.win, link)
		p.w.RunFrames(3)
		assert.Equal(t, painted, repaintsIn(p.w), "a hover draws its own part")

		p.scrollTo(0)
		assert.Positive(t, p.pictures(), "and in view again")
		assert.Empty(t, p.wrong)
	})
}

// TestAReaderComesIntoViewWithThePartThatHoldsIt has a part of the page that is drawn alone where it changes,
// with a reader below the window: one that a hover brings up, by a layout and by none, and one that another
// becomes by it.
func TestAReaderComesIntoViewWithThePartThatHoldsIt(t *testing.T) {
	for name, hovered := range map[string]string{
		"brought up": ".first:hover + .gap { height: 0; }",
		"moved up":   ".first:hover ~ .holder { transform: translateY(-880px); }",
		"become":     ".first:hover { backdrop-filter: invert(1); }",
	} {
		t.Run(name, func(t *testing.T) {
			eachWay(t, func(t *testing.T, framed bool) {
				first := Div(Class("first"))
				p := newReaderPage(t, framed, `
					body {
						background: linear-gradient(red, blue);
					}

					.part {
						position: relative;
						z-index: 0;
						height: 100px;
					}

					.first,
					.reader {
						height: 30px;
						width: 100px;
					}

					.gap {
						height: 900px;
					}

					.reader {
						backdrop-filter: invert(1);
					}
				`+hovered, Div(Class("part"), first, Div(Class("gap")), Div(Class("holder"), Div(Class("reader")))))
				require.Zero(t, p.pictures(), "the reader is out of view")

				hoverOver(p.win, first)
				p.w.RunFrames(3)

				assert.Positive(t, p.pictures(), "it reads the page")
				assert.Empty(t, p.wrong)
			})
		})
	}
}

// TestAPartThatHoldsAReaderIsNotDrawnAlone asks for one part of a page to be drawn again, with a reader out of
// view in it and with none. What moves in the part could bring the reader up. No page is known that comes to
// it: a layout has the page's root among what it wrote, and so all of it painted.
func TestAPartThatHoldsAReaderIsNotDrawnAlone(t *testing.T) {
	for class, alone := range map[string]bool{"plain": true, "reader": false} {
		first := Div(Class("first"))
		p := newReaderPage(t, false, `
			.part {
				position: relative;
				z-index: 0;
			}

			.first {
				height: 900px;
			}

			.reader {
				height: 30px;
				backdrop-filter: invert(1);
			}
		`, Div(Class("part"), first, Div(Class(class))))
		require.Zero(t, p.pictures())

		assert.Equal(t, alone, p.doc.replay.live.Rebuild([]*box.Box{p.doc.tree.Of[first]}), class)
	}
}

// TestAReaderThatStandsElsewhereThanInTheFlowIsSeen scrolls a page past where the flow has its reader, which
// shows all the same, or past one that a scroll takes along.
func TestAReaderThatStandsElsewhereThanInTheFlowIsSeen(t *testing.T) {
	for how, seen := range map[string]bool{
		"":                                 false,
		"position: relative; left: 5px":    false,
		"position: absolute; top: 20px":    false,
		"position: absolute; top: 520px":   true,
		"position: fixed; top: 20px":       true,
		"position: sticky; top: 0":         true,
		"transform: translateY(520px)":     true,
		"box-shadow: 0 480px 0 gold":       true,
		"margin-top: 560px":                true,
		"margin-top: 560px; opacity: 0.99": true,
	} {
		t.Run(how, func(t *testing.T) {
			eachWay(t, func(t *testing.T, framed bool) {
				reader := Div(Class("reader"), Attr("style", how))
				p := newReaderPage(t, framed, `
					.reader {
						width: 100px;
						height: 30px;
						mix-blend-mode: difference;
						background: white;
					}
				`, reader)

				p.scrollTo(500)

				assert.Equal(t, seen, p.pictures() > 0)
				assert.Empty(t, p.wrong)
			})
		})
	}
}

// TestAReaderIsSeenByWhatItHoldsElsewhere scrolls a page past a box that blends as one with what it holds, or
// that holds what blends, to where a child of it stands: placed there, or moved there by no layout.
func TestAReaderIsSeenByWhatItHoldsElsewhere(t *testing.T) {
	blends := "mix-blend-mode: difference"
	for name, c := range map[string]struct {
		holder, child string
		seen          bool
	}{
		"placed in view":                  {blends, "position: absolute; top: 520px", true},
		"placed out of view":              {blends, "position: absolute; top: 20px", false},
		"fixed":                           {blends, "position: fixed; top: 20px", true},
		"moved":                           {blends, "translate: 0 520px", true},
		"moved, and the child blends":     {"display: flow-root", blends + "; translate: 0 520px", true},
		"placed, and the child blends":    {"display: flow-root", blends + "; position: absolute; top: 520px", true},
		"out of view, and the child does": {"display: flow-root", blends + "; position: absolute; top: 20px", false},
	} {
		for _, deep := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, deeper: %v", name, deep), func(t *testing.T) {
				eachWay(t, func(t *testing.T, framed bool) {
					held := Div(Class("child"), Attr("style", c.child))
					if deep {
						held = Div(held)
					}
					p := newReaderPage(t, framed, `
						.holder {
							position: relative;
							height: 30px;
						}

						.child {
							width: 100px;
							height: 30px;
							background: white;
						}
					`, Div(Class("holder"), Attr("style", c.holder), held))

					p.scrollTo(500)

					assert.Equal(t, c.seen, p.pictures() > 0)
					assert.Empty(t, p.wrong)
				})
			})
		}
	}
}
