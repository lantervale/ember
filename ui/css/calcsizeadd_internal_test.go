package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestSizesAddUpThroughCalcSize(t *testing.T) {
	fit := computed.Length{Kind: computed.FitContent}
	hundred := computed.Px(100)

	sized := computed.Length{Kind: computed.FitContent, Sized: true, Scale: 1, Px: 10}
	summed := computed.Length{Kind: computed.FitContent, Sized: true, Scale: 1, Px: 110}

	got, ok := addSizes(sized, hundred, false)
	assert.True(t, ok)
	assert.Equal(t, summed, got, "calc-size(fit-content, size + 10px) and 100px")

	got, ok = addSizes(hundred, sized, false)
	assert.True(t, ok)
	assert.Equal(t, summed, got, "100px and calc-size(fit-content, size + 10px)")

	_, ok = addSizes(fit, hundred, false)
	assert.False(t, ok, "a keyword and a length don't add up with numeric-only sizes")

	got, ok = addSizes(fit, hundred, true)
	assert.True(t, ok)
	allowed := computed.Length{Kind: computed.FitContent, Sized: true, Scale: 1, Px: 100}
	assert.Equal(t, allowed, got, "they do with allow-keywords")

	got, ok = addSizes(hundred, computed.Px(20), false)
	assert.True(t, ok)
	assert.Equal(t, computed.Px(120), got, "two lengths")

	_, ok = addSizes(fit, computed.Length{Kind: computed.MaxContent}, true)
	assert.False(t, ok, "two bases don't add up")
}

func TestAMinOrMaxSizeIsWrittenFromItsStyleMovingOrStill(t *testing.T) {
	for _, name := range []string{"min-width", "min-height", "max-width", "max-height"} {
		assert.True(t, writtenFromStyle[name], name)
	}
}
