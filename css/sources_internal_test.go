package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Not parallel: AllocsPerRun refuses a parallel test.
func TestAChunkOfSourcesIsOneAllocation(t *testing.T) { //nolint:paralleltest // see above
	few := testing.AllocsPerRun(1, func() {
		var s sources
		for range sourceFirst {
			s.next()
		}
	})
	assert.Equal(t, 1.0, few, "a style attribute's one declaration is one source")

	grown := testing.AllocsPerRun(1, func() {
		var s sources
		for range 1 + 2 + 4 + 8 + 16 + 32 + sourceChunk {
			s.next()
		}
	})
	assert.Equal(t, 7.0, grown, "1, 2, 4, 8, 16, 32 and 64")
}

func TestTheSourcesGrowFromOneToAChunkOfSixtyFourAndStayThere(t *testing.T) {
	t.Parallel()
	var s sources
	var sizes []int
	for range 4 * sourceChunk {
		if len(s.free) == 0 {
			s.next()
			sizes = append(sizes, s.size)

			continue
		}
		s.next()
	}

	assert.Equal(t, []int{1, 2, 4, 8, 16, 32, 64, 64, 64, 64}, sizes)
}

func TestEachDeclarationHasASourceOfItsOwn(t *testing.T) {
	t.Parallel()
	var s sources
	first := s.next()
	second := s.next()

	first.tokens = []Component{{Kind: Ident, Text: "red"}}

	assert.NotSame(t, first, second)
	assert.Empty(t, second.tokens, "the second is blank")
	assert.Len(t, first.tokens, 1)
}
