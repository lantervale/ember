package desktop

import (
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/world"
)

// shellSystem is the system's shell round the program's windows: its tray
// icons, and its own icon's badge, bounce and menu.
type shellSystem interface {
	// showTray shows the tray id as t is now, making it the first time.
	showTray(id uint64, t *platform.Tray)
	removeTray(id uint64)
	setBadge(text string)
	requestAttention()
	// setDockMenu puts m on the program's icon; nil takes it away.
	setDockMenu(m *menu.Menu)
	// takeChosen are the items chosen in the tray and Dock menus since
	// last taken.
	takeChosen() []*menu.Item
}

// shell shows the World's trays and the program's icon.
type shell struct {
	trays  world.Group[platform.Trayed]
	icons  world.Group[platform.AppIconed]
	system shellSystem

	// shown is each tray's version as last shown, by its entity's ID.
	shown map[uint64]uint64
	// badge, dockMenu and dockVersion are the icon's as last set.
	badge       string
	dockMenu    *menu.Menu
	dockVersion uint64
}

// sync, as a frame begins, shows each tray and the icon as they are now,
// takes away the trays the World no longer holds, and runs the items
// chosen in their menus. A capture or a hidden run shows nothing, and
// drops the asks for attention.
func (s *shell) sync(scripted bool) {
	if scripted {
		for e := range s.icons.All() {
			e.GetAppIcon().TakeAttention()
		}

		return
	}

	s.syncTrays()
	s.syncIcon()

	for _, item := range s.system.takeChosen() {
		item.Activate()
	}
}

func (s *shell) syncTrays() {
	if s.shown == nil {
		s.shown = map[uint64]uint64{}
	}

	held := map[uint64]bool{}
	for e := range s.trays.All() {
		t := e.GetTray()
		id := e.ID()
		held[id] = true

		version, ok := s.shown[id]
		if ok && version == t.Version() {
			continue
		}

		s.system.showTray(id, t)
		s.shown[id] = t.Version()
	}

	for id := range s.shown {
		if !held[id] {
			s.system.removeTray(id)
			delete(s.shown, id)
		}
	}
}

// syncIcon shows the first AppIcon of the World; with none, the icon has
// no badge and no menu of the program's.
func (s *shell) syncIcon() {
	badge := ""
	var dock *menu.Menu

	for e := range s.icons.All() {
		icon := e.GetAppIcon()
		badge = icon.Badge()
		dock = icon.Menu()

		if icon.TakeAttention() {
			s.system.requestAttention()
		}

		break
	}

	if badge != s.badge {
		s.system.setBadge(badge)
		s.badge = badge
	}

	version := uint64(0)
	if dock != nil {
		version = dock.Version()
	}

	if dock != s.dockMenu || version != s.dockVersion {
		s.system.setDockMenu(dock)
		s.dockMenu = dock
		s.dockVersion = version
	}
}
