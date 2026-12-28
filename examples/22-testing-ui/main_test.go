package main

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// game is the form in a window that is never shown, and the World that
// runs it frame by frame, with whatever input the test set.
func game(t *testing.T, auto *automation.Automation) (*form, *Settings, *platform.Window, *world.World) {
	t.Helper()
	win := platform.NewWindow(platform.Size(520, 320))
	settings := &Settings{}
	f := newForm(settings)
	win.Add(f.doc)
	w := ember.New(ember.Automation(auto)).AddEntities(win)
	w.RunFrames(1)
	return f, settings, win, w
}

func TestAPlayerTypesTheirNameAndSaves(t *testing.T) {
	f, settings, win, w := game(t, automation.New())
	in := win.Input()
	frame := func() { w.RunFrames(1) }
	click := func(id string) {
		r, _ := f.doc.BoxOf(f.doc.ByID(id))
		in.SetMouse(r.Center())
		frame()
		in.SetMouseButton(input.MouseLeft, true)
		frame()
		in.SetMouseButton(input.MouseLeft, false)
		frame()
	}

	click("name")
	for _, r := range "Rowan" {
		in.AddText(r)
	}
	frame()
	click("music")
	click("save")
	frame()

	if *settings != (Settings{Name: "Rowan", Volume: 0.7, Music: false}) {
		t.Fatalf("saved %+v", *settings)
	}
	if f.status.Text() != "Saved Rowan, 70%" {
		t.Fatalf("status %q", f.status.Text())
	}
}

func TestAutomationFillsTheFormByID(t *testing.T) {
	auto := automation.New(automation.Recording())
	_, settings, _, w := game(t, auto)
	do := func(id, act string, value any) {
		t.Helper()
		if _, err := auto.Do(w, id, act, value); err != nil {
			t.Fatal(err)
		}
	}

	do("settings/name", automation.ActType, "Rowan")
	do("settings/volume", automation.ActSet, 0.3)
	do("settings/music", automation.ActSet, false)
	do("settings/save", automation.ActPress, nil)

	if *settings != (Settings{Name: "Rowan", Volume: 0.3, Music: false}) {
		t.Fatalf("saved %+v", *settings)
	}
	_, elements := auto.Snapshot("", "settings")
	for _, e := range elements {
		if e.ID == "settings/status" {
			if e.Label != "Saved Rowan, 30%" {
				t.Fatalf("automation reads the status: %+v", e)
			}
			return
		}
	}
	t.Fatalf("no settings/status among %v", elements)
}
