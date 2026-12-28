//go:build chrome

package css_test

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
)

// Chrome takes the generated text given in Go, writes each value back the same, and
// takes none of the values a sheet drops.
func TestChromeTakesTheGeneratedTextWrittenInGo(t *testing.T) {
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	taken := contentDeclarations()
	maps.Copy(taken, attributeContent())
	maps.Copy(taken, countDeclarations())
	for text := range taken {
		name, value := nameAndValue(t, text)
		assert.Equal(t, value, session.Written(name, value), text)
	}

	for text := range refusedContent() {
		name, value := nameAndValue(t, text)
		assert.False(t, session.Takes(name, value), text)
	}

	for text := range unstyledCounters() {
		name, value := nameAndValue(t, text)
		assert.True(t, session.Takes(name, value), "%s: refused by Chrome too now, it can move to refusedContent", text)
	}
}
