//go:build darwin

package desktop //nolint:testpackage // white-box: drives macOS's notifications without a driver

import (
	"testing"

	"github.com/lantervale/ember/platform"
)

// A test binary is a bare binary, as go run's is: no app bundle, so the
// system would throw at the first call to its notifications.
func TestABareBinarySaysItCannotNotifyAndRunsOn(t *testing.T) {
	sys := systemNotifications()

	sys.start()
	sys.ask()
	sys.post(platform.Notification{ID: "ready", Title: "The forge", Text: "Your sword is ready."})

	if got := sys.answer(); got != platform.NotifyUnavailable {
		t.Fatalf("outside an app bundle: %v, want unavailable", got)
	}

	if clicks := sys.takeClicks(); len(clicks) != 0 {
		t.Fatalf("nothing shown, nothing clicked: %v", clicks)
	}
}
