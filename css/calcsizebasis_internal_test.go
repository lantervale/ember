package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

func calcSizeOf(t *testing.T, value string) computed.Length {
	t.Helper()

	return resolvedOn(t, cascade.Element{}, "height: "+value).Size.Height
}

func TestACalcSizeKeepsItsBasis(t *testing.T) {
	auto := computed.Length{Kind: computed.Auto, Sized: true, Scale: 1}
	half := computed.Length{Kind: computed.Fixed, Sized: true, Percent: 50, IsPercent: true}
	fifty := computed.Length{Kind: computed.Fixed, Sized: true, Px: 50}

	assert.Equal(t, auto, calcSizeOf(t, "calc-size(auto, size)"))
	assert.Equal(t, half, calcSizeOf(t, "calc-size(50%, size)"))
	assert.Equal(t, fifty, calcSizeOf(t, "calc-size(50px, size)"))
}
