//go:build chrome

package css_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/internal/chrome"
)

// Chrome takes every value the default look declares, and writes it back the same.
func TestChromeDeclaresTheDefaultLookAsWritten(t *testing.T) {
	sheet := css.LookInGo()
	server, _ := chrome.Serve(t, ui.NewDocument(), nil, 0)
	session := chrome.Open(t, server.URL, geom.V2(200, 200), 1)

	asked := map[string]bool{}
	for i := range sheet.Rules {
		declarations := sheet.Rules[i].Declarations()
		list := make([]*css.Declaration, len(declarations))
		for at := range declarations {
			list[at] = &declarations[at]
		}

		for _, declared := range css.DeclaredOf(list) {
			text := declared.Name + ": " + declared.Value
			if asked[text] {
				continue
			}
			asked[text] = true

			assert.Equal(t, declared.Value, setInChrome(t, session, declared), text)
		}
	}
}

// setInChrome is what a style in Chrome gives for the property once it is set to
// the declared value, "" where Chrome refuses it.
func setInChrome(t *testing.T, session *chrome.Session, declared css.Declared) string {
	t.Helper()
	arguments, err := json.Marshal([]string{declared.Name, declared.Value})
	require.NoError(t, err)

	var written string
	session.Eval(`(([name, value]) => {
		const style = document.createElement("div").style;
		style.setProperty(name, value);
		return style.getPropertyValue(name);
	})(`+string(arguments)+`)`, &written)

	return written
}
