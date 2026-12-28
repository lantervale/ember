//go:build chrome

package css_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
)

// Chrome sets each longhand of a background as Go does: given background: none, a
// style holds none for the picture and initial for the rest.
func TestChromeSetsTheLonghandsOfABackgroundAsGoDoes(t *testing.T) {
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	for text, given := range backgrounds() {
		if text == "url(a.png)" {
			continue // Chrome writes the address back whole, joined to the page's
		}
		inGo := backgroundLonghands(t, given)
		names := make([]string, 0, len(inGo))
		for name := range inGo {
			names = append(names, name)
		}
		arguments, err := json.Marshal([]any{text, names})
		require.NoError(t, err)

		var longhands map[string]string
		session.Eval(`(([value, names]) => {
	const style = document.createElement("div").style;
	style.setProperty("background", value);
	const held = {};
	for (const name of names) {
		held[name] = style.getPropertyValue(name);
	}
	return held;
})(`+string(arguments)+`)`, &longhands)

		assert.Equal(t, inGo, longhands, text)
	}
}
