package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestASizeInterpolatesByTheInterpolateSizeOfTheStyleItMovesTo(t *testing.T) {
	keywords := style.Computed{KeywordSizes: true}
	keywords.Size.Width = style.Length{Kind: style.Auto}
	numeric := style.Computed{}
	numeric.Size.Width = style.Px(50)
	lerp := props["width"].anim.lerp

	var dst style.Computed
	assert.False(t, lerp(&dst, &keywords, &numeric, 0.5), "to a style of numeric-only, auto flips")
	numeric.KeywordSizes = true
	keywords.KeywordSizes = false
	assert.True(t, lerp(&dst, &keywords, &numeric, 0.5), "to a style of allow-keywords, auto interpolates")
}
