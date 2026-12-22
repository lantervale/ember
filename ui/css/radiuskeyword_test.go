package css //nolint:testpackage // tests the unexported interpolation

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func roundShapeOf(t *testing.T, value string) computed.ClipPath {
	t.Helper()
	d := el(dom.Div, "d")
	d.SetStyle("clip-path: " + value)
	Compute(page(d), nil)
	return styleOf(d).ClipPath
}

func TestAShapeWithARadiusKeywordNeitherMovesNorAdds(t *testing.T) {
	for _, pair := range [][2]string{
		{"circle(farthest-side at 25px 75%)", "circle(farthest-side at 50px center)"},
		{"ellipse(closest-side farthest-side at 1px 2px)", "ellipse(closest-side farthest-side at 3px 4px)"},
		{"circle(50px at 10px 20px)", "circle(farthest-side at 30px 40px)"},
		{"ellipse()", "ellipse(closest-side farthest-side)"},
	} {
		a := roundShapeOf(t, pair[0])
		b := roundShapeOf(t, pair[1])

		_, moved := clipPaths.lerp(a, b, 0.5)
		_, added := addClip(a, b, false)

		if moved || added {
			t.Errorf("%s with %s: moved %v, added %v", pair[0], pair[1], moved, added)
		}
	}
}

func TestShapesOfLengthRadiiStillMove(t *testing.T) {
	a := roundShapeOf(t, "circle(10px at 0px 0px)")
	b := roundShapeOf(t, "circle(30px at 20px 20px)")

	got, ok := clipPaths.lerp(a, b, 0.5)

	if text := ClipPathCSS(got); !ok || text != "circle(20px at 10px 10px)" {
		t.Errorf("%q %v", text, ok)
	}
}
