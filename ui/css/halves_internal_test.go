package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestEveryLonghandHasBothItsHalves(t *testing.T) {
	t.Parallel()

	for name, p := range props {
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

	met := 0
	for name, p := range props {
		initial := initialValue(name)
		specified, read := p.read(items(initial))
		if !read {
			continue
		}
		x := &ctx{c: computed.Blank(), parent: computed.Blank(), env: &measures{}}

		assert.NotPanics(t, func() { p.place(x, specified) }, "%s places what it reads", name)
		assert.NotPanics(t, func() { p.settle(x, p.late(name, name, initial)) }, "%s settles what it reads late", name)
		met++
	}
	t.Logf("%d of %d longhands", met, len(props))
}

// A longhand kept in several fields has no one value for its language to write.
func TestAValueOfSeveralFieldsHasNoTextWhileItMoves(t *testing.T) {
	t.Parallel()
	c := computed.Blank()

	assert.Empty(t, props["display"].writtenMoving(c))
	assert.Equal(t, "auto", props["width"].writtenMoving(c))
}
