package cascade //nolint:testpackage // reads the package's interpolations

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestAPercentageAndALengthImageWidthInterpolateIntoAMixedOne(t *testing.T) {
	pct := computed.ImageWidth{Kind: computed.WidthPercent, V: 10}
	length := computed.ImageWidth{Kind: computed.WidthLength, V: 20}

	got, ok := imageWidths.lerp(computed.All(pct), computed.All(length), 0.3)

	assert.True(t, ok, "a percentage and a length interpolate")
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthMixed, V: 6, Pct: 7}, got.Top)
}
