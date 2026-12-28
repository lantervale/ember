package ui

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

func TestALinkInABlockThatHidesTakesNoFocus(t *testing.T) {
	size := geom.V2(400, 300)
	for name, held := range map[string]func() []Arg{
		"text":              func() []Arg { return []Arg{Text("go")} },
		"a block":           func() []Arg { return []Arg{Text("go "), Div(Text("there"))} },
		"a button":          func() []Arg { return []Arg{element(dom.Button, Text("go"))} },
		"a button of links": func() []Arg { return []Arg{element(dom.Button, Span(Div(Text("go"))))} },
	} {
		d := usualDocument(sheetText(`.none { display: none }`))
		link := element(dom.A, append(held(), Attr("href", "#"))...)
		menu := Div(Div(link))
		d.Body().Append(menu)
		d.Layout(size)
		d.retarget()
		shown, place := len(d.targets[d.flip]), link.Box()
		require.NotZero(t, shown, name)

		menu.AddClass("none")
		d.Layout(size)
		d.retarget()
		assert.Empty(t, d.targets[d.flip], name)

		menu.RemoveClass("none")
		d.Layout(size)
		d.retarget()
		assert.Len(t, d.targets[d.flip], shown, name)
		assert.Equal(t, place, link.Box(), name)
	}
}

// TestWhatIsHiddenHasNoWidth hides and shows elements of random pages, of which the last
// three seeds each found an old box left behind.
func TestWhatIsHiddenHasNoWidth(t *testing.T) {
	const sheet = `
		.gone { display: none; }
		.inline { display: inline-block; }
		.contents { display: contents; }
		.flex { display: flex; }
		.float { float: left; }
		.out { position: absolute; }
		.pair { columns: 2; }
	`
	size := geom.V2(400, 300)
	classes := []string{"gone", "gone", "gone", "inline", "contents", "flex", "float", "out", "pair"}
	hidden := 0
	for _, seed := range []uint64{0, 1, 2, 17, 89, 159} {
		r := rand.New(rand.NewPCG(seed, 1694))
		d := usualDocument(sheetText(sheet))
		var all []*Node
		var grown func(depth int) *Node
		grown = func(depth int) *Node {
			args := []Arg{Text(fmt.Sprint("some words ", len(all), " "))}
			if depth > 0 {
				for range 2 + r.IntN(2) {
					args = append(args, grown(depth-1))
				}
			}
			tags := []dom.Tag{dom.Div, dom.Div, dom.A, dom.Span, dom.Button}
			n := element(tags[r.IntN(len(tags))], args...)
			all = append(all, n)

			return n
		}
		d.Body().Append(grown(3))

		for step := range 60 {
			for range 1 + r.IntN(2) {
				turn(all[r.IntN(len(all))], classes[r.IntN(len(classes))])
			}
			d.Layout(size)
			for i, n := range all {
				place := n.Box()
				require.Equal(t, place.W > 0, hasWidth(n), "seed %d, step %d, element %d", seed, step, i)
				if place == (geom.Rect{}) {
					hidden++
				}
			}
		}
	}
	assert.Greater(t, hidden, 500)
}
