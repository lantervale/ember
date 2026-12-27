//go:build !js

package wgpu_test

import (
	"archive/zip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tools are the commands fetch.sh runs besides the ones that unzip.
func tools() []string {
	return []string{"sh", "curl", "find", "head", "mktemp", "tr", "cp", "mkdir", "rm", "dirname"}
}

// The fetch script, run on a fake wgpu-native release served from a
// folder, unzips it with unzip, else with Windows' own tar by its path,
// else with the tar on PATH: on a Windows runner the tar on PATH is GNU's,
// which reads no zip (issue #566).
func TestTaskWgpuUnzipsWithUnzipElseWindowsTarByItsPathElseTheTarOnPath(t *testing.T) {
	needsTools(t)
	for _, c := range []struct {
		name            string
		unzip, windows  bool
		tarOnPathUnzips bool
		want            string
	}{
		{"unzip on PATH", true, true, false, "unzip"},
		{"no unzip, Windows' tar by its path", false, true, false, "windows"},
		{"no unzip, no Windows, the tar on PATH", false, false, true, "tar"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := newMachine(t, c.unzip, c.windows, c.tarOnPathUnzips)
			out, err := m.fetch("windows", "amd64")
			require.NoError(t, err, out)
			lib := filepath.Join(m.into, "windows-amd64", "wgpu_native.dll")
			data, err := os.ReadFile(lib)
			require.NoError(t, err, out)
			assert.Equal(t, "the library\n", string(data))
			assert.Equal(t, c.want, m.unzippedBy(), out)
		})
	}
}

// The iOS simulator's library is its own build, for GOOS=ios all the
// same: fetch.sh takes "iossimulator" as the os and fills a folder of
// that name, which the binding reads in the simulator.
func TestTaskWgpuFetchesTheSimulatorsLibraryIntoItsOwnFolder(t *testing.T) {
	needsTools(t)
	m := newMachine(t, true, false, false)

	out, err := m.fetch("iossimulator", "arm64")

	require.NoError(t, err, out)
	lib := filepath.Join(m.into, "iossimulator-arm64", "libwgpu_native.dylib")
	data, err := os.ReadFile(lib)
	require.NoError(t, err, out)
	assert.Equal(t, "the simulator's library\n", string(data))
}

// needsTools skips the test on a machine without fetch.sh's tools or unzip.
func needsTools(t *testing.T) {
	t.Helper()
	for _, tool := range tools() {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("no %s", tool)
		}
	}
	if _, err := exec.LookPath("unzip"); err != nil {
		t.Skip("no unzip")
	}
}

// machine is a PATH of fetch.sh's tools, a release folder and a Windows
// root, built for one run of the script.
type machine struct {
	t    *testing.T
	bin  string
	root string
	into string
	base string
	log  string
}

func newMachine(t *testing.T, unzip, windows, tarOnPathUnzips bool) *machine {
	t.Helper()
	dir := t.TempDir()
	m := &machine{
		t:    t,
		bin:  filepath.Join(dir, "bin"),
		root: filepath.Join(dir, "Windows"),
		into: filepath.Join(dir, "lib"),
		log:  filepath.Join(dir, "unzipped-by"),
	}
	require.NoError(t, os.MkdirAll(m.bin, 0o750))
	for _, tool := range tools() {
		m.link(tool)
	}
	if unzip {
		m.link("unzip")
	}
	if windows {
		m.fakeTar(filepath.Join(m.root, "System32", "tar.exe"), "windows", true)
	}
	m.fakeTar(filepath.Join(m.bin, "tar"), "tar", tarOnPathUnzips)

	host := filepath.Join(dir, "releases")
	version := pinnedVersion(t)
	fakeRelease(
		t,
		filepath.Join(host, version, "wgpu-windows-x86_64-gnu-release.zip"),
		"lib/wgpu_native.dll",
		"the library\n",
	)
	fakeRelease(
		t,
		filepath.Join(host, version, "wgpu-ios-aarch64-simulator-release.zip"),
		"lib/libwgpu_native.dylib",
		"the simulator's library\n",
	)
	m.base = (&url.URL{Scheme: "file", Path: filepath.ToSlash(host)}).String()
	return m
}

// link puts the real tool on the machine's PATH.
func (m *machine) link(tool string) {
	m.t.Helper()
	found, err := exec.LookPath(tool)
	require.NoError(m.t, err)
	require.NoError(m.t, os.Symlink(found, filepath.Join(m.bin, tool)))
}

// fakeTar writes a tar at path that logs its name, then unzips as bsdtar
// does, or fails as GNU tar does on a zip.
func (m *machine) fakeTar(path, name string, unzips bool) {
	m.t.Helper()
	unzip, err := exec.LookPath("unzip")
	require.NoError(m.t, err)
	script := "#!/bin/sh\n" +
		"printf '%s\\n' '" + name + "' >> '" + m.log + "'\n"
	if unzips {
		script += "exec '" + unzip + "' -q -o \"$2\" -d \"$4\"\n"
	} else {
		script += "echo 'tar: This does not look like a tar archive' >&2\nexit 1\n"
	}
	require.NoError(m.t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(m.t, os.WriteFile(path, []byte(script), 0o700))
}

// fetch runs fetch.sh for goos-goarch on the machine.
func (m *machine) fetch(goos, goarch string) (string, error) {
	cmd := exec.Command("sh", filepath.Join("scripts", "fetch.sh"), goos, goarch)
	cmd.Env = []string{
		"PATH=" + m.bin,
		"HOME=" + m.t.TempDir(),
		"TMPDIR=" + m.t.TempDir(),
		"SYSTEMROOT=" + m.root,
		"EMBER_WGPU_RELEASES=" + m.base,
		"EMBER_WGPU_FETCH_INTO=" + m.into,
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// unzippedBy is which tool unzipped the release: the fake tars log their
// name, unzip logs nothing.
func (m *machine) unzippedBy() string {
	data, err := os.ReadFile(m.log)
	if os.IsNotExist(err) {
		return "unzip"
	}
	require.NoError(m.t, err)
	return strings.TrimSpace(string(data))
}

func pinnedVersion(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("include", "VERSION"))
	require.NoError(t, err)
	return strings.TrimSpace(string(data))
}

// fakeRelease writes a release zip at path holding one member, the library.
func fakeRelease(t *testing.T, path, member, library string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	f, err := os.Create(path)
	require.NoError(t, err)
	z := zip.NewWriter(f)
	w, err := z.Create(member)
	require.NoError(t, err)
	_, err = w.Write([]byte(library))
	require.NoError(t, err)
	require.NoError(t, z.Close())
	require.NoError(t, f.Close())
}
