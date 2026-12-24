package cascade //nolint:testpackage // reads the package's interpolations

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

// roundShape is a circle or an ellipse with its radii and centre.
func roundShape(shape computed.ShapeKind, radii [2]computed.ShapeRadius, at ...computed.Length) computed.ClipPath {
	c := computed.ClipPath{Shape: shape, Radius: radii}
	if len(at) == 2 {
		c.At, c.AtSet = [2]computed.Length{at[0], at[1]}, true
	}

	return c
}

func TestAShapeWithARadiusKeywordNeitherMovesNorAdds(t *testing.T) {
	farthest := computed.ShapeRadius{Side: computed.RadiusFarthest}
	closest := computed.ShapeRadius{Side: computed.RadiusClosest}
	length := func(v float32) computed.ShapeRadius {
		return computed.ShapeRadius{Side: computed.RadiusLength, Length: px(v)}
	}

	for name, pair := range map[string][2]computed.ClipPath{
		"farthest-side circles": {
			roundShape(computed.ShapeCircle, [2]computed.ShapeRadius{farthest}, px(25), pct(75)),
			roundShape(computed.ShapeCircle, [2]computed.ShapeRadius{farthest}, px(50), pct(50)),
		},
		"keyword ellipses": {
			roundShape(computed.ShapeEllipse, [2]computed.ShapeRadius{closest, farthest}, px(1), px(2)),
			roundShape(computed.ShapeEllipse, [2]computed.ShapeRadius{closest, farthest}, px(3), px(4)),
		},
		"a length against a keyword": {
			roundShape(computed.ShapeCircle, [2]computed.ShapeRadius{length(50)}, px(10), px(20)),
			roundShape(computed.ShapeCircle, [2]computed.ShapeRadius{farthest}, px(30), px(40)),
		},
		"ellipses of default radii": {
			roundShape(computed.ShapeEllipse, [2]computed.ShapeRadius{closest, closest}),
			roundShape(computed.ShapeEllipse, [2]computed.ShapeRadius{closest, farthest}),
		},
	} {
		_, moved := clipPaths.lerp(pair[0], pair[1], 0.5)
		_, added := addClip(pair[0], pair[1], false)

		if moved || added {
			t.Errorf("%s: moved %v, added %v", name, moved, added)
		}
	}
}

func TestShapesOfLengthRadiiStillMove(t *testing.T) {
	length := func(v float32) computed.ShapeRadius {
		return computed.ShapeRadius{Side: computed.RadiusLength, Length: px(v)}
	}
	a := roundShape(computed.ShapeCircle, [2]computed.ShapeRadius{length(10)}, px(0), px(0))
	b := roundShape(computed.ShapeCircle, [2]computed.ShapeRadius{length(30)}, px(20), px(20))

	got, ok := clipPaths.lerp(a, b, 0.5)

	if !ok || got.Radius[0] != length(20) || got.At != [2]computed.Length{px(10), px(10)} {
		t.Errorf("%+v %+v %v, want circle(20px at 10px 10px)", got.Radius[0], got.At, ok)
	}
}
