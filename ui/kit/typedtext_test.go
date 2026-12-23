package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/internal/sheettest"
	"github.com/lantervale/ember/ui/kit"
)

func TestTheKitsRulesAreWrittenFromTheirValues(t *testing.T) {
	t.Parallel()
	total := 0
	for name, text := range kit.LooksInGo() {
		sheet, warns := css.Parse(name, text)
		require.Empty(t, warns)

		said, unsaid := sheettest.WritesItsValues(t, sheet)

		assert.Empty(t, unsaid, "properties of %s whose values have no text", name)
		total += said
	}

	assert.Greater(t, total, 100)
}
