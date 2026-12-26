//go:build chrome

package css_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
)

// notInChrome are the values CSS has and Chrome 158 refuses: ember draws them.
//
//nolint:gochecknoglobals // a test's table
var notInChrome = []string{
	"text-transform: full-width",
	"text-transform: full-size-kana",
	"text-transform: uppercase full-width",
	"appearance: slider-vertical",
}

// Chrome takes what these properties are given in Go, writes it back the same, and
// takes none of the values a sheet drops. A value of notInChrome that it takes one
// day fails here, for its line to go.
func TestChromeTakesAControlATableAndALineOfTextWrittenInGo(t *testing.T) {
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	for text := range controlDeclarations() {
		name, value := nameAndValue(t, text)
		if slices.Contains(notInChrome, text) {
			assert.False(t, session.Takes(name, value), text)
			continue
		}

		assert.Equal(t, value, session.Written(name, value), text)
	}

	for text := range refusedDeclarations() {
		name, value := nameAndValue(t, text)
		assert.False(t, session.Takes(name, value), text)
	}
}

// A script reads both of a textarea no rule names, as of one told auto or both. The
// textareas stand in an empty frame: the page round it is ember's, whose sheet gives
// them no resize.
func TestChromeComputesTheResizeOfATextareaAsBoth(t *testing.T) {
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	var computed map[string]string
	session.Eval(`(() => {
	const frame = document.createElement("iframe");
	document.body.append(frame);
	const page = frame.contentDocument;
	const read = {};
	for (const declared of ["", "auto", "both"]) {
		const area = page.createElement("textarea");
		area.style.resize = declared;
		page.body.append(area);
		read[declared] = frame.contentWindow.getComputedStyle(area).resize;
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
