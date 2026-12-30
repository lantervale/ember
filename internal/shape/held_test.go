package shape_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/internal/fontfile"
	"github.com/lantervale/ember/internal/shape"
)

// TestHeldIsAboutWhatAFontReadTakes reads one font many times, for what the heap gains by each.
func TestHeldIsAboutWhatAFontReadTakes(t *testing.T) {
	const copies = 50
	files := make([]*fontfile.Font, copies)
	shapers := make([]*shape.Font, copies)

	before := liveHeap()
	for i := range files {
		file, err := fontfile.Parse(goregular.TTF)
		require.NoError(t, err)
		files[i] = file
	}
	parsed := liveHeap()
	for i, file := range files {
		shapers[i] = shape.Parse(file, goregular.TTF)
	}
	shaped := liveHeap()

	assert.InEpsilon(t, (parsed-before)/copies, files[0].Held(), 0.25)
	assert.InEpsilon(t, (shaped-parsed)/copies, shapers[0].Held(), 0.25)
	runtime.KeepAlive(files)
	runtime.KeepAlive(shapers)
}

func TestHeldGrowsAsAFontShapes(t *testing.T) {
	file, err := fontfile.Parse(goregular.TTF)
	require.NoError(t, err)
	shaper := shape.Parse(file, goregular.TTF)
	unread := shaper.Held()

	shaper.Plan(shape.MakeTag("latn"), "")

	assert.Greater(t, shaper.Held(), unread)
	assert.Zero(t, (*shape.Font)(nil).Held())
}

// liveHeap is the bytes of the heap that are reached.
func liveHeap() int {
	runtime.GC()
	runtime.GC()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return int(m.HeapAlloc)
}
