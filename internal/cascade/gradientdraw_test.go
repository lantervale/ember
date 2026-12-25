package cascade //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"math"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestAGradientInALongerHueIsDrawnTheLongWayRound(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "background-image: linear-gradient(to right in hsl longer hue, red, blue)")
	Compute(page(d), nil, nil)
	g := styleOf(d).BackgroundLayer(0).Image.Gradient

	half := g.Stops[len(g.Stops)/2]
	srgb := half.Color.SRGB()

	if half.At.Percent != 50 || math.Abs(float64(srgb[1])-1) > 0.01 || srgb[0] > 0.01 || srgb[2] > 0.01 {
		t.Errorf("half way: %v at %v%%, want green at 50%%", srgb, half.At.Percent)
	}
}

func TestAGradientInSRGBKeepsItsStops(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "background-image: linear-gradient(in srgb, red, blue 30px)")
	Compute(page(d), nil, nil)

	g := styleOf(d).BackgroundLayer(0).Image.Gradient

	if len(g.Stops) != 2 {
		t.Errorf("%d stops, want the two written", len(g.Stops))
	}
}

func TestStopsArePlacedAsCSSPlacesThem(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "background-image: linear-gradient(red, lime, blue 80%, white, black)")
	Compute(page(d), nil, nil)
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
	d.SetAttr("style", "background-image: linear-gradient(to right, rgb(none 255 0), rgb(255 0 0))")
	Compute(page(d), nil, nil)

	g := styleOf(d).BackgroundLayer(0).Image.Gradient

	if len(g.Stops) != mixedSteps+1 {
		t.Errorf("%d stops, want them mixed in Oklab", len(g.Stops))
	}
}

func TestAGradientOfLegacyColoursPlacedInPixelsKeepsItsStops(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "background-image: linear-gradient(to right, red 0px, blue 100px)")
	Compute(page(d), nil, nil)

	g := styleOf(d).BackgroundLayer(0).Image.Gradient

	if len(g.Stops) != 2 {
		t.Errorf("%d stops, want the two written", len(g.Stops))
	}
}

func TestAStopAddedOnAGradientsPathLeavesItsMixedStopsAsTheyWere(t *testing.T) {
	plain := el(dom.Div, "plain")
	plain.SetAttr("style", "background-image: linear-gradient(to right in lch longer hue, red 20px, blue 80px)")
	withMiddle := el(dom.Div, "middle")
	withMiddle.SetAttr("style", "background-image: linear-gradient(to right in lch, red 20px, "+
		"color-mix(in lch longer hue, red, blue), blue 80px)")
	Compute(page(plain, withMiddle), nil, nil)

	a := styleOf(plain).BackgroundLayer(0).Image.Gradient.Stops
	b := styleOf(withMiddle).BackgroundLayer(0).Image.Gradient.Stops

	if len(a) != mixedSteps+1 {
		t.Fatalf("%d stops, want the two written and the line's cuts", len(a))
	}
	withMiddleAt := map[float32]computed.Stop{}
	for _, s := range b {
		withMiddleAt[s.At.Px] = s
	}
	for _, want := range a {
		got, ok := withMiddleAt[want.At.Px]
		if !ok {
			t.Errorf("no stop at %vpx with the middle stop", want.At.Px)
			continue
		}
		if !closeColours(want.Color, got.Color) {
			t.Errorf("at %vpx: %v, want %v as without the middle stop", want.At.Px, got.Color, want.Color)
		}
	}
}

func TestTwoStopsAtOnePlaceKeepTheirHardEdgeWhenMixed(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "background-image: linear-gradient(to right in hsl, red 50%, blue 50%)")
	Compute(page(d), nil, nil)

	stops := styleOf(d).BackgroundLayer(0).Image.Gradient.Stops

	var atHalf int
	for _, s := range stops {
		if s.At.Percent == 50 {
			atHalf++
		}
	}
	if atHalf != 2 {
		t.Errorf("%d stops at 50%%, want both written", atHalf)
	}
}

func TestStopsInPixelsAndPercentagesAreMixedPairByPair(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "background-image: linear-gradient(to right in hsl, red 10px, lime, blue 90%)")
	Compute(page(d), nil, nil)

	stops := styleOf(d).BackgroundLayer(0).Image.Gradient.Stops

	if len(stops) <= 3 {
		t.Errorf("%d stops, want them mixed between each two", len(stops))
	}
}

func closeColours(a, b color.Color) bool {
	return math.Abs(float64(a.R-b.R)) < 1e-5 && math.Abs(float64(a.G-b.G)) < 1e-5 &&
		math.Abs(float64(a.B-b.B)) < 1e-5 && math.Abs(float64(a.A-b.A)) < 1e-5
}
