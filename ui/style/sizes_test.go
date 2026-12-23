package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/values"
	"github.com/lantervale/ember/ui/style"
)

func TestALateRadiusRoundsItsCornerOnTheElement(t *testing.T) {
	t.Parallel()
	settle := func(value style.Value[style.Size], valid bool) (style.Value[values.Corner], bool) {
		radius := style.BorderTopLeftRadius(&style.Late[style.Size]{
			For: func(style.Element) (style.Value[style.Size], bool) { return value, valid },
		})
		late, isCorner := radius.Late().(*style.Late[values.Corner])
		require.True(t, isCorner)

		return late.For(table{})
	}

	round, ok := settle(style.Value[style.Size]{Specified: style.Px(6)}, true)
	assert.True(t, ok)
	assert.Equal(t, values.RoundCorner(style.Px(6)), round.Specified)

	inherited, ok := settle(style.Value[style.Size]{Keyword: style.Inherit}, true)
	assert.True(t, ok)
	assert.Equal(t, style.Inherit, inherited.Keyword)

	_, ok = settle(style.Value[style.Size]{}, false)
	assert.False(t, ok)
}
