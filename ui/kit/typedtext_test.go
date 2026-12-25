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
	for name, rulesets := range kit.Looks() {
		text := textOf(t, rulesets)
		sheet, warns := css.Parse(name, text)
		require.Empty(t, warns)

		total += sheettest.WritesItsValues(t, sheet)
	}

	assert.Greater(t, total, 100)
}
