package layout //nolint:testpackage // tests the unexported ends of a split word

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestASplitWordsPartIsShapedAmidWhatShapingReadsOfIt(t *testing.T) {
	word := strings.Repeat("é", 100) + "x" + strings.Repeat("ü", 100)
	carets := make([]float32, 202)
	for i := range carets {
		carets[i] = float32(i) * 10
	}
	c := &inlineContent{splits: []splitText{{text: word, carets: carets, at: 7}}}

	lead, trail, width := c.splitPart(&piece{text: "x", at: 107, split: 1})
	assert.Equal(t, strings.Repeat("é", splitContext), lead)
	assert.Equal(t, strings.Repeat("ü", splitContext), trail)
	assert.InDelta(t, 10, width, 0)

	lead, trail, _ = c.splitPart(&piece{text: "é", at: 7, split: 1})
	assert.Empty(t, lead)
	assert.Equal(t, strings.Repeat("é", splitContext), trail)

	lead, trail, _ = c.splitPart(&piece{text: "ü", at: 207, split: 1})
	assert.Equal(t, strings.Repeat("ü", splitContext), lead)
	assert.Empty(t, trail)
}
