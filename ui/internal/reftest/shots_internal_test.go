package reftest

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func TestTheShotsKeyChangesWithChromeTheCheckoutAndWhatIsServed(t *testing.T) {
	key := ShotsKey(146, "abc", "served")
	if key != ShotsKey(146, "abc", "served") {
		t.Error("the same Chrome, checkout and pages give another key")
	}
	for name, other := range map[string]string{
		"Chrome":   ShotsKey(147, "abc", "served"),
		"checkout": ShotsKey(146, "abd", "served"),
		"served":   ShotsKey(146, "abc", "other"),
	} {
		if other == key {
			t.Errorf("another %s keeps the key", name)
		}
	}
	if ShotsKey(146, "unknown", "served") != "" {
		t.Error("a checkout of unknown commit has a key")
	}
}

func TestServedIsTheSameEachTime(t *testing.T) {
	first := Served()
	if first == "" || first != Served() {
		t.Errorf("Served is %q, then %q", first, Served())
	}
}

func TestAShotIsMissedThenKept(t *testing.T) {
	dir := t.TempDir()
	shots := Shots{Dir: dir, Key: ShotsKey(146, "abc", "served")}
	const test = "css/css-demo/green.html"
	if _, ok := shots.Get(test); ok {
		t.Fatal("a shot before any was kept")
	}
	pic := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	pic.Set(1, 0, color.NRGBA{G: 255, A: 255})
	if err := shots.Put(test, pic); err != nil {
		t.Fatal(err)
	}
	got, ok := shots.Get(test)
	if !ok {
		t.Fatal("the shot kept is missed")
	}
	if got.Bounds() != pic.Bounds() || got.At(1, 0) != pic.At(1, 0) {
		t.Errorf("the shot came back as %v", got.At(1, 0))
	}
	other := Shots{Dir: dir, Key: ShotsKey(147, "abc", "served")}
	if _, found := other.Get(test); found {
		t.Error("another key finds the shot")
	}
}

func TestShotsWithoutAKeyKeepNothing(t *testing.T) {
	shots := Shots{Dir: t.TempDir()}
	if err := shots.Put("a.html", image.NewNRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	if _, ok := shots.Get("a.html"); ok {
		t.Error("a shot kept without a key")
	}
}

// Chrome's pictures are kept in .chrome/shots at ember's root, whichever
// folder of it the test runs from, unless EMBER_REFTEST_SHOTS names
// another folder; a folder of another module has no such root.
func TestTheShotsAreKeptAtEmbersRoot(t *testing.T) {
	root := t.TempDir()
	mod := []byte("module github.com/lantervale/ember\n\ngo 1.27.0\n")
	if err := os.WriteFile(filepath.Join(root, "go.mod"), mod, 0o600); err != nil {
		t.Fatal(err)
	}
	deep := filepath.Join(root, "ui", "internal", "reftest")
	if err := os.MkdirAll(deep, 0o700); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ShotsDir)

	for _, from := range []string{root, deep} {
		got, err := ShotsFolder("", from)
		if err != nil || got != want {
			t.Errorf("from %s: %q, %v; want %q", from, got, err, want)
		}
	}
	if got, err := ShotsFolder("/elsewhere/shots", deep); err != nil || got != "/elsewhere/shots" {
		t.Errorf("EMBER_REFTEST_SHOTS set: %q, %v", got, err)
	}
	other := t.TempDir()
	otherMod := []byte("module example.com/other\n")
	if err := os.WriteFile(filepath.Join(other, "go.mod"), otherMod, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := ShotsFolder("", other); err == nil {
		t.Errorf("a folder of another module found ember's root: %q", got)
	}
}
