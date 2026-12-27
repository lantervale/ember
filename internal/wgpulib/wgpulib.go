// Package wgpulib knows wgpu-native, the graphics library a windowed
// program loads as it starts: the version ember is written for, the file
// each system names it by, and the folder of the user's own caches where
// go run finds it, whatever program it runs.
package wgpulib

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
)

// Command is what fetches the library, run in the folder of a program that uses ember.
const Command = "go run github.com/lantervale/ember/tools/wgpu"

// maxArchive is more than any archive of wgpu-native weighs, the largest being 17 MB.
const maxArchive = 128 << 20

// ErrNoBuild is returned for a system wgpu-native has no build for.
var ErrNoBuild = errors.New("wgpu-native has no build for this system")

// Archive is the build of wgpu-native for one system.
type Archive struct {
	Name   string
	SHA256 string
}

// Release is a version of wgpu-native, where it is downloaded from, and its archives by
// system, "darwin-arm64" for instance.
type Release struct {
	Host     string
	Version  string
	Archives map[string]Archive
}

// Pinned is the release ember is written for, as internal/wgpu/include/VERSION names it.
func Pinned() Release {
	return Release{
		Host:    "https://github.com/gfx-rs/wgpu-native/releases/download",
		Version: "v29.0.0.0",
		Archives: map[string]Archive{
			"darwin-arm64": {
				Name:   "wgpu-macos-aarch64-release.zip",
				SHA256: "e3e3f6144f9b197b8199681e956391631cfc6d1cef057a1e8c5a1c6aedef5054",
			},
			"darwin-amd64": {
				Name:   "wgpu-macos-x86_64-release.zip",
				SHA256: "8201b3b9c05c395b9d3c8bb37d965c0c47c5e53a2e251cf6af04356f01e6c81a",
			},
			"linux-arm64": {
				Name:   "wgpu-linux-aarch64-release.zip",
				SHA256: "d763c855a15ab77d43638769514e4cb24b2ab025928160ffbd8b791b1d5a083f",
			},
			"linux-amd64": {
				Name:   "wgpu-linux-x86_64-release.zip",
				SHA256: "cf614af80f23c6364a13f6569e7ae4ca7367ebf6062e3d3d6e80e205264636b4",
			},
			"windows-arm64": {
				Name:   "wgpu-windows-aarch64-msvc-release.zip",
				SHA256: "f0f131424903b827378f242ff5f4652d075376461603ef6ca3a6d2b4199d4fb8",
			},
			"windows-amd64": {
				Name:   "wgpu-windows-x86_64-gnu-release.zip",
				SHA256: "a42357359100682b195550d6a7d2fad44415e1f4770b22ef1acb73e7b2039ae5",
			},
		},
	}
}

// Name is the library's file on goos.
func Name(goos string) string {
	switch goos {
	case "windows":
		return "wgpu_native.dll"
	case "darwin":
		return "libwgpu_native.dylib"
	}
	return "libwgpu_native.so"
}

// Path is where the pinned library stands among the user's caches once Command has fetched
// it. Each version has a folder of its own, so two programs can use two versions of ember.
func Path(goos, goarch string) (string, error) {
	caches, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return Pinned().PathIn(caches, goos, goarch), nil
}

// PathIn is where r's library stands in caches.
func (r Release) PathIn(caches, goos, goarch string) string {
	return filepath.Join(caches, "ember", "wgpu-native", r.Version, goos+"-"+goarch, Name(goos))
}

// Fetch downloads r's library for a system and writes it to file. An archive that is not the
// one r names by its checksum is refused, and file is left as it was.
func (r Release) Fetch(ctx context.Context, file, goos, goarch string) error {
	archive, ok := r.Archives[goos+"-"+goarch]
	if !ok {
		return fmt.Errorf("%w: %s-%s", ErrNoBuild, goos, goarch)
	}

	address := r.Host + "/" + r.Version + "/" + archive.Name
	data, err := download(ctx, address)
	if err != nil {
		return err
	}

	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != archive.SHA256 {
		return fmt.Errorf("%s is not the archive ember expects: its SHA-256 is %s, not %s", address, got, archive.SHA256)
	}

	library, err := unpack(data, Name(goos))
	if err != nil {
		return fmt.Errorf("%s: %w", address, err)
	}
	return write(file, library)
}

func download(ctx context.Context, address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answers %s", address, res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, maxArchive))
}

// unpack is the content of the file called name, in whichever folder of the archive.
func unpack(archive []byte, name string) ([]byte, error) {
	files, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, err
	}
	for _, f := range files.File {
		if path.Base(f.Name) != name {
			continue
		}
		return read(f)
	}
	return nil, fmt.Errorf("no %s in it", name)
}

func read(f *zip.File) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()

	return io.ReadAll(r)
}

// write puts data at file in one move, so that a program starting meanwhile never opens half
// a library.
func write(file string, data []byte) error {
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	part, err := os.CreateTemp(dir, "fetched-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(part.Name()) }()

	_, err = part.Write(data)
	if err = errors.Join(err, part.Close()); err != nil {
		return err
	}
	return os.Rename(part.Name(), file)
}
