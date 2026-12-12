package main

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

func TestBothMenusStrikeAndTheBadgeCounts(t *testing.T) {
	win := platform.NewWindow(platform.Size(640, 360))
	forge := newForge()
	win.Add(forge.page)
	w := ember.New().
		AddEntities(win, forge.tray, forge.icon).
		On(world.Update, "forge", forge.Update)
	w.RunFrames(2)

	forge.tray.Menu().Items()[0].Activate()
	forge.icon.Menu().Items()[0].Activate()
	w.RunFrames(1)

	if forge.swords.Text() != "Swords: 2" || forge.icon.Badge() != "2" || forge.tray.Title() != "2" {
		t.Fatalf("two swords, from the tray and the Dock: %q, badge %q, tray %q",
			forge.swords.Text(), forge.icon.Badge(), forge.tray.Title())
	}

	if forge.tray.Icon() == nil || !forge.tray.Template() {
		t.Fatal("the tray shows the anvil as a template")
	}
}

func TestCallMeAsksForAttentionLater(t *testing.T) {
	forge := newForge()
	w := ember.New().
		AddEntities(forge.tray, forge.icon).
		On(world.Update, "forge", forge.Update)

	forge.Call()
	for range 20 {
		w.Tick(0.1)
	}
	if forge.icon.TakeAttention() {
		t.Fatal("not yet, two seconds in")
	}

	for range 11 {
		w.Tick(0.1)
	}
	if !forge.icon.TakeAttention() {
		t.Fatal("asked once the delay is over")
	}
}

func TestQuitEndsTheProgram(t *testing.T) {
	forge := newForge()
	w := ember.New().On(world.Update, "forge", forge.Update)

	items := forge.tray.Menu().Items()
	items[len(items)-1].Activate()
	w.RunFrames(1)

	if !w.ShouldQuit() {
		t.Fatal("Quit ends the program")
	}
}
