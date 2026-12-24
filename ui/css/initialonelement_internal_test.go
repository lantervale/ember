package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/properties"
)

func TestAnInitialValueOfTheElementIsWhatTheLanguageReads(t *testing.T) {
	t.Parallel()
	var compared []string
	for _, l := range longhands {
		if l.initial == nil {
			assert.False(t, l.current, l.name)
			continue
		}
		read, ok := languageProps[l.name].read(componentsOf(properties.Known[l.name].Initial))
		require.True(t, ok, l.name)

		assert.Equal(t, read, l.initial, l.name)
		compared = append(compared, l.name)
	}

	assert.Contains(t, compared, propColor)
	assert.Contains(t, compared, propColumnRuleColor)
	assert.Contains(t, compared, "border-top-color")
}
