//go:build !js

package wgpu //nolint:testpackage // white-box: reaches the binding's unexported handles

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/wgpulib"
)

func TestTheLibraryIsLookedForWhereTaskWgpuPutsIt(t *testing.T) {
	t.Setenv(LibraryEnv, "/somewhere/libwgpu.dylib")
	got := candidatesFor("linux", "/games/survivors/survivors")
	beside := filepath.FromSlash("/games/survivors/libwgpu_native.so")
	if len(got) != 4 || got[0] != "/somewhere/libwgpu.dylib" || got[1] != beside {
		t.Fatalf("the env first, then beside the executable, the source tree, the caches: %v", got)
	}
	want := filepath.Join("internal", "wgpu", "lib", runtime.GOOS+"-"+runtime.GOARCH, libraryName())
	if !strings.HasSuffix(got[2], want) {
		t.Fatalf("task wgpu's folder: %s, want …%s", got[2], want)
	}
	fetched, err := wgpulib.Path("linux", runtime.GOARCH)
	if err != nil || got[3] != fetched {
		t.Fatalf("tools/wgpu's folder: %s, want %s (%v)", got[3], fetched, err)
	}
}

func TestAMacAppFindsTheLibraryInItsFrameworks(t *testing.T) {
	t.Setenv(LibraryEnv, "")
	got := candidatesFor("darwin", "/Applications/Survivors.app/Contents/MacOS/survivors")
	if len(got) != 4 || got[0] != filepath.FromSlash("/Applications/Survivors.app/Contents/MacOS/libwgpu_native.dylib") ||
		got[1] != filepath.FromSlash("/Applications/Survivors.app/Contents/Frameworks/libwgpu_native.dylib") {
		t.Fatalf("beside the executable, then the app's Frameworks: %v", got)
	}
	if win := candidatesFor(
		"windows",
		`C:\Games\survivors.exe`,
	); len(win) != 3 ||
		!strings.HasSuffix(win[0], "wgpu_native.dll") {
		t.Fatalf("Windows looks beside the exe: %v", win)
	}
}
