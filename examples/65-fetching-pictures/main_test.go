package main

import (
	"testing"
	"time"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheFetcherHasTheTwoPicturesItHoldsAndRefusesTheRest(t *testing.T) {
	seen := &asked{}

	_, tile := seen.fetch("tile.png", ui.RequestModifiers{})
	_, wall := seen.fetch("wall.png", ui.RequestModifiers{})
	_, moon := seen.fetch("moon.png", ui.RequestModifiers{})

	require.NoError(t, tile)
	require.NoError(t, wall)
	assert.ErrorContains(t, moon, "no picture")
}

func TestTheFetcherIsToldHowACSSSheetAsksForAPicture(t *testing.T) {
	seen := &asked{}

	_, _ = seen.fetch("tile.png", ui.RequestModifiers{})
	_, _ = seen.fetch("tile.png", ui.RequestModifiers{CrossOrigin: ui.CrossOriginAnonymous})

	assert.Equal(t, []string{"tile.png", "tile.png cross-origin(anonymous)"}, seen.all())
}

func TestThePageAsksForThreePicturesAndOneIsRefused(t *testing.T) {
	win := platform.NewWindow(platform.Size(480, 300))
	s := newScreen()
	win.Add(s.doc)
	world := ember.New().AddEntities(win).AddSystems(s)

	for range 400 {
		world.RunFrames(1)
		if len(s.doc.Warnings()) > 0 && len(s.seen.all()) == 3 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	world.RunFrames(2)

	assert.ElementsMatch(t, []string{"tile.png", "wall.png", "missing.png"}, s.seen.all())
	require.Len(t, s.doc.Warnings(), 1)
	assert.ErrorContains(t, s.doc.Warnings()[0], "no picture")
	assert.Contains(t, s.log.Text(), "missing.png")
}
