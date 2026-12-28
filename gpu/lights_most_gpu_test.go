//go:build gpu

package gpu //nolint:testpackage // white-box: gives the renderer the room of a smaller device

import (
	stdcolor "image/color"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/twod/light"
)

func holding(most int) *webgpu2D {
	r := &webgpu2D{}
	r.lights.most = most

	return r
}

func smallLight(x float32) *light.Light {
	return light.NewPoint(40, color.White, light.Falloff(1), light.At(x, 0))
}

func TestADeviceWithRoomForFewerLightsDrawsThemTheSame(t *testing.T) {
	lights := func() twod.Entity { return twod.NewLayer(1).Add(smallLight(0), smallLight(60)) }
	pillar := func() twod.Entity {
		white := filled(4, 10, stdcolor.RGBA{255, 255, 255, 255})

		return twod.NewSprite(white, twod.At(-75, 0), light.Silhouette())
	}

	desktop := litBy(t, holding(256), nil, lights(), pillar())
	bare := litBy(t, holding(256), nil, lights())
	phone := litBy(t, holding(128), nil, lights(), pillar())

	assert.False(t, slices.Equal(bare.Pix, desktop.Pix), "the pillar's shadow shows")
	assert.True(t, slices.Equal(desktop.Pix, phone.Pix), "not a byte differs")
	assert.Greater(t, at(phone, 60, 0), uint8(250), "the third light shines")
}

func TestLightsPastWhatTheDeviceHoldsAreLeftOutAndTheProgramTold(t *testing.T) {
	r := holding(2)

	drawn := litBy(t, r, nil, twod.NewLayer(1).Add(smallLight(0), smallLight(80)))

	assert.Greater(t, at(drawn, -60, 0), uint8(250), "the first light shines")
	assert.Less(t, at(drawn, 95, 0), uint8(5), "the third is left out")
	assert.True(t, r.lights.toldMost)
}
