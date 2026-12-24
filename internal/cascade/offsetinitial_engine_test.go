package cascade //nolint:testpackage // tests the unexported interpolations

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

func TestTheInitialOffsetDistanceMovesToALength(t *testing.T) {
	start := computed.Initial()
	to := computed.Px(20)

	got, ok := lerpLength(start.OffsetDistance, to, 0.3, false)

	if !ok || got != computed.Px(6) {
		t.Errorf("%v %v, want 6px", got, ok)
	}
}

func TestTheInitialOffsetRotateFlipsToAnAngle(t *testing.T) {
	start := computed.Initial()
	to := computed.OffsetRotation{Deg: 20}

	_, ok := offsetRotations.lerp(start.OffsetRotate, to, 0.3)

	if ok {
		t.Error("auto 0deg moved to 20deg")
	}
}
