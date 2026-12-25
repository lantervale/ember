//go:build chrome

package css_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/chrome"
)

// Chrome gives a font told a keyword the longhands Font gives it in Go, each with
// that keyword.
func TestChromeGivesAFontsKeywordToTheLonghandsGoDoes(t *testing.T) {
	server, _ := chrome.Serve(t, ui.NewDocument(), nil, 0)
	session := chrome.Open(t, server.URL, geom.V2(200, 200), 1)

	for keyword, group := range fontKeywords() {
		var declared map[string]string
		session.Eval(`(() => {
	const style = document.createElement("div").style;
	style.setProperty("font", `+"`"+keyword+"`"+`);
	const declared = {};
	for (let i = 0; i < style.length; i++) {
		declared[style.item(i)] = style.getPropertyValue(style.item(i));
	}
	return declared;
})()`, &declared)

		var names []string
		for _, declaration := range group {
			names = append(names, declaration.Name())
			assert.Equal(t, keyword, declared[declaration.Name()], declaration.Name())
		}
		var chromes []string
		for name := range declared {
			chromes = append(chromes, name)
		}
		slices.Sort(names)
		slices.Sort(chromes)
		assert.Equal(t, chromes, names, keyword)
	}
}
