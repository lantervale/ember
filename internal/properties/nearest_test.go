package properties_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/properties"
)

func TestTheNearestNameIsTheOneThatWasMeant(t *testing.T) {
	t.Parallel()

	for written, meant := range map[string]string{
		"widht":           "width",
		"colour":          "color",
		"Opacity":         "opacity",
		"backgroundColor": "background-color",
		"border_radius":   "border-radius",
		"tpo":             "top",
		"none":            "",
		"speed":           "",
		"":                "",
	} {
		assert.Equal(t, meant, properties.Nearest(written), written)
	}
}
