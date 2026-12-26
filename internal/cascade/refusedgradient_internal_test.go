package cascade

import (
	"math"
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

func TestAHueMethodIsRefusedOutsideAPolarSpace(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		method  *values.Interpolation
		refused bool
	}{
		"none":                  {nil, false},
		"a space alone":         {&values.Interpolation{Space: "srgb"}, false},
		"a hue in oklch":        {&values.Interpolation{Space: "oklch", Hue: "longer"}, false},
		"a hue in hsl":          {&values.Interpolation{Space: "hsl", Hue: "shorter"}, false},
		"a hue in srgb":         {&values.Interpolation{Space: "srgb", Hue: "longer"}, true},
		"a hue in oklab":        {&values.Interpolation{Space: "oklab", Hue: "increasing"}, true},
		"a hue in a predefined": {&values.Interpolation{Space: "display-p3", Hue: "longer"}, true},
		"a hue in no space":     {&values.Interpolation{Space: "nowhere", Hue: "longer"}, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := huedInHuelessSpace(c.method); got != c.refused {
				t.Fatalf("refused %v, want %v", got, c.refused)
			}
		})
	}
}

func TestAGradientIsRefusedForItsOwnWords(t *testing.T) {
	t.Parallel()
	red := values.Stop{}
	angle := values.Degrees(90)
	share := values.Pct(25)
	number := values.Num(0)
	far := values.Degrees(math.Inf(1))
	middle := values.NewSize(computed.Fixed, values.Pct(50))
	auto := values.NewSize(computed.Auto, values.Dim{})
	conic := func(stops ...values.Stop) *values.Gradient {
		return &values.Gradient{Kind: computed.ConicGradient, Stops: stops}
	}

	for name, c := range map[string]struct {
		gradient *values.Gradient
		refused  bool
	}{
		"nothing of its own":   {&values.Gradient{Kind: computed.LinearGradient}, false},
		"a centre in the box":  {&values.Gradient{At: &values.Position{X: middle, Y: middle}}, false},
		"a centre at auto":     {&values.Gradient{At: &values.Position{X: auto, Y: middle}}, true},
		"a known space":        {&values.Gradient{Method: &values.Interpolation{Space: "display-p3"}}, false},
		"a function's space":   {&values.Gradient{Method: &values.Interpolation{Space: "lch"}}, false},
		"a legacy function":    {&values.Gradient{Method: &values.Interpolation{Space: "rgb"}}, true},
		"no such space":        {&values.Gradient{Method: &values.Interpolation{Space: "nowhere"}}, true},
		"a hue in srgb":        {&values.Gradient{Method: &values.Interpolation{Space: "srgb", Hue: "longer"}}, true},
		"conic stops unplaced": {conic(red, red), false},
		"a conic stop at an angle": {conic(
			values.Stop{Placed: true, Turn: &angle}, red,
		), false},
		"a conic stop at a share": {conic(
			values.Stop{Placed: true, Turn: &share}, red,
		), false},
		"a conic stop at a number": {conic(
			values.Stop{Placed: true, Turn: &number}, red,
		), true},
		"a conic stop at nothing": {conic(
			values.Stop{Placed: true}, red,
		), true},
		"a conic stop past every angle": {conic(
			values.Stop{Placed: true, Turn: &far}, red,
		), true},
		"a linear stop is another's rule": {&values.Gradient{
			Kind:  computed.LinearGradient,
			Stops: []values.Stop{{Placed: true}, red},
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := refusedGradientParts(c.gradient); got != c.refused {
				t.Fatalf("refused %v, want %v", got, c.refused)
			}
		})
	}
}
