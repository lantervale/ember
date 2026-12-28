package ios

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/platform"
)

func onDemand() (*platform.Window, *demand) {
	win := platform.NewWindow(platform.FramesOnDemand())

	return win, &demand{win: win}
}

func TestAGameDrawsEveryFrame(t *testing.T) {
	d := &demand{win: platform.NewWindow()}

	assert.True(t, d.due(time.Now(), false))
	assert.True(t, d.due(time.Now(), false))
}

func TestAPageAtRestDrawsNothing(t *testing.T) {
	_, d := onDemand()

	assert.False(t, d.due(time.Now(), false))
}

func TestAPageDrawsOnceForEachFrameAskedFor(t *testing.T) {
	win, d := onDemand()
	win.RequestFrame()

	assert.True(t, d.due(time.Now(), false))
	assert.False(t, d.due(time.Now(), false))
}

func TestATouchIsReadAndThenShown(t *testing.T) {
	_, d := onDemand()
	d.heard()

	assert.True(t, d.due(time.Now(), false))
	assert.True(t, d.due(time.Now(), false), "what its scripts changed")
	assert.False(t, d.due(time.Now(), false))
}

func TestACaretBlinksWhenItsTimeComes(t *testing.T) {
	win, d := onDemand()
	now := time.Now()
	win.RequestFrameAt(now.Add(500 * time.Millisecond))

	assert.False(t, d.due(now, false))
	win.RequestFrameAt(now.Add(time.Second))
	assert.False(t, d.due(now.Add(400*time.Millisecond), false), "the earliest is kept")
	assert.True(t, d.due(now.Add(500*time.Millisecond), false))
	assert.False(t, d.due(now.Add(2*time.Second), false), "the frame asks again for the next")
}

func TestAPageDrawsForWhatElseWaits(t *testing.T) {
	_, d := onDemand()

	assert.True(t, d.due(time.Now(), true))
}

func TestAWindowAtRestWaitsForTheTimeAFrameWasAskedFor(t *testing.T) {
	win, d := onDemand()
	now := time.Now()
	require.False(t, d.due(now, false))
	assert.Equal(t, untilWoken, d.wait(now), "nothing was asked for")

	win.RequestFrameAt(now.Add(time.Second))
	require.False(t, d.due(now, false))

	assert.Equal(t, time.Second, d.wait(now))
	assert.Equal(t, time.Duration(0), d.wait(now.Add(2*time.Second)), "a time that is past is now")
}
