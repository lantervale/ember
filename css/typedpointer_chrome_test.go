//go:build chrome

package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
)

// onlyChromes are the values of pointer-events Chrome takes, for SVG's shapes,
// that ember's parser refuses and Go cannot give. One that Chrome refuses one day
// fails here, for its line to go.
//
//nolint:gochecknoglobals // a test's table
var onlyChromes = []string{
	"visiblePainted", "visibleFill", "visibleStroke", "visible",
	"painted", "fill", "stroke", "all", "bounding-box",
}

// Chrome takes whether the pointer finds an element as given in Go and writes it
// back the same; it takes SVG's values too, which ember does not.
func TestChromeTakesPointerEventsWrittenInGo(t *testing.T) {
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	for text := range pointerDeclarations() {
		name, value := nameAndValue(t, text)
		assert.Equal(t, value, session.Written(name, value), text)
	}

	for _, value := range onlyChromes {
		assert.True(t, session.Takes("pointer-events", value), value)
	}
}
