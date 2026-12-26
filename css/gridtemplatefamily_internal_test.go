package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

func TestATemplateIsReadWithNothingOfTheElement(t *testing.T) {
	t.Parallel()

	_, ok := readTemplate(nil)
	assert.False(t, ok, "a value of no component reads as nothing")

	none, ok := readTemplate(namesValue(t, "grid-template-columns: none"))
	assert.True(t, ok)
	assert.Equal(t, values.Template{}, none)

	tracks, _ := readTemplate(namesValue(t, "grid-template-columns: 2em repeat(3, 1fr)"))
	require.Len(t, tracks.Tracks, 2)
	assert.Equal(t, 2.0, tracks.Tracks[0].Tracks[0].Min.Em())
	assert.Equal(t, 3, tracks.Tracks[1].Count)

	subgrid, _ := readTemplate(namesValue(t, "grid-template-rows: subgrid [a] repeat(auto-fill, [b])"))
	assert.Equal(t, values.Template{
		Subgrid: true,
		Lines: []computed.TrackRepeat{
			{Count: 1, Names: [][]string{{"a"}}},
			{Count: computed.AutoFill, Names: [][]string{{"b"}}},
		},
	}, subgrid)
}

func TestATemplateIsResolvedOnTheElementAndInheritedWhole(t *testing.T) {
	t.Parallel()
	type template struct {
		tracks  []computed.TrackRepeat
		subgrid bool
	}
	templates := map[string]func(c *computed.Computed) template{
		"grid-template-columns": func(c *computed.Computed) template {
			return template{tracks: c.Columns, subgrid: c.Subgrid.Width}
		},
		"grid-template-rows": func(c *computed.Computed) template {
			return template{tracks: c.Rows, subgrid: c.Subgrid.Height}
		},
	}
	once := func(least, most computed.Length) computed.TrackRepeat {
		return computed.TrackRepeat{
			Count:  1,
			Tracks: []computed.Track{{Min: least, Max: most}},
		}
	}
	share := computed.Length{Kind: computed.Fr, Px: 1}
	twoEm := computed.Px(20)

	forms := map[string]template{
		"none":    {},
		"1fr 2em": {tracks: []computed.TrackRepeat{once(share, share), once(twoEm, twoEm)}},
		"minmax(10%, 3em) auto": {tracks: []computed.TrackRepeat{
			once(pct(10), computed.Px(30)),
			once(computed.Length{}, computed.Length{}),
		}},
		"[a] repeat(auto-fill, [b] 2em) [c]": {tracks: []computed.TrackRepeat{{
			Count:    computed.AutoFill,
			Repeated: true,
			Tracks:   []computed.Track{{Min: twoEm, Max: twoEm}},
			Names:    [][]string{{"b"}, nil},
			Before:   []string{"a"},
			After:    []string{"c"},
		}}},
		"subgrid": {subgrid: true},
		"subgrid [a b] [c]": {
			subgrid: true,
			tracks: []computed.TrackRepeat{
				{Count: 1, Names: [][]string{{"a", "b"}}},
				{Count: 1, Names: [][]string{{"c"}}},
			},
		},
	}

	for name, of := range templates {
		require.NotNil(t, languageProps[name].read, "%s is read once, at parse", name)
		for value, want := range forms {
			style := resolvedOn(t, cascade.Element{}, "font-size: 10px; "+name+": "+value)

			assert.Equal(t, want, of(style), "%s: %s", name, value)
			assert.Equal(t, want, of(inheriting(t, style, name)), "%s: %s, inherited", name, value)
		}
	}
}
