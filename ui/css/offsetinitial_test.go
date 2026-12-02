package css //nolint:testpackage // tests the unexported interpolations

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestTheInitialOffsetDistanceMovesToALength(t *testing.T) {
	start := style.Initial()
	to := style.Px(20)

	got, ok := lerpLength(start.OffsetDistance, to, 0.3, false)

	if !ok || lengthValue(got) != "6px" {
		t.Errorf("%q %v, want 6px", lengthValue(got), ok)
	}
}

func TestTheInitialOffsetRotateFlipsToAnAngle(t *testing.T) {
	start := style.Initial()
	to := style.OffsetRotation{Deg: 20}

	_, ok := offsetRotations.lerp(start.OffsetRotate, to, 0.3)

	if ok {
		t.Error("auto 0deg moved to 20deg")
	}
}
