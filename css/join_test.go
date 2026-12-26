package css //nolint:testpackage // reads the sheets' rules as the cascade does

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
)

const ruleByRule = `/* a comment */
.a\:b { color: #f00 }
@media (min-width: 600px) { .wide { width: 10px } @media (min-height: 10px) { .tall { height: 1px } } }
@layer base, theme;
@layer theme { p { margin: 1px } }
@layer { p { margin: 2px } }
@font-face { font-family: "Mine"; src: url(mine.ttf) }
p::before { content: "} {" }
`

func TestParseRulesGivesEachTopLevelRuleItsOwnSheetAndText(t *testing.T) {
	parts, warns := ParseRules("site.css", ruleByRule, Browser())
	assert.Empty(t, warns)
	var texts []string
	for _, p := range parts {
		texts = append(texts, RuleSource(p))
	}
	assert.Equal(t, []string{
		`.a\:b { color: #f00 }`,
		`@media (min-width: 600px) { .wide { width: 10px } @media (min-height: 10px) { .tall { height: 1px } } }`,
		`@layer base, theme;`,
		`@layer theme { p { margin: 1px } }`,
		`@layer { p { margin: 2px } }`,
		`@font-face { font-family: "Mine"; src: url(mine.ttf) }`,
		`p::before { content: "} {" }`,
	}, texts)
	require.Len(t, parts[1].Rules, 2)
	assert.Equal(t, Pos{Line: 3, Col: 29}, parts[1].Rules[0].Pos(), "a rule stands where it does in the whole text")
}

func TestJoinedRulesCascadeAsTheWholeSheetDoes(t *testing.T) {
	whole, _ := Parse("site.css", ruleByRule, Browser())
	parts, _ := ParseRules("site.css", ruleByRule, Browser())
	joined, warns := Join("site.css", "", parts)
	assert.Empty(t, warns)
	require.Len(t, joined.Rules, len(whole.Rules))
	for i, r := range whole.Rules {
		got := joined.Rules[i]
		assert.Equal(t, r.Pos(), got.Pos())
		assert.Len(t, got.Media, len(r.Media), "rule %d", i)
		assert.Equal(t, r.Layer, got.Layer, "rule %d", i)
		for j := range r.Media {
			assert.Equal(t, whole.Media[r.Media[j]].Written(), joined.Media[got.Media[j]].Written())
		}
	}
	assert.Equal(t, namedLayers(whole.Layers), namedLayers(joined.Layers))
	assert.Equal(t, whole.FontFaces(), joined.FontFaces())
	assert.Len(t, joined.Rules, 6)
}

// namedLayers are the layers in their order, an anonymous one (named by a
// number the sheet gives it) as "".
func namedLayers(layers []string) []string {
	named := make([]string, len(layers))
	for i, name := range layers {
		if !strings.HasPrefix(name, "\x00") {
			named[i] = name
		}
	}

	return named
}

// ruleHolds reports whether every @media rule the i-th rule of s stands in
// holds for m.
func ruleHolds(s *Sheet, i int, m Media) bool {
	for _, j := range s.Rules[i].Media {
		if !(MediaQueries{list: s.Media[j]}).Hold(m) {
			return false
		}
	}

	return true
}

func TestJoinPutsEveryRuleInTheMediaItIsGiven(t *testing.T) {
	parts, _ := ParseRules("", `p { color: #f00 } @media (min-height: 5px) { p { width: 3px } }`)
	joined, warns := Join("style", "(min-width: 600px)", parts)
	assert.Empty(t, warns)
	p := dom.NewElement(dom.P)
	narrow := Media{Width: 500, Height: 500}
	wide := Media{Width: 700, Height: 500}
	for i := range joined.Rules {
		assert.False(t, ruleHolds(joined, i, narrow), "rule %d under 600px", i)
		assert.True(t, ruleHolds(joined, i, wide), "rule %d at 700px", i)
	}
	assert.True(t, joined.Rules[0].Selectors()[0].Matches(p))
	assert.Contains(t, SheetText(joined), "@media (min-width: 600px) { p {")

	_, warns = Join("style", "(what", parts)
	assert.NotEmpty(t, warns)
}

func TestTwoJoinedSheetsNameOneLayerAndKeepTheirNamelessOnesApart(t *testing.T) {
	a, _ := ParseRules("", `@layer one { p { color: #f00 } } @layer { p { color: #0f0 } }`, Browser())
	b, _ := ParseRules("", `@layer { p { color: #00f } } @layer one { p { width: 1px } }`, Browser())
	joined, _ := Join("style", "", append(a, b...))
	require.Len(t, joined.Rules, 4)
	assert.Equal(t, joined.Rules[0].Layer, joined.Rules[3].Layer)
	assert.NotEqual(t, joined.Rules[1].Layer, joined.Rules[2].Layer)
	assert.Len(t, joined.Layers, 3)
}
