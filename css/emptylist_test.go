package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAnEmptyListOfSelectorsMatchesNothing has the answers of Chrome 159. GitHub's sheets have such
// rules, which lay what they match over the whole page.
func TestAnEmptyListOfSelectorsMatchesNothing(t *testing.T) {
	const rule = " { z-index: 7 }"
	page := spacesPage()
	every := page.taken("*" + rule)

	for selector, want := range map[string]string{
		":is()":                     "",
		":where()":                  "",
		":is( )":                    "",
		":is(/**/)":                 "",
		":is(,)":                    "",
		"*:is()":                    "",
		"#inOwn:is()":               "",
		"#inOwn:is(#inSVG,)":        "",
		"#inOwn:where(,#inSVG)":     "",
		"#inOwn:is(,#inOwn)":        "inOwn",
		"#inSVG:is(#inOwn,,#inSVG)": "inSVG",
		":is(:is())":                "",
		":nth-child(n of :is())":    "",
		":has(:is())":               "",
		":is() *":                   "",
		"#inOwn, :is()":             "inOwn",
		":not(:is())":               every,
	} {
		t.Run(selector, func(t *testing.T) {
			assert.Equal(t, want, page.taken(selector+rule))
			assert.Equal(t, want, page.taken("@layer x { @media all { "+selector+rule+" } }"), "in groups")
		})
	}
}

// TestAListWithAnEmptyPartIsNotSupported has the answers of Chrome 159.
func TestAListWithAnEmptyPartIsNotSupported(t *testing.T) {
	page := spacesPage()
	for selector, want := range map[string]string{
		":is()":       "",
		":where()":    "",
		":is(,)":      "",
		":is(a,)":     "",
		":is(,a)":     "",
		":is(a,,b)":   "",
		":not(:is())": "",
		":has(:is())": "",
		":is(a)":      "inOwn",
	} {
		t.Run(selector, func(t *testing.T) {
			assert.Equal(t, want, page.taken("@supports selector("+selector+") { #inOwn { z-index: 7 } }"))
		})
	}
}
