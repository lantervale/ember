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

// headed is a page of 80 rows under a header with a button that filters what is behind it, as
// github's, each fifth row a card of its own context, in a 300 by 200 window.
func headed(t *testing.T, sheet string) (*Document, *Node, []*Node, *platform.Window, *world.World) {
	t.Helper()
	d := usualDocument(ScrollingViewport(), sheetText(`
		body { margin: 0; background: #fdd; }
		.header { height: 60px; }
		.button { width: 32px; height: 32px; backdrop-filter: blur(4px); }
		p { margin: 0; height: 30px; }
		.card { position: relative; z-index: 0; background: #efe; }
		.card:hover { background: #cfc; }
	`+sheet))
	button := Div(Class("button"))
	d.Body().Append(Div(Class("header"), button))
	var cards []*Node
	for i := range 80 {
		row := P(Text(fmt.Sprintf("row %d", i)))
		if i%5 == 0 {
			row.AddClass("card")
			cards = append(cards, row)
		}
		d.Body().Append(row)
	}
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(290, 190))
	w.RunFrames(3)

	return d, button, cards, win, w
}

// TestAPageIsNoPictureOnceItsReadersAreScrolledAway counts the paints of a page by how near
// its filtering button is: a hover paints the page only while the button shows, and a scroll
// only while it is within a screen.
func TestAPageIsNoPictureOnceItsReadersAreScrolledAway(t *testing.T) {
	d, _, cards, win, w := headed(t, "")
	hovered := func(y float32) int {
		ScrollTo(d, d.HTML(), geom.V2(0, y))
		win.Input().SetMouse(geom.V2(290, 190))
		w.RunFrames(4)
		for _, card := range cards {
			if b := card.Box(); b.Y >= 0 && b.Y < 165 {
				before := repaintsIn(w)
				win.Input().SetMouse(geom.V2(b.X+9, b.Y+9))
				w.RunFrames(3)
				assert.Same(t, card, d.ElementAt(geom.V2(b.X+9, b.Y+9)), "the pointer is on it")

				return repaintsIn(w) - before
			}
		}

		return -1
	}
	scrolled := func(y float32) int {
		win.Input().SetMouse(geom.V2(290, 190))
		ScrollTo(d, d.HTML(), geom.V2(0, y))
		w.RunFrames(3)
		before := repaintsIn(w)
		for i := range 5 {
			ScrollTo(d, d.HTML(), geom.V2(0, y+float32(i+1)*7))
			w.RunFrames(1)
		}

		return repaintsIn(w) - before
	}

	assert.Positive(t, hovered(0), "the button shows")
	assert.Zero(t, hovered(100), "it is out of the window")
	assert.Zero(t, hovered(900), "it is far")
	assert.Positive(t, scrolled(5), "the button shows")
	assert.Positive(t, scrolled(100), "a scroll could bring it in")
	assert.LessOrEqual(t, scrolled(900), 1, "it is far: the page is moved")
}

// TestADrawerBesideTheWindowMakesNoPictureOfThePage has the reader fixed out of the window.
func TestADrawerBesideTheWindowMakesNoPictureOfThePage(t *testing.T) {
	_, _, _, win, w := headed(t, ".button { position: fixed; top: 20px; left: -90px; }")

	assert.Empty(t, draw.PassesFor(w, win))
}

// TestAReaderHasThePageToReadWhereverItComesFrom scrolls the button out and in, and has it
// come in by a class, from every place it may be kept in: while it is in the window the page
// is a picture for it to read, and each frame is held to a whole paint.
func TestAReaderHasThePageToReadWhereverItComesFrom(t *testing.T) {
	places := map[string]string{
		"in the page":  "",
		"in a context": ".header { position: relative; z-index: 1; }",
		"sticky":       ".header { position: sticky; top: 0; z-index: 2; }",
		"fixed":        ".header { position: fixed; top: 0; width: 100%; }",
		"far down":     ".header { position: absolute; top: 700px; }",
		"moved by itself": `
			.header { position: absolute; top: 700px; }
			.button { transition: transform 0.2s linear; }
			.in .button { transform: translateY(-400px); }`,
		"moved in a tall context": `
			.header { position: relative; z-index: 0; height: 1000px; }
			.button { position: absolute; top: 900px; }
			.button.in { top: 340px; }`,
		"moved down a tall context": `
			.header { position: relative; z-index: 0; height: 1000px; }
			.button { margin-top: 900px; }
			.button.in { margin-top: 340px; }`,
		"a drawer beside the window": `
			.button { position: fixed; top: 20px; left: -90px; }
			.in .button { left: 20px; }`,
		"placed by a class": ".header { position: absolute; top: 700px; } .in .header { top: 330px; }",
		"kept in a holder":  ".holder { position: relative; z-index: 0; } .in .button { margin-top: 330px; }",
		"that blends":       ".button { backdrop-filter: none; mix-blend-mode: multiply; background: red; }",
	}
	for name, sheet := range places {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
			d, button, _, win, w := headed(t, sheet)
			seen, changed := 0, d.Body()
			if strings.Contains(sheet, ".button.in") {
				changed = button
			}
			if name == "kept in a holder" {
				button.Parent().Parent().AddClass("holder")
			}

			shows := func() bool {
				for y := float32(4); y < 200; y += 12 {
					if d.ElementAt(geom.V2(26, y)) == button {
						return true
					}
				}

				return false
			}
			reads := func(when string) {
				if shows() {
					seen++
					assert.NotEmpty(t, draw.PassesFor(w, win), "the button shows and has nothing to read, %s", when)
				}
			}

			for i, y := range []float32{0, 40, 90, 320, 520, 300, 260, 70, 0} {
				ScrollTo(d, d.HTML(), geom.V2(0, y))
				w.RunFrames(2)
				win.Input().SetMouse(geom.V2(9, 60+float32(i)*11))
				w.RunFrames(2)
				reads(fmt.Sprintf("scrolled to %v", y))
				changed.AddClass("in")
				for range 15 {
					w.RunFrames(1)
					reads(fmt.Sprintf("coming in at %v", y))
				}
				changed.RemoveClass("in")
				w.RunFrames(15)
				reads(fmt.Sprintf("gone again at %v", y))
			}
			assert.Greater(t, seen, 5, "it did show")
		})
	}
}
