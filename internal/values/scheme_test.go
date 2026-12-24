package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/values"
)

func TestTheSideOfASchemeIsFoundThroughNestedPairs(t *testing.T) {
	t.Parallel()
	red, blue := values.Current{}, values.System{}
	nested := values.LightDark{Light: red, Dark: values.LightDark{Light: red, Dark: blue}}

	assert.Equal(t, values.Expr(red), values.SideOfScheme(nested, false))
	assert.Equal(t, values.Expr(blue), values.SideOfScheme(nested, true))
	assert.Equal(t, values.Expr(blue), values.SideOfScheme(blue, false), "no pair")
}

func TestALinearColourIsEncodedWithItsAlpha(t *testing.T) {
	t.Parallel()

	got := values.SRGBOf(color.Color{R: 1, G: 0, B: 0, A: 0.5})

	assert.InDelta(t, 1, got.R, 1e-6)
	assert.InDelta(t, 0, got.G, 1e-6)
	assert.InDelta(t, 0.5, got.A, 1e-6)
}
