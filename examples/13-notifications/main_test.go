package main

import (
	"slices"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

func TestTheForgeNotifiesAndShowsWhatTheSystemSays(t *testing.T) {
	win := platform.NewWindow(platform.Size(640, 360))
	notes := platform.NewNotifier()
	doc, forge := forgePage(notes)
	win.Add(doc)
	w := ember.New().
		AddEntities(win, notes).
		On(world.Update, "forge", forge.Update)
	w.RunFrames(2)

	in := win.Input()
	r, _ := doc.BoxOf(doc.ByID("notify"))
	in.SetMouse(r.Center())
	w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, true)
	w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, false)
	w.RunFrames(2)

	want := []platform.Notification{{ID: "sword-1", Title: "The forge", Text: "Sword 1 is ready."}}
	if got := notes.TakeNotifications(); !slices.Equal(got, want) {
		t.Fatalf("the click asks for one notification: %v", got)
	}

	notes.SyncPermission(platform.NotifyAllowed)
	notes.SyncClicked("sword-1")
	w.RunFrames(2)

	if got := forge.permission.Text(); got != "Permission: allowed" {
		t.Fatalf("the answer: %q", got)
	}

	if got := forge.clicked.Text(); got != "Clicked: sword-1" {
		t.Fatalf("the click: %q", got)
	}
}
