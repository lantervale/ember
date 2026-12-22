package world_test

import (
	"testing"

	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
)

type waited struct{}

func TestAnEventWaitsForTheFrameThatReadsIt(t *testing.T) {
	w := world.New()

	assert.False(t, w.EventsWaiting(), "nothing emitted")

	world.Emit(w, waited{})

	assert.True(t, w.EventsWaiting())

	w.EndFrame()

	assert.True(t, w.EventsWaiting(), "emitted this frame, read in the next")

	w.EndFrame()

	assert.False(t, w.EventsWaiting(), "its readers have had it")
}
