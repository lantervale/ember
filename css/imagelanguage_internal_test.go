package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The language writes an image's text from the reading of the element's scheme.
func TestAnImagesTextIsWrittenFromTheReadingOfTheScheme(t *testing.T) {
	t.Parallel()
	s := mustImage(t, "linear-gradient(light-dark(red, blue), Canvas)")
	require.NotNil(t, s.Dark, "read in both schemes")
	dark := pageElement{em: 16, dark: true}

	assert.Contains(t, imageTextOf(dark, s), "#ff0000", "the light reading's text")
	assert.Contains(t, imageTextOf(dark, *s.Dark), "#0000ff", "the dark reading's text")
	assert.NotEqual(t, imageTextOf(dark, s), imageTextOf(dark, *s.Dark))
}
