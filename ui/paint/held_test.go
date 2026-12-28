package paint //nolint:testpackage // white-box: zOf

import (
	"testing"

	"github.com/stretchr/testify/assert"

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
