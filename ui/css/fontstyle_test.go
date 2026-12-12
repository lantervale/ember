package css //nolint:testpackage // reads the package's specified forms

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestASpecifiedObliqueOfAPlainZeroIsNormal(t *testing.T) {
	for value, want := range map[string]string{
		"oblique 0deg":                "normal",
		"oblique calc(10deg - 10deg)": "oblique calc(10deg - 10deg)",
		"oblique 10grad":              "oblique 10grad",
		"Oblique -14deg":              "oblique -14deg",
	} {
		assert.Equal(t, want, Specified("font-style", componentsOf(value)), "font-style: %s", value)
	}
}
