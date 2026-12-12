package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestSizesAddUpThroughCalcSize(t *testing.T) {
	fit := style.Length{Kind: style.FitContent}
	hundred := style.Px(100)

	sized := style.Length{Kind: style.FitContent, Sized: true, Scale: 1, Px: 10}
	summed := style.Length{Kind: style.FitContent, Sized: true, Scale: 1, Px: 110}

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
	allowed := style.Length{Kind: style.FitContent, Sized: true, Scale: 1, Px: 100}
	assert.Equal(t, allowed, got, "they do with allow-keywords")

	got, ok = addSizes(hundred, style.Px(20), false)
	assert.True(t, ok)
	assert.Equal(t, style.Px(120), got, "two lengths")

	_, ok = addSizes(fit, style.Length{Kind: style.MaxContent}, true)
	assert.False(t, ok, "two bases don't add up")
}

func TestAMinOrMaxSizeIsWrittenFromItsStyleMovingOrStill(t *testing.T) {
	for _, name := range []string{"min-width", "min-height", "max-width", "max-height"} {
		assert.True(t, writtenFromStyle[name], name)
	}
}
