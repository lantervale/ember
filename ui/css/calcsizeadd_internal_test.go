package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestSizesAddUpThroughCalcSize(t *testing.T) {
	fit := style.Length{Kind: style.FitContent}
	hundred := style.Px(100)

	got, ok := addSizes(fit, hundred)
	assert.True(t, ok)
	assert.Equal(t, style.Length{Kind: style.FitContent, Sized: true, Scale: 1, Px: 100}, got, "fit-content and 100px")

	got, ok = addSizes(hundred, fit)
	assert.True(t, ok)
	assert.Equal(t, style.Length{Kind: style.FitContent, Sized: true, Scale: 1, Px: 100}, got, "100px and fit-content")

	got, ok = addSizes(hundred, style.Px(20))
	assert.True(t, ok)
	assert.Equal(t, style.Px(120), got, "two lengths")

	_, ok = addSizes(fit, style.Length{Kind: style.MaxContent})
	assert.False(t, ok, "two bases don't add up")
}

func TestAMinOrMaxSizeIsWrittenFromItsStyleMovingOrStill(t *testing.T) {
	for _, name := range []string{"min-width", "min-height", "max-width", "max-height"} {
		assert.True(t, writtenFromStyle[name], name)
	}
}
