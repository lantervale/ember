package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
)

// ui reads no @namespace: a selector with a namespace prefix matches
// nothing it can tell, so a browser's sheet drops it from its list
// without a word, and a :not() of it drops the rule, as before dead
// selectors (decision 0278 makes an unknown element real instead).
func TestANamespacePrefixDropsItsSelectorWithoutAWord(t *testing.T) {
	sheet, warns := css.Parse("", `html, a|p, div { margin: 0 }
a|* { width: 1px }
*|*:not(a|*) { height: 1px }
p:is(a|p, div) { top: 1px }`, css.Browser())
	require.Len(t, warns, 1)
	assert.Contains(t, warns[0].Msg, "rule dropped")
	assert.Equal(t, 3, warns[0].Pos.Line, "the :not() of a namespace")
	require.Len(t, sheet.Rules, 2)
	assert.Len(t, sheet.Rules[0].Selectors(), 2, "a|p dropped from the list")
	assert.Equal(t, "div", css.SelectorText(sheet.Rules[0].Selectors()[1]))
	assert.Len(t, sheet.Rules[1].Selectors()[0].Compounds()[0].Classes(), 0)
	assert.Equal(t, 4, sheet.Rules[1].Pos().Line, ":is() drops a|p and keeps div")
}
