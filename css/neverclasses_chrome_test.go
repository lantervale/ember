//go:build chrome

package css_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
)

// Each name in the places a sheet writes it, and what follows a pseudo-element: Chrome reads those
// ui reads, and writes them back the same.
func TestTheNamesThatStyleNothingAreReadAsInChrome(t *testing.T) {
	var asked []string
	for _, name := range chromesOwn() {
		asked = append(asked, name, "a"+name, "*"+name, "a:hover"+name, "a"+name+"()", "a"+name+" b", "a"+name+"::before",
			"a:not("+name+")", "a:has("+name+")", "a::before"+name, "a::part(x)"+name)
		if class := !strings.HasPrefix(name, "::"); class {
			asked = append(asked, "a:is("+name+", b)", ":host("+name+")")
		}
	}
	for selector := range whatFollows() {
		asked = append(asked, selector)
	}
	sent, err := json.Marshal(asked)
	require.NoError(t, err)
	var chromes map[string]string
	ask(t, geom.V2(400, 300), fmt.Sprintf(`
		const sheet = new CSSStyleSheet();
		const written = (selector) => {
			try {
				sheet.insertRule(selector + "{}", 0);
			} catch {
				return "refused";
			}
			return sheet.cssRules[0].selectorText;
		};
		return Object.fromEntries(%s.map(selector => [selector, written(selector)]));
	`, sent), &chromes)

	for _, selector := range asked {
		ours := "refused"
		if read, wrong := css.ParseSelectors(selector); wrong == nil {
			ours = css.SelectorText(read[0])
		}

		assert.Equal(t, chromes[selector], ours, selector)
	}
}
