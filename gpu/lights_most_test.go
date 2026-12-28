package gpu //nolint:testpackage // white-box: the lights a device takes

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/errlog"
)

func TestAWindowDrawsAsManyLightsAsTheDeviceBinds(t *testing.T) {
	assert.Equal(t, 256, lightsWithin(64<<10), "a desktop")
	assert.Equal(t, 256, lightsWithin(32<<10), "room for them exactly")
	assert.Equal(t, 128, lightsWithin(16<<10), "Apple's simulator")
	assert.Equal(t, 256, lightsWithin(0), "a device that does not say")
}

func TestTheShadersHoldTheLightsTheDeviceBinds(t *testing.T) {
	for _, src := range []string{lightPictureWGSL, silhouetteMaskWGSL} {
		assert.Equal(t, src, holdingLights(src, 256), "the shader of a desktop is as written")
		assert.Contains(t, holdingLights(src, 128), "array<GPULight, 128>")
		assert.NotContains(t, holdingLights(src, 128), "array<GPULight, 256>")
	}

	assert.Panics(t, func() { holdingLights(sunWGSL, 128) })
}

func TestAProgramIsToldOnceThatLightsAreLeftOut(t *testing.T) {
	read, write, err := os.Pipe()
	require.NoError(t, err)
	was := os.Stderr
	os.Stderr = write
	defer func() { os.Stderr = was }()
	stop := errlog.To(filepath.Join(t.TempDir(), "errors.log"))
	l := &lighting{most: 128}

	l.tellMost()
	l.tellMost()
	stop()
	require.NoError(t, write.Close())

	said, err := io.ReadAll(read)
	require.NoError(t, err)
	assert.Equal(
		t,
		"gpu: a window has more than 128 2D lights, the most this device draws: those after them are left out\n",
		string(said),
	)
}
