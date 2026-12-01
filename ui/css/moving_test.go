package css //nolint:testpackage // registers writers in the package's tables

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestAWriterRegisteredWhileMovingLeavesTheStillValueAsDeclared(t *testing.T) {
	write := func(*style.Computed) string { return "written" }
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
	if movingText[propClipPath] == nil || !writtenFromStyle[propClipPath] {
		t.Error("clip-path's writer is not registered to write it always")
	}
}
