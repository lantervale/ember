//go:build darwin

package desktop //nolint:testpackage // replaces the loop's waker and feigns AppKit's callbacks

import (
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

// woken counts the loop's wakes in place of GLFW's empty event.
func woken(t *testing.T) *atomic.Int32 {
	t.Helper()
	var count atomic.Int32
	was := wakeLoop
	wakeLoop = func() { count.Add(1) }
	t.Cleanup(func() { wakeLoop = was })

	return &count
}

func TestAMenuItemChosenWakesTheLoop(t *testing.T) {
	count := woken(t)

	feignChosen(999)

	assert.Equal(t, int32(1), count.Load(), "an Edit item's key equivalent waits for no other event")
	for tag := takeChosenTag(); tag >= 0; tag = takeChosenTag() {
	}
}

func TestATrayItemChosenWakesTheLoop(t *testing.T) {
	count := woken(t)

	feignShellChosen(999)
	(&darwinShell{}).takeChosen()

	assert.Equal(t, int32(1), count.Load())
}

func TestANotificationClickedWakesTheLoop(t *testing.T) {
	count := woken(t)

	feignClick("note-1")
	clicks := darwinNotifications{}.takeClicks()

	assert.Equal(t, int32(1), count.Load(), "the system clicks on a thread of its own")
	assert.Equal(t, []string{"note-1"}, clicks)
}

func TestADialogAnsweredWakesTheLoop(t *testing.T) {
	count := woken(t)

	emberDialogDone(0)

	assert.Equal(t, int32(1), count.Load())
}

func TestAFileOrLinkOpenedWakesTheLoop(t *testing.T) {
	count := woken(t)

	emberOpenedFile(nil)
	emberOpenedLink(nil)
	systemOpens = opens{}

	assert.Equal(t, int32(2), count.Load())
}
