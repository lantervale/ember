package fonts //nolint:testpackage // tests unexported internals

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/ui/internal/computed"
)

func TestTheMeasuredTextIsACacheThatCountsAndEmpties(t *testing.T) {
	s := Builtin()
	var r caches.Registry
	s.AddCaches(&r)
	f := computed.Font{Family: []string{"Go"}, Size: 16, Weight: 400}

	first := s.Advance(f, "measured")
	s.Advance(f, "measured")
	s.Advance(f, "once")
	stats := r.Stats()

	assert.Equal(t, "measured text", stats[0].Name)
	assert.Equal(t, 2, stats[0].Entries)
	assert.Positive(t, stats[0].Bytes)
	assert.Equal(t, DefaultKeptMeasures, stats[0].Limit)
	assert.True(t, stats[0].LimitBytes)
	assert.Equal(t, [2]uint64{1, 2}, [2]uint64{stats[0].Hits, stats[0].Misses})

	r.Empty("measured text")
	emptied := r.Stats()[0]

	assert.Equal(t, caches.Stats{Name: "measured text", Limit: DefaultKeptMeasures, LimitBytes: true}, emptied,
		"nothing held, the counts over")
	//nolint:testifylint // a width kept exactly
	assert.Equal(t, first, s.Advance(f, "measured"), "measured again to the same width")
}

func TestTheShapedRunsAreACacheThatCountsAndEmpties(t *testing.T) {
	s := Builtin()
	ttf, err := os.ReadFile("../../../internal/shape/testdata/go-features.ttf")
	require.NoError(t, err)
	require.NoError(t, s.Add("Featured", 400, false, ttf))
	var r caches.Registry
	s.AddCaches(&r)
	f := computed.Font{Family: []string{"Featured"}, Size: 16, Weight: 400}

	first := s.Advance(f, "office")
	s.advances.Empty()
	s.Advance(f, "office")
	stats := r.Stats()[1]

	assert.Equal(t, "shaped runs", stats.Name)
	assert.Equal(t, maxShaped, stats.Limit)
	assert.False(t, stats.LimitBytes, "a count of runs")
	assert.Positive(t, stats.Entries)
	assert.Positive(t, stats.Bytes)
	assert.Positive(t, stats.Misses)

	r.Empty("shaped runs")
	emptied := r.Stats()[1]

	assert.Equal(t, caches.Stats{Name: "shaped runs", Limit: maxShaped}, emptied)
	//nolint:testifylint // a width kept exactly
	assert.Equal(t, first, s.Advance(f, "office"), "shaped again to the same width")
}
