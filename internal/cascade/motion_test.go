package cascade //nolint:testpackage // reads the package's interpolations

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

func TestPathDataInterpolatesCommandByCommand(t *testing.T) {
	for _, tc := range []struct {
		from, to, want string
		ok             bool
	}{
		{"M 100 200 L 120 270", "M 100 200 L 200 230", "M 100 200 L 130 265", true},
		{"M 0 0 A 10 20 30 0 1 40 50", "M 0 0 A 30 40 50 1 0 60 70", "M 0 0 A 12.5 22.5 32.5 0 1 42.5 52.5", true},
		{"M 0 0 H 1 H 2", "M 0 0 H 3", "", false},
		{"M 10 0 H 11", "M 20 0 V 2", "", false},
	} {
		got, ok := lerpPathData(tc.from, tc.to, 0.125)

		if ok != tc.ok || got != tc.want {
			t.Errorf("%s to %s: %q %v, want %q %v", tc.from, tc.to, got, ok, tc.want, tc.ok)
		}
	}
}

func TestOffsetPathMovesARayOfOneSize(t *testing.T) {
	from := computed.OffsetPath{IsRay: true, Ray: computed.Ray{Deg: 0, Size: computed.RaySides}}
	to := computed.OffsetPath{IsRay: true, Ray: computed.Ray{Deg: 80, Size: computed.RaySides}}
	other := computed.OffsetPath{IsRay: true, Ray: computed.Ray{Deg: 80}}

	moved, okMoved := lerpOffsetPath(from, to, 0.25)
	_, okOther := lerpOffsetPath(from, other, 0.25)

	if !okMoved || moved.Ray.Deg != 20 {
		t.Errorf("a ray of one size: %+v %v, want 20deg", moved.Ray, okMoved)
	}
	if okOther {
		t.Error("rays of two sizes interpolate, want a flip")
	}
}
