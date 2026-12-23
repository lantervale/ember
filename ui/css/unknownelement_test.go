package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
)

// A selector naming an element ui has no tag for (applet, a custom
// element) names the elements of that name, which ui.Element makes:
// read without a word in a page's sheet and a screen's alike, kept with
// the others of its rule, as in Chrome (decision 0278).
func TestASelectorNamingAnElementUIHasNoTagForIsKeptWithoutAWord(t *testing.T) {
	for _, browser := range []bool{true, false} {
		var opts []css.ParseOption
		if browser {
			opts = append(opts, css.Browser())
		}
		sheet, warns := css.Parse("", `html, applet, div, object.wide > p, video:not(.x) { margin: 0 }
video, e-page-transition { width: 1px }
p:not(video) { height: 1px }`, opts...)
		require.Empty(t, warns, "browser %v", browser)
		require.Len(t, sheet.Rules, 3, "browser %v", browser)
		assert.Len(t, sheet.Rules[0].Selectors(), 5)
		assert.Equal(t, "applet", css.SelectorText(sheet.Rules[0].Selectors()[1]))
		assert.Equal(t, "video:not(.x)", css.SelectorText(sheet.Rules[0].Selectors()[4]))
		assert.Equal(t, css.Specificity{0, 0, 1}, sheet.Rules[0].Selectors()[1].Specificity(), "weighs as an element")
	}
}

func TestABrowsersSheetRefusesARuleWhoseUnknownElementIsBadlyWritten(t *testing.T) {
	sheet, warns := css.Parse("",
		"test;\n@charset \"UTF-8\";\n.a, #b { color: red }\nvideo > p:hover, #c { color: green }", css.Browser())
	require.Len(t, warns, 1)
	assert.Contains(t, warns[0].Msg, `unexpected ";" in selector; rule dropped`)
	require.Len(t, sheet.Rules, 1)
	require.Len(t, sheet.Rules[0].Selectors(), 2)
	assert.Equal(t, "#c", css.SelectorText(sheet.Rules[0].Selectors()[1]))
}
