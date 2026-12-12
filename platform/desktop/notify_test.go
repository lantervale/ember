package desktop //nolint:testpackage // white-box: drives the notifications' sync with a system of its own

import (
	"slices"
	"testing"

	"github.com/lantervale/ember/platform"
)

// fakeNotifications is a system that records what it is asked.
type fakeNotifications struct {
	starts, asks int
	posted       []platform.Notification
	permission   platform.NotifyPermission
	clicks       []string
}

func (f *fakeNotifications) start()                            { f.starts++ }
func (f *fakeNotifications) ask()                              { f.asks++ }
func (f *fakeNotifications) post(n platform.Notification)      { f.posted = append(f.posted, n) }
func (f *fakeNotifications) answer() platform.NotifyPermission { return f.permission }

func (f *fakeNotifications) takeClicks() []string {
	clicks := f.clicks
	f.clicks = nil

	return clicks
}

func notifying(system notifySystem, notifiers ...*platform.Notifier) *notifications {
	n := &notifications{system: system}
	for _, e := range notifiers {
		n.notifiers.Add(e.ID(), e)
	}

	return n
}

func TestTheSystemStartsOnlyOnceANotifierIsThere(t *testing.T) {
	sys := &fakeNotifications{}
	n := notifying(sys)

	n.sync(false)
	if sys.starts != 0 {
		t.Fatal("a program with no notifier never touches the system's notifications")
	}

	n.notifiers.Add(1, platform.NewNotifier())
	n.sync(false)
	n.sync(false)
	if sys.starts != 1 {
		t.Fatalf("started once: %d", sys.starts)
	}
}

func TestNotificationsReachTheSystemAndItsAnswersComeBack(t *testing.T) {
	sys := &fakeNotifications{permission: platform.NotifyAllowed}
	notes := platform.NewNotifier()
	n := notifying(sys, notes)
	ready := platform.Notification{ID: "ready", Title: "The forge", Text: "Your sword is ready."}

	notes.Ask()
	notes.Notify(ready)
	sys.clicks = []string{"ready"}
	n.sync(false)

	if sys.asks != 1 || !slices.Equal(sys.posted, []platform.Notification{ready}) {
		t.Fatalf("asked %d, posted %v", sys.asks, sys.posted)
	}

	if notes.Permission() != platform.NotifyAllowed {
		t.Fatalf("the system's answer: %v", notes.Permission())
	}

	if got := notes.TakeClicks(); !slices.Equal(got, []string{"ready"}) {
		t.Fatalf("the click: %v", got)
	}
}

func TestEveryNotifierHearsEachClick(t *testing.T) {
	sys := &fakeNotifications{}
	a, b := platform.NewNotifier(), platform.NewNotifier()
	n := notifying(sys, a, b)

	sys.clicks = []string{"ready"}
	n.sync(false)

	if !slices.Equal(a.TakeClicks(), []string{"ready"}) || !slices.Equal(b.TakeClicks(), []string{"ready"}) {
		t.Fatal("each notifier hears the click")
	}
}

func TestAProgramThatCannotNotifyDropsItsNotifications(t *testing.T) {
	for _, p := range []platform.NotifyPermission{platform.NotifyUnavailable, platform.NotifyDenied} {
		sys := &fakeNotifications{permission: p}
		notes := platform.NewNotifier()
		n := notifying(sys, notes)

		notes.Notify(platform.Notification{ID: "ready"})
		n.sync(false)

		if len(sys.posted) != 0 || notes.Permission() != p {
			t.Fatalf("%v: posted %v, permission %v", p, sys.posted, notes.Permission())
		}

		if left := notes.TakeNotifications(); len(left) != 0 {
			t.Fatalf("%v: dropped, not kept: %v", p, left)
		}
	}
}

func TestAScriptedRunAsksAndShowsNothing(t *testing.T) {
	sys := &fakeNotifications{permission: platform.NotifyAllowed}
	notes := platform.NewNotifier()
	n := notifying(sys, notes)

	notes.Notify(platform.Notification{ID: "ready"})
	n.sync(true)

	if sys.starts != 0 || len(sys.posted) != 0 || notes.Permission() != platform.NotifyUnknown {
		t.Fatalf("started %d, posted %v, permission %v", sys.starts, sys.posted, notes.Permission())
	}

	if left := notes.TakeNotifications(); len(left) != 0 {
		t.Fatalf("dropped, so a long capture holds none: %v", left)
	}
}
