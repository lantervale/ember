package wm //nolint:testpackage // shares windows_test's package

import (
	"slices"
	"testing"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

func TestTheWorldTellsANotifiersPermissionAndClicks(t *testing.T) {
	w := world.New().AddPlugins(Plugin{})
	notes := platform.NewNotifier()
	w.AddEntities(notes)

	var permissions world.Reader[platform.NotifyPermissionChanged]
	var clicks world.Reader[platform.NotificationClicked]

	w.RunFrames(1)
	if permissions.Count(w) != 0 || clicks.Count(w) != 0 {
		t.Fatal("with no backend nothing is known, and nothing is clicked")
	}

	notes.SyncPermission(platform.NotifyAllowed)
	notes.SyncClicked("ready")
	w.RunFrames(1)

	told := slices.Collect(permissions.Read(w))
	if len(told) != 1 || told[0].Permission != platform.NotifyAllowed {
		t.Fatalf("the permission now known is told once: %v", told)
	}

	clicked := slices.Collect(clicks.Read(w))
	if len(clicked) != 1 || clicked[0].ID != "ready" {
		t.Fatalf("the click is told once: %v", clicked)
	}

	notes.SyncPermission(platform.NotifyAllowed)
	w.RunFrames(2)
	if permissions.Count(w) != 0 || clicks.Count(w) != 0 {
		t.Fatal("the same permission again, and no new click, tell nothing")
	}
}
