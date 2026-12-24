package cascade //nolint:testpackage // tests the unexported rotation interpolation

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

// rounded is r written with two decimals, as the web-platform-tests
// compare it.
func rounded(r computed.Rotation) string {
	return fmt.Sprintf("%.2f %.2f %.2f %.2fdeg", r.Axis[0], r.Axis[1], r.Axis[2], r.Deg)
}

func TestARotationBetweenTwoAxesGoesTheShortestWayAsChromes(t *testing.T) {
	from := computed.Rotation{Deg: 90, Axis: [3]float32{1, 1, 0}, Set: true}
	to := computed.Rotation{Deg: 135, Axis: [3]float32{0, 1, 1}, Set: true}
	for at, want := range map[float32]string{
		0:    "0.71 0.71 0.00 90.00deg",
		0.25: "0.54 0.80 0.26 94.83deg",
		0.75: "0.17 0.78 0.61 118.68deg",
		1:    "0.00 0.71 0.71 135.00deg",
	} {
		got, ok := lerpRotation(from, to, at)

		if !ok || rounded(got) != want {
			t.Errorf("at %v: %s, want %s", at, rounded(got), want)
		}
	}
}

func TestARotationAboutOneAxisMovesItsAngle(t *testing.T) {
	from := computed.Rotation{Deg: 100, Axis: [3]float32{0, 1, 0}, Set: true}
	to := computed.Rotation{Deg: -100, Axis: [3]float32{0, 2, 0}, Set: true}

	got, _ := lerpRotation(from, to, 0.25)

	if got != (computed.Rotation{Deg: 50, Axis: [3]float32{0, 1, 0}, Set: true}) {
		t.Errorf("%+v, want 50deg about y", got)
	}
}

func TestNoneAndANoTurnTakeTheOtherRotationsAxis(t *testing.T) {
	none := computed.Rotation{}
	noTurn := computed.Rotation{Axis: [3]float32{0, 1, 0}, Set: true}
	about := computed.Rotation{Deg: 450, Axis: [3]float32{1, 0, 0}, Set: true}

	fromNone, _ := lerpRotation(none, about, 0.25)
	fromNoTurn, _ := lerpRotation(noTurn, about, 0.25)

	want := computed.Rotation{Deg: 112.5, Axis: [3]float32{1, 0, 0}, Set: true}
	if fromNone != want || fromNoTurn != want {
		t.Errorf("from none %+v, from no turn %+v, want %+v", fromNone, fromNoTurn, want)
	}
}

func TestRotationsAboutTwoAxesAddUpAsOneTurnAfterTheOther(t *testing.T) {
	quarterX := computed.Rotation{Deg: 90, Axis: [3]float32{1, 0, 0}, Set: true}
	quarterY := computed.Rotation{Deg: 90, Axis: [3]float32{0, 1, 0}, Set: true}

	got, _ := addRotation(quarterX, quarterY, false)

	if want := "0.58 0.58 -0.58 120.00deg"; rounded(got) != want {
		t.Errorf("%s, want %s", rounded(got), want)
	}
}
