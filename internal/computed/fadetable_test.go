package computed //nolint:testpackage // reaches the table itself: its key, its chains, its cap

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
)

func fadeOfRed(share float32) Fade {
	return Fade{Color: color.RGB(1, 0, 0), Colored: true, Share: share, Shared: true}
}

// The same pictures give the same address, and the address gives the
// pictures back; pictures that differ by one field give another.
func TestACrossFadesAddressNamesItsPicturesOnce(t *testing.T) {
	t.Parallel()
	t.Cleanup(func() { fades = fadeTable{entries: map[uint64][]*fadeEntry{}} })
	list := []Fade{{Source: "a.png"}, fadeOfRed(0.5)}

	address := FadeAddress(list)
	again := FadeAddress([]Fade{{Source: "a.png"}, fadeOfRed(0.5)})
	other := FadeAddress([]Fade{{Source: "a.png"}, fadeOfRed(0.4)})

	assert.True(t, IsFadeAddress(address), address)
	assert.Equal(t, address, again, "the same pictures")
	assert.NotEqual(t, address, other, "another share")
	got, ok := FadesAt(address)
	require.True(t, ok)
	assert.Equal(t, list, got)
	assert.False(t, IsFadeAddress("a.png"))
	_, ok = FadesAt("a.png")
	assert.False(t, ok, "a picture's own address")
	_, ok = FadesAt(fadeAddressPrefix + "nope")
	assert.False(t, ok, "no key")
}

// Two gradients that differ by their angle, their stops or their centre
// are two pictures; a gradient and none are too.
func TestGradientsOfACrossFadeAreToldApart(t *testing.T) {
	t.Parallel()
	t.Cleanup(func() { fades = fadeTable{entries: map[uint64][]*fadeEntry{}} })
	gradient := func(angle float32, stops ...Stop) *Gradient {
		return &Gradient{Kind: LinearGradient, Angle: angle, Stops: stops}
	}
	stops := []Stop{{Color: color.RGB(1, 0, 0)}, {Color: color.RGB(0, 0, 1), At: Percent(100), Placed: true}}

	at30 := FadeAddress([]Fade{{Gradient: gradient(30, stops...)}})
	at60 := FadeAddress([]Fade{{Gradient: gradient(60, stops...)}})
	oneStop := FadeAddress([]Fade{{Gradient: gradient(30, stops[0])}})
	none := FadeAddress([]Fade{{Source: ""}})

	assert.NotEqual(t, at30, at60)
	assert.NotEqual(t, at30, oneStop)
	assert.NotEqual(t, at30, none)
	assert.Equal(t, at30, FadeAddress([]Fade{{Gradient: gradient(30, stops...)}}))
}

// Pictures whose keys collide are ranked after the key, each with its own
// address.
func TestCollidingPicturesAreRanked(t *testing.T) {
	t.Parallel()
	table := &fadeTable{entries: map[uint64][]*fadeEntry{}}
	key := fadeKeyOf([]Fade{fadeOfRed(0.5)})
	table.entries[key] = []*fadeEntry{{fades: []Fade{{Source: "elsewhere"}}}}
	table.count = 1

	address := table.address([]Fade{fadeOfRed(0.5)})

	assert.Equal(t, fadeAddressOf(key, 1), address)
	got, ok := table.at(address)
	require.True(t, ok)
	assert.Equal(t, []Fade{fadeOfRed(0.5)}, got)
	first, ok := table.at(fadeAddressOf(key, 0))
	require.True(t, ok)
	assert.Equal(t, "elsewhere", first[0].Source)
	_, ok = table.at(fadeAddressOf(key, 2))
	assert.False(t, ok, "no third")
}

// Past its cap the table forgets the picture asked for the longest ago,
// and that one alone; asking for an address keeps it recent.
func TestTheTableForgetsTheLeastRecentlyAskedPastItsCap(t *testing.T) {
	t.Parallel()
	table := &fadeTable{entries: map[uint64][]*fadeEntry{}}
	addresses := make([]string, fadeTableCap)
	for i := range addresses {
		addresses[i] = table.address([]Fade{{Source: strconv.Itoa(i)}})
	}
	_, ok := table.at(addresses[0])
	require.True(t, ok, "the first, asked for again, is recent")

	one := table.address([]Fade{{Source: "one more"}})

	assert.Equal(t, fadeTableCap, table.count)
	_, ok = table.at(addresses[0])
	assert.True(t, ok, "kept: asked for")
	_, ok = table.at(addresses[1])
	assert.False(t, ok, "forgotten: the least recent")
	_, ok = table.at(addresses[2])
	assert.True(t, ok)
	_, ok = table.at(one)
	assert.True(t, ok)
}
