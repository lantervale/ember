// Package wgpulib knows wgpu-native, the graphics library a windowed
// program loads as it starts: the version ember is written for, the file
// each system names it by, and the folder of the user's own caches where
// go run finds it, whatever program it runs. Every program links it, so
// what downloads the library is in tools/wgpu.
package wgpulib

import (
	"os"
	"path/filepath"
)

// Command is what fetches the library, run in the folder of a program that uses ember.
const Command = "go run github.com/lantervale/ember/tools/wgpu"

// Version is the version ember is written for, as internal/wgpu/include/VERSION names it.
const Version = "v29.0.0.0"

// Name is the library's file on goos.
func Name(goos string) string {
	switch goos {
	case "windows":
		return "wgpu_native.dll"
	case "darwin", "ios":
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
	return filepath.Join(caches, "ember", "wgpu-native", Version, goos+"-"+goarch, Name(goos)), nil
}
