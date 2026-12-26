//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"image"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/world"
)

// gradientPage draws a 200×100 page whose body is the background given.
func gradientPage(t *testing.T, background string) *image.RGBA {
	t.Helper()
	return gradientPageWith(t, background, func(*webgpu2D) {})
}

// gradientPageWith is gradientPage with the renderer set up by set first.
func gradientPageWith(t *testing.T, background string, set func(r *webgpu2D)) *image.RGBA {
	t.Helper()
	d := device(t)
	r := &webgpu2D{}
	set(r)
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(200, 100), platform.Background(color.Black))
	doc := usual.Document(css.CSS(
		`html { background: #000; } body { margin: 0; width: 200px; height: 100px; background: ` + background + `; }`,
	))
	win.Add(doc)
	w.AddEntities(win)
	w.RunFrames(2)

	target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
	if err := wgpu.TakeError(); err != nil {
		t.Fatal(err)
	}
	img, err := d.Read(target)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// redNear checks the red at a pixel within a few levels: a pixel reads
// the gradient at its centre, half a pixel from the point asked.
func redNear(t *testing.T, img *image.RGBA, x, y int, want uint8, what string) {
	t.Helper()
	if got := int(img.RGBAAt(x, y).R); got < int(want)-8 || got > int(want)+8 {
		t.Errorf("%s: red %d at (%d, %d), %d wanted", what, got, x, y, want)
	}
}

// A gradient's quad is shaded from its ramp where its line lies under
// each pixel: in encoded sRGB, as Chrome blends it.
func TestAGradientQuadIsShadedFromItsRampAlongItsLine(t *testing.T) {
	img := gradientPage(t, "linear-gradient(to right, #000, #fff)")
	redNear(t, img, 0, 50, 0, "the start")
	redNear(t, img, 100, 50, 128, "half way, encoded 0.5")
	redNear(t, img, 199, 50, 255, "the end")
	redNear(t, img, 100, 5, 128, "the same across the line")

	img = gradientPage(t, "linear-gradient(to right, #00f 50%, #f00 50%)")
	redNear(t, img, 95, 50, 0, "blue before a hard stop")
	redNear(t, img, 105, 50, 255, "red past it")

	img = gradientPage(t, "radial-gradient(circle closest-side at 50px 50px, #fff, #000)")
	redNear(t, img, 50, 50, 255, "the centre")
	redNear(t, img, 50, 25, 128, "half a radius out")
	redNear(t, img, 50, 1, 0, "the edge")
	redNear(t, img, 150, 50, 0, "past the ellipse, the last colour")

	img = gradientPage(t, "conic-gradient(from 0deg at 100px 50px, #000, #fff)")
	redNear(t, img, 100, 5, 0, "up is the start of the turn")
	redNear(t, img, 150, 50, 64, "a quarter turn, encoded 0.25")
	redNear(t, img, 100, 95, 128, "half a turn")
	redNear(t, img, 50, 50, 191, "three quarters")
}

// A pixel at a hard stop takes the colour of the side its centre lies on,
// none between the two, as Chrome draws it.
func TestAHardStopTurnsAtThePixelCentresItPasses(t *testing.T) {
	for _, stop := range []struct {
		at  string
		red int
	}{
		{"50px", 50},
		{"50.3px", 50},
		{"50.6px", 51},
		{"50.95px", 51},
	} {
		img := gradientPage(t, "linear-gradient(to right, #00f "+stop.at+", #f00 "+stop.at+")")
		for x := 48; x < 54; x++ {
			want := uint8(0)
			if x >= stop.red {
				want = 255
			}
			if got := img.RGBAAt(x, 50).R; got != want {
				t.Errorf("a stop at %s: red %d at %d, %d wanted", stop.at, got, x, want)
			}
		}
	}

	img := gradientPage(t, "radial-gradient(circle at 100px 50px, #f00 30px, #00f 30px)")
	for y := range 100 {
		for x := range 200 {
			if c := img.RGBAAt(x, y); c.R != 0 && c.R != 255 {
				t.Fatalf("a disc's edge: %v at (%d, %d), red or blue wanted", c, x, y)
			}
		}
	}
}
