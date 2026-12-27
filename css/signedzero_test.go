package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
)

func TestAZeroOfAnyUnitKeepsItsSign(t *testing.T) {
	t.Parallel()

	for _, unit := range []string{"px", "em", "rem", "ex", "ch", "lh", "vw", "vmin", "cqw"} {
		for zero, want := range map[string]string{"-0" + unit: "-1", "0" + unit: "1"} {
			sheet, warnings := css.Parse("t.css", "p { scale: clamp(-1, 1 / sign(sign("+zero+")), 1) }")
			require.Empty(t, warnings, zero)

			assert.Equal(t, want, computedUnder(sheet, "scale"), zero)
		}
	}
}
