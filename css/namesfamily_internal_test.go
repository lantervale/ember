package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

// namesValue is the whole value of a declaration, checked.
func namesValue(t *testing.T, declaration string) []Component {
	t.Helper()
	decls, warns := ParseInline(declaration, Browser())
	require.Empty(t, warns, declaration)
	require.Len(t, decls, 1, declaration)

	return items(sourceOf(&decls[0]).value())
}

func TestTheNamingLonghandsAreReadByTheirWordsAlone(t *testing.T) {
	t.Parallel()
	_, ok := readQuotes(nil)
	assert.False(t, ok, "a value of no component reads as nothing")

	for _, name := range []string{
		"quotes", "hyphenate-character", "anchor-name", "anchor-scope", "position-anchor",
	} {
		assert.NotNil(t, languageProps[name].read, "%s is read once, at parse", name)
	}
}

func TestTheNamingLonghandsAreStoredAndInheritedWhole(t *testing.T) {
	t.Parallel()
	type kept struct {
		quotes       []string
		quotesNone   bool
		hyphenChosen bool
		hyphen       string
		anchoring    computed.Anchoring
	}
	keptOf := func(c *computed.Computed) kept {
		return kept{
			quotes:       c.Quotes,
			quotesNone:   c.QuotesNone,
			hyphenChosen: c.HyphenChosen,
			hyphen:       c.HyphenChar,
			anchoring:    c.Anchoring,
		}
	}

	for property, forms := range map[string]map[string]kept{
		"quotes": {
			"none":            {quotesNone: true},
			"auto":            {},
			`"«" "»" "‹" "›"`: {quotes: []string{"«", "»", "‹", "›"}},
		},
		"hyphenate-character": {
			"auto": {},
			`"-"`:  {hyphenChosen: true, hyphen: "-"},
		},
		"anchor-name": {
			"none":     {},
			"--a":      {anchoring: computed.Anchoring{Names: []string{"--a"}}},
			"--a, --b": {anchoring: computed.Anchoring{Names: []string{"--a", "--b"}}},
		},
		"anchor-scope": {
			"none": {},
			"all":  {anchoring: computed.Anchoring{Scope: computed.ScopeAll}},
			"--a, --b": {anchoring: computed.Anchoring{
				Scope:      computed.ScopeNames,
				ScopeNames: []string{"--a", "--b"},
			}},
		},
		"position-anchor": {
			"normal": {},
			"auto":   {anchoring: computed.Anchoring{Anchor: computed.AnchorAuto}},
			"none":   {anchoring: computed.Anchoring{Anchor: computed.AnchorNone}},
			"--a":    {anchoring: computed.Anchoring{Anchor: computed.AnchorNamed, AnchorName: "--a"}},
		},
	} {
		for value, want := range forms {
			want.anchoring.Visibility = computed.AnchorsVisible
			style := resolvedOn(t, cascade.Element{}, property+": "+value)

			assert.Equal(t, want, keptOf(style), "%s: %s", property, value)
			assert.Equal(t, want, keptOf(inheriting(t, style, property)), "%s: %s, inherited", property, value)
		}
	}
}
