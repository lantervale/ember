package desktop //nolint:testpackage // white-box: drives the tray and the Dock with a system of their own

import (
	"slices"
	"testing"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
)

// fakeShell is a system that records what it is asked.
type fakeShell struct {
	asked  []string
	chosen []*menu.Item
}

func (f *fakeShell) showTray(_ uint64, t *platform.Tray) {
	f.asked = append(f.asked, "tray "+t.Title())
}

func (f *fakeShell) removeTray(uint64) { f.asked = append(f.asked, "remove tray") }

func (f *fakeShell) setBadge(text string) { f.asked = append(f.asked, "badge "+text) }

func (f *fakeShell) requestAttention() { f.asked = append(f.asked, "attention") }

func (f *fakeShell) setDockMenu(m *menu.Menu) {
	if m == nil {
		f.asked = append(f.asked, "dock menu none")
		return
	}
	f.asked = append(f.asked, "dock menu "+m.Items()[0].Title())
}

func (f *fakeShell) takeChosen() []*menu.Item {
	chosen := f.chosen
	f.chosen = nil

	return chosen
}

func shellOf(system shellSystem) *shell {
	return &shell{system: system}
}

func TestATrayShowsAgainOnlyWhenItChanges(t *testing.T) {
	sys := &fakeShell{}
	s := shellOf(sys)
	tray := platform.NewTray(platform.TrayTitle("3"))
	s.trays.Add(tray.ID(), tray)

	s.sync(false)
	s.sync(false)
	tray.SetTitle("4")
	s.sync(false)

	if !slices.Equal(sys.asked, []string{"tray 3", "tray 4"}) {
		t.Fatalf("shown when new and when changed: %v", sys.asked)
	}
}

func TestATrayRemovedFromTheWorldGoes(t *testing.T) {
	sys := &fakeShell{}
	s := shellOf(sys)
	tray := platform.NewTray(platform.TrayTitle("3"))
	s.trays.Add(tray.ID(), tray)

	s.sync(false)
	s.trays.Remove(tray)
	s.sync(false)
	s.sync(false)

	if !slices.Equal(sys.asked, []string{"tray 3", "remove tray"}) {
		t.Fatalf("removed once: %v", sys.asked)
	}
}

func TestTheAppIconsBadgeMenuAndAttention(t *testing.T) {
	sys := &fakeShell{}
	s := shellOf(sys)
	dock := menu.New("", menu.NewItem("New game"))
	icon := platform.NewAppIcon(platform.Badge("2"), platform.AppIconMenu(dock))
	s.icons.Add(icon.ID(), icon)

	s.sync(false)
	s.sync(false)
	icon.SetBadge("")
	icon.RequestAttention()
	s.sync(false)
	s.icons.Remove(icon)
	s.sync(false)

	want := []string{"badge 2", "dock menu New game", "attention", "badge ", "dock menu none"}
	if !slices.Equal(sys.asked, want) {
		t.Fatalf("told what changed: %v", sys.asked)
	}
}

func TestAChosenItemRuns(t *testing.T) {
	ran := 0
	item := menu.NewItem("Show the forge", menu.Action(func() { ran++ }))
	sys := &fakeShell{chosen: []*menu.Item{item}}

	shellOf(sys).sync(false)

	if ran != 1 {
		t.Fatalf("ran %d times", ran)
	}
}

func TestAScriptedRunShowsNothing(t *testing.T) {
	sys := &fakeShell{}
	s := shellOf(sys)
	tray := platform.NewTray(platform.TrayTitle("3"))
	icon := platform.NewAppIcon(platform.Badge("2"))
	s.trays.Add(tray.ID(), tray)
	s.icons.Add(icon.ID(), icon)
	icon.RequestAttention()

	s.sync(true)

	if len(sys.asked) != 0 || icon.TakeAttention() {
		t.Fatalf("nothing asked, the attention dropped: %v", sys.asked)
	}
}
