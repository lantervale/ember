package layout //nolint:testpackage // tests the node cache's unexported entries

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheCacheHoldsAFinalLayoutInPlaceAndAProbeDropsIt(t *testing.T) {
	var c cache
	c.clear()
	in := input{run: performLayout, known: size{100, none}}
	laid := sizeOutput(size{100, 40})
	laid.lines = 3

	allocs := testing.AllocsPerRun(10, func() { c.store(in, laid, floatsView{}) })
	assert.Zero(t, allocs, "a final layout is held in place")

	got, ok := c.get(in, floatsView{})
	require.True(t, ok)
	assert.Equal(t, laid.size, got.size)
	assert.Equal(t, laid.lines, got.lines)
	_, ok = c.get(input{run: performLayout, known: size{120, none}}, floatsView{})
	assert.False(t, ok, "another width is another layout")

	probe := in
	probe.probe = true
	c.store(probe, sizeOutput(size{100, 10}), floatsView{})
	got, ok = c.get(probe, floatsView{})
	require.True(t, ok)
	assert.Equal(t, float32(10), got.size.h)
	_, ok = c.get(in, floatsView{})
	assert.False(t, ok, "a probe run again drops the final layout, which runs after it")

	c.clear()
	_, ok = c.get(probe, floatsView{})
	assert.False(t, ok)
}
