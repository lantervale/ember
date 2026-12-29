package paint

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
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
	list.Shuffled = true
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

// The boxes of a line come in three waves, its inline elements, what is out of the flow and
// its inline-blocks, whatever the order of the document.
func TestTheBoxesOfALineAreDrawnInTheOrderOfTheDocument(t *testing.T) {
	made := func(name string, edit func(s *computed.Computed), held ...*box.Box) *box.Box {
		b := el(0, 0, 50, 50, edit, held...)
		b.Node = dom.NewElement(dom.Div)
		b.Node.SetAttr("id", name)
		for _, h := range held {
			b.Node.Append(h.Node)
		}
		dom.Data(b.Node).Style, dom.Data(b.Node).Shown = b.Style, b.Style

		return b
	}
	label := made("label", above(green, 0))
	label.Style.Display, label.Style.Position = computed.Inline, computed.Relative
	badge := made("badge", above(red, 0))
	button := made("button", func(s *computed.Computed) { s.Display = computed.InlineBlock }, badge)
	placed := made("placed", above(blue, 0))
	list := overlaid(200, relative, label, placed, button)
	list.Shuffled = true
	list.Node = dom.NewElement(dom.Div)
	dom.Data(list.Node).Style, dom.Data(list.Node).Shown = list.Style, list.Style
	drawn := map[*box.Box]string{label: "green", button: "red", placed: "blue"}
	last := map[*box.Box]*box.Box{label: label, button: badge, placed: placed}

	for _, order := range [][]*box.Box{
		{label, button, placed}, {label, placed, button}, {button, label, placed},
		{button, placed, label}, {placed, label, button}, {placed, button, label},
	} {
		var want []string
		for _, b := range order {
			list.Node.Append(b.Node)
			want = append(want, drawn[b])
		}

		assert.Equal(t, strings.Join(append(want, "bar"), ", "), drawOrder(paintOne(list)))
		held, _ := new(painter).lastHeld(list)
		assert.Same(t, last[order[2]], held, want)
	}
}

// Items are drawn by their order, then as the document has them; one out of the flow has none.
func TestItemsAreDrawnByTheirOrder(t *testing.T) {
	item := func(c color.Color, order int) *box.Box {
		b := el(0, 0, 50, 50, above(c, 0))
		b.Style.Position, b.Style.Order = computed.Relative, order
		b.Node = dom.NewElement(dom.Div)
		dom.Data(b.Node).Style, dom.Data(b.Node).Shown = b.Style, b.Style

		return b
	}
	last, first, placed := item(red, 2), item(green, -1), item(blue, 9)
	placed.Style.Position = computed.Absolute
	list := overlaid(200, func(s *computed.Computed) {
		s.Position = computed.Relative
		s.Display = computed.FlexDisplay
	}, last, first, placed)
	list.Shuffled = true
	list.Node = dom.NewElement(dom.Div)
	list.Node.Append(last.Node, first.Node, placed.Node)
	dom.Data(list.Node).Style, dom.Data(list.Node).Shown = list.Style, list.Style

	assert.Equal(t, "green, blue, red, bar", drawOrder(paintOne(list)))
	held, _ := new(painter).lastHeld(list)
	assert.Same(t, last, held, "the bars of the list come after the item of the highest order")
}
