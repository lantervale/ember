package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/values"
)

func TestASystemColourHasAColourInEachScheme(t *testing.T) {
	canvas, known := values.SystemColour("canvas")

	require.True(t, known)
	assert.Equal(t, values.Color{R: 1, G: 1, B: 1, A: 1}, canvas.Light)
	assert.InDelta(t, 18.0/255, canvas.Dark.R, 1e-9)
}

func TestASystemColourIsNamedByTheFirstOfThoseAlike(t *testing.T) {
	names := map[string]string{
		"canvas":     "canvas",
		"canvastext": "canvastext",
		"window":     "canvas",
		"windowtext": "canvastext",
		"threedface": "buttonface",
		"linktext":   "linktext",
	}
	for name, want := range names {
		colour, _ := values.SystemColour(name)

		assert.Equal(t, want, colour.Name(), name)
	}
	assert.Empty(t, values.System{}.Name())
}

func TestNoSystemColourHasAnotherName(t *testing.T) {
	_, known := values.SystemColour("teal")

	assert.False(t, known)
}
