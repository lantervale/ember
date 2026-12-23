package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/align"
)

func TestBehavioursLineUp(t *testing.T) {
	for _, name := range names() {
		t.Run(name, func(t *testing.T) {
			doc := page(behaviours()[name]())
			doc.Layout(geom.V2(windowWidth, windowHeight))

			assert.Empty(t, align.Check(doc))
			assert.Empty(t, doc.Warnings())
		})
	}
}

func TestTheCardIsBoughtByAClickAndByEnter(t *testing.T) {
	card := press()
	win := platform.NewWindow(platform.Size(windowWidth, windowHeight))
	win.Add(page(card))
	w := ember.New().AddEntities(win)
	w.RunFrames(2)
	in := win.Input()

	in.SetMouse(card.Box().Center())
	w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, true)
	w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, false)
	w.RunFrames(2)
	assert.Contains(t, card.Text(), "1 owned")

	in.SetKey(input.KeyEnter, true)
	w.RunFrames(1)
	in.SetKey(input.KeyEnter, false)
	w.RunFrames(2)
	assert.Contains(t, card.Text(), "2 owned")
}
