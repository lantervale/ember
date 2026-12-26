//go:build chrome

package css_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// escapedByChrome are the names Chrome computes to a word with escapes, where ember
// keeps a string (docs/05-ui/10-missing.md), by ember's.
func escapedByChrome() map[string]string {
	return map[string]string{
		`"two words"`: `two\ words`,
		`"a\\b\"c"`:   `a\\b\"c`,
	}
}

// Chrome reads the text of an animation written in Go as ember reads the animation.
func TestAnAnimationWrittenInGoIsReadAsInChrome(t *testing.T) {
	computed := map[string]map[string]string{}
	for text, group := range animations() {
		sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Tag("p"), group))
		require.Empty(t, warns)
		said, err := css.RuleText(sheet.Rules[0].Rule)
		require.NoError(t, err)

		block := strings.TrimSuffix(strings.TrimPrefix(said, "p { "), " }")
		computed[block] = map[string]string{}
		for _, declaration := range group {
			name := declaration.Name()
			value := computedUnder(sheet, name)
			if escaped, differs := escapedByChrome()[value]; differs {
				value = escaped
			}
			computed[block][name] = value
		}
		require.Len(t, computed[block], 9, text)
	}
	asked, err := json.Marshal(computed)
	require.NoError(t, err)

	var want map[string]map[string]string
	ask(t, geom.V2(400, 300), `
const read = {};
for (const [block, longhands] of Object.entries(`+string(asked)+`)) {
	const box = document.createElement("p");
	box.style.cssText = block;
	document.body.appendChild(box);
	read[block] = {};
	for (const name of Object.keys(longhands)) {
		read[block][name] = getComputedStyle(box).getPropertyValue(name);
	}
}
return read;`, &want)

	for block, longhands := range computed {
		assert.Equal(t, want[block], longhands, block)
	}
}

// Chrome takes none of the longhands a sheet drops an animation for.
func TestChromeTakesNoAnimationASheetDrops(t *testing.T) {
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	for name, value := range map[string]string{
		"animation-duration":        "-1s",
		"animation-iteration-count": "-1",
		"animation-timing-function": "steps(0)",
	} {
		assert.False(t, session.Takes(name, value), name+": "+value)
	}
}
