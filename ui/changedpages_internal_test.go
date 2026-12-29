package ui

import (
	"fmt"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// changedPageSeeds are the pages of the first 60 that differed from a fresh one in
// v0.2.10, and those of the first 400 that did after (#1702).
//
//nolint:gochecknoglobals // a table of the test
var changedPageSeeds = []uint64{
	0, 1, 3, 4, 5, 9, 14, 16, 18, 21, 28, 36, 37, 38, 40, 43, 44, 45, 48, 49, 54, 58, 59,
	93, 131, 365,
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
				samePlaces(t, fresh, again, kept, root, at)
			}
		})
	}
}

// madeAgain is n and all it holds, made at once with the classes they have.
func madeAgain(n *Node) *Node {
	if n.IsText() {
		return dom.NewText(n.Text())
	}

	again := element(dom.TagOf(n))
	for _, class := range dom.ClassNames(n) {
		again.AddClass(class)
	}
	for _, c := range n.Children() {
		again.Append(madeAgain(c))
	}

	return again
}

// samePlaces asks that got, in the page kept, and all it holds stand where want and what it
// holds do in the page fresh, the lines of their texts too.
func samePlaces(t *testing.T, fresh *Document, want *Node, kept *Document, got *Node, at string) {
	t.Helper()
	if got.IsText() {
		sameLines(t, linesOf(fresh, want), linesOf(kept, got), at)

		return
	}

	where := fmt.Sprintf("%s: %s %v", at, got.TagName(), dom.ClassNames(got))
	sameRect(t, dom.BorderBoxOf(want), dom.BorderBoxOf(got), where)
	for i, c := range got.Children() {
		samePlaces(t, fresh, want.Children()[i], kept, c, at)
	}
}

// shownLine is a line of a text on the page.
type shownLine struct {
	text  string
	place geom.Rect
}

// linesOf are the lines of the text n as d shows them, none for a hidden one.
func linesOf(d *Document, n *Node) []shownLine {
	b := d.tree.Of[n]
	if b == nil || underNone(n) {
		return nil
	}

	in := b.Rect()
	var lines []shownLine
	for _, l := range b.Lines {
		place := l.Rect
		place.X += in.X
		place.Y += in.Y
		lines = append(lines, shownLine{
			text:  l.Text,
			place: place,
		})
	}

	return lines
}

// underNone reports a node in an element of display: none.
func underNone(n *Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		if dom.Data(p).Style.Display == computed.DisplayNone {
			return true
		}
	}

	return false
}

func sameLines(t *testing.T, want, got []shownLine, at string) {
	t.Helper()
	require.Len(t, got, len(want), "%s: the lines of a text, %v for %v", at, got, want)
	for i, line := range got {
		require.Equal(t, want[i].text, line.text, at)
		sameRect(t, want[i].place, line.place, fmt.Sprintf("%s: the line %q", at, line.text))
	}
}

// sameRect asks that got is want, but for rounding.
func sameRect(t *testing.T, want, got geom.Rect, at string) {
	t.Helper()
	const rounding = 0.01
	require.InDeltaSlice(
		t,
		[]float32{want.X, want.Y, want.W, want.H},
		[]float32{got.X, got.Y, got.W, got.H},
		rounding,
		at,
	)
}
