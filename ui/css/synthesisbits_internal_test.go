package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestALonghandOfFontSynthesisSetsTheBitsOfItsWords(t *testing.T) {
	t.Parallel()

	for name, words := range synthesisWords {
		var bits computed.FontSynthesis
		for _, b := range words {
			bits |= b
		}

		assert.Equal(t, bits, synthesisBits(name), name)
	}
	assert.Zero(t, synthesisBits("color"))
}
