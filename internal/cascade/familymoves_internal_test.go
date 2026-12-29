package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

// displayOf is the seven fields of c display sets, as one.
func displayOf(c *computed.Computed) values.Display {
	return values.NewDisplay(values.DisplayParts{
		Type:      c.Display,
		ListItem:  c.ListItem,
		FlowRoot:  c.FlowRoot,
		Table:     c.Table,
		TablePart: c.TablePart,
		Ruby:      c.Ruby,
		WebkitBox: c.WebkitBox,
	})
}

// What names, places or shows an element whole has no value between two.
func TestTheseLonghandsFlipHalfway(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		"align-content", "align-items", "align-self", "anchor-name", "anchor-scope", "box-sizing", "content",
		"counter-increment", "counter-reset", "counter-set", "cursor", "display", "hyphenate-character", "justify-content",
		"justify-items", "justify-self", "list-style-type", "overlay", "position-anchor", "position-area",
		"position-try-fallbacks", "position-try-order", "position-visibility", "quotes", "scroll-snap-align",
		"scroll-snap-type", "scrollbar-gutter", "scrollbar-width", "text-overflow", "text-wrap-mode", "white-space-collapse",
	} {
		assert.Equal(t, discrete, engineProps[name].anim.kind, name)
	}
}

func TestAnOverlayIsTheElementsOwn(t *testing.T) {
	t.Parallel()
	x := &ctx{c: computed.Blank(), node: dom.NewNamedElement("div")}

	assert.Empty(t, x.resolveOverlay("auto"), "it is not in the top layer")
	assert.True(t, x.perNode, "the style is this element's alone")
}

func TestTheWaysTextRunsStandStill(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"direction", "writing-mode", "unicode-bidi"} {
		assert.Equal(t, still, engineProps[name].anim.kind, name)
	}
}

func TestALengthMoves(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"margin-top", "letter-spacing", "width"} {
		assert.True(t, engineProps[name].anim.moves(), name)
	}

	from, to, halfway := computed.Blank(), computed.Blank(), computed.Blank()
	from.Size.Width = computed.Px(30)
	to.Size.Width = computed.Px(50)
	assert.True(t, engineProps["width"].anim.lerp(halfway, from, to, 0.5))
	assert.Equal(t, computed.Px(40), halfway.Size.Width)
}

func TestABorderStylePlacedAfterAHiddenOneClearsItsMark(t *testing.T) {
	t.Parallel()
	bottom := engineProps["border-bottom-style"]
	x := &ctx{c: computed.Blank(), parent: computed.Blank()}

	bottom.place(x, values.BorderStyle{Hidden: true})
	assert.Equal(t, computed.BorderNone, x.c.BorderStyle.Bottom)
	assert.Equal(t, computed.Sides[bool]{Bottom: true}, x.c.BorderHidden)

	bottom.place(x, values.BorderStyle{Style: computed.BorderDouble})
	assert.Equal(t, computed.BorderDouble, x.c.BorderStyle.Bottom)
	assert.False(t, x.c.BorderHidden.Bottom)
}

func TestContentReadsAnAttributeAndIsThenTheElementsOwn(t *testing.T) {
	t.Parallel()
	node := dom.NewNamedElement("div")
	node.SetAttr("data-x", "seen")
	shown := func(part values.ContentPart) (string, bool) {
		x := &ctx{c: computed.Blank(), node: node, env: &measures{}}
		content := x.resolveContent(values.Content{
			Kind:  computed.ContentItems,
			Parts: []values.ContentPart{part},
		})

		return content.Items[0].Text, x.perNode
	}

	text, own := shown(values.ContentPart{Said: computed.ContentItem{Kind: computed.ContentString, Text: "a"}})
	assert.Equal(t, "a", text)
	assert.False(t, own, "a style that asks nothing is shared")

	text, own = shown(values.ContentPart{Kind: values.ContentAttribute, Attribute: "data-x"})
	assert.Equal(t, "seen", text)
	assert.True(t, own)
}

// A display that moves keeps the element's box to the end: from none the
// box shows all along, to none it shows until the end.
func TestADisplayMovingKeepsTheBox(t *testing.T) {
	t.Parallel()
	none, block := computed.Blank(), computed.Blank()
	none.Display = computed.DisplayNone
	block.Display, block.FlowRoot = computed.Block, true
	p := engineProps["display"]
	assert.Equal(t, discrete, p.anim.kind)

	dst := computed.Blank()
	p.anim.lerp(dst, none, block, 0.1)
	assert.Equal(t, displayOf(block), displayOf(dst), "from none, the box is there from the start")
	p.anim.lerp(dst, block, none, 0.9)
	assert.Equal(t, displayOf(block), displayOf(dst), "to none, the box stays to the end")
	p.anim.lerp(dst, block, none, 1)
	assert.Equal(t, displayOf(none), displayOf(dst))
}

func TestASubgridFlipsWhereTracksInterpolate(t *testing.T) {
	t.Parallel()
	moves := engineProps["grid-template-columns"].anim
	column := func(width float32) *computed.Computed {
		c := computed.Blank()
		track := computed.Track{Min: computed.Px(width), Max: computed.Px(width)}
		c.OwnGrid().Columns = []computed.TrackRepeat{{Count: 1, Tracks: []computed.Track{track}}}

		return c
	}
	subgridded := func() *computed.Computed {
		c := computed.Blank()
		c.OwnGrid().Subgrid.Width = true

		return c
	}
	narrow, wide, subgrid := column(10), column(30), subgridded()
	moving := computed.Blank()

	assert.True(t, moves.lerp(moving, narrow, wide, 0.5))
	assert.Equal(t, computed.Px(20), moving.OwnGrid().Columns[0].Tracks[0].Min)
	assert.False(t, moves.lerp(moving, narrow, subgrid, 0.5))
	assert.False(t, moves.lerp(moving, subgrid, subgrid, 0.5), "two subgrids do not interpolate either")
	assert.False(t, moves.add(moving, subgrid, wide, false))
	assert.False(t, moves.add(moving, subgrid, subgrid, false))
	assert.True(t, moves.equal(subgrid, subgridded()))
	assert.False(t, moves.equal(subgrid, computed.Blank()))
}
