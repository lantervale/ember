package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/style"
)

// The rare look is shared until written: Blank styles point at one of
// zero values, a style started from the initial one at the initial's,
// and OwnRare gives a style a copy of its own once, which an Assign
// from it copies rather than shares.
func TestTheRareLookIsSharedUntilWritten(t *testing.T) {
	a, b := style.Blank(), style.Blank()
	require.Same(t, a.Rare, b.Rare, "two blank styles share the rare look")
	assert.False(t, a.OwnsRare())

	initial := style.Initial()
	s := style.Blank()
	s.Start(initial, initial)
	require.Same(t, initial.Rare, s.Rare, "a started style shares the initial's")

	own := s.OwnRare()
	require.NotSame(t, initial.Rare, own, "owned, the rare look is a copy")
	require.Same(t, own, s.Rare)
	require.Same(t, own, s.OwnRare(), "owning again keeps the one copy")
	assert.True(t, s.OwnsRare())
	own.ShapeMargin = style.Px(3)
	assert.Equal(t, style.Px(3), s.ShapeMargin, "the copy is read through the look")
	assert.NotEqual(t, style.Px(3), initial.ShapeMargin, "the initial's is untouched")

	c := s.Clone()
	require.NotSame(t, s.Rare, c.Rare, "a clone of an owning style takes a copy, which the owner cannot change")
	assert.Equal(t, style.Px(3), c.ShapeMargin)
	assert.True(t, c.Equal(s))

	d, e := style.Blank(), style.Blank()
	d.Assign(e)
	require.Same(t, e.Rare, d.Rare, "an assign from a style sharing its rare look shares it too")
	d.Assign(initial)
	require.NotSame(t, initial.Rare, d.Rare, "an assign from an owning style takes a copy")
	assert.True(t, style.SharedRareUntouched())
}
