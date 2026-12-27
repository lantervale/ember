package wgpulib_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/wgpulib"
)

func TestEachVersionAndSystemHasAFolderOfItsOwn(t *testing.T) {
	file, err := wgpulib.Path("windows", "arm64")

	require.NoError(t, err)
	want := filepath.Join("ember", "wgpu-native", wgpulib.Version, "windows-arm64", "wgpu_native.dll")
	assert.True(t, strings.HasSuffix(file, want), "%s, want …%s", file, want)
}

// Every program made with ember links the binding, and none but ember's tools downloads.
func TestTheBindingLinksNoWebClient(t *testing.T) {
	built, err := exec.CommandContext(t.Context(), "go", "list", "-deps", "../wgpu").CombinedOutput()

	require.NoError(t, err, string(built))
	packages := strings.Fields(string(built))
	assert.Contains(t, packages, "github.com/lantervale/ember/internal/wgpulib")
	assert.NotContains(t, packages, "net/http")
}
