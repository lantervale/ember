package css //nolint:testpackage // registers writers in the package's tables

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

func TestAWriterRegisteredWhileMovingLeavesTheStillValueAsDeclared(t *testing.T) {
	write := func(*computed.Computed) string { return "written" }
	t.Cleanup(func() {
		delete(movingText, "x-moving")
		delete(writtenFromStyle, "x-moving")
	})

	writes("x-moving", write, whileMoving)

	if movingText["x-moving"] == nil {
		t.Error("the writer is not registered")
	}
	if writtenFromStyle["x-moving"] {
		t.Error("a writer while moving writes the still value too")
	}
}

func TestClipPathIsWrittenFromItsStyleAlways(t *testing.T) {
	if movingText[computed.PropClipPath] == nil || !writtenFromStyle[computed.PropClipPath] {
		t.Error("clip-path's writer is not registered to write it always")
	}
}

func TestARadiusIsWrittenOnceWhenRoundAndAsAPairWhenNot(t *testing.T) {
	s := computed.Blank()
	s.Radius.TopLeft = computed.Size[computed.Length]{Width: computed.Px(3), Height: computed.Px(3)}
	s.Radius.BottomLeft = computed.Size[computed.Length]{Width: computed.Px(3), Height: computed.Px(9)}

	round := radiusText(topLeftOf)(s)
	elliptic := radiusText(bottomLeftOf)(s)

	if round != "3px" || elliptic != "3px 9px" {
		t.Errorf("the radii are written %q and %q, want 3px and 3px 9px", round, elliptic)
	}
}
