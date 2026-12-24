//go:build chrome

package css_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/chrome"
)

// Chrome takes what these properties are given in Go, writes it back the same, and
// takes none of the values a sheet drops.
func TestChromeTakesAControlATableAndALineOfTextWrittenInGo(t *testing.T) {
	server, _ := chrome.Serve(t, ui.NewDocument(), nil, 0)
	session := chrome.Open(t, server.URL, geom.V2(200, 200), 1)

	for text := range controlDeclarations() {
		name, value := nameAndValue(t, text)
		assert.Equal(t, value, session.Written(name, value), text)
	}

	for text := range refusedDeclarations() {
		name, value := nameAndValue(t, text)
		assert.False(t, session.Takes(name, value), text)
	}
}

// A textarea's resize: auto computes both, the word ResizeBoth is written by.
func TestChromeComputesTheResizeOfATextareaAsBoth(t *testing.T) {
	server, _ := chrome.Serve(t, ui.NewDocument(), nil, 0)
	session := chrome.Open(t, server.URL, geom.V2(200, 200), 1)

	var resize string
	session.Eval(`getComputedStyle(document.body.appendChild(document.createElement("textarea"))).resize`, &resize)

	assert.Equal(t, "both", resize)
}

func nameAndValue(t *testing.T, text string) (string, string) {
	t.Helper()
	name, value, declared := strings.Cut(text, ": ")
	require.True(t, declared, text)

	return name, value
}
