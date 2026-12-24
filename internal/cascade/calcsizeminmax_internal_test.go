package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestMinAndMaxSizesInterpolateThroughCalcSize(t *testing.T) {
	for _, name := range []string{"min-width", "min-height", "max-width", "max-height"} {
		from := computed.Blank()
		from.KeywordSizes = true
		to := computed.Blank()
		to.KeywordSizes = true
		dst := computed.Blank()
		lerp := engineProps[name].anim.lerp
		*sizeOf(name, from) = computed.Length{Kind: computed.Auto}
		*sizeOf(name, to) = computed.Px(20)

		assert.True(t, lerp(dst, from, to, 0.3), name)
		assert.Equal(t, computed.Length{Kind: computed.Auto, Sized: true, Scale: 0.7, Px: 6}, *sizeOf(name, dst), name)
	}
}

func sizeOf(name string, c *computed.Computed) *computed.Length {
	switch name {
	case "min-width":
		return &c.MinSize.Width
	case "min-height":
		return &c.MinSize.Height
	case "max-width":
		return &c.MaxSize.Width
	}

	return &c.MaxSize.Height
}
