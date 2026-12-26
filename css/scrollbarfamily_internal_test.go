package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

func TestTheScrollbarLonghandsAreReadByTheirWordsAlone(t *testing.T) {
	t.Parallel()
	_, ok := one(readScrollbarWidth)(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
	_, ok = readScrollbarWidth(word("wide"))
	assert.False(t, ok, "a word that is no width reads as nothing")
	_, ok = readScrollbarGutter(nil)
	assert.False(t, ok)

	assert.NotNil(t, languageProps["scrollbar-width"].read, "a declaration reads it once, at parse")
	assert.NotNil(t, languageProps["scrollbar-gutter"].read)
}

func TestTheScrollbarLonghandsSetTheirFlagsAndAreInheritedWhole(t *testing.T) {
	t.Parallel()
	type flags struct{ none, thin, stable, bothEdges bool }
	flagsOf := func(c *computed.Computed) flags {
		return flags{
			none:      c.ScrollbarNone,
			thin:      c.ScrollbarThin,
			stable:    c.GutterStable,
			bothEdges: c.GutterBothEdges,
		}
	}

	for property, forms := range map[string]map[string]flags{
		"scrollbar-width": {
			"auto": {},
			"thin": {thin: true},
			"none": {none: true},
		},
		"scrollbar-gutter": {
			"auto":              {},
			"stable":            {stable: true},
			"stable both-edges": {stable: true, bothEdges: true},
			"both-edges stable": {stable: true, bothEdges: true},
		},
	} {
		for value, want := range forms {
			style := resolvedOn(t, cascade.Element{}, property+": "+value)

			assert.Equal(t, want, flagsOf(style), "%s: %s", property, value)
			assert.Equal(t, want, flagsOf(inheriting(t, style, property)), "%s: %s, inherited", property, value)
		}
	}
}
