package main

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

type game struct {
	w      *world.World
	screen *screen
	in     *input.State
}

func start(t *testing.T) game {
	t.Helper()

	win := platform.NewWindow(platform.Size(480, 300))
	screen := newScreen()
	win.Add(screen.doc)

	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	return game{w: w, screen: screen, in: win.Input()}
}

func (g game) click(at geom.Vec2) {
	g.in.SetMouse(at)
	g.w.RunFrames(1)
	g.in.SetMouseButton(input.MouseLeft, true)
	g.w.RunFrames(1)
	g.in.SetMouseButton(input.MouseLeft, false)
	g.w.RunFrames(2)
}

func (g game) typeName(text string) {
	g.screen.doc.Focus(g.screen.name)
	for _, r := range text {
		g.in.AddText(r)
	}
	g.w.RunFrames(3)
}

func TestTheGreetingAsksForANameUntilOneIsGiven(t *testing.T) {
	g := start(t)

	if got := g.screen.greeting.Text(); got != "Who are you?" {
		t.Fatalf("at the start: %q", got)
	}
}

func TestTheButtonGreetsTheNameTyped(t *testing.T) {
	g := start(t)
	g.typeName("Ada")

	button, _ := g.screen.doc.BoxOf(g.screen.doc.ByID("hello"))
	g.click(button.Center())

	if got := g.screen.greeting.Text(); got != "Hello, Ada!" {
		t.Fatalf("after the button: %q", got)
	}
}

func TestEnterInTheFieldGreetsToo(t *testing.T) {
	g := start(t)
	g.typeName("Grace")

	g.in.SetKey(input.KeyEnter, true)
	g.w.RunFrames(1)
	g.in.SetKey(input.KeyEnter, false)
	g.w.RunFrames(2)

	if got := g.screen.greeting.Text(); got != "Hello, Grace!" {
		t.Fatalf("after Enter: %q", got)
	}
}

func TestAnEmptyNameAsksAgain(t *testing.T) {
	g := start(t)

	button, _ := g.screen.doc.BoxOf(g.screen.doc.ByID("hello"))
	g.click(button.Center())

	if got := g.screen.greeting.Text(); got != "Who are you?" {
		t.Fatalf("with no name: %q", got)
	}
}

func TestThePanelStandsInTheMiddleOfTheWindow(t *testing.T) {
	g := start(t)

	panel, _ := g.screen.doc.BoxOf(g.screen.doc.Body().Children()[0])
	middle := panel.Center()

	if middle.X < 235 || middle.X > 245 || middle.Y < 145 || middle.Y > 155 {
		t.Fatalf("the panel's middle is %v, the window's is 240, 150", middle)
	}
}

func TestTheNameFieldHasTheFocusFromTheStart(t *testing.T) {
	g := start(t)

	g.in.AddText('A')
	g.w.RunFrames(3)

	if got := g.screen.doc.Value(g.screen.name); got != "A" {
		t.Fatalf("the field holds %q after one letter typed with no click", got)
	}
}
