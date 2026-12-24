package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// namesValue is the whole value of a declaration, checked.
func namesValue(t *testing.T, declaration string) []Component {
	t.Helper()
	decls, warns := ParseInline(declaration, Browser())
	require.Empty(t, warns, declaration)
	require.Len(t, decls, 1, declaration)

	return items(sourceOf(&decls[0]).value)
}

func TestTheNamingLonghandsAreReadThenResolvedAndStored(t *testing.T) {
	t.Parallel()
	quotes := describedQuotes()
	_, ok := readQuotes(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
	marks, ok := readQuotes(namesValue(t, `quotes: "«" "»" "‹" "›"`))
	assert.True(t, ok)
	assert.Equal(t, computedQuotes{marks: []string{"«", "»", "‹", "›"}}, marks, "read with nothing of the element")
	none, _ := readQuotes(namesValue(t, "quotes: none"))
	assert.Equal(t, computedQuotes{none: true}, none)
	auto, _ := readQuotes(namesValue(t, "quotes: auto"))
	assert.Equal(t, computedQuotes{}, auto, "auto is the language's own")

	hyphen, _ := readHyphenateCharacter(namesValue(t, `hyphenate-character: "-"`)[0])
	assert.Equal(t, computedHyphenChar{chosen: true, char: "-"}, hyphen)
	hyphenAuto, _ := readHyphenateCharacter(word("auto"))
	assert.Equal(t, computedHyphenChar{}, hyphenAuto)

	names, _ := readAnchorNames(namesValue(t, "anchor-name: --a, --b"))
	assert.Equal(t, []string{"--a", "--b"}, names)
	noNames, _ := readAnchorNames(namesValue(t, "anchor-name: none"))
	assert.Nil(t, noNames)
	scope, _ := readAnchorScope(namesValue(t, "anchor-scope: --a"))
	assert.Equal(t, computedAnchorScope{scope: computed.ScopeNames, names: []string{"--a"}}, scope)
	all, _ := readAnchorScope(namesValue(t, "anchor-scope: all"))
	assert.Equal(t, computedAnchorScope{scope: computed.ScopeAll}, all)
	named, _ := readPositionAnchor(namesValue(t, "position-anchor: --a")[0])
	assert.Equal(t, computedPositionAnchor{anchor: computed.AnchorNamed, name: "--a"}, named)

	x := &ctx{c: computed.Blank()}
	assert.Equal(t, marks, quotes.resolve(x, marks), "the value is its own computed value")
	p := bothHalves["quotes"]
	p.readAndPlace(x, namesValue(t, "quotes: none"))
	assert.True(t, x.c.QuotesNone, "the table's entry is the described one")
	assert.Nil(t, x.c.Quotes)
	assert.NotNil(t, p.read, "a declaration reads it once, at parse")
	child := computed.Blank()
	p.inherit(child, x.c)
	assert.True(t, child.QuotesNone, "inherited whole")
}

// What the table's entries read at parse and place on the element is what
// their set gives, for the forms the five grammars take.
func TestANamingValuePlacedIsTheValueSet(t *testing.T) {
	t.Parallel()
	forms := map[string][]string{
		"quotes":              {"none", "auto", `"a" "b"`, `"a" "b" "c" "d"`},
		"hyphenate-character": {"auto", `"-"`, `"‐"`},
		"anchor-name":         {"none", "--a", "--a, --b"},
		"anchor-scope":        {"none", "all", "--a", "--a, --b"},
		"position-anchor":     {"auto", "none", "--a"},
	}
	type kept struct {
		quotes     []string
		quotesNone bool
		hyphen     computedHyphenChar
		anchoring  computed.Anchoring
	}
	keptOf := func(c *computed.Computed) kept {
		return kept{
			quotes:     c.Quotes,
			quotesNone: c.QuotesNone,
			hyphen:     computedHyphenChar{chosen: c.HyphenChosen, char: c.HyphenChar},
			anchoring:  c.Anchoring,
		}
	}
	for name, values := range forms {
		p := bothHalves[name]
		assert.Equal(t, discrete, p.anim.kind, name)
		for _, value := range values {
			v := namesValue(t, name+": "+value)
			set := &ctx{c: computed.Blank()}
			p.readAndPlace(set, v)

			s, ok := p.read(v)
			require.True(t, ok, "%s: %s", name, value)
			placed := &ctx{c: computed.Blank()}
			p.place(placed, s)

			assert.Equal(t, keptOf(set.c), keptOf(placed.c), "%s: %s", name, value)
		}
	}
}
