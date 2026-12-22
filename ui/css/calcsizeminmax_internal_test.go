package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestMinAndMaxSizesTakeCalcSizeAndInterpolateThroughIt(t *testing.T) {
	for _, name := range []string{"min-width", "min-height", "max-width", "max-height"} {
		decls, warns := ParseInline(name+": calc-size(auto, size * 2)", Browser())
		require.Empty(t, warns, name)
		require.Len(t, decls, 1, name)

		from := style.Blank()
		from.KeywordSizes = true
		to := style.Blank()
		to.KeywordSizes = true
		dst := style.Blank()
		lerp := props[name].anim.lerp
		*sizeOf(name, from) = style.Length{Kind: style.Auto}
		*sizeOf(name, to) = style.Px(20)

		assert.True(t, lerp(dst, from, to, 0.3), name)
		assert.Equal(t, style.Length{Kind: style.Auto, Sized: true, Scale: 0.7, Px: 6}, *sizeOf(name, dst), name)
	}
}

func sizeOf(name string, c *style.Computed) *style.Length {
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
