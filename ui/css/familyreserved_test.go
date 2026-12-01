package css //nolint:testpackage // reads the package's validation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAFamilyListNamesNoCSSWideKeywordBare(t *testing.T) {
	refused := map[string][]string{
		"font-family": {"simple, default", "initial, simple", "simple, unset"},
		"font":        {"16px default", "italic 16px inherit", "16px simple, initial"},
	}
	taken := map[string][]string{
		"font-family": {"default", "simple, default bongo", "simple, 'initial'", "initial simple"},
		"font":        {"16px 'default'", "16px simple default"},
	}

	for property, values := range refused {
		for _, value := range values {
			assert.Error(t, validate(property, componentsOf(value)), "%s: %s", property, value)
		}
	}
	for property, values := range taken {
		for _, value := range values {
			assert.NoError(t, validate(property, componentsOf(value)), "%s: %s", property, value)
		}
	}
}
