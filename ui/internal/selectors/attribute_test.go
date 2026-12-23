package selectors_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/selectors"
)

func elementWith(tag dom.Tag, name, value string) *dom.Node {
	e := dom.NewElement(tag)
	e.SetAttr(name, value)

	return e
}

func TestAnAttributeSelectorMatchesByItsComparison(t *testing.T) {
	data := selectors.Attr("data-x")

	tests := map[string]struct {
		selector selectors.Attribute
		matched  []string
		missed   []string
	}{
		"present":  {data, []string{"", "a"}, nil},
		"equals":   {data.Equals("ab"), []string{"ab"}, []string{"", "a", "abc", "AB"}},
		"nothing":  {data.Equals(""), []string{""}, []string{"a"}},
		"word":     {data.Word("ab"), []string{"ab", "x ab\ty"}, []string{"", "abc", "x-ab"}},
		"dash":     {data.Dash("en"), []string{"en", "en-GB"}, []string{"", "eng", "fr-en"}},
		"starts":   {data.Starts("ab"), []string{"ab", "abc"}, []string{"", "xab"}},
		"ends":     {data.Ends("ab"), []string{"ab", "xab"}, []string{"", "abc"}},
		"contains": {data.Contains("ab"), []string{"ab", "xaby"}, []string{"", "a b"}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			for _, value := range test.matched {
				e := elementWith(dom.Div, "data-x", value)
				assert.True(t, test.selector.Matches(e), "%q", value)
			}
			for _, value := range test.missed {
				e := elementWith(dom.Div, "data-x", value)
				assert.False(t, test.selector.Matches(e), "%q", value)
			}
			assert.False(t, test.selector.Matches(dom.NewElement(dom.Div)), "without the attribute")
		})
	}
}

func TestAnEmptyOrSpacedPartMatchesNothing(t *testing.T) {
	data := selectors.Attr("data-x")
	e := elementWith(dom.Div, "data-x", "a b")

	assert.False(t, data.Word("").Matches(e))
	assert.False(t, data.Word("a b").Matches(e))
	assert.False(t, data.Starts("").Matches(e))
	assert.False(t, data.Ends("").Matches(e))
	assert.False(t, data.Contains("").Matches(e))
}

func TestCaseCountsAsHTMLSaysUnlessTheSelectorSays(t *testing.T) {
	data := selectors.Attr("data-x").Equals("ab")
	align := selectors.Attr("align").Equals("left")
	divData := elementWith(dom.Div, "data-x", "AB")
	divAlign := elementWith(dom.Div, "align", "LEFT")
	svgAlign := elementWith(dom.Svg, "align", "LEFT")

	assert.False(t, data.Matches(divData))
	assert.True(t, data.CaseInsensitive().Matches(divData))
	assert.True(t, align.Matches(divAlign))
	assert.False(t, align.CaseSensitive().Matches(divAlign))
	assert.False(t, align.Matches(svgAlign), "HTML's list is for HTML's elements")
	assert.True(t, align.CaseInsensitive().Matches(svgAlign))
}

func TestOnlyASCIILettersFold(t *testing.T) {
	kelvin := elementWith(dom.Div, "data-x", "\u212a")
	k := selectors.Attr("data-x").Equals("k").CaseInsensitive()

	assert.False(t, k.Matches(kelvin))
}

func TestTheLastWordOnTheCaseWins(t *testing.T) {
	a := selectors.Attr("align").Equals("left")

	assert.Equal(t, a.CaseSensitive(), a.CaseInsensitive().CaseSensitive())
	assert.Equal(t, a.CaseInsensitive(), a.CaseSensitive().CaseInsensitive())
}

func TestAnAttributeSelectorIsReadBack(t *testing.T) {
	a := selectors.Attr("DATA-X").Starts("Ab").CaseSensitive()

	assert.Equal(t, "data-x", a.Name())
	assert.Equal(t, selectors.Starts, a.Comparison())
	assert.Equal(t, "Ab", a.Value())
	assert.Equal(t, selectors.CaseSensitive, a.Case())
}

func TestAComparisonLeavesItsSelectorAsItWas(t *testing.T) {
	present := selectors.Attr("data-x")

	_ = present.Equals("a").CaseInsensitive()

	assert.Equal(t, selectors.Attr("data-x"), present)
}
