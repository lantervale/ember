package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestSizesInterpolateThroughCalcSize(t *testing.T) {
	auto := computed.Length{}
	got, ok := lerpSizes(computed.Px(0), auto, 0.25, true)
	assert.True(t, ok)
	assert.Equal(t, computed.Length{Kind: computed.Auto, Sized: true, Scale: 0.25}, got,
		"0 to auto: a quarter of auto's size")

	_, ok = lerpSizes(computed.Px(0), auto, 0.25, false)
	assert.False(t, ok, "without interpolate-size: allow-keywords, a keyword flips")

	half := computed.Length{Kind: computed.Auto, Sized: true, Scale: 0.5}
	got, ok = lerpSizes(half, computed.Px(100), 0.5, false)
	assert.True(t, ok, "calc-size() interpolates whatever interpolate-size says")
	assert.Equal(t, computed.Length{Kind: computed.Auto, Sized: true, Scale: 0.25, Px: 50}, got)

	_, ok = lerpSizes(auto, computed.Length{Kind: computed.MinContent}, 0.5, true)
	assert.False(t, ok, "two keywords of their own sizes don't interpolate")
}

func TestCalcSizeComputes(t *testing.T) {
	sheet, warns := Parse("t.css", `p { height: calc-size(calc-size(auto, size + 10px), size * 0.5 + 4px) }`)
	assert.Empty(t, warns)
	v := sourceOf(&sheet.Rules[0].Declarations()[0]).value
	x := &ctx{c: computed.Blank()}
	assert.Equal(t, computed.Length{Kind: computed.Auto, Sized: true, Scale: 0.5, Px: 9}, x.length(items(v)[0]))
}
