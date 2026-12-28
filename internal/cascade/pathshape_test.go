package cascade //nolint:testpackage // tests the unexported interpolation

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

// shapeFrom is a shape() starting at x, y with its commands.
func shapeFrom(x, y float32, commands ...computed.ShapeCommand) computed.ClipPath {
	return computed.ClipPath{
		Shape:    computed.ShapeShape,
		Start:    [2]computed.Length{computed.Px(x), computed.Px(y)},
		Commands: commands,
	}
}

// pathOf is a path() of the data, every command absolute as the computed value holds it.
func pathOf(data string) computed.ClipPath {
	return computed.ClipPath{Shape: computed.ShapePath, Path: data}
}

func TestAPathMovesWithAShapeOfTheSameCommands(t *testing.T) {
	hline := func(x float32) computed.ShapeCommand {
		return computed.ShapeCommand{Op: computed.ShapeHLine, To: [2]computed.Length{px(x)}}
	}
	vline := func(y float32) computed.ShapeCommand {
		return computed.ShapeCommand{Op: computed.ShapeVLine, To: [2]computed.Length{{}, px(y)}}
	}
	closing := computed.ShapeCommand{Op: computed.ShapeClose}
	smoothBy := func(x, y float32, control ...float32) computed.ShapeCommand {
		cmd := computed.ShapeCommand{Op: computed.ShapeSmooth, By: true, To: [2]computed.Length{px(x), px(y)}}
		if len(control) == 2 {
			cmd.Control[0] = computed.ShapeControl{At: [2]computed.Length{px(control[0]), px(control[1])}}
			cmd.Controls = 1
		}

		return cmd
	}
	arcTo := func(x, y, rx, ry float32, cw bool) computed.ShapeCommand {
		return computed.ShapeCommand{
			Op:     computed.ShapeArc,
			To:     [2]computed.Length{px(x), px(y)},
			Radius: [2]computed.Length{px(rx), px(ry)},
			CW:     cw,
		}
	}

	for name, tc := range map[string]struct {
		from, to, want computed.ClipPath
		at             float32
	}{
		"lines and a close": {
			shapeFrom(5, 5, hline(5), vline(-5), closing),
			pathOf("M 15 15 H 25 V -15 Z"),
			shapeFrom(10, 10, hline(15), vline(-10), closing),
			0.5,
		},
		"smooth curves by an offset": {
			pathOf("M 5 5 S 5 85 15 15 T 45 35"),
			shapeFrom(15, 15, smoothBy(20, 0, 10, 60), smoothBy(20, 30)),
			shapeFrom(10, 10, smoothBy(15, 5, 5, 70), smoothBy(25, 25)),
			0.5,
		},
		"an arc": {
			pathOf("M 5 5 A 10 20 0 0 0 15 -15"),
			shapeFrom(15, 15, arcTo(5, -25, 20, 30, true)),
			shapeFrom(8, 8, arcTo(12, -18, 13, 23, true)),
			0.3,
		},
	} {
		got, ok := clipPaths.lerp(tc.from, tc.to, tc.at)

		if !ok || !got.Equal(&tc.want) {
			t.Errorf("%s at %v: %+v %v, want %+v", name, tc.at, got, ok, tc.want)
		}
	}
}

func TestAPathOfOtherCommandsThanTheShapesFlips(t *testing.T) {
	from := pathOf("M 5 5 L 10 10")
	to := shapeFrom(5, 5, computed.ShapeCommand{Op: computed.ShapeHLine, To: [2]computed.Length{computed.Px(10)}})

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
