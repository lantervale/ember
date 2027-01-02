package ui

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
)

// blendingTree is a tree of boxes that seed gives, some of which blend, and where its page is scrolled to.
func blendingTree(seed int) (*Node, float32) {
	r := rand.New(rand.NewPCG(uint64(seed), 2236))
	place := func() string {
		absolute := fmt.Sprintf("position: absolute; top: %dpx", r.IntN(1200))
		low := fmt.Sprintf("margin-top: %dpx", r.IntN(500))
		of := []string{
			"", "", "position: relative", "position: relative; top: 90px", absolute, "float: left", low,
			"display: flow-root", "overflow: clip", "display: flex", "z-index: 1; position: relative",
		}

		return of[r.IntN(len(of))]
	}

	var tree func(depth int, in bool) *Node
	tree = func(depth int, in bool) *Node {
		style := place() + "; width: 40px; min-height: 20px; background: white"
		blends := !in && r.IntN(4) == 0
		if blends {
			style += "; mix-blend-mode: difference"
		}
		n := Div(Attr("style", style))
		if depth == 0 {
			return n
		}
		for range r.IntN(4) {
			n.Append(tree(depth-1, in || blends))
		}

		return n
	}
	root := tree(4, false)

	return root, float32(r.IntN(900))
}

// TestAPageOfBoxesThatBlendIsKeptAsAWholePaintShowsIt has boxes out of sight that blend: the drawing a
// screen ahead has a group of theirs through a picture, where a whole paint has it straight.
func TestAPageOfBoxesThatBlendIsKeptAsAWholePaintShowsIt(t *testing.T) {
	for seed := range 1500 {
		t.Run(fmt.Sprint("seed ", seed), func(t *testing.T) {
			root, y := blendingTree(seed)
			p := newReaderPage(t, seed%2 == 0, ``, root)

			p.scrollTo(y)

			assert.Empty(t, p.wrong)
		})
	}
}
