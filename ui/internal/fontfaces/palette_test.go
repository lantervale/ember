package fontfaces_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/fontfaces"
)

func TestAPaletteIsOfItsFamiliesInAnyCase(t *testing.T) {
	palette := fontfaces.Palette{Name: "--blue", Families: []string{"Layered", "Two Words"}}

	assert.True(t, palette.For("layered"))
	assert.True(t, palette.For("Two Words"))
	assert.False(t, palette.For("Other"))
	assert.False(t, fontfaces.Palette{Name: "--blue"}.For(""))
}
