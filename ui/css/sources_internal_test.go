package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Not parallel: AllocsPerRun refuses a parallel test.
func TestTheSourcesOfAChunkOfDeclarationsAreOneAllocation(t *testing.T) { //nolint:paralleltest // see above
	var s sources

	allocations := testing.AllocsPerRun(1, func() {
		for range sourceChunk {
			s.next()
		}
	})

	assert.Equal(t, 1.0, allocations)
}

func TestEachDeclarationHasASourceOfItsOwn(t *testing.T) {
	t.Parallel()
	var s sources
	first := s.next()
	second := s.next()

	first.vals = []Component{{Kind: Ident, Text: "red"}}

	assert.NotSame(t, first, second)
	assert.Empty(t, second.vals, "the second is blank")
	assert.Len(t, first.vals, 1)
}
