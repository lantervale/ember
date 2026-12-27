package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestAMovingMinOrMaxSizeIsWrittenAsItsCalcSize(t *testing.T) {
	s := computed.Blank()
	s.MinSize.Width = computed.Length{Kind: computed.Auto, Sized: true, Scale: 1.3, Px: -6}
	s.MaxSize.Height = computed.Length{Kind: computed.Stretch, Sized: true, Scale: -0.3}
	s.MinSize.Height = computed.Px(12)

	assert.Equal(t, "calc-size(auto, -6px + (1.3 * size))", movingText["min-width"](s))
	assert.Equal(t, "calc-size(stretch, 0px + (-0.3 * size))", movingText["max-height"](s))
	assert.Equal(t, "12px", movingText["min-height"](s))
}
