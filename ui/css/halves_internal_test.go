package css

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

// The two tables name the same longhands, those of properties: one missing from
// either would be read and never placed, or placed and never read.
func TestTheTwoTablesNameTheSameLonghands(t *testing.T) {
	t.Parallel()

	engine := slices.Sorted(maps.Keys(engineProps))
	language := slices.Sorted(maps.Keys(languageProps))
	assert.Equal(t, engine, language)
	assert.Len(t, order, len(engine))
}

func TestEveryLonghandHasBothItsHalves(t *testing.T) {
	t.Parallel()

	for name, p := range bothHalves {
		assert.NotNil(t, p.inherit, "%s is inherited", name)
		assert.NotNil(t, p.place, "%s is placed", name)
		assert.NotNil(t, p.settle, "%s settles a late value", name)
		assert.NotNil(t, p.read, "%s is read", name)
		assert.NotNil(t, p.late, "%s is read late", name)
		assert.NotNil(t, p.moving, "%s is written while it moves", name)
	}
}

// The two halves of a longhand meet by the type of its specified value: what one
// reads, late or not, the other takes.
func TestWhatALonghandReadsIsWhatItPlacesAndSettles(t *testing.T) {
	t.Parallel()

	agreeing := 0
	for name, p := range bothHalves {
		initial := initialValue(name)
		specified, read := p.read(items(initial))
		if !read {
			continue
		}
		x := &ctx{c: computed.Blank(), parent: computed.Blank(), env: &measures{}}

		assert.NotPanics(t, func() { p.place(x, specified) }, "%s places what it reads", name)
		assert.NotPanics(t, func() { p.settle(x, p.late(name, name, initial)) }, "%s settles what it reads late", name)
		agreeing++
	}
	t.Logf("%d of %d longhands", agreeing, len(bothHalves))
}

// A longhand kept in several fields has no one value for its language to write.
func TestAValueOfSeveralFieldsHasNoTextWhileItMoves(t *testing.T) {
	t.Parallel()
	c := computed.Blank()

	assert.Empty(t, bothHalves["display"].writtenMoving(c))
	assert.Equal(t, "auto", bothHalves["width"].writtenMoving(c))
}
