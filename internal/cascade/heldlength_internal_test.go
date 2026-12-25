package cascade

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

func TestALengthMovingOrSummedIsHeldWhereNoNegativeIsTaken(t *testing.T) {
	from := sizeLength.within(computed.Length{Kind: computed.Fixed, Px: -40, Percent: 10, IsPercent: true})
	to := computed.Length{Kind: computed.Fixed, Px: -20, Percent: 10, IsPercent: true}

	moving, _ := sizeLength.lerp(from, to, 0.5)
	if got := moving.At(100); got != 0 {
		t.Errorf("moving, it is %v against 100, want 0", got)
	}

	summed, _ := sizeLength.add(from, computed.Px(5), false)
	if got := summed.At(100); got != 0 {
		t.Errorf("summed, it is %v against 100, want 0", got)
	}

	margin, _ := anyLength.lerp(to, to, 0.5)
	if got := margin.At(100); got != -10 {
		t.Errorf("a margin moving is %v against 100, want -10", got)
	}
}
