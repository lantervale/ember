package paint //nolint:testpackage // white-box: zOf

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// A faint element is a stacking context, which the z-index of what it holds does not leave.
func TestWhatAFaintInlineElementHoldsStacksInsideIt(t *testing.T) {
	const own = 5
	for name, c := range map[string]struct {
		opacity  float32
		position computed.Position
		z        int
	}{
		"in the flow":            {opacity: 0.5, z: 0},
		"positioned":             {opacity: 0.5, position: computed.Relative, z: 3},
		"not faint, its own one": {opacity: 1, position: computed.Relative, z: own},
	} {
		t.Run(name, func(t *testing.T) {
			b := heldIn(t, func(st *computed.Computed) {
				st.Opacity = c.opacity
				st.Position = c.position
				st.ZAuto, st.ZIndex = false, 3
			}, above(red, own))

			how, z := placedAlone(b, b.Style)

			assert.Equal(t, standsWhole, how)
			assert.Equal(t, c.z, z)
			assert.Equal(t, c.z, zOf(b), "as they are sorted")
		})
	}
}

// heldIn is a box of the style held gives it, in the page but held by an inline element of
// the style holder gives.
func heldIn(t *testing.T, holder, held func(st *computed.Computed)) *box.Box {
	t.Helper()
	inline, node := dom.NewElement(dom.Span), dom.NewElement(dom.Div)
	page := dom.NewElement(dom.Div)
	page.Append(inline)
	inline.Append(node)

	st := computed.Initial()
	st.Display = computed.Inline
	holder(st)
	dom.Data(inline).Style, dom.Data(inline).Shown = st, st

	b := el(0, 0, 50, 50, held)
	b.Node, b.Held = node, true
	dom.Data(node).Style, dom.Data(node).Shown = b.Style, b.Style
	b.Parent = &box.Box{Kind: box.Element, Node: page, Style: computed.Initial()}

	return b
}

// A masked inline element masks the blocks it holds too, each over its own box, and an
// element masked in it is masked twice.
func TestAMaskReachesTheBlocksAnInlineElementHolds(t *testing.T) {
	masked := func(st *computed.Computed) {
		st.OwnRare().MaskImages = []computed.Image{{Gradient: computed.Solid(red)}}
	}
	plain := func(*computed.Computed) {}
	for name, c := range map[string]struct {
		holder, held func(st *computed.Computed)
		pictures     int
	}{
		"neither masked":  {holder: plain, held: plain, pictures: 0},
		"the holder":      {holder: masked, held: plain, pictures: 2},
		"the block alone": {holder: plain, held: masked, pictures: 2},
		"both":            {holder: masked, held: masked, pictures: 4},
	} {
		t.Run(name, func(t *testing.T) {
			r := newPicturing()
			b := heldIn(t, c.holder, func(st *computed.Computed) {
				st.Background = red
				c.held(st)
			})
			b.Parent.Children, b.Parent.Size = []*box.Box{b}, geom.V2(100, 100)

			Paint(r, tree(b.Parent))

			assert.Len(t, opsOf(r.ops, "begin"), c.pictures, "a picture of what is masked and one of its mask, for each")
		})
	}
}

// What blends or filters its backdrop in an inline element that is faint or masked reads
// nothing of the page, as in Chrome 158: the block the element holds, or what is in it.
func TestABlendStaysInTheInlineElementThatSetsItApart(t *testing.T) {
	plain := func(*computed.Computed) {}
	faint := func(st *computed.Computed) { st.Opacity = 0.5 }
	masked := func(st *computed.Computed) {
		st.OwnRare().MaskImages = []computed.Image{{Gradient: computed.Solid(red)}}
	}
	blends := func(st *computed.Computed) { st.BlendMode = computed.BlendMultiply }
	filters := func(st *computed.Computed) {
		st.BackdropFilters = []computed.Filter{{Kind: computed.Invert, Amount: 1}}
	}
	for name, c := range map[string]struct {
		holder, block, inside func(st *computed.Computed)
		group, reads          bool
	}{
		"plain, the block blends":      {holder: plain, block: blends, inside: plain, reads: true},
		"plain, the block filters":     {holder: plain, block: filters, inside: plain, reads: true},
		"plain, what is in it blends":  {holder: plain, block: plain, inside: blends, reads: true},
		"plain, what is in it filters": {holder: plain, block: plain, inside: filters, reads: true},
		"faint, the block blends":      {holder: faint, block: blends, inside: plain},
		"faint, the block filters":     {holder: faint, block: filters, inside: plain},
		"faint, what is in it blends":  {holder: faint, block: plain, inside: blends, group: true},
		"faint, what is in it filters": {holder: faint, block: plain, inside: filters, group: true},
		"masked, the block blends":     {holder: masked, block: blends, inside: plain},
		"masked, what is in it blends": {holder: masked, block: plain, inside: blends, group: true},
		"masked, both blend":           {holder: masked, block: blends, inside: blends, group: true},
	} {
		t.Run(name, func(t *testing.T) {
			b := heldIn(t, c.holder, c.block)
			inside := el(0, 0, 20, 20, c.inside)
			inside.Node, inside.Parent = dom.NewElement(dom.Div), b
			b.Node.Append(inside.Node)
			dom.Data(inside.Node).Style, dom.Data(inside.Node).Shown = inside.Style, inside.Style
			b.Children = []*box.Box{inside}
			b.Parent.Children, b.Parent.Size = []*box.Box{b}, geom.V2(100, 100)

			Paint(newPicturing(), tree(b.Parent))

			assert.Equal(t, c.group, b.Group, "it is where what is in it stops")
			assert.Equal(t, c.reads, b.Blends || b.Backdrops, "the page is read")
		})
	}
}

// The pictures of the mask of an inline element are named after the block they are of.
func TestThePicturesOfAHeldMaskAreNamed(t *testing.T) {
	r := newPicturing()
	b := heldIn(t, func(st *computed.Computed) {
		st.OwnRare().MaskImages = []computed.Image{{Gradient: computed.Solid(red)}}
	}, bg(red))
	b.Parent.Children, b.Parent.Size = []*box.Box{b}, geom.V2(100, 100)

	Paint(r, tree(b.Parent))

	assert.Equal(t, []string{"mask div", "mask div"}, r.begun)
}
