package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestAMovingMinOrMaxSizeIsWrittenAsItsCalcSize(t *testing.T) {
	var s style.Computed
	s.MinSize.Width = style.Length{Kind: style.Auto, Sized: true, Scale: 1.3, Px: -6}
	s.MaxSize.Height = style.Length{Kind: style.Stretch, Sized: true, Scale: -0.3}
	s.MinSize.Height = style.Px(12)

	assert.Equal(t, "calc-size(auto, -6px + size * 1.3)", movingText["min-width"](&s))
	assert.Equal(t, "calc-size(stretch, 0px + size * -0.3)", movingText["max-height"](&s))
	assert.Equal(t, "12px", movingText["min-height"](&s))
}
