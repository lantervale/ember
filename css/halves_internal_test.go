package css

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

func TestTheLanguageHoldsAHalfOfEveryLonghand(t *testing.T) {
	t.Parallel()

	assert.ElementsMatch(t, properties.Order, slices.Collect(maps.Keys(languageProps)))
	for name, p := range languageProps {
		assert.NotNil(t, p.read, "%s is read", name)
		assert.NotNil(t, p.late, "%s is read late", name)
		assert.NotNil(t, p.moving, "%s is written while it moves", name)
	}
}

// The two halves of a longhand meet by the type of its specified value: what one
// reads, late or not, the other takes.
func TestWhatALonghandReadsTheEngineTakesLateOrNot(t *testing.T) {
	t.Parallel()

	for name := range languageProps {
		initial := name + ": " + properties.Known[name].Initial
		declarations, warnings := ParseInline(initial, Browser())
		require.Empty(t, warnings, initial)
		require.Len(t, declarations, 1, initial)
		plain := &declarations[0]
		late := readOnTheElement(plain)

		assert.Equal(t, cascade.Resolve(cascade.Element{}, plain), cascade.Resolve(cascade.Element{}, &late), name)
	}
}

func TestALengthIsWrittenWhileItMoves(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "auto", languageProps["width"].moving(computed.Length{}))
}
