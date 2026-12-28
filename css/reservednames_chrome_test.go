//go:build chrome

package css_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
)

// No property that takes names takes one that stands for a value of every property, or
// default, as a name, beside another one or in brackets: held to Chrome.
func TestTheWordsOfEveryPropertyAreNoNamesAsInChrome(t *testing.T) {
	properties := []string{
		"will-change", "container-name", "counter-reset", "counter-set", "counter-increment", "view-transition-name",
		"view-transition-class", "animation-name", "animation", "transition-property", "transition", "anchor-name",
		"anchor-scope", "position-anchor", "scroll-timeline-name", "view-timeline-name", "timeline-scope",
		"grid-row-start", "grid-area", "grid-template-columns", "font-family", "list-style-type", "color-scheme",
	}
	var declared [][2]string
	for _, word := range []string{"initial", "inherit", "unset", "revert", "revert-layer", "Revert-Rule", "default"} {
		for _, property := range properties {
			for _, form := range []string{"x, %s", "x %s", "%s x", "--x, %s", "1s %s", "[%s] 1px", "2 %s"} {
				declared = append(declared, [2]string{property, fmt.Sprintf(form, word)})
			}
		}
	}

	asked, err := json.Marshal(declared)
	require.NoError(t, err)
	found, err := uichrome.Eval(usual.Document(), geom.V2(100, 100), fmt.Sprintf(
		`return %s.map(([property, value]) => CSS.supports(property, value))`, asked))
	require.NoError(t, err)
	var taken []bool
	require.NoError(t, json.Unmarshal(found, &taken))
	require.Len(t, taken, len(declared))

	for i, d := range declared {
		declarations, _ := css.ParseInline(d[0] + ": " + d[1])
		assert.Equal(t, taken[i], len(declarations) > 0, "%s: %s", d[0], d[1])
	}
}
