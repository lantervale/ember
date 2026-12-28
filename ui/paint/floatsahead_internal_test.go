package paint

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// A positioned float stands ahead of the lines round it, and is drawn over what the document
// has before it in those lines, under what it has after it.
func TestAFloatAheadOfItsLinesIsDrawnWhereTheDocumentHasIt(t *testing.T) {
	made := func(edit func(s *computed.Computed)) *box.Box {
		b := el(0, 0, 50, 50, edit)
		b.Node = dom.NewElement(dom.Div)
		dom.Data(b.Node).Style, dom.Data(b.Node).Shown = b.Style, b.Style

		return b
	}
	first, card, last := made(above(green, 0)), made(above(red, 0)), made(above(blue, 0))
	card.Style.Float = computed.FloatLeft
	lines := el(0, 0, 400, 50, nil, first, last)
	lines.Kind = box.AnonymousBlock
	list := overlaid(200, relative, card, lines)
	list.FloatsAhead = true
	list.Node = dom.NewElement(dom.Div)
	dom.Data(list.Node).Style, dom.Data(list.Node).Shown = list.Style, list.Style

	list.Node.Append(first.Node, card.Node, last.Node)
	assert.Equal(t, "green, red, blue, bar", drawOrder(paintOne(list)))

	list.Node.Append(card.Node)
	assert.Equal(t, "green, blue, red, bar", drawOrder(paintOne(list)))
	held, _ := new(painter).lastHeld(list)
	assert.Same(t, card, held, "the bars of the list come after the float")
	assert.True(t, treeBefore(last, card))
	assert.False(t, treeBefore(card, last))
}
