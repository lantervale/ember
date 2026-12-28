package cascade //nolint:testpackage // reads the package's interpolations

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

func TestAClipPathRadiusStopsAtZeroPastTheStart(t *testing.T) {
	from := computed.ClipPath{Shape: computed.ShapeCircle,
		Radius: [2]computed.ShapeRadius{{Side: computed.RadiusLength, Length: computed.Px(10)}}}
	to := from
	to.Radius[0].Length = computed.Px(50)

	before := lerpClip(&from, &to, -0.3)

	if got := before.Radius[0].Length; got != computed.Px(0) {
		t.Errorf("before the start: %v, want 0px", got)
	}
}
