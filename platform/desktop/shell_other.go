//go:build !darwin

package desktop

import (
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
)

// otherShell waits for a backend: only macOS shows a tray icon and the
// program icon's badge, bounce and menu for now, and elsewhere they show
// nothing.
type otherShell struct{}

func (otherShell) showTray(uint64, *platform.Tray) {}
func (otherShell) removeTray(uint64)               {}
func (otherShell) setBadge(string)                 {}
func (otherShell) requestAttention()               {}
func (otherShell) setDockMenu(*menu.Menu)          {}
func (otherShell) takeChosen() []*menu.Item        { return nil }

func systemShell() shellSystem { return otherShell{} }
