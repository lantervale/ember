package css

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestARandomValueReadsAsTheNumberItComputesTo(t *testing.T) {
	for _, c := range []struct{ name, value string }{
		{"scale", "random(1, 11)"},
		{"rotate", "random(1deg, 11deg)"},
	} {
		tr, _, d, _ := animationPage(t, `div { `+c.name+`: `+c.value+` }`)

		got, ok := Inspect(tr.Element(d)).ComputedValue(c.name)

		require.True(t, ok, c.name)
		n, err := strconv.ParseFloat(strings.TrimSuffix(got, "deg"), 64)
		require.NoError(t, err, "%s reads %q", c.name, got)
		assert.NotZero(t, n, c.name)
	}
}
