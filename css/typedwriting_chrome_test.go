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

// Chrome takes how a text is written and where an item stands as given in Go, writes
// each back the same, and takes none of the values a sheet drops.
func TestChromeTakesHowATextIsWrittenInGo(t *testing.T) {
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	taken := decorationDeclarations()
	maps.Copy(taken, writingDeclarations())
	maps.Copy(taken, placeDeclarations())
	for text := range taken {
		name, value := nameAndValue(t, text)
		assert.Equal(t, value, session.Written(name, value), text)
	}

	for text := range refusedWriting() {
		name, value := nameAndValue(t, text)
		assert.False(t, session.Takes(name, value), text)
	}
}
