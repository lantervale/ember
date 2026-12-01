package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"math"
	"testing"

	"github.com/lantervale/ember/ui/internal/dom"
)

func TestAGradientInALongerHueIsDrawnTheLongWayRound(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetStyle("background-image: linear-gradient(to right in hsl longer hue, red, blue)")
	Compute(page(d), nil)
	g := styleOf(d).BackgroundLayer(0).Image.Gradient

	half := g.Stops[len(g.Stops)/2]
	srgb := half.Color.SRGB()

	if half.At.Percent != 50 || math.Abs(float64(srgb[1])-1) > 0.01 || srgb[0] > 0.01 || srgb[2] > 0.01 {
		t.Errorf("half way: %v at %v%%, want green at 50%%", srgb, half.At.Percent)
	}
}

func TestAGradientInSRGBKeepsItsStops(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetStyle("background-image: linear-gradient(in srgb, red, blue 30px)")
	Compute(page(d), nil)

	g := styleOf(d).BackgroundLayer(0).Image.Gradient

	if len(g.Stops) != 2 {
		t.Errorf("%d stops, want the two written", len(g.Stops))
	}
}

func TestStopsArePlacedAsCSSPlacesThem(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetStyle("background-image: linear-gradient(red, lime, blue 80%, white, black)")
	Compute(page(d), nil)
	stops := styleOf(d).BackgroundLayer(0).Image.Gradient.Stops

	placed := placeStops(stops)

	var at []float32
	for _, s := range placed {
		at = append(at, s.At.Percent)
	}
	want := []float32{0, 40, 80, 90, 100}
	for i := range want {
		if math.Abs(float64(at[i]-want[i])) > 1e-4 {
			t.Errorf("%v, want %v", at, want)
			break
		}
	}
}

func TestAGradientOfAColourWithNoneMixesInOklab(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetStyle("background-image: linear-gradient(to right, rgb(none 255 0), rgb(255 0 0))")
	Compute(page(d), nil)

	g := styleOf(d).BackgroundLayer(0).Image.Gradient

	if len(g.Stops) != mixedSteps+1 {
		t.Errorf("%d stops, want them mixed in Oklab", len(g.Stops))
	}
}

func TestAGradientOfLegacyColoursPlacedInPixelsKeepsItsStops(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetStyle("background-image: linear-gradient(to right, red 0px, blue 100px)")
	Compute(page(d), nil)

	g := styleOf(d).BackgroundLayer(0).Image.Gradient

	if len(g.Stops) != 2 {
		t.Errorf("%d stops, want the two written", len(g.Stops))
	}
}
