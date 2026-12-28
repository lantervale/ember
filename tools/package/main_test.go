package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAProgramIsNamedAfterItsFolder(t *testing.T) {
	t.Chdir(folderOf(t, "My Notes"))

	o, err := asked(nil)

	require.NoError(t, err)
	assert.Equal(t, order{
		program: ".",
		name:    "My Notes",
		into:    "dist",
		version: "0.0.0",
		arch:    runtime.GOARCH,
	}, o)
	assert.Equal(t, "my-notes", identifier(o.name))
}

func TestTheOptionsNameTheApp(t *testing.T) {
	o, err := asked([]string{
		"-name", "Notes",
		"-id", "com.example.notes",
		"-version", "1.2",
		"-arch", "amd64",
		"-into", "out",
		"./cmd/notes",
	})

	require.NoError(t, err)
	assert.Equal(t, order{
		program: "./cmd/notes",
		name:    "Notes",
		into:    "out",
		id:      "com.example.notes",
		version: "1.2",
		arch:    "amd64",
	}, o)
}

func TestWhatCannotBeMadeIsRefusedFirst(t *testing.T) {
	for says, args := range map[string][]string{
		"no name for a program: give one with -name":     {"-name", "a/b"},
		"such as com.example.notes with -id":             {"-id", "notes"},
		"such as 1.2.0 with -version":                    {"-version", "1.x"},
		"-arch is arm64 or amd64":                        {"-arch", "riscv64"},
		"one program at a time":                          {"./a", "./b"},
		"-version is for an app: leave it out with -web": {"-web", "-version", "1.2"},
	} {
		t.Run(says, func(t *testing.T) {
			err := run(t.Context(), &bytes.Buffer{}, "darwin", args)

			assert.ErrorContains(t, err, says)
		})
	}
}

func TestAnotherSystemIsToldWhatToGive(t *testing.T) {
	err := run(t.Context(), &bytes.Buffer{}, "windows", nil)

	require.ErrorContains(t, err, "wgpu_native.dll")
	assert.ErrorContains(t, err, "go run github.com/lantervale/ember/tools/wgpu")
}

func TestTheNameIsWrittenAsXML(t *testing.T) {
	file := filepath.Join(t.TempDir(), "Info.plist")
	a := app{name: "Salt & <Sea>", id: "com.example.salt", version: "1.0"}

	require.NoError(t, a.writeProperties(file))

	text, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Contains(t, string(text), "<string>Salt &amp; &lt;Sea&gt;</string>")
	assert.Contains(t, string(text), "<key>LSMinimumSystemVersion</key><string>11.0</string>")
}

func TestAPackageThatIsNoProgramIsRefusedAndNothingIsLeft(t *testing.T) {
	folder := folderOf(t, "lib")
	require.NoError(t, os.WriteFile(filepath.Join(folder, "go.mod"), []byte("module example.com/lib\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "lib.go"), []byte("package lib\n"), 0o600))
	t.Chdir(folder)
	t.Setenv("GOWORK", "off")
	a := app{program: ".", name: "lib", arch: "arm64"}

	_, err := a.make(t.Context(), "dist")

	require.ErrorContains(t, err, "holds the package lib, no program")
	left, err := os.ReadDir("dist")
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestAFileThatNeedsALaterMacOSIsRefused(t *testing.T) {
	older := machoFor(t, buildVersionCommand, versionOf(11, 0))
	first := machoFor(t, versionMinCommand, versionOf(10, 15))
	later := machoFor(t, buildVersionCommand, versionOf(13, 3))

	require.NoError(t, runsOnOldest(older, first))
	assert.ErrorContains(t, runsOnOldest(older, later), "needs macOS 13.3, later than 11.0")
}

func folderOf(t *testing.T, name string) string {
	t.Helper()
	folder := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.Mkdir(folder, 0o750))

	return folder
}

// machoFor is a file of nothing but the load command that says it needs version.
func machoFor(t *testing.T, command, version uint32) string {
	t.Helper()
	const (
		magic64   = 0xfeedfacf
		arm64     = 0x0100000c
		execute   = 2
		size      = 24
		macOS     = 1
		noFlags   = 0
		unusedSDK = 0
	)
	header := []uint32{magic64, arm64, 0, execute, 1, size, noFlags, 0}
	load := []uint32{command, size, macOS, version, unusedSDK, 0}
	if command == versionMinCommand {
		load = []uint32{command, size, version, unusedSDK, 0, 0}
	}

	var data bytes.Buffer
	require.NoError(t, binary.Write(&data, binary.LittleEndian, append(header, load...)))
	file := filepath.Join(t.TempDir(), "program")
	require.NoError(t, os.WriteFile(file, data.Bytes(), 0o600))

	return file
}
