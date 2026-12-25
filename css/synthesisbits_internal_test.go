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

		assert.Equal(t, bits, computed.SynthesisBits(name), name)
	}
	assert.Zero(t, computed.SynthesisBits("color"))
}
