package memsize_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/memsize"
)

func TestAStructIsCountedWithoutWhatItPointsTo(t *testing.T) {
	type list struct {
		value int64
		next  *list
	}
	two := &list{value: 1, next: &list{value: 2}}

	assert.Equal(t, 16, memsize.Struct(two))
	assert.Zero(t, memsize.Struct[list](nil))
}

func TestASliceIsCountedWithTheRoomPastItsLength(t *testing.T) {
	assert.Equal(t, 40, memsize.Slice(make([]int32, 3, 10)))
	assert.Zero(t, memsize.Slice[int](nil))
}

func TestAMapIsCountedAboutAsTheHeapHoldsIt(t *testing.T) {
	assert.Zero(t, memsize.Map[int, int](nil))

	for _, size := range []int{1, 8, 100, 5000, 100_000} {
		copies := 2 + 20_000/size
		before := liveHeap()
		held := make([]map[int]int, copies)
		for i := range held {
			held[i] = map[int]int{}
			for k := range size {
				held[i][k] = k
			}
		}
		grown := liveHeap() - before

		assert.InEpsilon(t, grown, copies*memsize.Map(held[0]), 0.35, "%d pairs", size)
		runtime.KeepAlive(held)
	}
}

// liveHeap is the bytes of the heap that are reached.
func liveHeap() int {
	runtime.GC()
	runtime.GC()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return int(m.HeapAlloc)
}
