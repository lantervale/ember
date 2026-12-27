package main

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
)

// playOnAPhone is the example on an iPhone's screen.
func playOnAPhone(t *testing.T) game {
	t.Helper()
	g := play(t)
	inputfeed.Of(g.in).SetTouchOnly()
	g.win.Sync(geom.V2(402, 874), geom.V2(1206, 2622), true)
	g.win.SyncSafeArea(platform.SafeArea{Top: 62, Bottom: 34})
	g.w.RunFrames(2)

	return g
}

func TestOnAPhoneTheSettingsAreTheWholeScreen(t *testing.T) {
	g := playOnAPhone(t)

	if got, want := g.box(g.s.window), (geom.Rect{Y: 62, W: 402, H: 874 - 62 - 34}); got != want {
		t.Fatalf("the settings hold %v, want all the phone leaves, %v", got, want)
	}
	if at := g.box(g.s.name); at.Y < 62 {
		t.Fatalf("the first field is at %v, under the notch", at)
	}
	if at := g.box(g.s.status); at.Y+at.H > 874-34 {
		t.Fatalf("the status line is at %v, under the home bar", at)
	}
	for _, bar := range g.s.window.Children() {
		if shown := g.box(bar); bar.HasClass("kit-window-bar") && shown.H > 0 {
			t.Fatalf("a title bar shows at %v", shown)
		}
	}
}

func TestOnAPhoneTheStatusLineStaysOverTheSettingsAPressRaises(t *testing.T) {
	g := playOnAPhone(t)

	g.click(g.box(kit.CheckBox(g.s.fullscreen)).Center())

	at := g.box(g.s.status).Center()
	if top := g.s.doc.ElementAt(at); top != g.s.status {
		t.Fatalf("a %s is over the status line", top.TagName())
	}
}
