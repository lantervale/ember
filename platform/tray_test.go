package platform //nolint:testpackage // shares window_test's package

import (
	"image"
	"testing"

	"github.com/lantervale/ember/platform/menu"
)

func TestATrayIsBuiltWithItsOptions(t *testing.T) {
	icon := image.NewRGBA(image.Rect(0, 0, 16, 16))
	items := menu.New("", menu.NewItem("Show the forge"))
	tray := NewTray(
		TrayIcon(icon),
		TrayTemplate(),
		TrayTitle("3"),
		TrayTooltip("The forge"),
		TrayMenu(items),
	)

	if tray.Icon() != icon || !tray.Template() || tray.Title() != "3" || tray.Tooltip() != "The forge" ||
		tray.Menu() != items {
		t.Fatalf("each option reads back: %+v", tray)
	}
}

func TestATraysLookChangesItsVersion(t *testing.T) {
	items := menu.New("", menu.NewItem("Show the forge"))
	tray := NewTray(TrayTitle("3"), TrayMenu(items))
	before := tray.Version()

	tray.SetTitle("3")
	if tray.Version() != before {
		t.Fatal("the same title again changes nothing")
	}

	changes := map[string]func(){
		"title":   func() { tray.SetTitle("4") },
		"tooltip": func() { tray.SetTooltip("Two swords") },
		"icon":    func() { tray.SetIcon(image.NewRGBA(image.Rect(0, 0, 8, 8))) },
		"menu":    func() { tray.SetMenu(menu.New("")) },
		"an item": func() { tray.Menu().Append(menu.NewItem("Quit")) },
	}
	for name, change := range changes {
		was := tray.Version()
		change()
		if tray.Version() == was {
			t.Errorf("a new %s is a new version", name)
		}
	}
}

func TestAnAppIconsBadgeAndAttention(t *testing.T) {
	dock := menu.New("", menu.NewItem("New game"))
	icon := NewAppIcon(Badge("2"), AppIconMenu(dock))

	if icon.Badge() != "2" || icon.Menu() != dock {
		t.Fatalf("each option reads back: %q %v", icon.Badge(), icon.Menu())
	}

	icon.SetBadge("")
	if icon.Badge() != "" {
		t.Fatal("an empty badge takes it away")
	}

	if icon.TakeAttention() {
		t.Fatal("nothing asked yet")
	}

	icon.RequestAttention()
	if !icon.TakeAttention() || icon.TakeAttention() {
		t.Fatal("an ask for attention is taken once")
	}
}
