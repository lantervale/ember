package css_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// backgrounds are the backgrounds written in Go in one call, by the text of each.
func backgrounds() map[string]style.Group {
	return map[string]style.Group{
		"none":       style.Background(style.NoImage),
		"url(a.png)": style.Background(style.Picture("a.png")),
		"inherit":    style.Background(style.Inherit),
		"initial":    style.Background(style.Initial),
	}
}

// backgroundLonghands are the longhands Background gives, each by the text it is
// written as.
func backgroundLonghands(t *testing.T, given style.Group) map[string]string {
	t.Helper()
	said, err := css.RuleText(style.Rule(selector.Any(), given))
	require.NoError(t, err)

	inside := strings.TrimSuffix(strings.TrimPrefix(said, "* { "), "; }")
	longhands := map[string]string{}
	for declared := range strings.SplitSeq(inside, "; ") {
		name, value, ok := strings.Cut(declared, ": ")
		require.True(t, ok, declared)
		longhands[name] = value
	}

	return longhands
}

// A background in one call sets each longhand its text does, and so takes away the
// colour a rule before it gave. The text gives the colour transparent where Go
// gives it initial, as Chrome writes it (TestChromeSetsTheLonghandsOfABackgroundAsGoDoes):
// both are no colour.
func TestABackgroundWrittenInGoIsTheOneOfItsText(t *testing.T) {
	t.Parallel()

	for text, given := range backgrounds() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			require.Len(t, given, len(css.LonghandsOf("background")))
			for i, name := range css.LonghandsOf("background") {
				assert.Equal(t, name, given[i].Name())
			}

			red := style.BackgroundColor(style.RGB(255, 0, 0))
			inGo, warns := cascade.SheetOf("item", style.Rule(selector.Tag("p"), red, given))
			require.Empty(t, warns)
			inText, warns := css.Parse("item", "p { background-color: red; background: "+text+"; }")
			require.Empty(t, warns)

			initial, warns := css.Parse("item", "p { background-color: red; background-color: initial; }")
			require.Empty(t, warns)

			for _, name := range css.LonghandsOf("background") {
				want := computedUnder(inText, name)
				if name == "background-color" && text != "inherit" {
					// a text gives the colour transparent, Go and Chrome initial: the same
					want = computedUnder(initial, name)
				}
				assert.Equal(t, want, computedUnder(inGo, name), name)
			}
			assert.Len(t, backgroundLonghands(t, given), len(given))
		})
	}
}

// No background in Go draws no colour, whatever rule came before it.
func TestNoBackgroundInGoDrawsNoColour(t *testing.T) {
	t.Parallel()
	red := style.BackgroundColor(style.RGB(255, 0, 0))

	sheet, warns := cascade.SheetOf("item", style.Rule(selector.Tag("p"), red, style.Background(style.NoImage)))

	require.Empty(t, warns)
	none, _ := css.Parse("item", "p { }")
	assert.Equal(t, computedUnder(none, "background-color"), computedUnder(sheet, "background-color"))
	assert.Equal(t, "none", computedUnder(sheet, "background-image"))
}
