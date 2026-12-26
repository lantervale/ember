package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

func TestCalcSizeComputes(t *testing.T) {
	style := resolvedOn(t, cascade.Element{}, "height: calc-size(calc-size(auto, size + 10px), size * 0.5 + 4px)")

	assert.Equal(t, computed.Length{Kind: computed.Auto, Sized: true, Scale: 0.5, Px: 9}, style.Size.Height)
}
