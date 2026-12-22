package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
)

// The rare look is shared until written: Blank styles point at one of
// zero values, a style started from the initial one at the initial's,
// and OwnRare gives a style a copy of its own once, which an Assign
// from it copies rather than shares.
func TestTheRareLookIsSharedUntilWritten(t *testing.T) {
	a, b := computed.Blank(), computed.Blank()
	require.Same(t, a.Rare, b.Rare, "two blank styles share the rare look")
	assert.False(t, a.OwnsRare())

	initial := computed.Initial()
	s := computed.Blank()
	s.Start(initial, initial)
	require.Same(t, initial.Rare, s.Rare, "a started style shares the initial's")

	own := s.OwnRare()
	require.NotSame(t, initial.Rare, own, "owned, the rare look is a copy")
	require.Same(t, own, s.Rare)
	require.Same(t, own, s.OwnRare(), "owning again keeps the one copy")
	assert.True(t, s.OwnsRare())
	own.ShapeMargin = computed.Px(3)
	assert.Equal(t, computed.Px(3), s.ShapeMargin, "the copy is read through the look")
	assert.NotEqual(t, computed.Px(3), initial.ShapeMargin, "the initial's is untouched")

	c := s.Clone()
	require.NotSame(t, s.Rare, c.Rare, "a clone of an owning style takes a copy, which the owner cannot change")
	assert.Equal(t, computed.Px(3), c.ShapeMargin)
	assert.True(t, c.Equal(s))

	d, e := computed.Blank(), computed.Blank()
	d.Assign(e)
	require.Same(t, e.Rare, d.Rare, "an assign from a style sharing its rare look shares it too")
	d.Assign(initial)
	require.NotSame(t, initial.Rare, d.Rare, "an assign from an owning style takes a copy")
	assert.True(t, computed.SharedGroupsUntouched())
}

// A Bare style has no text group of its own until it is started, when it
// shares its parent's, or writes one; a Blank one owns one from the
// start, and an Assign always copies.
func TestABareStyleSharesItsTextUntilWritten(t *testing.T) {
	a, b := computed.Bare(), computed.Bare()
	require.Same(t, a.Text, b.Text, "two bare styles share the zero text group")
	assert.True(t, a.SharesText())
	initial := computed.Initial()
	a.Start(initial, initial)
	require.Same(t, initial.Text, a.Text, "started, a style shares its parent's")
	a.OwnText()
	require.NotSame(t, initial.Text, a.Text)
	assert.False(t, a.SharesText())
	own := a.Text
	a.Start(initial, initial)
	a.OwnText()
	require.Same(t, own, a.Text, "started again, a style reuses the text group it made")

	c := computed.Blank()
	assert.False(t, c.SharesText(), "a blank style owns its text group")
	d := a.Clone()
	require.NotSame(t, a.Text, d.Text, "a clone copies the text group")
	assert.True(t, d.Equal(a))
	assert.True(t, computed.SharedGroupsUntouched())
}

// The flex and grid groups go the same way: a Bare style shares the
// zero ones, a started style the initial's, until a rule writes one.
func TestABareStyleSharesItsFlexAndGridUntilWritten(t *testing.T) {
	a, b := computed.Bare(), computed.Bare()
	require.Same(t, a.Flex, b.Flex)
	require.Same(t, a.Grid, b.Grid)
	initial := computed.Initial()
	a.Start(initial, initial)
	require.Same(t, initial.Flex, a.Flex, "started, a style shares the initial flex group")
	require.Same(t, initial.Grid, a.Grid, "and the initial grid group")
	assert.False(t, a.OwnsFlex())

	a.OwnFlex().Grow = 2
	assert.True(t, a.OwnsFlex())
	assert.Equal(t, float32(2), a.Grow)
	assert.Equal(t, float32(0), initial.Grow, "the initial's is untouched")
	own := a.Flex
	a.Start(initial, initial)
	require.Same(t, own, a.OwnFlex(), "started again, a style reuses the flex group it made")

	c := computed.Blank()
	assert.True(t, c.OwnsFlex() && c.OwnsGrid(), "a blank style owns them")
	d := a.Clone()
	require.NotSame(t, a.Flex, d.Flex, "a clone copies them")
	assert.True(t, d.Equal(a))
	assert.True(t, computed.SharedGroupsUntouched())
}
