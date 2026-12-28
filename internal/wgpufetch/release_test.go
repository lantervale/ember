package wgpufetch_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/wgpufetch"
)

// released serves one archive that holds file, and is the release that names it.
func released(t *testing.T, file string) wgpufetch.Release {
	t.Helper()
	var zipped bytes.Buffer
	z := zip.NewWriter(&zipped)
	f, err := z.Create("lib/" + file)
	require.NoError(t, err)
	_, err = f.Write([]byte("the library"))
	require.NoError(t, err)
	require.NoError(t, z.Close())

	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/wgpu.zip" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(zipped.Bytes())
	}))
	t.Cleanup(host.Close)

	sum := sha256.Sum256(zipped.Bytes())
	return wgpufetch.Release{
		Host:    host.URL,
		Version: "v1",
		Archives: map[string]wgpufetch.Archive{
			"linux-amd64": {Name: "wgpu.zip", SHA256: hex.EncodeToString(sum[:])},
		},
	}
}

func TestTheLibraryIsFetchedWhereAProgramLooksForIt(t *testing.T) {
	r := released(t, "libwgpu_native.so")
	file := filepath.Join(t.TempDir(), "v1", "libwgpu_native.so")

	require.NoError(t, r.Fetch(t.Context(), file, "linux", "amd64"))

	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "the library", string(data))
	beside, err := os.ReadDir(filepath.Dir(file))
	require.NoError(t, err)
	assert.Len(t, beside, 1, "nothing is left beside it")
}

func TestWhatIsNotTheExpectedLibraryIsRefused(t *testing.T) {
	other := func(change func(*wgpufetch.Archive)) wgpufetch.Release {
		r := released(t, "libwgpu_native.so")
		a := r.Archives["linux-amd64"]
		change(&a)
		r.Archives["linux-amd64"] = a
		return r
	}
	for name, c := range map[string]struct {
		release wgpufetch.Release
		goos    string
		says    string
	}{
		"another archive": {
			other(func(a *wgpufetch.Archive) { a.SHA256 = strings.Repeat("0", 64) }),
			"linux",
			"is not the archive ember expects",
		},
		"an address that is gone": {
			other(func(a *wgpufetch.Archive) { a.Name = "gone.zip" }),
			"linux",
			"answers 404 Not Found",
		},
		"an archive without it": {
			released(t, "readme.txt"),
			"linux",
			"no libwgpu_native.so in it",
		},
		"a system with no build": {
			released(t, "libwgpu_native.so"),
			"plan9",
			"no build for this system: plan9-amd64",
		},
	} {
		t.Run(name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "lib")

			err := c.release.Fetch(t.Context(), file, c.goos, "amd64")

			require.ErrorContains(t, err, c.says)
			assert.NoFileExists(t, file)
		})
	}
}

func TestThePinnedReleaseIsTheOneTheHeadersComeFrom(t *testing.T) {
	version, err := os.ReadFile(filepath.Join("..", "wgpu", "include", "VERSION"))
	require.NoError(t, err)

	r := wgpufetch.Pinned()

	assert.Equal(t, strings.TrimSpace(string(version)), r.Version)
	assert.Len(t, r.Archives, 6)
	for system, a := range r.Archives {
		assert.Len(t, a.SHA256, 64, system)
	}
}
