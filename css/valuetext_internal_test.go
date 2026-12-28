package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A value read once for every element keeps its place in the sheet's text: its tokens
// would weigh ten times it, for the day a script asks.
func TestAValueKeepsItsTextInPlaceOfItsTokens(t *testing.T) {
	t.Parallel()
	for declared, want := range map[string]struct{ text, written string }{
		"color: red":                               {text: "red", written: "red"},
		"color: red !important":                    {text: "red", written: "red"},
		"color: red/* so */ !important":            {text: "red/* so */", written: "red"},
		"margin: 1px/**/2px":                       {text: "1px/**/2px", written: "1px2px"},
		"margin: 1px  2px ;":                       {text: "1px  2px", written: "1px 2px"},
		`font-family: "A \"b\"", c\64 `:            {text: `"A \"b\"", c\64 `, written: `"A \"b\"", cd`},
		"width: calc(1px + (2px * 3))":             {text: "calc(1px + (2px * 3))", written: "calc(1px + (2px * 3))"},
		"width: calc(1px + 2px":                    {text: "calc(1px + 2px", written: "calc(1px + 2px)"},
		"color: var(--ink)":                        {written: "var(--ink)"},
		"--ink:  red":                              {written: "red"},
		"width: calc(1px * sibling-index())":       {written: "calc(1px * sibling-index())"},
		"display: -webkit-inline-flex":             {written: "inline-flex"},
		"-webkit-transition: -webkit-transform 1s": {written: "transform 1s"},
	} {
		declarations, warns := ParseInline(declared, Browser())
		require.Empty(t, warns, declared)
		require.Len(t, declarations, 1, declared)
		kept := sourceOf(&declarations[0])

		assert.Equal(t, want.text, kept.text, declared)
		assert.Equal(t, want.text == "", kept.tokens != nil, declared)
		assert.Equal(t, want.written, declaredValue(&declarations[0]), declared)
	}
}

// Each declaration of a sheet has its own words, wherever the lines of the sheet end.
func TestEachValueOfASheetHasItsOwnText(t *testing.T) {
	t.Parallel()
	const src = "/* é */ .a { color: red;\r\n margin: 0 auto }\r\n" +
		"@media screen { .b { width: 3px } .c { .d & { top: 4px } } }"
	sheet, warns := Parse("a.css", src, Browser())
	require.Empty(t, warns)

	var texts []string
	for i := range sheet.Rules {
		for j := range sheet.Rules[i].Declarations() {
			texts = append(texts, sourceOf(&sheet.Rules[i].Declarations()[j]).text)
		}
	}

	assert.Equal(t, []string{"red", "0 auto", "3px", "4px"}, texts)
}
