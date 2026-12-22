//go:build darwin

package desktop //nolint:testpackage // feigns AppKit choosing a pop-up menu's item

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPopUpItemChosenWakesTheLoopAndIsNoted(t *testing.T) {
	count := woken(t)

	noted := feignPopChosen(3)

	assert.Equal(t, 3, noted, "the menu notes the item chosen")
	assert.Equal(t, int32(1), count.Load(), "and wakes a loop drawing on demand")
}
