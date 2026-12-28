package ui_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/kept"
)

const drawnPageSheet = `
	.scroll { overflow: auto; height: 60px; width: 200px; }
	.rel { position: relative; }
	.row { height: 20px; background: #888; }
	.slow { transition: opacity 80ms, transform 80ms; }
	.faint { opacity: 0.5; }
	.turned { transform: rotate(3deg); }
	.up { position: relative; z-index: 2; }
	.higher { position: relative; z-index: 5; }
	.under { position: relative; z-index: -1; }
	.abs { position: absolute; top: 5px; left: 30px; width: 50px; height: 30px; background: #f00; }
	.fixed { position: fixed; top: 40px; left: 10px; width: 50px; height: 30px; background: #00f; }
	.iso { isolation: isolate; }
	.gone { display: none; }
	.hid { content-visibility: hidden; }
	.clamp { overflow: hidden; -webkit-line-clamp: 2; display: -webkit-box; -webkit-box-orient: vertical; }
	.blinks { animation: blink 100ms infinite alternate; }
	.floats { float: left; width: 40px; }

	@keyframes blink {
		from { opacity: 1; }
		to { opacity: 0.2; }
	}
`

// drawnPage is a random page of rows in rows, whose classes and scrolls change.
type drawnPage struct {
	random   *rand.Rand
	elements []*ui.Node
}

// grown is a row of text holding, down to depth, two to four others.
func (p *drawnPage) grown(depth int) *ui.Node {
	held := []ui.Arg{ui.Class("row"), ui.Text(fmt.Sprint("some words ", len(p.elements)))}
	if depth > 0 {
		for range 2 + p.random.IntN(3) {
			held = append(held, p.grown(depth-1))
		}
	}

	var n *ui.Node
	if p.random.IntN(5) == 0 {
		n = html.Span(held...)
	} else {
		n = html.Div(held...)
	}
	p.elements = append(p.elements, n)

	return n
}

// change gives classes to up to three elements, or takes them back, and may scroll one.
func (p *drawnPage) change(doc *ui.Document) {
	classes := []string{
		"rel", "row", "slow", "faint", "turned", "up", "higher", "under", "abs", "fixed", "iso", "gone", "hid", "clamp",
		"blinks", "floats", "scroll",
	}
	for range 1 + p.random.IntN(3) {
		n := p.elements[p.random.IntN(len(p.elements))]
		class := classes[p.random.IntN(len(classes))]
		if n.HasClass(class) {
			n.RemoveClass(class)
		} else {
			n.AddClass(class)
		}
	}

	if p.random.IntN(3) == 0 {
		n := p.elements[p.random.IntN(len(p.elements))]
		doc.SetScroll(n, geom.V2(0, float32(p.random.IntN(60))))
	}
}

// TestAKeptDrawingIsThatOfAWholePaint holds each frame drawn again from what was kept to
// the same frame painted whole. Pages 27, 30 and 33 differed on a Mac (#1704).
func TestAKeptDrawingIsThatOfAWholePaint(t *testing.T) {
	for seed := range uint64(40) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			step := 0
			t.Cleanup(kept.Set(kept.Check, func(what string) {
				t.Fatalf("step %d: %.200s", step, what)
			}))
			page := &drawnPage{random: rand.New(rand.NewPCG(seed, 7))}
			l := liveDoc(t, page.grown(3))
			css.AddSheet(l.doc, drawnPageSheet)
			l.frames(1)

			for step = range 60 {
				page.change(l.doc)
				l.frames(1 + page.random.IntN(4))
			}
		})
	}
}
