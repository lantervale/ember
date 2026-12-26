package css //nolint:testpackage // reads the package's expansion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFlexTakesItsBasisBeforeOrAfterItsFactors(t *testing.T) {
	cases := []struct{ value, grow, shrink, basis string }{
		{"6px 4 5", "4", "5", "6px"},
		{"4 5 6px", "4", "5", "6px"},
		{"6px 4", "4", "1", "6px"},
		{"1 0", "1", "0", "0%"},
	}
	for _, c := range cases {
		long, err := expand("flex", items(componentsOf(c.value)))

		assert.NoError(t, err, c.value)
		assert.Equal(t, c.grow, join(long["flex-grow"]), c.value)
		assert.Equal(t, c.shrink, join(long["flex-shrink"]), c.value)
		assert.Equal(t, c.basis, join(long["flex-basis"]), c.value)
	}

	for _, value := range []string{"4 6px 5", "1 2 3", "6px 7px"} {
		_, err := expand("flex", items(componentsOf(value)))
		assert.Error(t, err, value)
	}
}
