package layout

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestALayoutNodeTakesNoMoreThanItsSize holds what every element laid out costs. What few
// nodes need goes in a part of its own.
func TestALayoutNodeTakesNoMoreThanItsSize(t *testing.T) {
	assert.Equal(t, uintptr(1072), unsafe.Sizeof(node{}))
}

// measuredAt is a question a layout asks of a node: its size at a width.
func measuredAt(width float32) input {
	return input{
		run:   computeSize,
		axis:  axisBoth,
		known: size{none, none},
		avail: spaces{w: space{kind: definite, v: width}, h: space{kind: maxContent}},
	}
}

func wideAs(width float32) output { return sizeOutput(size{w: width, h: 1}) }

func TestACacheKeepsNineSizesAndGivesUpOneNotAskedForSince(t *testing.T) {
	var c cache
	kept := func(width float32) bool {
		out, ok := c.get(measuredAt(width), floatsView{})
		if ok {
			require.InDelta(t, width, out.size.w, 0)
		}

		return ok
	}
	for width := range cacheSize {
		c.store(measuredAt(float32(width)), wideAs(float32(width)), floatsView{})
	}
	for width := range cacheSize {
		assert.True(t, kept(float32(width)), "size %d of nine", width)
	}

	c.store(measuredAt(100), wideAs(100), floatsView{})
	assert.True(t, kept(100))
	assert.False(t, kept(0), "all were asked for: the first goes")
	c.store(measuredAt(101), wideAs(101), floatsView{})
	assert.True(t, kept(100), "asked for since")
	assert.Len(t, c.measures, cacheSize)
}

func TestACacheClearedKeepsNothingButItsRoom(t *testing.T) {
	var c cache
	c.store(measuredAt(10), wideAs(10), floatsView{})

	c.clear()

	_, ok := c.get(measuredAt(10), floatsView{})
	assert.False(t, ok)
	assert.Empty(t, c.measures)
	assert.Equal(t, firstMeasures, cap(c.measures))
}
