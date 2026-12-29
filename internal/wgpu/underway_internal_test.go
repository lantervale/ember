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

func (g *slowGPU) wait(sent int) { g.done = max(g.done, sent) }

func TestAThousandFramesNeverQueueOnAGPUThatDoesNotFinish(t *testing.T) {
	gpu := &slowGPU{}
	frames := underWay[int]{wait: gpu.wait}

	for range 1000 {
		frames.begin()
		gpu.send()
		frames.sent(gpu.sent)
	}

	assert.Equal(t, 1000, gpu.sent)
	assert.Equal(t, framesUnderWay, gpu.most)
}

func TestAFrameOfSeveralSubmissionsIsUnderWayUntilItsLast(t *testing.T) {
	gpu := &slowGPU{}
	frames := underWay[int]{wait: gpu.wait}

	const each = 3
	for range 10 {
		frames.begin()
		for range each {
			gpu.send()
			frames.sent(gpu.sent)
		}
	}

	assert.Equal(t, framesUnderWay*each, gpu.most)
}

func TestAFrameThatSendsNothingWaitsForNothing(t *testing.T) {
	waits := 0
	frames := underWay[int]{wait: func(int) { waits++ }}

	frames.sent(1)
	for range 10 {
		frames.begin()
	}

	assert.Zero(t, waits)
}
