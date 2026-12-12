package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
)

// A browser's sheet keeps a selector naming an element ui has none of,
// as Chrome keeps one naming an element it has none of: it is read,
// written back and matches nothing, and a :not() of it matches
// everything.
func TestABrowsersSheetKeepsASelectorNamingAnElementUIHasNotDead(t *testing.T) {
	sheet, warns := css.Parse("", `html, applet, div { margin: 0 }
video, e-page-transition { width: 1px }
p:not(video) { height: 1px }
p:is(video, div) { top: 1px }
p:has(video) { left: 1px }`, css.Browser())
	require.Empty(t, warns)
	require.Len(t, sheet.Rules, 5)

	kept := sheet.Rules[0].Selectors
	require.Len(t, kept, 3)
	assert.Equal(t, "applet", kept[1].String(), "written as read")
	assert.Equal(t, "video, e-page-transition", sheet.Rules[1].Selectors[0].String()+", "+
		sheet.Rules[1].Selectors[1].String(), "a rule of dead selectors alone is kept")
	assert.Equal(t, css.Specificity{0, 0, 1}, sheet.Rules[0].Selectors[1].Specificity, "weighs as its element")
	assert.Equal(t, css.Specificity{0, 0, 2}, sheet.Rules[3].Selectors[0].Specificity, ":is() weighs its dead one too")
}
