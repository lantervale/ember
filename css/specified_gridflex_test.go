package css //nolint:testpackage // reads the package's specified forms

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGapsFlexAndGridTemplatesAreSpecifiedAsChromeSerializesThem(t *testing.T) {
	cases := []struct{ name, value, want string }{
		{"gap", "normal normal", "normal"},
		{"gap", "10px 10px", "10px"},
		{"gap", "0 20%", "0px 20%"},
		{"grid-gap", "20% 20%", "20%"},
		{"flex", "none", "0 0 auto"},
		{"flex", "1", "1 1 0%"},
		{"flex", "6px 4", "4 1 6px"},
		{"flex", "1 2 0", "1 2 0px"},
		{"flex", "auto 0", "0 1 auto"},
		{"flex-flow", "nowrap column", "column"},
		{"flex-flow", "wrap row-reverse", "row-reverse wrap"},
		{"flex-flow", "nowrap", "row"},
		{"flex-flow", "row wrap", "wrap"},
		{"grid-auto-flow", "row dense", "dense"},
		{"grid-auto-flow", "dense column", "column dense"},
		{"grid-auto-flow", "row", "row"},
		{"grid-template-columns", "[] 150px [] 1fr []", "150px 1fr"},
		{"grid-template-rows", "repeat(1, [] 10px [])", "repeat(1, 10px)"},
		{"grid-template-rows", "[a] 10px [b c]", "[a] 10px [b c]"},
		{"grid-template-rows", "subgrid []", "subgrid []"},
		{"grid-template-rows", "subgrid [a] [b] [] [c]", "subgrid [a] [b] [] [c]"},
		{"grid-template-columns", "subgrid [] [] [] []", "subgrid [] [] [] []"},
		{"grid-template-columns", "subgrid repeat(auto-fill, [])", "subgrid repeat(auto-fill, [])"},
		{"grid-template-columns", "subgrid [] repeat(2, []) []", "subgrid [] repeat(2, []) []"},
		{"grid-template-areas", `"  a  	  b  "`, `"a b"`},
		{"grid-template-areas", `"first ..." "a b"`, `"first ." "a b"`},
		{"grid-template-areas", "none", "none"},
		{"columns", "auto 3", "3"},
		{"columns", "10em auto", "10em"},
		{"columns", "3 10em", "10em 3"},
		{"grid-row-start", "+90", "90"},
		{"grid-column-start", "SpAn i 2", "span 2 i"},
		{"grid-row-end", "2 i span", "span 2 i"},
		{"grid-row-start", "az 2", "2 az"},
		{"grid-column-end", "AuTo", "auto"},
		{"grid-row", "auto / auto", "auto"},
		{"grid-row", "-zπ/-zπ", "-zπ"},
		{"grid-column", "i SpAn", "span i"},
		{"grid-area", "span 1 i", "span i"},
		{"grid-area", "i 2 SpAn", "span 2 i"},
		{"grid-area", "auto / auto / auto / auto", "auto"},
		{"grid-area", "1 / i  / auto / i", "1 / i"},
		{"grid-area", "+90 -a-", "90 -a-"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, Specified(c.name, componentsOf(c.value)), "%s: %s", c.name, c.value)
	}
}
