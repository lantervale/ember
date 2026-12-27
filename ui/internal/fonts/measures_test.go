package fonts //nolint:testpackage // tests unexported internals

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

// heldHeap is what the heap holds after a collection.
func heldHeap() int {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return int(m.HeapAlloc) //nolint:gosec // a test's heap
}

// TestTheMeasuredTextHoldsWhatItCounts fills a store with words and with texts between
// others, to under and over its limit.
func TestTheMeasuredTextHoldsWhatItCounts(t *testing.T) {
	word := func(i int) advanceKey {
		return advanceKey{font: 3, text: fmt.Sprintf("word%05d", i), own: all}
	}
	amid := func(i int) advanceKey {
		return advanceKey{font: 200, text: fmt.Sprintf("word%05d", i), lead: "“", trail: ",", own: all}
	}
	for _, c := range []struct {
		name  string
		key   func(int) advanceKey
		texts int
	}{
		{"words", word, 1000},
		{"words", word, 40000},
		{"words", word, 125000},
		{"words", word, 600000},
		{"texts between others", amid, 125000},
	} {
		before := heldHeap()
		a := &advances{}
		for i := range c.texts {
			a.put(c.key(i), measured{width: float32(i)})
		}
		held := heldHeap() - before
		counted := a.Stats().Bytes
		name := fmt.Sprintf("%d %s, %d kept", c.texts, c.name, a.kept())
		assert.LessOrEqual(t, held, counted*11/10, "%s: more is held than counted", name)
		assert.LessOrEqual(t, counted, held*5/4, "%s: more is counted than held", name)
		assert.LessOrEqual(t, counted, DefaultKeptMeasures, name)
		runtime.KeepAlive(a)
	}
}

func TestALongArticlesTextsAreKeptWhole(t *testing.T) {
	a := &advances{}
	const texts = 125000
	for i := range texts {
		a.put(advanceKey{text: fmt.Sprintf("word%05d", i), lead: "“", trail: ",", own: all}, measured{width: 1})
	}
	assert.Equal(t, texts, a.kept())
}

func TestKeysThatDifferPackDifferently(t *testing.T) {
	keys := []advanceKey{
		{text: "ab", own: all},
		{font: 1, text: "ab", own: all},
		{font: 'a', text: "b", own: all},
		{text: "ab"},
		{text: "ab", own: part{0, 1}},
		{text: "b", before: "a", own: all},
		{text: "b", lead: "a", own: all},
		{text: "a", trail: "b", own: all},
		{text: "a", after: "b", own: all},
		{before: "ab", own: all},
		{lead: "ab", own: all},
		{lead: "a", trail: "b", own: all},
		{before: "a", after: "b", own: all},
		{own: all},
	}
	packed := map[string]advanceKey{}
	for _, k := range keys {
		as := string(k.pack(nil))
		other, taken := packed[as]
		assert.False(t, taken, "%+v packs as %+v", k, other)
		packed[as] = k
	}
}

func TestReadingAMeasuredTextAllocatesNothing(t *testing.T) {
	a := &advances{}
	k := advanceKey{text: "word", lead: "“", trail: ",", own: all}
	a.put(k, measured{width: 7})

	allocated := testing.AllocsPerRun(100, func() {
		m, ok := a.get(k)
		if !ok || m.width != 7 {
			t.Error("not held")
		}
	})
	assert.Zero(t, allocated)
}
