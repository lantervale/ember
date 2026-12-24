package computed //nolint:testpackage // reaches the table itself: its key, its chains, its cap

import (
	"strconv"
	"testing"
	"unique"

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

// A forgotten entry leaves a place in its chain: the entries after it keep
// their ranks and are found past it, and the next entry under the key takes
// the place.
func TestAForgottenPlaceInAChainIsSkippedThenTakenAgain(t *testing.T) {
	t.Parallel()
	table := &fadeTable{entries: map[uint64][]*fadeEntry{}}
	first, second := []Fade{{Source: "first"}}, []Fade{fadeOfRed(0.5)}
	key := fadeKeyOf(second)
	table.entries[key] = []*fadeEntry{{fades: first, used: 1}, {fades: second, used: 2}}
	table.count = 2

	table.forgetOldest()

	assert.Equal(t, 1, table.count)
	assert.Equal(t, fadeAddressOf(key, 1), table.address(second), "found past the place")
	_, ok := table.at(fadeAddressOf(key, 0))
	assert.False(t, ok, "the place answers nothing")
	assert.Equal(t, 0, table.place(key, &fadeEntry{fades: first}), "the place taken again")
	assert.Equal(t, 2, table.count)
	got, ok := table.at(fadeAddressOf(key, 0))
	require.True(t, ok)
	assert.Equal(t, first, got)
}

// Once every entry under a key is forgotten, the key goes, and the next
// entry under it starts a chain again.
func TestAKeyWhoseEntriesAreAllForgottenStartsAgain(t *testing.T) {
	t.Parallel()
	table := &fadeTable{entries: map[uint64][]*fadeEntry{}}
	list := []Fade{{Source: "alone"}}
	address := table.address(list)

	table.forgetOldest()

	assert.Empty(t, table.entries, "the key went with its one entry")
	assert.Equal(t, address, table.address(list), "the same address again")
	assert.Equal(t, 1, table.count)
}

// Two stops that differ by their calc() alone are two pictures.
func TestStopsDifferingByTheirCalcAloneAreTwoPictures(t *testing.T) {
	t.Parallel()
	stopWith := func(code string) Stop {
		at := Length{Kind: Fixed, Calc: unique.Make(Calc{code: code})}
		return Stop{Color: color.RGB(1, 0, 0), At: at, Placed: true}
	}
	one := []Fade{{Gradient: &Gradient{Kind: LinearGradient, Stops: []Stop{stopWith("a")}}}}
	other := []Fade{{Gradient: &Gradient{Kind: LinearGradient, Stops: []Stop{stopWith("b")}}}}

	assert.NotEqual(t, fadeKeyOf(one), fadeKeyOf(other))
}
