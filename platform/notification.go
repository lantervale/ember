package platform

import (
	"slices"

	"github.com/lantervale/ember/world"
)

// NotifyPermission is whether the system lets the program show its
// notifications.
type NotifyPermission int

const (
	// NotifyUnknown is a system that has not said: before the program
	// asks, and in a test, a hidden run or a capture.
	NotifyUnknown NotifyPermission = iota
	// NotifyAllowed is a user who let the program notify.
	NotifyAllowed
	// NotifyDenied is a user who refused, now or in the system's settings.
	NotifyDenied
	// NotifyUnavailable is a program that cannot notify: on macOS one run
	// outside an app bundle, as by go run, and on any other system for now.
	NotifyUnavailable
)

func (p NotifyPermission) String() string {
	switch p {
	case NotifyAllowed:
		return "allowed"
	case NotifyDenied:
		return "denied"
	case NotifyUnavailable:
		return "unavailable"
	case NotifyUnknown:
	}

	return unknown
}

// Notification is one notification of the system: its Title above its
// Text. ID names it: the click on it says it, and a notification of the
// same ID still shown is replaced.
type Notification struct {
	ID    string
	Title string
	Text  string
}

// NotificationClicked is emitted when the user clicks a notification of
// the program's, its ID said.
type NotificationClicked struct {
	ID string
}

// NotifyPermissionChanged is emitted when the system's answer changes,
// the first time it is known included.
type NotifyPermissionChanged struct {
	Permission NotifyPermission
}

// Notifier shows the program's notifications in the system's, and is an
// entity: once it is in the World, the platform shows each notification
// as the next frame begins, asking the user's permission the first time,
// and the permission and the clicks are emitted as a frame begins.
//
//	notes := platform.NewNotifier()
//	w.AddEntity(notes)
//	notes.Notify(platform.Notification{ID: "ready", Title: "The forge", Text: "Your sword is ready."})
//
// A notification the system won't show is dropped: Permission says why.
// Nothing is asked or shown in a test, a hidden run or a capture: the
// Sync methods then stand for the system.
type Notifier struct {
	*world.BasicEntity
	permission, told NotifyPermission
	asked            bool
	pending          []Notification
	clicks           []string
}

// Notifying is any entity that is a notifier.
type Notifying interface {
	world.BasicFace
	GetNotifier() *Notifier
}

func NewNotifier() *Notifier { return &Notifier{BasicEntity: world.NewBasic()} }

func (n *Notifier) GetNotifier() *Notifier { return n }

// Permission is whether the system shows the program's notifications,
// NotifyUnknown until it says.
func (n *Notifier) Permission() NotifyPermission { return n.permission }

// Ask asks the user's permission as the next frame begins, rather than
// at the first notification: the system asks once, and answers from what
// the user chose after.
func (n *Notifier) Ask() { n.asked = true }

// Notify shows note as the next frame begins.
func (n *Notifier) Notify(note Notification) { n.pending = append(n.pending, note) }

// TakeAsk reports, once, that the program asked for the permission.
// Called by platform implementations.
func (n *Notifier) TakeAsk() bool {
	asked := n.asked
	n.asked = false

	return asked
}

// TakeNotifications returns the notifications asked since they were last
// taken, in order. Called by platform implementations.
func (n *Notifier) TakeNotifications() []Notification {
	notes := n.pending
	n.pending = nil

	return notes
}

// SyncPermission records the system's answer. Called by platform
// implementations, and by tests in their place.
func (n *Notifier) SyncPermission(p NotifyPermission) { n.permission = p }

// SyncClicked records a click on the notification id. Called by platform
// implementations, and by tests in their place.
func (n *Notifier) SyncClicked(id string) { n.clicks = append(n.clicks, id) }

// TakePermission returns the permission and whether it changed since it
// was last taken. Called by the World's windows.
func (n *Notifier) TakePermission() (NotifyPermission, bool) {
	changed := n.permission != n.told
	n.told = n.permission

	return n.permission, changed
}

// TakeClicks returns the notifications clicked since they were last
// taken, in order. Called by the World's windows.
func (n *Notifier) TakeClicks() []string {
	clicks := slices.Clone(n.clicks)
	n.clicks = n.clicks[:0]

	return clicks
}
