package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestAnAreaIsPlacedByTheElementsFlow(t *testing.T) {
	t.Parallel()
	area, ok := readPositionArea(namesValue(t, "position-area: start end"))
	require.True(t, ok)

	horizontal := &ctx{c: computed.Blank()}
	assert.Equal(t, computed.PositionArea{Set: true, X: endTrack, Y: startTrack}, horizontal.resolveArea(area))

	mirrored := &ctx{c: computed.Blank(), flow: flow{rtl: true}}
	assert.Equal(t, computed.PositionArea{Set: true, X: startTrack, Y: startTrack}, mirrored.resolveArea(area))

	vertical := &ctx{c: computed.Blank(), flow: flow{mode: computed.VerticalLR}}
	assert.Equal(t, computed.PositionArea{Set: true, X: startTrack, Y: endTrack}, vertical.resolveArea(area))
}

func TestAnAreaOfOneAxisSpansTheOther(t *testing.T) {
	t.Parallel()
	x := &ctx{c: computed.Blank()}

	for text, want := range map[string]computed.PositionArea{
		"none":        {},
		"top":         {Set: true, X: spanAll, Y: startTrack},
		"center":      {Set: true, X: centerTrack, Y: centerTrack},
		"top left":    {Set: true, X: startTrack, Y: startTrack},
		"center left": {Set: true, X: startTrack, Y: centerTrack},
	} {
		area, ok := readPositionArea(namesValue(t, "position-area: "+text))
		require.True(t, ok, text)
		assert.Equal(t, want, x.resolveArea(area), text)
	}

	_, ok := readPositionArea(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
}

func TestAFallbackIsTacticsOrAnArea(t *testing.T) {
	t.Parallel()
	tries, ok := readTryFallbacks(namesValue(t, "position-try-fallbacks: flip-block --below flip-inline, end"))
	require.True(t, ok)

	x := &ctx{c: computed.Blank(), flow: flow{rtl: true}}
	assert.Equal(t, []computed.PositionTry{
		{Name: "--below", Flips: []computed.Flip{computed.FlipBlock, computed.FlipInline}},
		{Area: computed.PositionArea{Set: true, X: startTrack, Y: endTrack}},
	}, x.resolveFallbacks(tries))

	_, err := fallbacksOf(namesValue(t, "position-try-fallbacks: flip-block")[:0])
	require.Error(t, err)
}

func TestAnOverlayIsWhatTheTopLayerSays(t *testing.T) {
	t.Parallel()
	node := dom.NewNamedElement("div")
	x := &ctx{c: computed.Blank(), node: node}

	assert.Empty(t, x.resolveOverlay(kwAuto), "a page's own overlay is lost")
	assert.True(t, x.perNode, "the style is this element's alone")
	assert.Empty(t, (&ctx{c: computed.Blank()}).resolveOverlay(kwAuto))
}

// What the table's entries read at parse and place on the element is what their
// set gives, and a child inherits it whole.
func TestAPositionPlacedIsTheValueSet(t *testing.T) {
	t.Parallel()
	forms := map[string][]string{
		"position-area":          {"none", "start end", "span-left", "block-start inline-end"},
		"position-try-fallbacks": {"none", "flip-block, --a flip-x", "top left, end"},
		"position-try-order":     {"normal", "most-width", "most-block-size"},
		"position-visibility":    {"always", "anchor-valid no-overflow", "anchor-visible"},
		"overlay":                {"none", "auto"},
	}

	for name, values := range forms {
		p := props[name]
		require.NotNil(t, p.read, "%s is read once, at parse", name)
		for _, value := range values {
			written := namesValue(t, name+": "+value)
			inFlow := flow{rtl: true}
			set := &ctx{c: computed.Blank(), flow: inFlow}
			p.readAndPlace(set, written)

			specified, ok := p.read(written)
			require.True(t, ok, "%s: %s", name, value)
			placed := &ctx{c: computed.Blank(), flow: inFlow}
			p.place(placed, specified)
			child := computed.Blank()
			p.inherit(child, placed.c)

			assert.Equal(t, set.c, placed.c, "%s: %s", name, value)
			assert.Equal(t, placed.c, child, "%s: %s", name, value)
		}
	}
}
