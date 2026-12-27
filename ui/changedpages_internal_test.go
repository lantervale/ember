package ui

import (
	"fmt"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// changedPageSeeds are the pages of the first 60 that differed from a fresh one in
// v0.2.10, and 131, the last of the first 400 to (#1702).
//
//nolint:gochecknoglobals // a table of the test
var changedPageSeeds = []uint64{
	0, 1, 3, 4, 5, 9, 14, 16, 18, 21, 28, 36, 37, 38, 40, 43, 44, 45, 48, 49, 54, 58, 59, 131,
}

const changedPageSheet = `
	.gone { display: none; }
	.inline { display: inline-block; }
	.contents { display: contents; }
	.flex { display: flex; }
	.float { float: left; }
	.out { position: absolute; }
	.pair { columns: 2; }
`

// changedPage is a random page of elements in elements, whose classes change step by step.
type changedPage struct {
	random *rand.Rand
	// elements are its elements, each after those it holds.
	elements []*Node
}

func newChangedPage(seed uint64) *changedPage {
	return &changedPage{random: rand.New(rand.NewPCG(seed, 1694))}
}

// grown is an element holding text and, down to depth, two or three others.
func (p *changedPage) grown(depth int) *Node {
	text := fmt.Sprint("some words ", len(p.elements), " ")
	held := []Arg{Text(text)}
	if depth > 0 {
		for range 2 + p.random.IntN(2) {
			held = append(held, p.grown(depth-1))
		}
	}

	tags := []dom.Tag{dom.Div, dom.Div, dom.A, dom.Span, dom.Button}
	n := element(tags[p.random.IntN(len(tags))], held...)
	p.elements = append(p.elements, n)

	return n
}

// change gives a class to one or two elements, or takes it back, and says which.
func (p *changedPage) change() string {
	// an element hides as often as it does all the rest
	classes := []string{"gone", "gone", "gone", "inline", "contents", "flex", "float", "out", "pair"}
	said := ""
	for range 1 + p.random.IntN(2) {
		i := p.random.IntN(len(p.elements))
		class := classes[p.random.IntN(len(classes))]
		turnClass(p.elements[i], class)
		said += fmt.Sprintf(" %s of element %d", class, i)
	}

	return said
}

func turnClass(n *Node, class string) {
	if n.HasClass(class) {
		n.RemoveClass(class)

		return
	}
	n.AddClass(class)
}

// seedsToChange are changedPageSeeds, or the count from first that EMBER_CHANGED_PAGES
// names as first:count: the nightly gives new pages each time.
func seedsToChange(t *testing.T) []uint64 {
	t.Helper()
	asked := os.Getenv("EMBER_CHANGED_PAGES")
	if asked == "" {
		return changedPageSeeds
	}

	var first, count uint64
	_, err := fmt.Sscanf(asked, "%d:%d", &first, &count)
	require.NoError(t, err, "EMBER_CHANGED_PAGES=%s is no first:count", asked)
	require.NotZero(t, count, "EMBER_CHANGED_PAGES=%s asks for no page", asked)

	seeds := make([]uint64, count)
	for i := range seeds {
		seeds[i] = first + uint64(i)
	}

	return seeds
}

// TestAChangedPageIsLaidOutAsAFreshOne changes pages and lays each out again, against the
// same page made at once.
func TestAChangedPageIsLaidOutAsAFreshOne(t *testing.T) {
	size := geom.V2(400, 300)
	for _, seed := range seedsToChange(t) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			page := newChangedPage(seed)
			root := page.grown(3)
			kept := usualDocument(sheetText(changedPageSheet))
			kept.Body().Append(root)

			for step := range 60 {
				changed := page.change()
				kept.Layout(size)

				again := madeAgain(root)
				fresh := usualDocument(sheetText(changedPageSheet))
				fresh.Body().Append(again)
				fresh.Layout(size)

				at := fmt.Sprintf("EMBER_CHANGED_PAGES=%d:1 shows it, step %d, after%s", seed, step, changed)
				samePlaces(t, again, root, at)
			}
		})
	}
}

// madeAgain is n and all it holds, made at once with the classes they have.
func madeAgain(n *Node) *Node {
	if n.IsText() {
		return dom.NewText(n.Text())
	}

	again := element(n.Tag())
	for _, class := range n.Classes() {
		again.AddClass(class)
	}
	for _, c := range n.Children() {
		again.Append(madeAgain(c))
	}

	return again
}

// samePlaces asks that got and all it holds stand where want and what it holds do.
func samePlaces(t *testing.T, want, got *Node, at string) {
	t.Helper()
	if got.IsText() {
		return
	}

	wanted, is := want.Box(), got.Box()
	const rounding = 0.01
	require.InDeltaSlice(
		t,
		[]float32{wanted.X, wanted.Y, wanted.W, wanted.H},
		[]float32{is.X, is.Y, is.W, is.H},
		rounding,
		"%s: %s %v",
		at,
		got.TagName(),
		got.Classes(),
	)
	for i, c := range got.Children() {
		samePlaces(t, want.Children()[i], c, at)
	}
}
