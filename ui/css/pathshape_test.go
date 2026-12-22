package css //nolint:testpackage // tests the unexported interpolation

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func shapeOf(t *testing.T, value string) computed.ClipPath {
	t.Helper()
	d := el(dom.Div, "d")
	d.SetStyle("clip-path: " + value)
	Compute(page(d), nil)
	return styleOf(d).ClipPath
}

func TestAPathMovesWithAShapeOfTheSameCommands(t *testing.T) {
	for _, tc := range []struct {
		from, to, want string
		at             float32
	}{
		{
			`shape(from 5px 5px, hline to 5px, vline to -5px, close)`,
			`path("M 15 15 H 25 V -15 Z")`,
			"shape(from 10px 10px, hline to 15px, vline to -10px, close)",
			0.5,
		},
		{
			`path("M 5 5 s 0 80 10 10 t 30 20")`,
			`shape(from 15px 15px, smooth by 20px 0px with 10px 60px, smooth by 20px 30px)`,
			"shape(from 10px 10px, smooth by 15px 5px with 5px 70px, smooth by 25px 25px)",
			0.5,
		},
		{
			`path("M 5 5 A 10,20 0 0,0 15,-15")`,
			`shape(from 15px 15px, arc to 5px -25px of 20px 30px cw)`,
			"shape(from 8px 8px, arc to 12px -18px of 13px 23px cw)",
			0.3,
		},
	} {
		got, ok := clipPaths.lerp(shapeOf(t, tc.from), shapeOf(t, tc.to), tc.at)

		if text := ClipPathCSS(got); !ok || text != tc.want {
			t.Errorf("%s to %s at %v: %q %v, want %q", tc.from, tc.to, tc.at, text, ok, tc.want)
		}
	}
}

func TestAPathOfOtherCommandsThanTheShapesFlips(t *testing.T) {
	from := shapeOf(t, `path("M 5 5 L 10 10")`)
	to := shapeOf(t, "shape(from 5px 5px, hline to 10px)")

	_, ok := clipPaths.lerp(from, to, 0.5)

	if ok {
		t.Error("a line and an hline moved")
	}
}

func TestAnArcsFlagsAreAnEndsOwnAtItAndEithersBetween(t *testing.T) {
	for _, tc := range []struct {
		a, b bool
		at   float32
		want bool
	}{
		{false, true, -0.3, false},
		{false, true, 0, false},
		{false, true, 0.3, true},
		{true, false, 0.7, true},
		{true, false, 1, false},
		{true, false, 1.5, false},
	} {
		if got := arcFlag(tc.a, tc.b, tc.at); got != tc.want {
			t.Errorf("%v to %v at %v: %v, want %v", tc.a, tc.b, tc.at, got, tc.want)
		}
	}
}

func TestAControlOfAnOffsetIsFromItsStartUnlessItSays(t *testing.T) {
	const from = "shape(from 20px 40px, "
	for value, want := range map[string]string{
		"curve by 20px 20px with 10px 30px)":             "curve by 20px 20px with 10px 30px)",
		"curve by 20px 20px with 10px 30px from start)":  "curve by 20px 20px with 10px 30px)",
		"curve by 20px 20px with 10px 30px from origin)": "curve by 20px 20px with 10px 30px from origin)",
		"curve to 20px 20px with 10px 30px from origin)": "curve to 20px 20px with 10px 30px)",
	} {
		if got := ClipPathCSS(shapeOf(t, from+value)); got != from+want {
			t.Errorf("%s: %q, want %q", value, got, from+want)
		}
	}
}
