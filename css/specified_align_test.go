package css //nolint:testpackage // tests the unexported grammar

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestJustifyItemsTakesLegacyOnEitherSideOfItsSide(t *testing.T) {
	for _, value := range []string{"left legacy", "legacy right", "center legacy"} {
		assert.NoError(t, validate("justify-items", componentsOf(value)), value)
	}
	for _, value := range []string{"legacy start", "legacy legacy", "safe legacy"} {
		assert.Error(t, validate("justify-items", componentsOf(value)), value)
	}
	assert.Error(t, validate("justify-self", componentsOf("left legacy")))
	assert.Equal(t, "legacy left", alignComputed("left legacy"))
}

func TestAlignmentsAreSpecifiedAsChromeSerializesThem(t *testing.T) {
	cases := []struct{ name, value, want string }{
		{"align-items", "first baseline", "baseline"},
		{"align-self", "last baseline", "last baseline"},
		{"justify-items", "left legacy", "legacy left"},
		{"justify-content", "Safe Center", "safe center"},
		{"place-items", "stretch stretch", "stretch"},
		{"place-items", "first baseline", "baseline"},
		{"place-items", "last baseline last baseline", "last baseline"},
		{"place-self", "auto auto", "auto"},
		{"place-self", "center start", "center start"},
		{"place-content", "normal normal", "normal"},
		{"place-content", "baseline", "baseline start"},
		{"place-content", "first baseline start", "baseline start"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, Specified(c.name, componentsOf(c.value)), "%s: %s", c.name, c.value)
	}
}
