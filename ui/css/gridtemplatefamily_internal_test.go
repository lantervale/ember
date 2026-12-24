package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

func TestATemplateIsReadWithNothingOfTheElement(t *testing.T) {
	t.Parallel()

	_, ok := readTemplate(nil)
	assert.False(t, ok, "a value of no component reads as nothing")

	none, ok := readTemplate(namesValue(t, "grid-template-columns: none"))
	assert.True(t, ok)
	assert.Equal(t, specifiedTemplate{}, none)

	tracks, _ := readTemplate(namesValue(t, "grid-template-columns: 2em repeat(3, 1fr)"))
	require.Len(t, tracks.Tracks, 2)
	assert.Equal(t, 2.0, tracks.Tracks[0].Tracks[0].Min.Em())
	assert.Equal(t, 3, tracks.Tracks[1].Count)

	subgrid, _ := readTemplate(namesValue(t, "grid-template-rows: subgrid [a] repeat(auto-fill, [b])"))
	assert.Equal(t, specifiedTemplate{
		Subgrid: true,
		Lines: []computed.TrackRepeat{
			{Count: 1, Names: [][]string{{"a"}}},
			{Count: computed.AutoFill, Names: [][]string{{"b"}}},
		},
	}, subgrid)
}

// What the table's entries read at parse and place on the element is what their
// set gives, and a child inherits it whole.
func TestATemplatePlacedIsTheTemplateSet(t *testing.T) {
	t.Parallel()
	fields := map[string]templateField{
		"grid-template-columns": func(c *computed.Computed) (*[]computed.TrackRepeat, *bool) {
			return &c.OwnGrid().Columns, &c.OwnGrid().Subgrid.Width
		},
		"grid-template-rows": func(c *computed.Computed) (*[]computed.TrackRepeat, *bool) {
			return &c.OwnGrid().Rows, &c.OwnGrid().Subgrid.Height
		},
	}
	values := []string{
		"none", "1fr 2em", "minmax(10%, 3em) auto", "[a] repeat(auto-fill, [b] 2em) [c]", "subgrid",
		"subgrid [a b] [c]",
	}

	for name, field := range fields {
		p := bothHalves[name]
		require.NotNil(t, p.read, "%s is read once, at parse", name)
		for _, value := range values {
			written := namesValue(t, name+": "+value)
			set := &ctx{c: computed.Blank(), em: 10}
			p.readAndPlace(set, written)

			specified, ok := p.read(written)
			require.True(t, ok, "%s: %s", name, value)
			placed := &ctx{c: computed.Blank(), em: 10}
			p.place(placed, specified)
			child := computed.Blank()
			p.inherit(child, placed.c)

			assert.Equal(t, field.of(set.c), field.of(placed.c), "%s: %s", name, value)
			assert.Equal(t, field.of(placed.c), field.of(child), "%s: %s", name, value)
		}
	}
}

func TestASubgridFlipsWhereTracksInterpolate(t *testing.T) {
	t.Parallel()
	p := bothHalves["grid-template-columns"]
	styled := func(value string) *computed.Computed {
		x := &ctx{c: computed.Blank(), em: 10}
		p.readAndPlace(x, namesValue(t, "grid-template-columns: "+value))

		return x.c
	}
	narrow, wide, subgrid := styled("10px"), styled("30px"), styled("subgrid")
	moving := computed.Blank()

	assert.True(t, p.anim.lerp(moving, narrow, wide, 0.5))
	assert.Equal(t, float32(20), moving.OwnGrid().Columns[0].Tracks[0].Min.Px)
	assert.False(t, p.anim.lerp(moving, narrow, subgrid, 0.5))
	assert.False(t, p.anim.add(moving, subgrid, wide, false))
	assert.True(t, p.anim.equal(subgrid, styled("subgrid")))
	assert.False(t, p.anim.equal(subgrid, styled("none")))
}
