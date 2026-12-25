//go:build chrome

package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/chrome"
)

// Chrome takes the forms of a font given in Go, writes each back the same, the
// shorthand too, and takes none of those a sheet drops.
func TestChromeTakesTheFormsOfAFontWrittenInGo(t *testing.T) {
	server, _ := chrome.Serve(t, ui.NewDocument(), nil, 0)
	session := chrome.Open(t, server.URL, geom.V2(200, 200), 1)

	for text := range fontVariantDeclarations() {
		name, value := nameAndValue(t, text)
		assert.Equal(t, value, session.Written(name, value), text)
	}

	for text := range fontVariantShorthands() {
		assert.Equal(t, text, session.Written("font-variant", text), text)
	}

	for text := range refusedFontVariants() {
		name, value := nameAndValue(t, text)
		assert.False(t, session.Takes(name, value), text)
	}
}
