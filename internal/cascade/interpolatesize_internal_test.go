package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestASizeInterpolatesByTheInterpolateSizeOfTheStyleItMovesTo(t *testing.T) {
	keywords := computed.Blank()
	keywords.KeywordSizes = true
	keywords.Size.Width = computed.Length{Kind: computed.Auto}
	numeric := computed.Blank()
	numeric.Size.Width = computed.Px(50)
	lerp := engineProps["width"].anim.lerp

	dst := computed.Blank()
	assert.False(t, lerp(dst, keywords, numeric, 0.5), "to a style of numeric-only, auto flips")
	numeric.KeywordSizes = true
	keywords.KeywordSizes = false
	assert.True(t, lerp(dst, keywords, numeric, 0.5), "to a style of allow-keywords, auto interpolates")
}
