package look

import (
	"image"
	"image/color"
	_ "image/png" // the pack's pictures
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/games/internal/save"
	"github.com/lantervale/ember/ui"
)

const (
	// pointsPerPixel is the size the pack's pictures are drawn at.
	pointsPerPixel = 2
	// leastContrast is what WCAG asks between a focus indicator and what is beside it.
	leastContrast = 3
)

func TestTheFocusRingShowsInTheMenu(t *testing.T) {
	doc := HUD()
	win := Window("test")
	win.Add(doc)
	w := ember.New()
	w.AddEntities(win)
	menu := NewMenu(doc, Hooks{Data: func() *save.Data { return &save.Data{} }})
	menu.showOptions()
	w.RunFrames(2)

	controls := map[string]*ui.Node{
		"button": menu.toggle,
		"slider": menu.musicSlider,
	}
	for name, control := range controls {
		doc.Focus(control)
		w.RunFrames(2)
		if shown := computed(t, doc, control, "outline-style"); shown != "solid" {
			t.Fatalf("the focused %s has an outline %q, want a solid one", name, shown)
		}

		ring := hex(t, computed(t, doc, control, "outline-color"))
		beside := roundTheRing(t, doc, control)
		if got := contrast(ring, beside); got < leastContrast {
			t.Errorf("the %s's ring has a contrast of %.1f with what is round it, want %d", name, got, leastContrast)
		}
	}
}

// roundTheRing is the colour just outside control's focus ring: its own frame's for a
// ring drawn inside it, else the dialog's parchment.
func roundTheRing(t *testing.T, doc *ui.Document, control *ui.Node) color.Color {
	t.Helper()

	reach := points(t, doc, control, "outline-width") + points(t, doc, control, "outline-offset")
	if reach < 0 {
		wood := picture(t, "wood.png")
		outside := int(-reach/pointsPerPixel) - 1

		return wood.At(wood.Bounds().Dx()/2, outside)
	}

	plate := picture(t, "plate.png")
	size := plate.Bounds().Size()

	return plate.At(size.X/2, size.Y/2)
}

func computed(t *testing.T, doc *ui.Document, n *ui.Node, property string) string {
	t.Helper()

	value, ok := css.ComputedValue(doc, n, property)
	if !ok {
		t.Fatalf("no computed %s", property)
	}

	return value
}

func points(t *testing.T, doc *ui.Document, n *ui.Node, property string) float64 {
	t.Helper()

	text := strings.TrimSuffix(computed(t, doc, n, property), "px")
	length, err := strconv.ParseFloat(text, 64)
	if err != nil {
		t.Fatal(err)
	}

	return length
}

func hex(t *testing.T, text string) color.Color {
	t.Helper()

	rgb, err := strconv.ParseUint(strings.TrimPrefix(text, "#"), 16, 32)
	if err != nil || len(text) != len("#rrggbb") {
		t.Fatalf("%q is no #rrggbb colour", text)
	}

	return color.RGBA{
		R: uint8(rgb >> 16),
		G: uint8(rgb >> 8),
		B: uint8(rgb),
		A: 255,
	}
}

func picture(t *testing.T, name string) image.Image {
	t.Helper()

	file, err := skin.Open("adventure/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		t.Fatal(err)
	}

	return img
}

// contrast is WCAG's ratio between two colours, from 1 to 21.
func contrast(a, b color.Color) float64 {
	lighter := max(luminance(a), luminance(b))
	darker := min(luminance(a), luminance(b))

	return (lighter + 0.05) / (darker + 0.05)
}

func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()

	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

func linear(channel uint32) float64 {
	v := float64(channel) / math.MaxUint16
	if v <= 0.04045 {
		return v / 12.92
	}

	return math.Pow((v+0.055)/1.055, 2.4)
}
