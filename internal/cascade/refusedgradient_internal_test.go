package cascade

import (
	"testing"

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
