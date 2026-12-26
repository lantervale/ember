//go:build chrome

package chrome

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// SystemPath is the Chrome installed on macOS.
const SystemPath = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"

// Path is the Chrome the tests run: EMBER_CHROME, else the pinned Chrome for
// Testing task chrome fetched, else the system's.
func Path() string {
	return PathIn(os.Getenv("EMBER_CHROME"), filepath.Join(PinFolder(), "lib"), runtime.GOOS, runtime.GOARCH)
}

// PathIn is Path where EMBER_CHROME is named and task chrome fetches into lib.
func PathIn(named, lib, goos, goarch string) string {
	if named != "" {
		return named
	}
	if p := PinnedIn(lib, goos, goarch); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return SystemPath
}

// PinnedIn is where fetch.sh puts the pinned Chrome's executable under
// lib for goos and goarch, empty where Chrome for Testing has no build.
func PinnedIn(lib, goos, goarch string) string {
	var platform, exe string
	switch goos + "-" + goarch {
	case "darwin-arm64", "darwin-amd64":
		platform = map[string]string{"arm64": "mac-arm64", "amd64": "mac-x64"}[goarch]
		exe = "Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing"
	case "linux-amd64":
		platform, exe = "linux64", "chrome"
	case "windows-amd64", "windows-386":
		platform = map[string]string{"amd64": "win64", "386": "win32"}[goarch]
		exe = "chrome.exe"
	default:
		return ""
	}
	return filepath.Join(lib, PinnedVersion(), "chrome-"+platform, filepath.FromSlash(exe))
}

// PinFolder is where the pin is, its VERSION and MD5SUMS and what task chrome fetches:
// ui/internal/chrome, the folder the comparisons left for internal/uichrome.
func PinFolder() string {
	_, file, _, _ := runtime.Caller(0)
	module := filepath.Dir(filepath.Dir(filepath.Dir(file)))

	return filepath.Join(module, "ui", "internal", "chrome")
}

// PinnedVersion is the Chrome for Testing version CI checks ember against, which
// task chrome fetches.
//
//nolint:gochecknoglobals // read once
var PinnedVersion = sync.OnceValue(func() string {
	version, err := os.ReadFile(filepath.Join(PinFolder(), "VERSION"))
	if err != nil {
		panic(fmt.Sprintf("chrome: no pinned version: %v", err))
	}

	return strings.TrimSpace(string(version))
})

// PinnedName is what the pinned build says of itself.
func PinnedName() string { return "Google Chrome for Testing " + PinnedVersion() }

// Told is the name and the version the Chrome at exe says it has, and whether it
// is the pinned build: its --version says so, or, on Windows, where it prints
// nothing, the folder of its resources beside it is named by the version.
func Told(exe string) (string, bool, error) {
	version := PinnedVersion()
	if info, err := os.Stat(filepath.Join(filepath.Dir(exe), version)); err == nil && info.IsDir() {
		return PinnedName(), true, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, exe, "--version").Output()
	if err != nil {
		return "", false, fmt.Errorf("chrome: %s --version: %w", exe, err)
	}

	name := strings.TrimSpace(string(out))
	isPinned := strings.Contains(name, "Chrome for Testing ") && slices.Contains(strings.Fields(name), version)

	return name, isPinned, nil
}
