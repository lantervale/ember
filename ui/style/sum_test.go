package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/style"
)

func TestASumIsItsPartsTogether(t *testing.T) {
	t.Parallel()

	sum := style.Sum(style.Percent(100), style.Px(-40), style.Em(1), style.Rem(2), style.Px(4), style.Percent(-25))

	percent, hasPercent := sum.Percent()
	assert.True(t, hasPercent)
	assert.InDelta(t, 75, percent, 0)
	assert.InDelta(t, -36, sum.Px(), 0)
	assert.InDelta(t, 1, sum.Em(), 0)
	assert.InDelta(t, 2, sum.Rem(), 0)
}

func TestASumOfOneIsThatSize(t *testing.T) {
	t.Parallel()

	assert.Equal(t, style.Px(3), style.Sum(style.Px(3)))
	assert.Equal(t, style.Percent(0), style.Sum(style.Percent(0)), "0% still depends on what contains it")
}

func TestASumTakesNoKeyword(t *testing.T) {
	t.Parallel()

	for name, size := range map[string]style.Size{
		"auto":              style.Auto,
		"min-content":       style.MinContent,
		"max-content":       style.MaxContent,
		"fit-content":       style.FitContent,
		"stretch":           style.Stretch,
		"none":              style.NoLimit,
		"a share of a grid": style.Fr(1).Min,
	} {
		assert.Panics(t, func() { style.Sum(size) }, "%s alone", name)
		assert.Panics(t, func() { style.Sum(size, style.Px(1)) }, "%s first", name)
		assert.Panics(t, func() { style.Sum(style.Px(1), size) }, "%s last", name)
	}
}

func TestASumTakesNoMemory(t *testing.T) {
	var sum style.Size

	allocations := testing.AllocsPerRun(100, func() {
		sum = style.Sum(style.Percent(100), style.Px(-40))
	})

	assert.Zero(t, allocations)
	assert.InDelta(t, -40, sum.Px(), 0)
}
