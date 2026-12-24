package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/values"
)

func TestAPlainColourIsDeclaredUnderTheNameItHas(t *testing.T) {
	t.Parallel()
	half := 128.0 / values.RGBScale
	grey := values.Colour{Ch: [3]float64{half, half, half}, Alpha: 1}

	named := values.ColourValue{
		Kind:  values.ColourPlain,
		Plain: grey,
		Name:  "gray",
	}
	unnamed := values.ColourValue{
		Kind:  values.ColourPlain,
		Plain: grey,
	}

	read, valid := readColourValue(false)(componentsOf("Gray")[0])

	assert.True(t, valid)
	assert.Equal(t, named, read)
	assert.Equal(t, "gray", colourDeclared(named))
	assert.Equal(t, "rgb(128, 128, 128)", colourDeclared(unnamed))
}
