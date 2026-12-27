//go:build !js

package desktop

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wgpulib"
)

func TestAMissingLibrarySaysHowToFetchIt(t *testing.T) {
	missing := fmt.Errorf("%w: no libwgpu_native.so", wgpu.ErrNoLibrary)

	err := noLibrary(missing)

	require.ErrorIs(t, err, missing)
	assert.Contains(t, err.Error(), wgpulib.Command)
	assert.Contains(t, err.Error(), "installing it again puts it back")
}

func TestALibraryThatDoesNotOpenIsNotSaidMissing(t *testing.T) {
	broken := errors.New("wgpu: not a mach-o file")

	err := noLibrary(broken)

	require.ErrorIs(t, err, broken)
	assert.NotContains(t, err.Error(), wgpulib.Command, "fetching it again would find it there")
}
