//go:build !darwin

package desktop

import "github.com/lantervale/ember/platform"

// otherNotifications waits for a backend: only macOS shows a program's
// notifications for now, and elsewhere a notifier says it cannot.
type otherNotifications struct{}

func (otherNotifications) start()                     {}
func (otherNotifications) ask()                       {}
func (otherNotifications) post(platform.Notification) {}
func (otherNotifications) takeClicks() []string       { return nil }

func (otherNotifications) answer() platform.NotifyPermission { return platform.NotifyUnavailable }

func systemNotifications() notifySystem { return otherNotifications{} }
