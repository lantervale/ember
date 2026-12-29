package wgpu

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// gpuModel draws one frame after another, each for frame, on a clock of its own. A program looks
// at it at once, and a wait for it ends only after a rest, as a system's does.
type gpuModel struct {
	clock time.Time
	frame time.Duration
	// ready is when each frame sent is done, and most how many were not, at most.
	ready []time.Time
	most  int
}

const systemsRest = 150 * time.Microsecond

func (g *gpuModel) send() {
	begins := g.clock
	if last := len(g.ready) - 1; last >= 0 && g.ready[last].After(begins) {
		begins = g.ready[last]
	}
	g.ready = append(g.ready, begins.Add(g.frame))

	queued := 0
	for _, done := range g.ready {
		if done.After(g.clock) {
			queued++
		}
	}
	g.most = max(g.most, queued)
}

func (g *gpuModel) isDone(mark int) bool { return !g.ready[mark-1].After(g.clock) }

func (g *gpuModel) frames() underWay[int] {
	return underWay[int]{
		mark: func() int { return len(g.ready) },
		done: g.isDone,
		wait: func(mark int) {
			for !g.isDone(mark) {
				g.clock = g.clock.Add(systemsRest)
			}
		},
		now: func() time.Time { return g.clock },
	}
}

// run makes count frames, each for work, and is how long it took until the last was drawn.
func (g *gpuModel) run(count int, work time.Duration, bound bool) time.Duration {
	began := g.clock
	frames := g.frames()
	for range count {
		if bound {
			frames.begin()
		}
		g.clock = g.clock.Add(work)
		g.send()
		frames.sent()
	}

	return g.ready[count-1].Sub(began)
}

func TestAThousandFramesNeverQueueWhereTheGPUFallsBehind(t *testing.T) {
	const work = 100 * time.Microsecond
	for name, c := range map[string]struct {
		frame time.Duration
		most  int
	}{
		"a frame takes 1s":   {time.Second, framesUnderWay},
		"a frame takes 20ms": {20 * time.Millisecond, framesUnderWay},
		"a frame takes 1ms":  {time.Millisecond, tinyFrames},
		"tiny frames":        {110 * time.Microsecond, tinyFrames},
	} {
		t.Run(name, func(t *testing.T) {
			gpu := &gpuModel{frame: c.frame}

			gpu.run(1000, work, true)

			assert.LessOrEqual(t, gpu.most, c.most)
		})
	}
}

func TestTheBoundCostsNoTime(t *testing.T) {
	const count = 6000
	for name, c := range map[string]struct{ frame, work time.Duration }{
		"tiny frames, the GPU behind":    {110 * time.Microsecond, 90 * time.Microsecond},
		"tiny frames, the GPU far ahead": {20 * time.Microsecond, 90 * time.Microsecond},
		"a frame of 1ms":                 {time.Millisecond, 100 * time.Microsecond},
		"a frame of 20ms":                {20 * time.Millisecond, time.Millisecond},
	} {
		t.Run(name, func(t *testing.T) {
			free := (&gpuModel{frame: c.frame}).run(count, c.work, false)
			held := (&gpuModel{frame: c.frame}).run(count, c.work, true)

			assert.InEpsilon(t, free, held, 0.01, "%s without the bound, %s with it", free, held)
		})
	}
}

func TestFewFramesAreNotLookedAt(t *testing.T) {
	looks := 0
	frames := underWay[int]{
		mark: func() int { return 1 },
		done: func(int) bool {
			looks++

			return true
		},
		wait: func(int) { looks++ },
		now:  func() time.Time { return time.Time{} },
	}

	for range framesUnderWay - 1 {
		frames.sent()
		frames.begin()
	}
	frames.begin()

	assert.Zero(t, looks)
}

func TestAFrameOfSeveralSubmissionsIsOne(t *testing.T) {
	gpu := &gpuModel{frame: time.Hour}
	frames := gpu.frames()
	for range framesUnderWay - 1 {
		frames.begin()
		for range 5 {
			gpu.send()
			frames.sent()
		}
	}

	frames.begin()

	assert.Len(t, frames.ends, framesUnderWay-1)
}
