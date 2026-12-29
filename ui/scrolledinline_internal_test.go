package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// listWithTip is a list that scrolls, with a text in it and a tip beside the text, placed by
// the inline element round it when placing is set, else by what is round the list.
func listWithTip(placing bool) (*Document, *Node, *Node) {
	const sheet = `
		.list { width: 200px; height: 100px; overflow: scroll; }
		.above { height: 60px; }
		.tall { height: 400px; }
		.placing { position: relative; }
		.tip { position: absolute; left: 0; width: 20px; height: 10px; }
	`
	tip := Div(Class("tip"))
	round := Span(Text("some text"), tip)
	if placing {
		round.AddClass("placing")
	}
	list := Div(Class("list"), Div(Class("above")), element(dom.P, round, Text(" more")), Div(Class("tall")))
	d := usualDocument(sheetText(sheet))
	d.Body().Append(list)

	return d, list, tip
}

func TestATipPlacedByAnInlineFollowsItsListAsItScrolls(t *testing.T) {
	size := geom.V2(300, 300)
	kept, list, tip := listWithTip(true)
	kept.Layout(size)
	was := kept.BorderBox(tip)

	for _, scrolled := range []float32{30, 120, 20} {
		kept.ScrollBy(list, geom.V2(0, scrolled-kept.Scroll(list).Y))
		kept.Layout(size)

		fresh, freshList, freshTip := listWithTip(true)
		dom.Data(freshList).SetScroll(geom.V2(0, scrolled))
		fresh.Layout(size)
		assert.Equal(t, dom.BorderBoxOf(freshTip), dom.BorderBoxOf(tip), "scrolled by %v, as a fresh layout", scrolled)
		assert.Equal(t, was.Y-scrolled, dom.BorderBoxOf(tip).Y, "scrolled by %v", scrolled)

		under := kept.ElementAt(dom.BorderBoxOf(tip).Center())
		assert.Equal(t, scrolled < 100, under == tip, "scrolled by %v, the list cuts it once out", scrolled)
	}
}

func TestATipPlacedOutsideTheListStaysAsItScrolls(t *testing.T) {
	size := geom.V2(300, 300)
	kept, list, tip := listWithTip(false)
	kept.Layout(size)
	was := kept.BorderBox(tip)
	require.NotZero(t, was)

	kept.ScrollBy(list, geom.V2(0, 90))
	kept.Layout(size)

	fresh, freshList, freshTip := listWithTip(false)
	dom.Data(freshList).SetScroll(geom.V2(0, 90))
	fresh.Layout(size)
	assert.Equal(t, was, dom.BorderBoxOf(tip))
	assert.Equal(t, dom.BorderBoxOf(freshTip), dom.BorderBoxOf(tip), "as a fresh layout")
	assert.Same(t, tip, kept.ElementAt(was.Center()), "nor does the list cut it")
}
