package wgpu

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// slowGPU finishes nothing until it is waited for: then all that was sent up to there.
type slowGPU struct {
	sent, done, most int
}

func (g *slowGPU) send() {
	g.sent++
	g.most = max(g.most, g.sent-g.done)
}

func (g *slowGPU) frames() underWay[int] {
	return underWay[int]{
		mark: func() int { return g.sent },
		wait: func(mark int) { g.done = max(g.done, mark) },
	}
}

func TestAThousandFramesNeverQueueOnAGPUThatDoesNotFinish(t *testing.T) {
	gpu := &slowGPU{}
	frames := gpu.frames()

	for range 1000 {
		frames.begin()
		gpu.send()
		frames.sent()
	}

	assert.Equal(t, 1000, gpu.sent)
	assert.Equal(t, framesUnderWay, gpu.most)
}

func TestAFrameOfSeveralSubmissionsIsUnderWayUntilItsLast(t *testing.T) {
	gpu := &slowGPU{}
	frames := gpu.frames()

	const each = 3
	for range 10 {
		frames.begin()
		for range each {
			gpu.send()
			frames.sent()
		}
	}

	assert.Equal(t, framesUnderWay*each, gpu.most)
}

func TestAFrameThatSendsNothingWaitsForNothing(t *testing.T) {
	waits := 0
	frames := underWay[int]{
		mark: func() int { return 1 },
		wait: func(int) { waits++ },
	}

	frames.sent()
	for range 10 {
		frames.begin()
	}

	assert.Zero(t, waits)
}
