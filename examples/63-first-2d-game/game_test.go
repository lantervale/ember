package main

import (
	"testing"

	"github.com/lantervale/ember/audio"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
)

func play(t *testing.T) (*game, *input.State) {
	t.Helper()
	g, err := newGame()
	if err != nil {
		t.Fatal(err)
	}
	g.world.RunFrames(2)

	return g, g.win.Input()
}

func TestASecondOfPlayTakesTheFirstCoin(t *testing.T) {
	g, in := play(t)
	heard := audio.NewRecorder(g.mixer)
	start := g.hero.Position()

	in.SetKey(input.KeyRight, true)
	g.world.RunFrames(30)
	in.SetKey(input.KeyRight, false)
	in.SetKey(input.KeyDown, true)
	g.world.RunFrames(30)
	in.SetKey(input.KeyDown, false)
	g.world.RunFrames(1)

	moved := g.hero.Position().Sub(start)
	if moved.X < 70 || moved.Y < 70 {
		t.Fatalf("moved %v", moved)
	}
	if g.taken != 1 {
		t.Fatalf("%d coins, hero at %v, coin at %v", g.taken, g.hero.Position(), g.coins[0].Position())
	}
	if heard.Peak(0, heard.Frames()) == 0 {
		t.Fatal("no sound")
	}
}

func TestAWallStopsHim(t *testing.T) {
	g, in := play(t)
	in.SetKey(input.KeyLeft, true)
	g.world.RunFrames(120)
	if x := g.hero.Position().X; x < 39 || x > 41 {
		t.Fatalf("stands at %v", x)
	}
}

func TestAPadWalksAndPauses(t *testing.T) {
	g, in := play(t)
	in.ConnectGamepad(0, "Pad")
	in.SetGamepadStick(0, input.LeftStick, geom.V2(1, 0))
	g.world.RunFrames(10)
	at := g.hero.Position()

	press := func(b input.GamepadButton) {
		in.SetGamepadButton(0, b, true)
		g.world.RunFrames(1)
		in.SetGamepadButton(0, b, false)
		g.world.RunFrames(2)
	}
	press(input.GamepadStart)
	if !g.paused() {
		t.Fatal("Start does not pause")
	}
	at = g.hero.Position()
	g.world.RunFrames(30)
	if g.hero.Position() != at {
		t.Fatal("he walks while the game is paused")
	}
	press(input.GamepadStart)
	if g.paused() {
		t.Error("a second Start does not resume")
		press(input.GamepadEast)
	}
	if g.paused() {
		t.Error("East does not resume")
	}
}

func TestEscapeOpensAndCloses(t *testing.T) {
	g, in := play(t)
	press := func(k input.Key) {
		in.SetKey(k, true)
		g.world.RunFrames(1)
		in.SetKey(k, false)
		g.world.RunFrames(2)
	}
	press(input.KeyEscape)
	if !g.paused() {
		t.Fatal("not paused")
	}
	press(input.KeyEscape)
	if g.paused() {
		t.Fatal("Escape does not resume")
	}
	press(input.KeyEscape)
	press(input.KeyEnter)
	if g.paused() {
		t.Fatal("Enter on Resume does not resume")
	}
}
