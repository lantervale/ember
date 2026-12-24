package properties_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/selectors"
)

func TestAPseudoElementTakesItsOwnPropertiesOnly(t *testing.T) {
	t.Parallel()

	assert.True(t, properties.TakesProperty("before", "width"), "a generated box takes every one")
	assert.True(t, properties.TakesProperty("placeholder", "color"))
	assert.False(t, properties.TakesProperty("placeholder", "width"))
	assert.True(t, properties.TakesProperty("placeholder", "--ink"), "and a custom one is never refused")
	assert.False(t, properties.TakesProperty(selectors.BeforeMarker, "width"), "a ::before's marker is a marker")
}

func TestAShorthandIsTakenWithOneOfItsLonghands(t *testing.T) {
	t.Parallel()

	assert.False(t, properties.TakesProperty("first-letter", "margin"))
	assert.True(t, properties.TakesDeclared("first-letter", "margin"))
	assert.False(t, properties.TakesDeclared("placeholder", "margin"))
}

func TestARefusedPseudoElementSaysWhy(t *testing.T) {
	t.Parallel()

	for name, pe := range properties.PseudoElements {
		assert.Equal(t, pe.Status == properties.PseudoRefused, pe.Why != "", name)
	}
}
