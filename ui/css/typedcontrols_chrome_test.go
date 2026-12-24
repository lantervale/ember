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

// A script reads both of a textarea no rule names, as of one told auto or both.
func TestChromeComputesTheResizeOfATextareaAsBoth(t *testing.T) {
	server, _ := chrome.Serve(t, ui.NewDocument(), nil, 0)
	session := chrome.Open(t, server.URL, geom.V2(200, 200), 1)

	var computed map[string]string
	session.Eval(`(() => {
	const read = {};
	for (const declared of ["", "auto", "both"]) {
		const area = document.createElement("textarea");
		area.style.resize = declared;
		document.body.append(area);
		read[declared] = getComputedStyle(area).resize;
	}
	return read;
})()`, &computed)

	t.Logf("getComputedStyle(textarea).resize by what is declared: %v", computed)
	assert.Equal(t, map[string]string{
		"":     "both",
		"auto": "both",
		"both": "both",
	}, computed)
}

func nameAndValue(t *testing.T, text string) (string, string) {
	t.Helper()
	name, value, declared := strings.Cut(text, ": ")
	require.True(t, declared, text)

	return name, value
}
