package platform //nolint:testpackage // shares window_test's package

import (
	"slices"
	"testing"
)

func TestANotifierKnowsNothingUntilTheSystemSays(t *testing.T) {
	n := NewNotifier()

	if n.Permission() != NotifyUnknown {
		t.Fatalf("with no backend: %v", n.Permission())
	}

	if _, changed := n.TakePermission(); changed {
		t.Fatal("nothing changed yet")
	}

	words := map[NotifyPermission]string{
		NotifyUnknown:     "unknown",
		NotifyAllowed:     "allowed",
		NotifyDenied:      "denied",
		NotifyUnavailable: "unavailable",
	}
	for p, word := range words {
		if p.String() != word {
			t.Fatalf("a permission prints as its word: %q, want %q", p.String(), word)
		}
	}
}

func TestNotificationsWaitForThePlatformInOrder(t *testing.T) {
	n := NewNotifier()
	first := Notification{ID: "ready", Title: "The forge", Text: "Your sword is ready."}
	second := Notification{ID: "letter", Title: "A letter", Text: "From the valley."}

	n.Notify(first)
	n.Notify(second)

	got := n.TakeNotifications()
	if !slices.Equal(got, []Notification{first, second}) {
		t.Fatalf("taken in the order they were asked: %v", got)
	}

	if again := n.TakeNotifications(); len(again) != 0 {
		t.Fatalf("taken once: %v", again)
	}
}

func TestAnAskIsTakenOnce(t *testing.T) {
	n := NewNotifier()

	if n.TakeAsk() {
		t.Fatal("nothing asked yet")
	}

	n.Ask()
	n.Ask()

	if !n.TakeAsk() {
		t.Fatal("the program asked")
	}

	if n.TakeAsk() {
		t.Fatal("an ask is taken once")
	}
}

func TestAPermissionIsToldOncePerChange(t *testing.T) {
	n := NewNotifier()

	n.SyncPermission(NotifyDenied)
	if n.Permission() != NotifyDenied {
		t.Fatal("the permission reads at once")
	}

	if p, changed := n.TakePermission(); !changed || p != NotifyDenied {
		t.Fatalf("the first one known is a change: %v %v", p, changed)
	}

	n.SyncPermission(NotifyDenied)
	if _, changed := n.TakePermission(); changed {
		t.Fatal("the same permission again is no change")
	}

	n.SyncPermission(NotifyAllowed)
	if p, changed := n.TakePermission(); !changed || p != NotifyAllowed {
		t.Fatalf("the user allowed it in the system's settings: %v %v", p, changed)
	}
}

func TestClicksAreTakenInOrderOnce(t *testing.T) {
	n := NewNotifier()

	n.SyncClicked("ready")
	n.SyncClicked("letter")

	if got := n.TakeClicks(); !slices.Equal(got, []string{"ready", "letter"}) {
		t.Fatalf("the clicks in the order the user made them: %v", got)
	}

	if again := n.TakeClicks(); len(again) != 0 {
		t.Fatalf("taken once: %v", again)
	}
}
