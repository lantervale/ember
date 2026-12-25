//go:build chrome

package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/chrome"
)

// Chrome takes how a flex container wraps and where its lines stand as given in
// Go, writes each back the same, and takes none of the values a sheet drops.
func TestChromeTakesAWrapAndItsLinesWrittenInGo(t *testing.T) {
	server, _ := chrome.Serve(t, ui.NewDocument(), nil, 0)
	session := chrome.Open(t, server.URL, geom.V2(200, 200), 1)

	for text := range wrapDeclarations() {
		name, value := nameAndValue(t, text)
		assert.Equal(t, value, session.Written(name, value), text)
	}

	for text := range refusedWraps() {
		name, value := nameAndValue(t, text)
		assert.False(t, session.Takes(name, value), text)
	}
}
