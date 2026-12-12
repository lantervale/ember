//go:build darwin

package desktop //nolint:testpackage // white-box: reads the shell's tags without AppKit

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
)

func TestAChosenTagFindsItsMenusItem(t *testing.T) {
	forge := menu.NewItem("Show the forge")
	quit := menu.NewItem("Quit")
	s, isAppKit := systemShell().(*darwinShell)
	if !isAppKit {
		t.Fatal("macOS's shell is AppKit's")
	}
	s.menus[dockOwner] = &macMenus{tags: []chosen{{item: forge}}}
	s.menus[2] = &macMenus{tags: []chosen{{item: forge}, {item: quit}}}

	if got, ok := s.itemOf(2*menuSpan + 1); !ok || got != quit {
		t.Fatalf("the second item of the second tray's menu: %v %v", got, ok)
	}

	if got, ok := s.itemOf(dockOwner*menuSpan + 0); !ok || got != forge {
		t.Fatalf("the Dock menu's item: %v %v", got, ok)
	}

	for _, gone := range []int{3 * menuSpan, 2*menuSpan + 2} {
		if _, ok := s.itemOf(gone); ok {
			t.Errorf("tag %d: no menu holds it now", gone)
		}
	}
}

func TestATraysIconGoesAsPNG(t *testing.T) {
	icon := image.NewRGBA(image.Rect(0, 0, 4, 2))
	icon.Set(1, 1, color.RGBA{R: 255, A: 255})

	encoded := pngOf(platform.NewTray(platform.TrayIcon(icon)))
	decoded, err := png.Decode(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}

	r, g, b, a := decoded.At(1, 1).RGBA()
	wantR, wantG, wantB, wantA := icon.At(1, 1).RGBA()
	same := r == wantR && g == wantG && b == wantB && a == wantA
	if decoded.Bounds() != icon.Bounds() || !same {
		t.Fatal("the picture comes back as it was")
	}

	if pngOf(platform.NewTray()) != nil {
		t.Fatal("no icon, no picture")
	}
}
