package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

func TestAnAreaIsPlacedByTheElementsFlow(t *testing.T) {
	t.Parallel()

	for flow, want := range map[string]computed.PositionArea{
		"direction: ltr":            {Set: true, X: computed.EndTrack, Y: computed.StartTrack},
		"direction: rtl":            {Set: true, X: computed.StartTrack, Y: computed.StartTrack},
		"writing-mode: vertical-lr": {Set: true, X: computed.StartTrack, Y: computed.EndTrack},
	} {
		style := resolvedOn(t, cascade.Element{}, "position-area: start end; "+flow)
		assert.Equal(t, want, style.Anchoring.Area, flow)
	}
}

func TestAnAreaOfOneAxisSpansTheOther(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]computed.PositionArea{
		"none":        {},
		"top":         {Set: true, X: computed.SpanAll, Y: computed.StartTrack},
		"center":      {Set: true, X: computed.CenterTrack, Y: computed.CenterTrack},
		"top left":    {Set: true, X: computed.StartTrack, Y: computed.StartTrack},
		"center left": {Set: true, X: computed.StartTrack, Y: computed.CenterTrack},
		"span-left":   {Set: true, X: computed.SpanStart, Y: computed.SpanAll},
	} {
		style := resolvedOn(t, cascade.Element{}, "position-area: "+text)
		assert.Equal(t, want, style.Anchoring.Area, text)
	}

	_, ok := readPositionArea(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
}

func TestAFallbackIsTacticsOrAnArea(t *testing.T) {
	t.Parallel()

	style := resolvedOn(t, cascade.Element{},
		"direction: rtl; position-try-fallbacks: flip-block --below flip-inline, end")
	assert.Equal(t, []computed.PositionTry{
		{Name: "--below", Flips: []computed.Flip{computed.FlipBlock, computed.FlipInline}},
		{Area: computed.PositionArea{Set: true, X: computed.StartTrack, Y: computed.EndTrack}},
	}, style.Anchoring.Fallbacks)
	assert.Nil(t, resolvedOn(t, cascade.Element{}, "position-try-fallbacks: none").Anchoring.Fallbacks)

	_, err := fallbacksOf(nil)
	require.Error(t, err)
}

func TestThePositionLonghandsAreStoredAndInheritedWhole(t *testing.T) {
	t.Parallel()
	area := computed.PositionArea{Set: true, X: computed.EndTrack, Y: computed.StartTrack}

	for property, forms := range map[string]map[string]computed.Anchoring{
		"position-area": {
			"none":      {},
			"start end": {Area: area},
		},
		"position-try-fallbacks": {
			"none": {},
			"--a flip-block, start end": {Fallbacks: []computed.PositionTry{
				{Name: "--a", Flips: []computed.Flip{computed.FlipBlock}},
				{Area: area},
			}},
		},
		"position-try-order": {
			"normal":          {},
			"most-width":      {Order: computed.TryMostWidth},
			"most-block-size": {Order: computed.TryMostHeight},
		},
		"position-visibility": {
			"always":                   {},
			"anchor-valid no-overflow": {Visibility: computed.AnchorValid | computed.NoOverflow},
			"anchor-visible":           {Visibility: computed.AnchorsVisible},
		},
	} {
		require.NotNil(t, languageProps[property].read, "%s is read once, at parse", property)
		for value, want := range forms {
			if property != "position-visibility" {
				want.Visibility = computed.AnchorsVisible
			}
			style := resolvedOn(t, cascade.Element{}, property+": "+value)

			assert.Equal(t, want, style.Anchoring, "%s: %s", property, value)
			assert.Equal(t, want, inheriting(t, style, property).Anchoring, "%s: %s, inherited", property, value)
		}
	}
}

func TestAPagesOwnOverlayIsLost(t *testing.T) {
	t.Parallel()

	assert.Empty(t, resolvedOn(t, cascade.Element{}, "overlay: auto").Overlay)
}
