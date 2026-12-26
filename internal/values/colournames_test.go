package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/values"
)

func TestTheHueMethodsAreNamedInTheirOrder(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []string{"shorter", "longer", "increasing", "decreasing"}, values.HueMethodNames[:])
	assert.Equal(t, "shorter", values.HueMethodNames[values.HueShorter])
}

func TestEverySpaceOfColorIsNamedAndNoOther(t *testing.T) {
	t.Parallel()

	named := map[values.Space]string{
		values.SRGB:            "srgb",
		values.SRGBLinear:      "srgb-linear",
		values.DisplayP3:       "display-p3",
		values.DisplayP3Linear: "display-p3-linear",
		values.A98:             "a98-rgb",
		values.ProPhoto:        "prophoto-rgb",
		values.Rec2020:         "rec2020",
		values.XYZD50:          "xyz-d50",
		values.XYZD65:          "xyz-d65",
		values.Lab:             "",
		values.LCH:             "",
		values.Oklab:           "",
		values.Oklch:           "",
		values.HSL:             "",
		values.HWB:             "",
	}

	for space, want := range named {
		if int(space) >= len(values.SpaceNames) {
			assert.Empty(t, want, "a space written by its own function stands past the table")

			continue
		}
		assert.Equal(t, want, values.SpaceNames[space])
	}
}
