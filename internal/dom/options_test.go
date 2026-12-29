package dom_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/dom"
)

// TestASelectCountsTheOptionsThatHTMLCounts has an option in each place below a select: Chrome 159
// counts the same.
func TestASelectCountsTheOptionsThatHTMLCounts(t *testing.T) {
	for path, counted := range map[string]bool{
		"":                      true,
		"div":                   true,
		"optgroup":              true,
		"div optgroup div":      true,
		"hr":                    false,
		"datalist":              false,
		"select":                false,
		"option":                false,
		"optgroup optgroup":     false,
		"optgroup div optgroup": false,
		"optgroup hr":           false,
	} {
		t.Run(path, func(t *testing.T) {
			list, option := element("select"), element("option")
			in := list
			for _, name := range strings.Fields(path) {
				inner := element(name)
				in.Append(inner)
				in = inner
			}
			in.Append(option)

			if got := slices.Contains(dom.Options(list), option); got != counted {
				t.Errorf("counted: %v, want %v", got, counted)
			}
		})
	}
}

func element(name string) *dom.Node { return dom.NewElementNS(htmlSpace, name) }
